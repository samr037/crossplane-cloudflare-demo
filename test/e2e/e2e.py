#!/usr/bin/env python3
"""End-to-end tests of provider-cloudflare against a real Cloudflare account.

Every check is made twice: in Kubernetes (Ready condition) and in Cloudflare
(direct API call). Objects get a random prefix and are deleted at the end,
even when a test fails. Nothing proxied, no custom domain: no certificate is
issued, nothing appears in Certificate Transparency logs.

Environment
  CLOUDFLARE_API_TOKEN        required, token of the "default" ProviderConfig
  CLOUDFLARE_ACCOUNT_ID       required
  CLOUDFLARE_ZONE_ID          required, a test zone
  CLOUDFLARE_ZONE_NAME        required
  CLOUDFLARE_USER_TOKENS_TOKEN     optional, dashboard token with user "API Tokens: Edit"
  CLOUDFLARE_ACCOUNT_TOKENS_TOKEN  optional, dashboard token with account "API Tokens: Edit"
  E2E_R2=1                    optional, R2 must be enabled on the account
  E2E_KEEP=1                  optional, keep the objects for inspection
  E2E_UPGRADE_TO=<package>    optional, switch the provider package after the
                              drift phase and check nothing is recreated
                              (test/upgrade/run.sh sets it)

The current kubectl context must run Crossplane and provider-cloudflare with
the kinds of gitops/cloudflare/activation-policy.yaml active
(./quickstart/kind.sh does that).
"""
import json
import os
import random
import re
import string
import subprocess
import sys
import time
import urllib.error
import urllib.request

API = "https://api.cloudflare.com/client/v4"
G = "cloudflare.m.crossplane.io"
NS = os.environ.get("E2E_NAMESPACE", "e2e")
PREFIX = "e2e-" + "".join(random.choices(string.ascii_lowercase + string.digits, k=5))
MARKER = "Managed by Crossplane"

env = os.environ.get
TOKEN, ACC, ZONE, ZONE_NAME = (env(k) for k in
    ("CLOUDFLARE_API_TOKEN", "CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_ZONE_ID", "CLOUDFLARE_ZONE_NAME"))
if not all((TOKEN, ACC, ZONE, ZONE_NAME)):
    sys.exit(__doc__)
TOKENS = {"default": TOKEN, "user-tokens": env("CLOUDFLARE_USER_TOKENS_TOKEN"),
          "account-tokens": env("CLOUDFLARE_ACCOUNT_TOKENS_TOKEN")}

results = []  # (test, ok, detail, seconds); ok None = skipped
skipped = set()  # objects not created because of an account limit


# ------------------------------------------------------------------ helpers
def cf(method, path, body=None, identity="default"):
    req = urllib.request.Request(f"{API}/{path}", method=method,
                                 headers={"Authorization": f"Bearer {TOKENS[identity]}",
                                          "Content-Type": "application/json"},
                                 data=json.dumps(body).encode() if body is not None else None)
    try:
        with urllib.request.urlopen(req, timeout=30) as r:
            return r.status, json.loads(r.read() or b"{}")
    except urllib.error.HTTPError as e:
        try:
            return e.code, json.loads(e.read() or b"{}")
        except ValueError:
            return e.code, {}


def kubectl(*args, stdin=None, check=True):
    p = subprocess.run(["kubectl", *args], input=stdin, text=True, capture_output=True)
    if check and p.returncode:
        raise RuntimeError(f"kubectl {' '.join(args)}: {p.stderr.strip()}")
    return p.stdout


QUOTA_HINTS = ("maximum number", "quota", "limit reached", "upgrade your plan", "not entitled")


def record(test, ok, detail="", started=None):
    """ok: True pass, False fail, None skipped (account limit, not a provider issue)."""
    secs = round(time.time() - started, 1) if started else 0
    results.append((test, ok, detail, secs))
    label = {True: "PASS", False: "FAIL", None: "SKIP"}[ok]
    print(f"  {label}  {test:58} {detail} {f'({secs}s)' if started else ''}", flush=True)
    return ok


def sync_message(obj):
    conds = get(obj, "").get("status", {}).get("conditions", [])
    return " ".join(c.get("message", "") for c in conds if c.get("status") != "True")


def wait(pred, timeout=180, every=3):
    end = time.time() + timeout
    while time.time() < end:
        try:
            if pred():
                return True
        except Exception:  # noqa: BLE001 - transient API or kubectl errors
            pass
        time.sleep(every)
    return False


def mr(kind, group, name, fp, pc="default", policies=None, ext=None, conn=False):
    o = {"apiVersion": f"{group}.{G}/v1alpha1", "kind": kind,
         "metadata": {"name": f"{PREFIX}-{name}", "namespace": NS},
         "spec": {"forProvider": fp, "providerConfigRef": {"kind": "ProviderConfig", "name": pc}}}
    if ext:
        o["metadata"]["annotations"] = {"crossplane.io/external-name": ext}
    if policies:
        o["spec"]["managementPolicies"] = policies
    if conn:
        o["spec"]["writeConnectionSecretToRef"] = {"name": f"{PREFIX}-{name}"}
    return o


def ref(name):
    return {"name": f"{PREFIX}-{name}"}


def get(obj, path):
    return json.loads(kubectl("get", f"{obj['kind'].lower()}.{obj['apiVersion'].split('/')[0]}",
                              obj["metadata"]["name"], "-n", NS, "-o", "json"))


def ext_name(obj):
    return get(obj, "").get("metadata", {}).get("annotations", {}).get("crossplane.io/external-name", "")


def ready(obj):
    conds = get(obj, "").get("status", {}).get("conditions", [])
    return any(c["type"] == "Ready" and c["status"] == "True" for c in conds)


def exists(api_path, identity="default"):
    code, body = cf("GET", api_path, identity=identity)
    if code != 200 or not body.get("success"):
        return False
    res = body.get("result")
    if isinstance(res, list):
        return any(not r.get("deleted_at") for r in res)
    return bool(res) and not (isinstance(res, dict) and res.get("deleted_at"))


# ------------------------------------------------------------------ cases
# (test object, Cloudflare API path with {e} = external name, identity)
A = {"accountIdRef": ref("account")}
setting = cf("GET", f"zones/{ZONE}/settings/ip_geolocation")[1].get("result", {}).get("value", "on")
token_policy = [{"effect": "allow",
                 "permissionGroups": [{"id": "82e64a83756745bbbb1c9c2701bf816b"}],  # DNS Read
                 "resources": json.dumps({f"com.cloudflare.api.account.zone.{ZONE}": "*"},
                                         separators=(",", ":"))}]
imports = [
    (mr("Account", "iam", "account", {}, policies=["Observe"], ext=ACC), f"accounts/{ACC}", "default"),
    (mr("Zone", "zone", "zone", {}, policies=["Observe"], ext=ZONE), f"zones/{ZONE}", "default"),
]
cases = [
    (mr("DnsRecord", "dns", "txt", {"zoneIdRef": ref("zone"), "name": f"{PREFIX}.{ZONE_NAME}",
        "type": "TXT", "content": '"v1"', "ttl": 300, "proxied": False}),
     f"zones/{ZONE}/dns_records/{{e}}", "default"),
    (mr("ZoneSetting", "performance", "ipgeo", {"zoneIdRef": ref("zone"),
        "settingId": "ip_geolocation", "value": setting},  # current value: no change
        # a setting cannot be deleted: manage it without the Delete action
        policies=["Observe", "Create", "Update", "LateInitialize"]),
     f"zones/{ZONE}/settings/ip_geolocation", "default"),
    (mr("RuleList", "security", "ips", {**A, "kind": "ip", "name": f"{PREFIX.replace('-', '_')}_ips",
        "items": [{"ip": "192.0.2.10", "comment": "TEST-NET-1"}]}),
     f"accounts/{ACC}/rules/lists/{{e}}", "default"),
    (mr("TurnstileWidget", "security", "turnstile", {**A, "name": PREFIX, "domains": [ZONE_NAME],
        "mode": "managed"}), f"accounts/{ACC}/challenges/widgets/{{e}}", "default"),
    (mr("WorkersScript", "workers", "worker", {**A, "scriptName": f"{PREFIX}-worker",
        "mainModule": "worker.js",
        "content": "export default { fetch() { return new Response('e2e') } }"}),
     f"accounts/{ACC}/workers/scripts/{{e}}/settings", "default"),
    (mr("WorkersKvNamespace", "workers", "kv", {**A, "title": f"{PREFIX}-kv"}),
     f"accounts/{ACC}/storage/kv/namespaces/{{e}}", "default"),
    (mr("D1Database", "storage", "d1", {**A, "name": f"{PREFIX}-d1"}),
     f"accounts/{ACC}/d1/database/{{e}}", "default"),
    (mr("Queue", "storage", "queue", {**A, "queueName": f"{PREFIX}-queue"}),
     f"accounts/{ACC}/queues/{{e}}", "default"),
    (mr("ZeroTrustTunnelCloudflared", "tunnel", "tunnel", {**A, "name": f"{PREFIX}-tunnel",
        "configSrc": "cloudflare"}), f"accounts/{ACC}/cfd_tunnel/{{e}}", "default"),
    (mr("ZeroTrustTunnelCloudflaredConfig", "tunnel", "tunnel", {**A, "tunnelIdRef": ref("tunnel"),
        "config": {"ingress": [{"service": "http_status:404"}]}}),
     f"accounts/{ACC}/cfd_tunnel/{{e}}/configurations", "default"),
    (mr("ZeroTrustTunnelCloudflaredVirtualNetwork", "tunnel", "vnet", {**A, "name": f"{PREFIX}-vnet"}),
     f"accounts/{ACC}/teamnet/virtual_networks?id={{e}}&is_deleted=false", "default"),
    (mr("ZeroTrustAccessGroup", "access", "group", {**A, "name": f"{PREFIX}-group",
        "include": [{"emailDomain": {"domain": ZONE_NAME}}]}),
     f"accounts/{ACC}/access/groups/{{e}}", "default"),
    (mr("ZeroTrustAccessPolicy", "access", "policy", {**A, "name": f"{PREFIX}-policy",
        "decision": "allow", "include": [{"emailDomain": {"domain": ZONE_NAME}}]}),
     f"accounts/{ACC}/access/policies/{{e}}", "default"),
    (mr("ZeroTrustAccessApplication", "access", "app", {**A, "name": f"{PREFIX}-app",
        "type": "self_hosted", "domain": f"{PREFIX}-app.{ZONE_NAME}"}),
     f"accounts/{ACC}/access/apps/{{e}}", "default"),
    (mr("ZeroTrustAccessServiceToken", "access", "svc", {**A, "name": f"{PREFIX}-svc"}, conn=True),
     f"accounts/{ACC}/access/service_tokens/{{e}}", "default"),
    (mr("ZeroTrustList", "gateway", "list", {**A, "name": f"{PREFIX}-list", "type": "DOMAIN",
        "items": [{"value": f"{PREFIX}.invalid"}]}), f"accounts/{ACC}/gateway/lists/{{e}}", "default"),
    (mr("ZeroTrustGatewayPolicy", "gateway", "gwpolicy", {**A, "name": f"{PREFIX}-gwpolicy",
        "action": "block", "enabled": False, "filters": ["dns"],
        "traffic": f'any(dns.domains[*] == "{PREFIX}.invalid")'}),
     f"accounts/{ACC}/gateway/rules/{{e}}", "default"),
]
if env("E2E_R2") == "1":
    bucket = f"{PREFIX}-bucket"
    cases += [
        (mr("R2Bucket", "storage", "bucket", {**A, "name": bucket, "location": "weur"}),
         f"accounts/{ACC}/r2/buckets/{{e}}", "default"),
        (mr("R2BucketCors", "storage", "bucket", {**A, "bucketName": bucket, "rules": [
            {"allowed": {"methods": ["GET"], "origins": [f"https://{ZONE_NAME}"]}}]}),
         f"accounts/{ACC}/r2/buckets/{bucket}/cors", "default"),
    ]
if TOKENS["user-tokens"]:
    cases.append((mr("ApiToken", "iam", "apitoken", {"name": f"{PREFIX}-apitoken",
                     "policies": token_policy}, pc="user-tokens", conn=True),
                  "user/tokens/{e}", "user-tokens"))
if TOKENS["account-tokens"]:
    cases.append((mr("AccountToken", "iam", "accttoken", {**A, "name": f"{PREFIX}-accttoken",
                     "policies": token_policy}, pc="account-tokens", conn=True),
                  f"accounts/{ACC}/tokens/{{e}}", "account-tokens"))


def by(kind):
    return next(o for o, _, _ in cases if o["kind"] == kind)


# ------------------------------------------------------------------ setup
def setup():
    kubectl("create", "namespace", NS, "--dry-run=client", "-o", "yaml")
    kubectl("apply", "-f", "-", stdin=kubectl("create", "namespace", NS, "--dry-run=client", "-o", "yaml"))
    for ident, tok in TOKENS.items():
        if not tok:
            continue
        secret = kubectl("create", "secret", "generic", f"e2e-{ident}", "-n", NS,
                         "--from-file=credentials=/dev/stdin", "--dry-run=client", "-o", "yaml",
                         stdin=json.dumps({"api_token": tok}))
        kubectl("apply", "-f", "-", stdin=secret)
        pc = {"apiVersion": f"{G}/v1beta1", "kind": "ProviderConfig",
              "metadata": {"name": ident, "namespace": NS},
              "spec": {"credentials": {"source": "Secret", "secretRef":
                       {"name": f"e2e-{ident}", "namespace": NS, "key": "credentials"}}}}
        kubectl("apply", "-f", "-", stdin=json.dumps(pc))


def apply(objs):
    kubectl("apply", "-f", "-", stdin=json.dumps({"apiVersion": "v1", "kind": "List", "items": objs}))


# ------------------------------------------------------------------ phases
def phase_create():
    print("\n== create: Ready in Kubernetes and present in Cloudflare")
    for o, _, _ in imports:
        apply([o])
    for o, path, ident in imports:
        t = time.time()
        ok = wait(lambda o=o: ready(o)) and exists(path, ident)
        record(f"import {o['kind']} (Observe)", ok, "", t)
    t0 = time.time()
    apply([o for o, _, _ in cases])
    for o, path, ident in cases:
        # stop waiting early when Cloudflare refuses the object for an account limit
        wait(lambda o=o: ready(o) or any(h in sync_message(o).lower() for h in QUOTA_HINTS), timeout=300)
        ok_ready = ready(o)
        e = ext_name(o) if ok_ready else ""
        ok = ok_ready and wait(lambda p=path.format(e=e), i=ident: exists(p, i), timeout=30)
        if not ok_ready:
            msg = sync_message(o)
            if any(h in msg.lower() for h in QUOTA_HINTS):
                skipped.add(o["metadata"]["name"] + o["kind"])
                m = re.findall(r'"message":\s*"([^"]+)"', msg)
                record(f"create {o['kind']}", None, "account limit: " + (m[-1] if m else msg[-80:]), t0)
                continue
        detail = f"external-name={e[:12]}"
        if not ok:
            m = re.findall(r'"message":\s*"([^"]+)"', sync_message(o))
            detail = "not ready: " + (m[-1] if m else sync_message(o)[-100:] or "no error reported")
        record(f"create {o['kind']}", ok, detail, t0)


def phase_secrets():
    print("\n== connection secrets")
    for o, _, _ in cases:
        if "writeConnectionSecretToRef" not in o["spec"]:
            continue
        name = o["spec"]["writeConnectionSecretToRef"]["name"]
        data = json.loads(kubectl("get", "secret", name, "-n", NS, "-o", "json", check=False) or "{}").get("data", {})
        record(f"secret of {o['kind']}", bool(data), f"keys={sorted(data)}")


def phase_marker():
    print("\n== managed-by marker in Cloudflare")
    e = ext_name(by("DnsRecord"))
    comment = cf("GET", f"zones/{ZONE}/dns_records/{e}")[1].get("result", {}).get("comment") or ""
    record("DnsRecord comment carries the marker", comment.startswith(MARKER), repr(comment))
    e = ext_name(by("ZeroTrustGatewayPolicy"))
    desc = cf("GET", f"accounts/{ACC}/gateway/rules/{e}")[1].get("result", {}).get("description") or ""
    record("Gateway policy description carries the marker", desc.startswith(MARKER), repr(desc))


def poke(o):
    kubectl("annotate", f"{o['kind'].lower()}.{o['apiVersion'].split('/')[0]}", o["metadata"]["name"],
            "-n", NS, f"reconcile.crossplane.io/poke={time.time()}", "--overwrite")


def dns_content():
    e = ext_name(by("DnsRecord"))
    return cf("GET", f"zones/{ZONE}/dns_records/{e}")[1]["result"]


def phase_update():
    print("\n== change through the CRD")
    o = by("DnsRecord")
    t = time.time()
    kubectl("patch", f"dnsrecord.dns.{G}", o["metadata"]["name"], "-n", NS, "--type=merge",
            "-p", json.dumps({"spec": {"forProvider": {"content": '"v2"', "ttl": 600}}}))
    ok = wait(lambda: dns_content()["content"] == '"v2"' and dns_content()["ttl"] == 600, 120)
    record("DnsRecord content and TTL updated in Cloudflare", ok, "", t)
    o = by("ZeroTrustAccessGroup")
    e = ext_name(o)
    t = time.time()
    kubectl("patch", f"zerotrustaccessgroup.access.{G}", o["metadata"]["name"], "-n", NS, "--type=merge",
            "-p", json.dumps({"spec": {"forProvider": {"name": f"{PREFIX}-group-v2"}}}))
    ok = wait(lambda: cf("GET", f"accounts/{ACC}/access/groups/{e}")[1]["result"]["name"] == f"{PREFIX}-group-v2", 120)
    record("Access group renamed in Cloudflare", ok, "", t)


def phase_drift():
    print("\n== drift: changes made in Cloudflare are reverted")
    o = by("DnsRecord")
    e = ext_name(o)
    cf("PATCH", f"zones/{ZONE}/dns_records/{e}", {"content": '"tampered"', "comment": "edited by hand"})
    t = time.time()
    poke(o)
    ok = wait(lambda: dns_content()["content"] == '"v2"' and (dns_content().get("comment") or "").startswith(MARKER), 180)
    record("DnsRecord content and marker restored", ok, "", t)
    o = by("ZeroTrustAccessGroup")
    e = ext_name(o)
    cf("PUT", f"accounts/{ACC}/access/groups/{e}",
       {"name": "tampered", "include": [{"email_domain": {"domain": ZONE_NAME}}]})
    t = time.time()
    poke(o)
    ok = wait(lambda: cf("GET", f"accounts/{ACC}/access/groups/{e}")[1]["result"]["name"] == f"{PREFIX}-group-v2", 180)
    record("Access group name restored", ok, "", t)


def phase_delete():
    print("\n== delete: gone from Cloudflare, imports untouched")
    paths = {o["metadata"]["name"] + o["kind"]: (path.format(e=ext_name(o)), ident) for o, path, ident in cases}
    t = time.time()
    for o, _, _ in reversed(cases):
        kubectl("delete", f"{o['kind'].lower()}.{o['apiVersion'].split('/')[0]}", o["metadata"]["name"],
                "-n", NS, "--wait=false", "--ignore-not-found")
    for o, _, _ in cases:
        name = o["metadata"]["name"]
        gone_k8s = wait(lambda o=o: not kubectl("get", f"{o['kind'].lower()}.{o['apiVersion'].split('/')[0]}",
                                                 o["metadata"]["name"], "-n", NS, "--ignore-not-found"), 300)
        path, ident = paths[name + o["kind"]]
        if name + o["kind"] in skipped:
            record(f"delete {o['kind']}", None if gone_k8s else False, "not created (account limit)")
            continue
        if o["kind"] == "ZoneSetting":
            ok = gone_k8s and exists(path, ident)  # a setting cannot be deleted, only released
            record("delete ZoneSetting (setting kept)", ok, "", t)
            continue
        gone_cf = wait(lambda p=path, i=ident: not exists(p, i), 60)
        detail = "" if gone_cf else "still in Cloudflare, delete it by hand"
        if not gone_k8s:
            detail = "deletion stuck: " + sync_message(o)[-100:]
        record(f"delete {o['kind']}", gone_k8s and gone_cf, detail, t)
    for o, path, ident in imports:
        kubectl("delete", f"{o['kind'].lower()}.{o['apiVersion'].split('/')[0]}", o["metadata"]["name"],
                "-n", NS, "--wait=true", "--timeout=120s", "--ignore-not-found")
        record(f"import {o['kind']} untouched after delete", exists(path, ident))


# ------------------------------------------------------------------ main
def phase_validation():
    """IP list entries checked at admission (gitops/cloudflare/validation-ip.yaml).

    Server-side dry-run only: nothing reaches Cloudflare."""
    print("\n# validation (kubectl apply --dry-run=server)")
    if subprocess.run(["kubectl", "get", "validatingadmissionpolicy", "cloudflare-rulelist-ips"],
                      capture_output=True).returncode:
        record("IP list validation policy installed", None, "policy not installed")
        return
    cases = {"192.0.2.10": True, "198.51.100.0/24": True, "2001:db8::/64": True,
             "999.1.1.1": False, "192.0.2.1/24": False, "10.0.0.0/7": False,
             "2001:DB8::1": False, "198.51.100.7/32": False}
    for value, allowed in cases.items():
        for kind, fp in (("RuleList", {**A, "kind": "ip", "name": "e2e_probe",
                                       "items": [{"ip": "192.0.2.20"}, {"ip": value}]}),
                         ("RuleListItem", {**A, "listId": "0" * 32, "ip": value})):
            obj = mr(kind, "security", "probe", fp)
            p = subprocess.run(["kubectl", "apply", "--dry-run=server", "-f", "-"],
                               input=json.dumps(obj), text=True, capture_output=True)
            ok = (p.returncode == 0) == allowed
            detail = "" if p.returncode == 0 else p.stderr.split("denied request: ")[-1].strip()[:90]
            record(f"{kind} {value!r} {'accepted' if allowed else 'refused'}", ok, detail)
    # gitops/cloudflare/ownership.yaml: taking an existing object needs Observe
    if subprocess.run(["kubectl", "get", "validatingadmissionpolicy", "cloudflare-adoption-guard"],
                      capture_output=True).returncode:
        record("adoption guard installed", None, "policy not installed")
        return
    for policies, allowed in ((None, False), (["Observe"], True)):
        obj = mr("DnsRecord", "dns", "adopt", {"zoneId": ZONE, "name": f"{PREFIX}.{ZONE_NAME}", "type": "TXT",
                                               "content": '"x"', "ttl": 300}, policies=policies, ext="0" * 32)
        p = subprocess.run(["kubectl", "apply", "--dry-run=server", "-f", "-"],
                           input=json.dumps(obj), text=True, capture_output=True)
        detail = "" if p.returncode == 0 else p.stderr.split("denied request: ")[-1].strip()[:90]
        record(f"external-name with {policies or 'full management'} {'accepted' if allowed else 'refused'}",
               (p.returncode == 0) == allowed, detail)


def cond(o, kind):
    for c in get(o, "").get("status", {}).get("conditions", []):
        if c["type"] == kind:
            return c["status"] == "True"
    return False


def phase_upgrade(to):
    """Switch the Provider package, then check that the new version takes over
    every object without creating or updating anything in Cloudflare."""
    print(f"\n== upgrade: provider package -> {to}")
    prov = ["providers.pkg.crossplane.io", "provider-cloudflare"]
    live = [(o, p, i) for o, p, i in imports + cases if o["metadata"]["name"] + o["kind"] not in skipped]
    before = {o["metadata"]["name"] + o["kind"]: ext_name(o) for o, _, _ in live}
    rev = json.loads(kubectl("get", *prov, "-o", "json"))["status"].get("currentRevision", "")
    t = time.time()
    kubectl("patch", *prov, "--type", "merge", "-p", json.dumps({"spec": {"package": to}}))

    def switched():
        st = json.loads(kubectl("get", *prov, "-o", "json"))["status"]
        healthy = any(c["type"] == "Healthy" and c["status"] == "True" for c in st.get("conditions", []))
        return st.get("currentRevision", rev) != rev and healthy
    ok = wait(switched, 600, 5)
    new = json.loads(kubectl("get", *prov, "-o", "json"))["status"].get("currentRevision", "")
    detail = f"{rev} -> {new}"
    if not ok:
        conds = json.loads(kubectl("get", *prov, "-o", "json"))["status"].get("conditions", [])
        detail += ": " + " ".join(c.get("message", "") for c in conds if c["status"] != "True")[:160]
    record("provider running the new package revision", ok, detail, t)
    if not ok:
        return

    since = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    for o, _, _ in live:  # reconcile now instead of waiting for the next poll
        kubectl("annotate", f"{o['kind'].lower()}.{o['apiVersion'].split('/')[0]}", o["metadata"]["name"],
                "-n", NS, f"reconcile.crossplane.io/poke={time.time()}", "--overwrite")
    # the conditions written by the old pod stay True: wait until the new pod
    # has reconciled every kind at least as many times as there are objects
    pod = kubectl("get", "pods", "-n", "crossplane-system", "-l", f"pkg.crossplane.io/revision={new}",
                  "-o", "jsonpath={.items[0].metadata.name}")
    want = {}
    for o, _, _ in live:
        k = f"{o['apiVersion']}, kind={o['kind'].lower()}"
        want[k] = want.get(k, 0) + 1

    def reconciled():
        counts, errors = {}, 0
        raw = kubectl("get", "--raw", f"/api/v1/namespaces/crossplane-system/pods/{pod}:8080/proxy/metrics")
        for m in re.finditer(r'controller_runtime_reconcile_total\{controller="managed/([^"]+)",result="(\w+)"\} (\d+)', raw):
            if m.group(2) == "error":
                errors += int(m.group(3))
            else:
                counts[m.group(1)] = counts.get(m.group(1), 0) + int(m.group(3))
        missing = [k for k, n in want.items() if counts.get(k, 0) < n]
        return missing, errors
    t = time.time()
    ok = wait(lambda: not reconciled()[0], 300, 5)
    missing, errors = reconciled()
    record("new provider pod reconciled every object", ok and not errors,
           f"{len(want)} kinds, reconcile errors={errors}" + (f", missing {missing[:3]}" if missing else ""), t)
    t = time.time()
    for o, path, ident in live:
        ok = wait(lambda o=o: ready(o) and cond(o, "Synced"), 300)
        e = ext_name(o)
        same = e == before[o["metadata"]["name"] + o["kind"]]
        there = exists(path.format(e=e), ident)
        detail = "" if same else f"external-name changed: {before[o['metadata']['name'] + o['kind']][:12]} -> {e[:12]}"
        if not ok:
            detail = "not Ready/Synced: " + sync_message(o)[-100:]
        elif not there:
            detail = "not found in Cloudflare"
        record(f"after upgrade {o['kind']}: Ready, same object", ok and same and there, detail, t)

    time.sleep(60)  # let late reconciles report
    events = json.loads(kubectl("get", "events", "-n", NS, "-o", "json"))["items"]
    writes = sorted({f"{e['involvedObject']['kind']} {e['reason']}" for e in events
                     if e.get("reason") in ("CreatedExternalResource", "UpdatedExternalResource")
                     and max(e.get("lastTimestamp") or "", e.get("eventTime") or "") >= since})
    record("no create or update in Cloudflare after the upgrade", not writes, ", ".join(writes))


def phase_conflict():
    """A Workers script whose name is already taken outside Kubernetes must not
    be overwritten, nor deleted with the Kubernetes object."""
    print("\n== same name: object created outside Kubernetes")
    name = f"{PREFIX}-taken"
    boundary = "e2e" + PREFIX.replace("-", "")
    js = "export default { fetch() { return new Response('outside') } }"
    body = (f"--{boundary}\r\nContent-Disposition: form-data; name=\"metadata\"\r\n"
            "Content-Type: application/json\r\n\r\n" + json.dumps({"main_module": "worker.js"}) +
            f"\r\n--{boundary}\r\nContent-Disposition: form-data; name=\"worker.js\"; filename=\"worker.js\"\r\n"
            f"Content-Type: application/javascript+module\r\n\r\n{js}\r\n--{boundary}--\r\n").encode()
    req = urllib.request.Request(f"{API}/accounts/{ACC}/workers/scripts/{name}", method="PUT", data=body,
                                 headers={"Authorization": f"Bearer {TOKEN}",
                                          "Content-Type": f"multipart/form-data; boundary={boundary}"})
    try:
        urllib.request.urlopen(req, timeout=30).read()
    except urllib.error.HTTPError as e:
        record("same name: script created outside Kubernetes", False, f"HTTP {e.code}")
        return

    def content():
        req = urllib.request.Request(f"{API}/accounts/{ACC}/workers/scripts/{name}/content/v2",
                                     headers={"Authorization": f"Bearer {TOKEN}"})
        try:
            return urllib.request.urlopen(req, timeout=30).read().decode(errors="replace")
        except urllib.error.HTTPError:
            return ""
    o = mr("WorkersScript", "workers", "taken", {**A, "scriptName": name, "mainModule": "worker.js",
                                                 "content": "export default { fetch() { return new Response('k8s') } }"})
    try:
        t = time.time()
        apply([o])
        wait(lambda: "this name" in sync_message(o) or "id in tfstate" in sync_message(o), 120)
        msg = sync_message(o)
        record("same name: Kubernetes object not synced", not cond(o, "Synced"), "", t)
        record("same name: existing script not overwritten", "outside" in content())
        record("same name: error names the conflict", "already has an object with this name" in msg,
               msg[-110:] if "already has an object" not in msg else "")
        kubectl("delete", *[f"{o['kind'].lower()}.{o['apiVersion'].split('/')[0]}", o["metadata"]["name"]],
                "-n", NS, "--wait=true", "--timeout=120s")
        record("same name: existing script kept after deleting the object", "outside" in content())
    finally:
        cf("DELETE", f"accounts/{ACC}/workers/scripts/{name}?force=true")


def main():
    print(f"provider-cloudflare e2e, prefix {PREFIX}, namespace {NS}, zone {ZONE_NAME}")
    setup()
    phase_validation()
    try:
        phase_create()
        phase_secrets()
        phase_marker()
        phase_update()
        phase_drift()
        if env("E2E_UPGRADE_TO"):
            phase_upgrade(env("E2E_UPGRADE_TO"))
        phase_conflict()
    finally:
        if env("E2E_KEEP") == "1":
            print(f"\nE2E_KEEP=1: objects kept in namespace {NS} (prefix {PREFIX})")
        else:
            phase_delete()
    failed = [r for r in results if r[1] is False]
    skips = [r for r in results if r[1] is None]
    print(f"\n{len(results) - len(failed) - len(skips)}/{len(results)} passed, {len(skips)} skipped, {len(failed)} failed")
    for test, _, detail, _ in skips:
        print(f"  SKIP {test} {detail}")
    for test, _, detail, _ in failed:
        print(f"  FAIL {test} {detail}")
    if os.environ.get("E2E_REPORT"):
        with open(os.environ["E2E_REPORT"], "w") as f:
            f.write("| Test | Result | Detail |\n|---|---|---|\n")
            for test, ok, detail, _ in results:
                f.write(f"| {test} | {dict([(True, 'pass'), (False, 'FAIL'), (None, 'skip')])[ok]} | {detail} |\n")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())

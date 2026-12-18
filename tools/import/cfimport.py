#!/usr/bin/env python3
"""Bring existing Cloudflare objects under the provider, in two reviewed steps.

1. Generate read-only manifests (managementPolicies: ["Observe"]) for objects
   that already exist, from one of:
     tfstate   `terraform show -json` output: every cloudflare_* resource,
               with spec.forProvider filled from the Terraform state
     dns       the Cloudflare API: every DNS record of a zone (objects managed
               by hand in the dashboard)
   Apply them, let the provider read each object, check status.atProvider.
2. adopt     read the Observe-only objects of a namespace from the cluster and
             write manifests with full management and spec.forProvider copied
             from what the provider read. Review the diff, commit, apply. The
             namespace needs the label cloudflare.crossplane.io/allow-adoption=true
             (gitops/cloudflare/ownership.yaml).

Nothing is applied by this tool: it only writes YAML files.

    python3 tools/import/cfimport.py tfstate state.json -n team-web -o out/
    CLOUDFLARE_API_TOKEN=... python3 tools/import/cfimport.py dns --zone-id <id> -n team-web -o out/
    python3 tools/import/cfimport.py adopt -n team-web -o out/

Requires PyYAML. Reads the CRDs from provider/package/crds.
"""
import argparse
import glob
import json
import os
import re
import subprocess
import sys
import urllib.request

import yaml

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
CRDS = os.path.join(ROOT, "provider", "package", "crds")
APIS = os.path.join(ROOT, "provider", "apis", "namespaced")
EXT = "crossplane.io/external-name"
API = "https://api.cloudflare.com/client/v4"


# ------------------------------------------------------------------ schema
class Catalog:
    """Kinds of the provider: Terraform type -> group, version, kind, schemas."""

    def __init__(self, crds=CRDS, apis=APIS):
        tf = {}
        for f in glob.glob(os.path.join(apis, "*", "*", "zz_*_terraformed.go")):
            src = open(f).read()
            for kind, t in re.findall(r'func \(mg \*(\w+)\) GetTerraformResourceType\(\) string \{\s*return "([^"]+)"', src):
                tf[(os.path.basename(os.path.dirname(os.path.dirname(f))), kind)] = t
        self.by_tf, self.by_kind = {}, {}
        for f in glob.glob(os.path.join(crds, "*.yaml")):
            c = yaml.safe_load(open(f))
            group, kind = c["spec"]["group"], c["spec"]["names"]["kind"]
            if c["spec"].get("scope") != "Namespaced" or not group.endswith(".m.crossplane.io"):
                continue
            v = next(x for x in c["spec"]["versions"] if x.get("storage"))
            props = v["schema"]["openAPIV3Schema"]["properties"]
            if "forProvider" not in props.get("spec", {}).get("properties", {}):
                continue  # ProviderConfig, usages: not managed resources
            entry = {"group": group, "version": v["name"], "kind": kind, "plural": c["spec"]["names"]["plural"],
                     "forProvider": props["spec"]["properties"].get("forProvider", {}),
                     "atProvider": props.get("status", {}).get("properties", {}).get("atProvider", {})}
            t = tf.get((group.split(".")[0], kind))
            if t:
                entry["tf"] = t
                self.by_tf[t] = entry
            self.by_kind[(group, kind)] = entry


def camel(snake):
    first, *rest = snake.split("_")
    return first + "".join(p[:1].upper() + p[1:] for p in rest)


def convert(value, schema, path, notes):
    """Terraform state value -> forProvider value, following the CRD schema.
    Unknown and sensitive fields are dropped and reported in notes."""
    if value is None:
        return None
    t = schema.get("type")
    if t == "array" and isinstance(value, list):
        out = [convert(v, schema.get("items", {}), f"{path}[]", notes) for v in value]
        out = [v for v in out if v is not None]
        return out or None
    if t == "object" and isinstance(value, dict):
        props = schema.get("properties")
        if props is None:  # map[string]string and similar
            return {k: v for k, v in value.items() if v is not None} or None
        out = {}
        for k, v in value.items():
            if v is None or v == [] or v == {}:
                continue
            key = k if k in props else camel(k)
            if key not in props:
                if key + "SecretRef" in props:
                    notes.append(f"{path}.{key}: sensitive, create a Secret and set {key}SecretRef by hand")
                elif key != "id":
                    notes.append(f"{path}.{key}: not an input field, skipped")
                continue
            c = convert(v, props[key], f"{path}.{key}", notes)
            if c is not None:
                out[key] = c
        return out or None
    if t == "number" and isinstance(value, (int, float)):
        return value
    if t == "integer" and isinstance(value, (int, float)):
        return int(value)
    if t == "boolean" and isinstance(value, bool):
        return value
    if t == "string":
        return value if isinstance(value, str) else json.dumps(value)
    return value


def k8s_name(*parts):
    n = re.sub(r"[^a-z0-9-]+", "-", "-".join(str(p) for p in parts if p not in (None, "")).lower()).strip("-")
    return (n[:63].rstrip("-")) or "imported"


def manifest(entry, name, namespace, fp, ext, pc, observe=True):
    m = {"apiVersion": f"{entry['group']}/{entry['version']}", "kind": entry["kind"],
         "metadata": {"name": name, "namespace": namespace},
         "spec": {"forProvider": fp or {}, "providerConfigRef": {"kind": "ProviderConfig", "name": pc}}}
    if ext:
        m["metadata"]["annotations"] = {EXT: ext}
    if observe:
        m["spec"]["managementPolicies"] = ["Observe"]
    return m


# ------------------------------------------------------------------ sources
def from_tfstate(state, cat, namespace, pc):
    """`terraform show -json` -> (manifests, report lines)."""
    out, report, seen = [], [], set()

    def walk(module):
        yield from module.get("resources", [])
        for child in module.get("child_modules", []):
            yield from walk(child)

    for r in walk(state.get("values", {}).get("root_module", {})):
        if r.get("mode") != "managed" or not r["type"].startswith("cloudflare_"):
            continue
        entry = cat.by_tf.get(r["type"])
        if not entry:
            report.append(f"SKIP {r['address']}: {r['type']} is not exposed by the provider")
            continue
        notes = []
        attrs = r.get("values", {})
        fp = convert(attrs, entry["forProvider"], "forProvider", notes) or {}
        name = k8s_name(r["name"], r.get("index"))
        base, i = name, 2
        while (entry["kind"], name) in seen:
            name, i = k8s_name(base, i), i + 1
        seen.add((entry["kind"], name))
        out.append(manifest(entry, name, namespace, fp, attrs.get("id"), pc))
        report.append(f"OK   {r['address']} -> {entry['kind']}/{name}" + "".join(f"\n       {n}" for n in notes))
    return out, report


def cf_get_all(path, token):
    page, items = 1, []
    while True:
        sep = "&" if "?" in path else "?"
        req = urllib.request.Request(f"{API}/{path}{sep}page={page}&per_page=100",
                                     headers={"Authorization": f"Bearer {token}"})
        d = json.loads(urllib.request.urlopen(req, timeout=30).read())
        items += d.get("result") or []
        info = d.get("result_info") or {}
        if page >= info.get("total_pages", 1):
            return items
        page += 1


def from_dns(records, cat, zone_id, namespace, pc):
    """Cloudflare DNS records (API objects) -> (manifests, report lines)."""
    entry = cat.by_tf["cloudflare_dns_record"]
    out, report, seen = [], [], set()
    for r in records:
        name = k8s_name(r["type"], r["name"])
        base, i = name, 2
        while name in seen:
            name, i = k8s_name(base, i), i + 1
        seen.add(name)
        out.append(manifest(entry, name, namespace, {"zoneId": zone_id}, r["id"], pc))
        report.append(f"OK   {r['type']:6} {r['name']} -> DnsRecord/{name}")
    return out, report


def adopt(objects, cat):
    """Observe-only objects read from the cluster -> full-management manifests."""
    out, report = [], []
    for o in objects:
        if o.get("spec", {}).get("managementPolicies") != ["Observe"]:
            continue
        group = o["apiVersion"].split("/")[0]
        entry = cat.by_kind.get((group, o["kind"]))
        at = o.get("status", {}).get("atProvider")
        name = o["metadata"]["name"]
        ready = any(c["type"] == "Ready" and c["status"] == "True" for c in o.get("status", {}).get("conditions", []))
        if not entry or not at or not ready:
            report.append(f"WAIT {o['kind']}/{name}: not read by the provider yet (Ready false or no status.atProvider)")
            continue
        notes = []
        fp = convert(at, entry["forProvider"], "forProvider", notes) or {}
        # what the provider read wins; keep the user's references and any field
        # the provider did not report
        for k, v in o["spec"].get("forProvider", {}).items():
            if v not in (None, "", [], {}) and (k.endswith(("Ref", "Selector")) or k not in fp):
                fp[k] = v
        m = {"apiVersion": o["apiVersion"], "kind": o["kind"],
             "metadata": {"name": name, "namespace": o["metadata"]["namespace"],
                          "annotations": {EXT: o["metadata"]["annotations"][EXT]}},
             "spec": {k: v for k, v in o["spec"].items() if k not in ("managementPolicies", "forProvider", "initProvider")}}
        m["spec"]["forProvider"] = fp
        if o["metadata"].get("labels"):
            m["metadata"]["labels"] = o["metadata"]["labels"]
        out.append(m)
        notes = [n for n in notes if "not an input field" not in n]
        report.append(f"OK   {o['kind']}/{name}" + "".join(f"\n       {n}" for n in notes))
    return out, report


# ------------------------------------------------------------------ output
def write(manifests, report, outdir):
    os.makedirs(outdir, exist_ok=True)
    by_kind = {}
    for m in manifests:
        by_kind.setdefault(m["kind"], []).append(m)
    for kind, ms in sorted(by_kind.items()):
        with open(os.path.join(outdir, f"{kind.lower()}.yaml"), "w") as f:
            yaml.safe_dump_all(ms, f, sort_keys=False, explicit_start=True)
    with open(os.path.join(outdir, "REPORT.txt"), "w") as f:
        f.write("\n".join(report) + "\n")
    print("\n".join(report))
    print(f"\n{len(manifests)} manifests in {outdir} ({', '.join(f'{len(v)} {k}' for k, v in sorted(by_kind.items()))})")


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    sub = p.add_subparsers(dest="cmd", required=True)
    for name in ("tfstate", "dns", "adopt"):
        s = sub.add_parser(name)
        s.add_argument("-n", "--namespace", required=True)
        s.add_argument("-o", "--out", required=True, help="output directory")
        if name != "adopt":
            s.add_argument("--provider-config", default="default")
        if name == "tfstate":
            s.add_argument("state", help="`terraform show -json` output file")
        if name == "dns":
            s.add_argument("--zone-id", required=True)
    a = p.parse_args(argv)
    cat = Catalog()
    if a.cmd == "tfstate":
        ms, rep = from_tfstate(json.load(open(a.state)), cat, a.namespace, a.provider_config)
    elif a.cmd == "dns":
        token = os.environ.get("CLOUDFLARE_API_TOKEN") or sys.exit("set CLOUDFLARE_API_TOKEN (DNS read)")
        ms, rep = from_dns(cf_get_all(f"zones/{a.zone_id}/dns_records", token), cat, a.zone_id,
                           a.namespace, a.provider_config)
    else:
        raw = subprocess.run(["kubectl", "get", "managed", "-n", a.namespace, "-o", "json"],
                             check=True, capture_output=True, text=True).stdout
        ms, rep = adopt(json.loads(raw)["items"], cat)
    write(ms, rep, a.out)


if __name__ == "__main__":
    main()

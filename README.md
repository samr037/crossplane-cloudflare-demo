<p align="center">
  <img src="https://cdn.simpleicons.org/cloudflare/F38020" alt="Cloudflare" height="72">
  &nbsp;&nbsp;&nbsp;&nbsp;
  <img src="https://raw.githubusercontent.com/cncf/artwork/main/projects/crossplane/icon/color/crossplane-icon-color.svg" alt="Crossplane" height="72">
</p>

<h1 align="center">Cloudflare, managed from Kubernetes</h1>

<p align="center">
  A Crossplane provider generated from the official Cloudflare Terraform provider,<br>
  with a GitOps layout, tested demo manifests and a one-command kind quick start.
</p>

<p align="center">
  <a href="../../actions/workflows/ci.yml"><img src="../../actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Crossplane-v2-35D0BA" alt="Crossplane v2">
  <img src="https://img.shields.io/badge/Cloudflare%20Terraform%20provider-5.29.0-F38020" alt="Cloudflare Terraform provider 5.29.0">
  <img src="https://img.shields.io/badge/managed%20resources-289-blue" alt="289 managed resources">
</p>

---

```yaml
apiVersion: dns.cloudflare.m.crossplane.io/v1alpha1
kind: DnsRecord
metadata:
  name: www
  namespace: cloudflare
spec:
  forProvider:
    zoneIdRef: { name: example-com }
    name: www.example.com
    type: CNAME
    content: app.example.net
    ttl: 300
  providerConfigRef: { kind: ProviderConfig, name: default }
```

`kubectl apply` it and the record exists in Cloudflare. Change it in the
dashboard and Crossplane puts it back. Delete the object and the record is gone.

## Why

- **One API for everything.** DNS, WAF rules, Workers, R2, Tunnels, Access,
  Gateway and API tokens are Kubernetes objects: same `kubectl`, same GitOps,
  same RBAC as your workloads.
- **Continuous reconciliation.** Drift is corrected on every poll, not on the
  next `terraform apply`.
- **The whole provider, generated.** All 289 resources of the Cloudflare
  Terraform provider v5, regenerated from its schema on each version bump.
- **No Terraform at runtime.** The provider runs the Terraform provider code
  in-process: no CLI, no state files, no process per resource.

## How it works

```mermaid
%%{init: {"flowchart": {"wrappingWidth": 360, "nodeSpacing": 40, "rankSpacing": 45}}}%%
flowchart TB
  G["Git repository: DnsRecord, Ruleset, WorkersScript, ..."]
  subgraph K["Kubernetes cluster"]
    direction TB
    A["Argo CD or kubectl"]
    API["Kubernetes API server"]
    P["provider-cloudflare (Cloudflare Terraform provider v5, in-process)"]
    A --> API
    API <-->|"watch spec, write status"| P
  end
  CF[("Cloudflare API")]
  G --> A
  P -->|"create, update, delete"| CF
  CF -.->|"observe, revert drift"| P
```

| You change | Where | Rebuild? |
|---|---|---|
| A Cloudflare object | a manifest in `gitops/cloudflare/` | no |
| Which kinds are enabled (CRDs) | one line in `activation-policy.yaml` | no |
| The provider version | the tag in `provider.yaml` | no, use a published package |
| The Terraform provider version | `TERRAFORM_PROVIDER_VERSION`, then `hack/release.sh` | yes |

## Screenshots

Objects created from the demo manifests, as seen in the Cloudflare dashboard.

**A Worker deployed by Crossplane**

<img src="docs/images/dashboard-worker.png" alt="Worker created by Crossplane in the Cloudflare dashboard" width="100%">

**A Cloudflare Tunnel, waiting for its first connector**

<img src="docs/images/dashboard-tunnel.png" alt="Tunnel created by Crossplane" width="100%">

**Every object carries who manages it.** Resources with a comment or
description field get `Managed by Crossplane: <namespace>/<name>`, restored
if someone edits it by hand.

<img src="docs/images/dashboard-managed-marker.png" alt="Gateway policy showing the Managed by Crossplane description" width="360">

## Quick start (kind, about 1 minute)

Requirements: Docker, [kind](https://kind.sigs.k8s.io/), kubectl and Helm.

1. Create a Cloudflare API token (My Profile → API Tokens → *Edit zone DNS*
   template, limited to one test zone).
2. Run:

```console
git clone https://github.com/samr037/crossplane-cloudflare-demo.git
cd crossplane-cloudflare-demo

export PROVIDER_PACKAGE=ghcr.io/samr037/crossplane-cloudflare-demo/provider-cloudflare:v0.1.1
export CLOUDFLARE_API_TOKEN=...          # never printed, stored in a Secret
export CLOUDFLARE_ACCOUNT_ID=...         # dashboard URL: dash.cloudflare.com/<account id>
export CLOUDFLARE_ZONE_ID=...            # zone Overview page, right column
export CLOUDFLARE_ZONE_NAME=example.com  # your test zone

./quickstart/kind.sh
```

The script creates a kind cluster, installs Crossplane and the provider, then
creates two DNS records on `crossplane-quickstart.<your zone>` (not proxied,
pointing to a documentation IP). It ends with:

```text
NAME                                                SYNCED   READY   EXTERNAL-NAME
dnsrecord.dns.cloudflare.m.crossplane.io/demo-a     True     True    141c2582b75d…
dnsrecord.dns.cloudflare.m.crossplane.io/demo-txt   True     True    9db015393b60…

NAME                                          SYNCED   READY   EXTERNAL-NAME
account.iam.cloudflare.m.crossplane.io/main   True     True    <account id>

NAME                                               SYNCED   READY   EXTERNAL-NAME
zone.zone.cloudflare.m.crossplane.io/example-com   True     True    <zone id>
```

followed by the dashboard link of each object.

To build the provider from source instead, leave `PROVIDER_PACKAGE` unset
(needs Go and the crossplane CLI, `git clone --recurse-submodules`, about 20
minutes the first time).

Clean up (deletes the records from Cloudflare, then the cluster):

```console
./quickstart/cleanup.sh
```

## Examples

[`gitops/cloudflare/examples/`](gitops/cloudflare/examples) holds 25 objects,
each tested against a real account (create, change, revert a dashboard edit,
delete). Replace `<ACCOUNT_ID>`, `<ZONE_ID>` and `example.com` first.

| File | Objects |
|---|---|
| `00-account-and-zone.yaml` | Account and zone, imported read-only and referenced by name |
| `10-dns.yaml` | A and TXT records |
| `20-security.yaml` | WAF custom rule, IP list, Turnstile widget |
| `30-developer-platform.yaml` | Worker script, KV namespace, D1 database, Queue |
| `40-r2.yaml` | R2 bucket with CORS and lifecycle rules |
| `50-zero-trust.yaml` | Tunnel and its config, virtual network, Access group / policy / application, service token, Gateway list and DNS policy |
| `60-api-tokens.yaml` | User and account API tokens, value written to a Secret |

Objects reference each other instead of copying IDs:

```yaml
apiVersion: tunnel.cloudflare.m.crossplane.io/v1alpha1
kind: ZeroTrustTunnelCloudflaredConfig
metadata: { name: demo-tunnel, namespace: cloudflare }
spec:
  forProvider:
    accountIdRef: { name: main }          # the imported Account
    tunnelIdRef: { name: demo-tunnel }    # the ZeroTrustTunnelCloudflared above
    config:
      ingress:
      - service: http_status:404
  providerConfigRef: { kind: ProviderConfig, name: default }
```

Secrets produced by Cloudflare land in Kubernetes Secrets:

```yaml
kind: ApiToken
spec:
  forProvider:
    name: ci-dns-read
    policies:
    - effect: allow
      permissionGroups: [{ id: 82e64a83756745bbbb1c9c2701bf816b }]   # DNS Read
      resources: '{"com.cloudflare.api.account.zone.<ZONE_ID>":"*"}'
  writeConnectionSecretToRef: { name: ci-dns-read-token }
```

`./gitops/cloudflare/examples/dashboard-links.py` prints the dashboard URL of
every managed object.

## Tests

`test/e2e/run.sh` creates a throw-away kind cluster, installs the provider and
runs `test/e2e/e2e.py` against a real account. Every check is made in
Kubernetes and again through the Cloudflare API; objects use a random prefix
and are always deleted.

```console
export CLOUDFLARE_API_TOKEN=... CLOUDFLARE_ACCOUNT_ID=... CLOUDFLARE_ZONE_ID=... CLOUDFLARE_ZONE_NAME=example.com
./test/e2e/run.sh        # about 3 minutes with the published package
```

| Phase | What is checked |
|---|---|
| Validation | Bad IP list entries refused at admission, good ones accepted (server-side dry-run) |
| Import | Account and Zone adopted read-only (`Observe`) |
| Create | 17 kinds Ready and present in Cloudflare: DnsRecord, ZoneSetting, RuleList, TurnstileWidget, WorkersScript, KV, D1, Queue, Tunnel + config + virtual network, Access group / policy / application / service token, Gateway list and policy |
| Optional | R2 bucket + CORS (`E2E_R2=1`), user and account API tokens (`CLOUDFLARE_USER_TOKENS_TOKEN`, `CLOUDFLARE_ACCOUNT_TOKENS_TOKEN`) |
| Secrets | Service token secret and API token values written to Kubernetes Secrets |
| Marker | `Managed by Crossplane: <ns>/<name>` present in Cloudflare |
| Update | DNS content and TTL, Access group name changed through the CRD |
| Drift | DNS record and Access group edited through the API, then restored |
| Delete | Every object gone from Cloudflare; imports untouched; settings released, not deleted |

Objects refused because of an account limit (for example the free plan's
single IP list) are reported as skipped, not failed. Last run on the free
plan: 71 of 73 checks passed, 0 failed, 2 skipped (the account's single IP list
was in use). The full list of what has been tested, including
IP list scale tests and malformed entries, is in [TESTS.md](TESTS.md).

`test/upgrade/run.sh` runs the same objects through a provider upgrade
(`UPGRADE_TO=<package>`) and checks that nothing is recreated or changed in
Cloudflare. Results of every suite: [TESTS.md](TESTS.md).

## Repository layout

| Path | What |
|---|---|
| [`provider/`](provider) | The Crossplane provider (upjet). Config is generated from the Terraform schema by `hack/autoconfig.py`; exceptions live in `config/overrides.go`. |
| [`gitops/crossplane/`](gitops/crossplane) | Helm values for Crossplane (`defaultActivations: []`). |
| [`gitops/cloudflare/`](gitops/cloudflare) | Provider, activation policy, ProviderConfigs, credentials format, examples. |
| [`gitops/argocd/`](gitops/argocd) | Argo CD Applications (Crossplane, then Cloudflare). |
| [`quickstart/`](quickstart) | kind quick start and cleanup. |
| [`test/e2e/`](test/e2e) | End-to-end tests against a real account; results in [`TESTS.md`](TESTS.md). |
| [`test/upgrade/`](test/upgrade) | Provider upgrade test (old package, objects, new package). |
| [`tools/import/`](tools/import) | Import existing objects from a Terraform state or the Cloudflare API, then adopt them ([docs/migration.md](docs/migration.md)). |
| [`docs/`](docs) | Migration guide and operations runbook. |

## Things to know

- **Enabling kinds is one-way.** The package defines all 289 kinds, but a CRD
  only exists for kinds listed in the `ManagedResourceActivationPolicy`. An
  activated kind cannot be deactivated. Never let Crossplane activate `*`.
- **Three identities.** Resources use the `default` ProviderConfig. Managing
  API tokens needs dashboard-created tokens with "API Tokens: Edit" (user or
  account): Cloudflare does not let a token created by another token manage
  tokens.
- **Import instead of recreate.** `managementPolicies: ["Observe"]` plus the
  `crossplane.io/external-name` annotation adopts an existing object
  read-only; composite import IDs (`<account_id>/<id>`) are generated.
  [`gitops/cloudflare/ownership.yaml`](gitops/cloudflare/ownership.yaml)
  refuses taking an existing object with full management unless the
  namespace is labelled `cloudflare.crossplane.io/allow-adoption=true`: two
  objects on one Cloudflare object overwrite each other, and deleting one
  deletes it for both.
- **Same names.** Cloudflare refuses a second queue, tunnel, Access
  application or list with an existing name, but adds a second DNS record
  with an existing name next to the first one. Give each namespace its DNS
  names with the `cloudflare.crossplane.io/dns-names` annotation
  (same file).
- **The CRDs only check types.** upjet does not carry the Terraform
  validators over, so a bad value is accepted by `kubectl` and refused by
  Cloudflare at reconcile time (`Synced=False`). IP list entries are checked
  at admission by [`gitops/cloudflare/validation-ip.yaml`](gitops/cloudflare/validation-ip.yaml)
  (Kubernetes 1.31+); other fields need their own ValidatingAdmissionPolicy.
- **Drift is reverted, not prevented.** Restrict dashboard write access in
  Cloudflare if nobody should edit by hand.
- **Not covered** (not in the Terraform provider): Vectorize, Containers,
  Registrar, Browser Rendering, Workers AI models.
- **Tested** on the free plan. Paid and Enterprise resources (load balancing,
  Waiting Room, Magic WAN, DLP, CASB) are generated but untested.

See [SECURITY.md](SECURITY.md) before using it with production credentials,
[docs/migration.md](docs/migration.md) to bring an existing account under the
provider, and [docs/operations.md](docs/operations.md) for day-to-day tasks.

## Upgrading the Cloudflare Terraform provider

```console
cd provider
sed -i 's/^export TERRAFORM_PROVIDER_VERSION ?= .*/export TERRAFORM_PROVIDER_VERSION ?= 5.30.0/' Makefile
make generate                                   # vendors the new provider, regenerates CRDs and controllers
make build PLATFORMS=linux_amd64 VERSION=v0.2.0
```

Releases are built on a workstation: linking the provider binary needs about
24 GB of RAM, more than GitHub's standard runners offer.

```console
gh auth refresh -s write:packages
gh auth token | docker login ghcr.io -u "$(gh api user --jq .login)" --password-stdin
./hack/release.sh v0.1.1            # linux/amd64 + linux/arm64, pushed to GHCR
git tag v0.1.1 && git push origin v0.1.1
```

CI (`ci.yml`) regenerates the provider on every push and fails if the
committed code is out of date.

## Credits

Built with [Crossplane](https://crossplane.io) and
[upjet](https://github.com/crossplane/upjet) on top of the
[Cloudflare Terraform provider](https://github.com/cloudflare/terraform-provider-cloudflare).
Not affiliated with or endorsed by Cloudflare, Inc. or the Crossplane project.
Cloudflare and Crossplane names and logos are trademarks of their respective
owners and are used here only to identify the software this project works with.

# What has been tested

Provider generated with upjet (no-fork mode) from the Cloudflare Terraform
provider v5.29.0. Every result below was checked in Kubernetes **and** through
the Cloudflare API. Runs were made on the free Cloudflare plan.

| Suite | Result |
|---|---|
| End-to-end (`test/e2e/run.sh`, with R2 and API tokens) | **55 / 55** in 219 s |
| Resource kinds created and deleted | **21** |
| IP list lifecycle and scale (50 → 2,000 entries) | **13 / 13** |
| Malformed IP entries | **5 / 5** refused without damage |

## End-to-end suite

### Read-only import

| Resource | Check | Result |
|---|---|---|
| `Account` | Adopted with `managementPolicies: ["Observe"]`, Ready, never written | ✅ |
| `Zone` | Adopted with `managementPolicies: ["Observe"]`, Ready, never written | ✅ |

### Create, then delete

Each object is created from Kubernetes, checked in the Cloudflare API, then
deleted: it must disappear on both sides.

| Resource | Area | Create | Delete | Note |
|---|---|---|---|---|
| `DnsRecord` | DNS | ✅ | ✅ | TXT, not proxied: no certificate issued |
| `ZoneSetting` | Zone | ✅ | ✅ kept | Managed without `Delete`; a setting cannot be deleted |
| `RuleList` | Security | ✅ | ✅ | Free plan allows 1 list; skipped automatically if the slot is taken |
| `TurnstileWidget` | Security | ✅ | ✅ | |
| `WorkersScript` | Workers | ✅ | ✅ | ES module |
| `WorkersKvNamespace` | Workers | ✅ | ✅ | |
| `D1Database` | Storage | ✅ | ✅ | |
| `Queue` | Storage | ✅ | ✅ | |
| `R2Bucket` | Storage | ✅ | ✅ | `E2E_R2=1` |
| `R2BucketCors` | Storage | ✅ | ✅ | Resource without a Terraform `id` |
| `ZeroTrustTunnelCloudflared` | Tunnels | ✅ | ✅ | |
| `ZeroTrustTunnelCloudflaredConfig` | Tunnels | ✅ | ✅ | Reference to the tunnel resolved |
| `ZeroTrustTunnelCloudflaredVirtualNetwork` | Tunnels | ✅ | ✅ | |
| `ZeroTrustAccessGroup` | Access | ✅ | ✅ | |
| `ZeroTrustAccessPolicy` | Access | ✅ | ✅ | |
| `ZeroTrustAccessApplication` | Access | ✅ | ✅ | Self-hosted, no proxied record |
| `ZeroTrustAccessServiceToken` | Access | ✅ | ✅ | Connection secret written |
| `ZeroTrustList` | Gateway | ✅ | ✅ | |
| `ZeroTrustGatewayPolicy` | Gateway | ✅ | ✅ | Disabled DNS rule |
| `ApiToken` | IAM | ✅ | ✅ | User token, dedicated identity |
| `AccountToken` | IAM | ✅ | ✅ | Account token, dedicated identity |

### Secrets, marker, update, drift

| Phase | Check | Result |
|---|---|---|
| Secrets | Connection secret written for `ApiToken`, `AccountToken`, `ZeroTrustAccessServiceToken` | ✅ 3 / 3 |
| Marker | DNS record comment starts with `Managed by Crossplane: <ns>/<name>` | ✅ |
| Marker | Gateway policy description carries the same marker | ✅ |
| Update | DNS content and TTL changed in YAML, applied in Cloudflare | ✅ |
| Update | Access group renamed in YAML, applied in Cloudflare | ✅ |
| Drift | DNS record edited through the API: content and marker restored | ✅ |
| Drift | Access group edited through the API: name restored | ✅ |
| Delete | Imported Account and Zone untouched after their Kubernetes objects are deleted | ✅ 2 / 2 |

## IP lists

A `RuleList` used by a WAF rule (`ip.src in $list`). All addresses come from
reserved, never-routed ranges (RFC 5737 and 198.18.0.0/15).

| Step | Scenario | Result |
|---|---|---|
| 50 IPs | List created with 50 entries | ✅ |
| WAF rule | Rule Ready, expression points at the list | ✅ |
| +10 | 10 entries added (60) | ✅ |
| −20 | 20 entries removed (40) | ✅ |
| swap 5 | 5 entries replaced in one change | ✅ |
| CIDR | 2 CIDR ranges added (42) | ✅ |
| Drift | Entry added by hand in Cloudflare, removed on reconcile | ✅ |
| 300 | List replaced with 300 entries | ✅ |
| 1,000 | Grown to 1,000 entries (+700) | ✅ |
| 600 | 400 entries removed | ✅ |
| swap 100 | 100 entries replaced in one change | ✅ |
| 2,000 | Everything replaced with 2,000 new entries (253 KiB object) | ✅ |
| Drift at 2,000 | 2 entries added by hand, removed on reconcile | ✅ |

### Malformed entries

The CRD only checks that `items[].ip` is a string, so `kubectl apply`
accepts any value. The Cloudflare API refuses it at reconcile time.

| Entry | Behaviour | Result |
|---|---|---|
| `999.1.1.1` | Refused by Cloudflare (`invalid value for ip at position N`), `SYNCED=False`, existing list untouched, back to `SYNCED=True` once the YAML is fixed | ✅ |
| `not-an-ip` | same | ✅ |
| `192.0.2.1/33` | same | ✅ |
| `"192.0.2.1 "` | same | ✅ |
| `::gg` | same | ✅ |

Open: a CEL rule (`isIP(self) || isCIDR(self)`) so that `kubectl apply`
refuses these entries directly.

## Packaging

| Check | Result |
|---|---|
| Package v0.1.0 (amd64 + arm64) pulled anonymously from GHCR | ✅ |
| kind quick start from the published package on a clean cluster | ✅ |
| CRDs activated on demand (`defaultActivations: []` + activation policy) | ✅ |
| CI: lint (shellcheck, Python, YAML) and `make generate` with no diff | ✅ |
| No orphaned objects left in Cloudflare after the runs | ✅ |

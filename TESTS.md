# What has been tested

Provider generated with upjet (no-fork mode) from the Cloudflare Terraform
provider v5.29.0. Every result below was checked in Kubernetes **and** through
the Cloudflare API. Runs were made on the free Cloudflare plan.

| Suite | Result |
|---|---|
| End-to-end (`test/e2e/run.sh`, with R2 and API tokens, both policies installed) | **71 / 73**, 0 failed (2 skipped: the account's single IP list was in use) |
| Resource kinds created and deleted | **21** |
| IP list lifecycle and scale (50 → 2,000 entries) | **13 / 13** |
| Malformed IP entries | **5 / 5** refused without damage |
| Provider upgrade (`test/upgrade/run.sh`) | v0.1.0 → v0.1.1-rc.1: **100 / 102**, 0 failed |
| Same name and double owner (measured) | 7 cases, 2 risks, both covered by `ownership.yaml` (20 / 20) |
| IP list admission policy | **50 / 50** (lab) + 16 / 16 in e2e |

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

### Admission validation

[`gitops/cloudflare/validation-ip.yaml`](gitops/cloudflare/validation-ip.yaml)
refuses these entries at `kubectl apply`, for `RuleList` and `RuleListItem`.
Its rules come from probing the Cloudflare API: IPv4 CIDR /8 to /32, IPv6
/12 to /128, no host bits, no IPv4-mapped IPv6, and Cloudflare rewrites
uppercase IPv6, leading zeros and /32 or /128 into a bare address, which would
show as permanent drift, so the policy asks for the canonical form.

| Value | Accepted | Message |
|---|---|---|
| `192.0.2.10`, `198.51.100.0/24`, `10.0.0.0/8`, `2001:db8::1`, `2001:db8::/64`, `2000::/12`, `2001:db8::/127` | ✅ | |
| `999.1.1.1`, `not-an-ip`, `192.0.2.1/33`, `"192.0.2.1 "`, `::gg`, `010.0.0.1`, `::ffff:192.0.2.1`, `""` | ❌ | `(not an IP address or CIDR)` |
| `192.0.2.1/24` | ❌ | `(write 192.0.2.0/24)` |
| `10.0.0.0/7`, `2001::/11` | ❌ | `(prefix too short: IPv4 /8 minimum, IPv6 /12 minimum)` |
| `2001:DB8::1`, `2001:0db8::1`, `2001:db8::1/128` | ❌ | `(write 2001:db8::1)` |
| `198.51.100.7/32` | ❌ | `(write 198.51.100.7)` |

All 22 values were checked on both kinds (44 checks), plus:

| Check | Result |
|---|---|
| Live list of 1,994 entries accepted | ✅ |
| 3,015 entries with 15 bad ones: refused in 0.12 s, message lists the first 10 | ✅ |
| Object created before the policy with a bad entry: metadata updates and deletion still work, spec changes refused | ✅ |
| e2e phase `validation`: 16 server-side dry-runs, nothing sent to Cloudflare | ✅ 16 / 16 |

## Same name and double owner

Measured on the test account: an object created directly in Cloudflare plays
the production object, then a Kubernetes object asks for the same name.

| Case | What Cloudflare and the provider do | Risk |
|---|---|---|
| `Queue`, `ZeroTrustTunnelCloudflared`, `ZeroTrustAccessApplication` with an existing name | Refused (`already taken`, `already exists`), existing object untouched, also after deleting the Kubernetes object | none |
| `DnsRecord` A, existing name, same IP | Refused: `An identical record already exists` | none |
| `DnsRecord` CNAME on a name with an A record | Refused | none |
| `DnsRecord` A, existing name, other IP | **Added next to it**: the name answers with both addresses | DNS scope policy |
| `WorkersScript` with an existing name | Not overwritten: the provider finds the script but cannot attach it, stays `Synced=False` (while showing `Ready=True`); deleting the object leaves the script. Up to v0.1.0 the error was `cannot find id in tfstate`; from v0.1.1 it says that Cloudflare already has an object with this name and how to import it. Checked by the e2e phase `same name` | low |
| Two objects with the same `crossplane.io/external-name` | **Each reconcile writes its own value** (`owner-b`, `owner-a`, `owner-b`, ...); deleting one deletes the record, the other recreates it with a new ID | adoption guard |

[`gitops/cloudflare/ownership.yaml`](gitops/cloudflare/ownership.yaml) checks, on the lab:

| Check | Result |
|---|---|
| External name with full management refused; with `Observe`, or in a namespace labelled `allow-adoption=true`, accepted; without external name, accepted | ✅ 4 / 4 |
| Observe import switched to full management refused; edited while still Observe accepted | ✅ 2 / 2 |
| External name set by hand on a managed object refused; other edits accepted | ✅ 2 / 2 |
| The provider still writes the external name of a new object (real record) | ✅ |
| Second object on that record refused | ✅ |
| DNS scope: unscoped namespace accepts any name; scoped namespace accepts names inside its suffixes (any case), refuses the zone apex, other names, `evildev.` look-alikes, relative names and `@` | ✅ 10 / 10 |

Found while writing it: `matchConditions` cannot read `namespaceObject`. A
first version that did failed closed and refused every `DnsRecord` write,
the provider's included; the namespace check now lives in a variable.

## Provider upgrade

`test/upgrade/run.sh` installs a package, runs the e2e create, update and
drift phases, switches the `Provider` to another package, checks that the new
version takes over, then deletes everything with the new version.

Run of 2026-12-08: from the published v0.1.0 to the v0.1.1 release
candidate. All 22 objects taken over (same external name, Ready, Synced), no
create or update in Cloudflare, then the `same name` phase passed on the new
version: 100 / 102, 0 failed, 2 skipped (IP list slot in use).

Run of 2026-12-06: from the published v0.1.0 to v0.1.0 repackaged with a new
digest (`UPGRADE_TO=repack`, the default while no newer release exists). Same
binary, but Crossplane creates a new package revision and starts a new
provider pod with no state in memory.

| Check | Result |
|---|---|
| New package revision Healthy, old one Inactive | ✅ 20 s |
| New pod reconciled every object (controller-runtime metrics, 22 kinds), 0 reconcile errors | ✅ |
| Each of the 22 objects Ready and Synced, same external name, still in Cloudflare | ✅ 22 / 22 |
| No `CreatedExternalResource` or `UpdatedExternalResource` event after the switch | ✅ |
| Every object deleted by the new version, imports untouched | ✅ |

Found while writing it: Crossplane fetches the package as `linux/amd64`
whatever the host, so a package pushed for a single other platform (or with
build attestations in its index) never becomes a revision.

## Packaging

| Check | Result |
|---|---|
| Packages v0.1.0 and v0.1.1 (amd64 + arm64) pulled anonymously from GHCR | ✅ |
| kind quick start from the published package on a clean cluster | ✅ |
| CRDs activated on demand (`defaultActivations: []` + activation policy) | ✅ |
| CI: lint (shellcheck, Python, YAML) and `make generate` with no diff | ✅ |
| No orphaned objects left in Cloudflare after the runs | ✅ |

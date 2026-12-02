# provider-cloudflare

A [Crossplane](https://crossplane.io) provider for Cloudflare, generated with
[upjet](https://github.com/crossplane/upjet) from the official Cloudflare
Terraform provider (v5, Plugin Framework). It runs the Terraform provider
in-process ("no-fork"): no terraform binary, no process per resource.

- 289 managed resources, namespaced (Crossplane v2), API groups
  `<group>.cloudflare.m.crossplane.io` (`dns`, `access`, `tunnel`, `gateway`,
  `workers`, `storage`, `security`, `iam`, ...).
- Configuration is generated from the Terraform schema by
  `hack/autoconfig.py`; hand-written exceptions live in `config/overrides.go`.

## Layout

| Path | What |
|---|---|
| `hack/autoconfig.py` | Generates `config/zz_autoconfig.go`: API group, Kind, references, external names, late-init rules, managed marker for every resource |
| `hack/vendor-tf-provider.sh` | Vendors the Terraform provider source at `TERRAFORM_PROVIDER_VERSION` and exports its constructor (it lives in `internal/`) |
| `config/external_name.go` | External-name helpers (composite import IDs, settings resources, not-found handling) |
| `config/managed_marker.go` | Writes `Managed by Crossplane: <ns>/<name>` into comment/description/notes fields |
| `config/overrides.go` | Per-resource exceptions (kept short) |

## Upgrade the Terraform provider

```console
# 1. bump the version
sed -i 's/^export TERRAFORM_PROVIDER_VERSION ?= .*/export TERRAFORM_PROVIDER_VERSION ?= 5.30.0/' Makefile
# 2. regenerate (vendors the new provider, refreshes schema and docs)
make generate
# 3. build the package
make build PLATFORMS=linux_arm64 VERSION=v0.2.0
# 4. push it
crossplane xpkg push -f _output/xpkg/linux_arm64/*.xpkg <registry>/provider-cloudflare:v0.2.0
```

The first build compiles the Terraform provider itself (about 10 minutes);
later builds are cached.

## Behaviour worth knowing

- **Activation**: the package defines every kind, but Crossplane only creates
  CRDs for kinds listed in a `ManagedResourceActivationPolicy`. Activation is
  one-way. See `../gitops`.
- **Drift**: changes made in the Cloudflare dashboard are reverted at the next
  poll (`--poll`, 10 minutes by default). They are not blocked.
- **Identities**: resources that manage API tokens need a token created in
  the dashboard; Cloudflare forbids a token created by another token from
  managing tokens.
- **Read-only import**: set `managementPolicies: ["Observe"]` and the
  `crossplane.io/external-name` annotation to adopt an existing object.
- **Orphan on delete**: in Crossplane v2 use `managementPolicies` without
  `Delete` (there is no `deletionPolicy`).

## Known limits

- Not covered by the Terraform provider: Vectorize, Containers, Registrar,
  Browser Rendering, Workers AI models.
- `stream` and a few other resources without an `id` attribute have not been
  tested.

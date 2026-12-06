# GitOps: Crossplane + Cloudflare provider

| You want to | Change | Rebuild? |
|---|---|---|
| Manage a Cloudflare object | add a manifest in `cloudflare/resources/` | no |
| Use a new kind (more CRDs) | add one line in `cloudflare/activation-policy.yaml` | no |
| Refuse bad input at `kubectl apply` | add a ValidatingAdmissionPolicy next to `cloudflare/validation-ip.yaml` | no |
| Give a team its DNS names, or let it take over existing objects | annotate / label its namespace, see `cloudflare/ownership.yaml` | no |
| Upgrade / roll back the provider | the tag in `cloudflare/provider.yaml` | no (CI already built it) |
| Pick up a new Terraform provider version | `provider-cloudflare` repo: `make generate && make build`, push the package | yes, in CI |

Rules
- Activation is one-way: once a kind is active it cannot be deactivated. Add kinds one by one.
- `crossplane/values.yaml` sets `provider.defaultActivations: []`, otherwise
  Crossplane recreates a policy activating every kind ('*') when it is missing.
- Secrets (Cloudflare tokens) never go in git; see `cloudflare/providerconfigs.yaml`.
- Replace the package registry in `cloudflare/provider.yaml` with the one your CI publishes to.

Argo CD: `argocd/crossplane.yaml` (wave 0) then `argocd/cloudflare.yaml` (wave 1).

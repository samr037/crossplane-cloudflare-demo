# Security

## Reporting a vulnerability

Please use GitHub's **private vulnerability reporting** (Security tab →
"Report a vulnerability") instead of opening a public issue. You will get an
answer within a few days.

## Operating this provider safely

The provider acts on your Cloudflare account with the credentials you give it.
Most risks come from who can reach those credentials through Kubernetes.

### Credentials

- **Least privilege.** Create a dedicated token per ProviderConfig with only
  the permission groups for the products you manage, scoped to the zones you
  manage. Avoid the Global API Key.
- **Account-owned tokens.** Prefer *Account API tokens* (Manage account → API
  tokens) over user tokens, so access does not depend on one person's account.
- **Token-management identities are admin keys.** A token that can create API
  tokens can grant itself anything. Only create the `ApiToken` /
  `AccountToken` identities if you manage tokens through Crossplane, keep them
  in a separate namespace, and set an expiry.
- **No secrets in git.** Use SOPS or External Secrets
  (`gitops/cloudflare/secrets.example.yaml`). `.gitignore` blocks the usual
  secret file names, but it is not a control.
- **Rotation.** Update the Secret; the provider reads it again on the next
  reconcile, no restart needed. Set an expiry on every token.

### Kubernetes access = Cloudflare access

- Managed resources are **namespaced** and use a `ProviderConfig` from their own
  namespace. Anyone who can create `*.cloudflare.m.crossplane.io` objects in a
  namespace can act on Cloudflare with that namespace's token. Grant those
  verbs with RBAC like you would grant the token itself.
- A `ClusterProviderConfig` can be referenced from **any** namespace. Do not
  create one unless every namespace may use it.
- Connection secrets (`writeConnectionSecretToRef`) hold live credentials
  (API token values, service token secrets, Turnstile secrets). Restrict
  `get` on Secrets in those namespaces.

### Ownership of Cloudflare objects

- `gitops/cloudflare/ownership.yaml` makes taking an existing Cloudflare
  object an explicit decision: with `crossplane.io/external-name` set by a
  person, only a read-only import (`managementPolicies: ["Observe"]`) is
  accepted, unless the namespace has the label
  `cloudflare.crossplane.io/allow-adoption=true`. Otherwise two objects can
  point at the same Cloudflare object, overwrite each other, and deleting one
  deletes the object for both.
- Annotate each namespace with the DNS names it may use
  (`cloudflare.crossplane.io/dns-names: dev.example.com`): a DNS record with
  an existing name is added next to it by Cloudflare, without error.
- These are admission policies: anyone who can delete them can bypass them.
  Keep ValidatingAdmissionPolicy objects under cluster-admin only.

### Changes made outside Kubernetes

- Edits in the Cloudflare dashboard are **reverted**, not blocked, at the next
  poll (10 minutes by default). To prevent them, give humans read-only roles in
  Cloudflare and let Crossplane be the only writer.
- Deleting a Kubernetes object deletes the Cloudflare object. To keep it, use
  `managementPolicies` without `Delete`, or `["Observe"]` for read-only imports.

### Certificate Transparency

Proxied records, custom hostnames, custom domains (Workers, R2) and
certificate packs cause certificates to be issued, which publishes the
hostnames in public CT logs. The demo manifests avoid all of them.

### Supply chain

- The image is built from source with `provider/hack/release.sh`; it contains the provider binary and
  CA certificates only (no terraform CLI, no shell tools beyond Alpine's base).
- GitHub Actions are pinned to commit SHAs, workflows run with read-only
  permissions by default, and Dependabot proposes updates for actions and Go
  modules.
- The Cloudflare Terraform provider is vendored at an exact version by
  `provider/hack/vendor-tf-provider.sh`.

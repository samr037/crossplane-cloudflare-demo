# Migrating an existing Cloudflare account

How to bring objects that already exist (managed in Terraform or by hand in
the dashboard) under the provider without recreating or changing them.

The rule: **read first, write later**. Every object enters Kubernetes in
`Observe` mode, the provider reads it, and only a reviewed manifest built from
what it read is allowed to write.

## Before you start

| Check | Why |
|---|---|
| One owner per object | Two managers of the same object (Terraform and Crossplane, or two Kubernetes objects) overwrite each other at every run, and deleting one deletes the object for both (measured, see [TESTS.md](../TESTS.md)). |
| A namespace per team, with its own token | The token scopes what the namespace can reach; give it only the zones and permission groups of that team. |
| `gitops/cloudflare/ownership.yaml` installed | Taking an existing object with full management needs the label `cloudflare.crossplane.io/allow-adoption=true` on the namespace: set it only for the time of the migration. |
| A read-only token for the import tool | `tools/import/cfimport.py dns` only lists objects. |

## Step 1: read-only manifests

From Terraform (the state has every object and its arguments):

```console
terraform show -json > state.json
pip install pyyaml
python3 tools/import/cfimport.py tfstate state.json -n team-web -o import/team-web
```

From the dashboard (objects no tool manages today), DNS records of a zone:

```console
CLOUDFLARE_API_TOKEN=<read-only token> \
  python3 tools/import/cfimport.py dns --zone-id <zone id> -n team-web -o import/team-web
```

Each manifest has `managementPolicies: ["Observe"]` and the Cloudflare ID in
`crossplane.io/external-name`. `REPORT.txt` lists what was skipped:

- `not exposed by the provider`: the Terraform type has no kind here (see
  "Not covered" in the README). Keep it in Terraform.
- `sensitive`: secrets are never copied out of the state. Create a Kubernetes
  Secret and set the `...SecretRef` field by hand.

Apply, then check that every object is read:

```console
kubectl apply -f import/team-web/
kubectl get managed -n team-web       # READY True, SYNCED True for every object
```

Nothing is written to Cloudflare in this step: `Observe` only reads, and
deleting these Kubernetes objects leaves Cloudflare untouched.

## Step 2: take ownership

1. **Stop the other manager first.** For Terraform, remove the objects from
   its state so that it forgets them without deleting them:
   `terraform state rm cloudflare_dns_record.www` (or a `removed` block with
   `lifecycle { destroy = false }`), then remove them from the `.tf` files.
2. Build the full-management manifests from what the provider read:
   ```console
   python3 tools/import/cfimport.py adopt -n team-web -o import/team-web-owned
   ```
   `spec.forProvider` is copied from `status.atProvider`, so applying it
   changes nothing in Cloudflare. Review the files, commit them to the
   GitOps repository.
3. Allow adoption for the namespace, apply, then remove the label:
   ```console
   kubectl label namespace team-web cloudflare.crossplane.io/allow-adoption=true
   kubectl apply -f import/team-web-owned/
   kubectl label namespace team-web cloudflare.crossplane.io/allow-adoption-
   ```
4. Check that nothing was written: `kubectl get managed -n team-web` stays
   Ready and Synced, and the objects' "modified on" date in Cloudflare does not
   change. From now on, the YAML is the source of truth and dashboard edits are
   reverted.

## Things to know

- **A field missing from `forProvider` is not "left as is".** Terraform treats
  it as empty and may reset it. Never hand-write the manifest of an existing
  object: always go through `adopt`.
- **Free-text fields get the managed marker.** On kinds that have a comment,
  description or notes field, an empty one is filled with
  `Managed by Crossplane: <namespace>/<name>` at adoption: that is the one
  write you will see in Cloudflare.
- **Singletons are adopted without an external name.** Zone settings and
  account-level settings exist once per zone or account: creating the
  Kubernetes object takes over the live setting. Manage them without the
  `Delete` action.
- **Go zone by zone.** Start with a zone nobody depends on, run it for a
  week, then the next ones. Keep the Terraform code until a zone has been
  stable under the provider.

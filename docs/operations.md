# Operations

Day-to-day tasks and what to do when something goes wrong.

## Health at a glance

```console
kubectl get providers.pkg.crossplane.io          # INSTALLED and HEALTHY True
kubectl get managed -A | grep -v 'True.*True'    # objects not Synced or not Ready
```

The provider pod exposes Prometheus metrics on port 8080. Useful alerts:

| Metric | Alert when |
|---|---|
| `controller_runtime_reconcile_total{result="error"}` | rate above 0 for 15 minutes |
| `controller_runtime_reconcile_time_seconds` (p99) | above 30 s: Cloudflare API slow or throttled |
| `crossplane_managed_resource_exists - crossplane_managed_resource_synced` (per kind) | above 0 for 30 minutes: objects not Synced |

## An object is not Synced

```console
kubectl describe <kind>.<group> <name> -n <namespace>   # conditions and events
```

| Message contains | Meaning | Fix |
|---|---|---|
| `invalid value`, `400 Bad Request` | Cloudflare refused the spec | Fix the YAML. The Cloudflare object is unchanged. |
| `already exists`, `already taken`, `already has an object with this name` | The name is used by an object Kubernetes does not manage | Choose another name, or import the existing object ([migration.md](migration.md)). |
| `maximum number`, `quota`, `upgrade your plan` | Account limit | Raise the limit or delete unused objects. |
| `403`, `Authentication error` | Token missing a permission, or expired | Check the token of the namespace's ProviderConfig. |
| `429` | Cloudflare rate limit | Fewer objects per token, or a longer poll interval (provider argument `--poll`, default `10m`, set through a DeploymentRuntimeConfig). |

An error can stay visible up to a few minutes after the YAML is fixed: it
clears at the next successful reconcile.

## A deletion is stuck

The Kubernetes object keeps a finalizer until Cloudflare confirms the delete.

1. `kubectl describe` shows why (often a dependency: a tunnel with live
   connections, a list used by a rule).
2. Remove the dependency, the deletion completes at the next reconcile.
3. To give up on the Cloudflare object and only drop the Kubernetes one:
   ```console
   kubectl patch <kind>.<group> <name> -n <ns> --type merge \
     -p '{"spec":{"managementPolicies":["Observe"]}}'
   kubectl delete <kind>.<group> <name> -n <ns>
   ```

## Rotating a token

1. Create the new token in Cloudflare with the same permissions.
2. Update the Secret referenced by the ProviderConfig (SOPS or External
   Secrets): the provider reads it again at the next reconcile, no restart.
3. Check `kubectl get managed -n <ns>` stays Synced, then revoke the old token.

## Upgrading or rolling back the provider

1. Before a release: `UPGRADE_TO=<new package> ./test/upgrade/run.sh` against
   a test account (creates objects with the current version, switches, checks
   nothing is recreated).
2. Change the tag in `gitops/cloudflare/provider.yaml`, commit. Crossplane
   starts the new revision and the new pod takes over every object.
3. Rolling back is the same change with the previous tag.

## Rebuilding a cluster

Everything needed is in git: Crossplane values, provider, activation policy,
ProviderConfigs (without secrets), and the managed objects with their
`crossplane.io/external-name`.

1. Install Crossplane and `gitops/cloudflare/`, restore the token Secrets.
2. Label the namespaces `cloudflare.crossplane.io/allow-adoption=true`: the
   manifests carry external names, which the ownership policy otherwise
   refuses with full management.
3. Apply the managed objects. Each one finds its Cloudflare object through its
   external name; nothing is recreated.
4. Remove the labels.

Objects created by the provider whose manifest has no external name in git
(it is written by the provider after creation) would be created again. Export
the annotation into git after each creation, or restore from a cluster backup
(Velero) that keeps annotations.

## Limits

- **Tested on the free plan.** Paid and Enterprise resources (load balancing,
  Waiting Room, Magic WAN, DLP, CASB, managed WAF rules) are generated but
  untested.
- **API rate limit.** Cloudflare allows about 1,200 requests per 5 minutes per
  user. Each object is read at every poll (10 minutes by default): measure
  with your number of objects before scaling, and split tokens per namespace.
- **No field validation beyond types** in the generated CRDs; the admission
  policies cover IP lists, adoption and DNS scope only.
- **Versions.** The Cloudflare Terraform provider ships often; each upgrade is
  a regenerate, build, upgrade test and release (see the README).

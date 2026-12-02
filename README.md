# crossplane-cloudflare-demo

Manage Cloudflare from Kubernetes with Crossplane: a generated provider
covering the whole Cloudflare Terraform provider, plus a GitOps layout and
demo manifests.

| Folder | What |
|---|---|
| [`provider/`](provider) | The Crossplane provider (upjet, Cloudflare Terraform provider v5.29, 289 resources) |
| [`gitops/`](gitops) | Crossplane Helm values, provider, activation policy, ProviderConfigs, Argo CD apps |
| [`gitops/cloudflare/examples/`](gitops/cloudflare/examples) | Demo manifests: DNS, WAF, Workers/KV/D1/Queues, R2, Tunnel, Access, Gateway, API tokens |

## Quick start (kind)

```console
kind create cluster
helm repo add crossplane-stable https://charts.crossplane.io/stable
helm install crossplane crossplane-stable/crossplane -n crossplane-system \
  --create-namespace -f gitops/crossplane/values.yaml
kubectl apply -k gitops/cloudflare            # provider, activation policy, ProviderConfigs
# create the credential Secrets (see gitops/cloudflare/secrets.example.yaml), then
# replace <ACCOUNT_ID>, <ZONE_ID> and example.com in the examples and:
kubectl apply -f gitops/cloudflare/examples/
kubectl get managed -n cloudflare
```

## What was tested

Create, change through the CRD, change from the Cloudflare dashboard (reverted),
and delete, against a real account on the free plan: DNS records, WAF ruleset,
IP list, Turnstile, Workers script, KV, D1, Queues, Pages, R2 bucket + CORS +
lifecycle + event notifications, Tunnel + config + virtual network, Access
group / policy / application / service token, Gateway list and policy, user
and account API tokens, zone setting, read-only import of account, member and
zone. Paid or Enterprise features (load balancing, Waiting Room, Magic WAN,
DLP, CASB) are generated but untested.

None of the demo manifests issues a certificate: no proxied record, custom
hostname or custom domain.

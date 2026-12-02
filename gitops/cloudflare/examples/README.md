# Demo manifests

Apply all: `kubectl apply -f examples/` (namespace `cloudflare`, ProviderConfigs
from `../providerconfigs.yaml`). Remove all: `kubectl delete -f examples/`.

| File | Objects |
|---|---|
| 00-account-and-zone | Account, Zone (read-only imports, referenced by the others) |
| 10-dns | A and TXT records (not proxied) |
| 20-security | WAF custom rule, IP list, Turnstile widget |
| 30-developer-platform | Worker script, KV, D1, Queue |
| 40-r2 | Bucket, CORS, lifecycle |
| 50-zero-trust | Tunnel + config, virtual network, Access group/policy/app, service token, Gateway list/policy |
| 60-api-tokens | User API token, account API token (values in Secrets) |

None of them issues a certificate (no proxied record, custom hostname or
custom domain), so nothing shows up in Certificate Transparency logs.

Dashboard link of every object: `./dashboard-links.py` (reads the cluster).

#!/usr/bin/env bash
# Run the end-to-end tests on a throw-away kind cluster.
#
#   export CLOUDFLARE_API_TOKEN=... CLOUDFLARE_ACCOUNT_ID=... \
#          CLOUDFLARE_ZONE_ID=... CLOUDFLARE_ZONE_NAME=...
#   ./test/e2e/run.sh                       # published package
#   PROVIDER_PACKAGE= ./test/e2e/run.sh     # build the provider from source
#
# Optional: CLOUDFLARE_USER_TOKENS_TOKEN, CLOUDFLARE_ACCOUNT_TOKENS_TOKEN,
# E2E_R2=1, KEEP_CLUSTER=1. See test/e2e/e2e.py for details.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
export CLUSTER_NAME="${CLUSTER_NAME:-crossplane-cloudflare-e2e}"
export PROVIDER_PACKAGE="${PROVIDER_PACKAGE-ghcr.io/samr037/crossplane-cloudflare-demo/provider-cloudflare:v0.1.0}"
export QUICKSTART_DEMO=0
export E2E_REPORT="${E2E_REPORT:-$ROOT/test/e2e/report.md}"

"$ROOT/quickstart/kind.sh"
status=0
python3 "$ROOT/test/e2e/e2e.py" || status=$?
if [ "${KEEP_CLUSTER:-0}" != 1 ]; then
  kind delete cluster --name "$CLUSTER_NAME"
fi
echo "report: $E2E_REPORT"
exit "$status"

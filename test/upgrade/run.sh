#!/usr/bin/env bash
# Provider upgrade test on a throw-away kind cluster.
#
# Installs UPGRADE_FROM, creates every e2e object, switches the Provider
# package to UPGRADE_TO, then checks that the new version takes over each
# object (same external name, still in Cloudflare, Ready and Synced) without
# any create or update in Cloudflare, and finally deletes everything with the
# new version.
#
#   export CLOUDFLARE_API_TOKEN=... CLOUDFLARE_ACCOUNT_ID=... \
#          CLOUDFLARE_ZONE_ID=... CLOUDFLARE_ZONE_NAME=...
#   UPGRADE_TO=ghcr.io/<owner>/crossplane-cloudflare-demo/provider-cloudflare:v0.2.0 \
#     ./test/upgrade/run.sh
#
# UPGRADE_FROM defaults to the published v0.1.0. UPGRADE_TO=repack (default)
# re-tags UPGRADE_FROM with one extra label: same binary, new digest. It checks
# the upgrade mechanics (new package revision, cold start of a new provider
# pod) when no newer release exists yet.
# Other e2e options (E2E_R2, token variables, KEEP_CLUSTER) apply. Set
# REGISTRY_PORT if 5001 is taken on this machine.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
export CLUSTER_NAME="${CLUSTER_NAME:-crossplane-cloudflare-upgrade}"
REGISTRY_NAME="${REGISTRY_NAME:-crossplane-cloudflare-registry}"
REGISTRY_PORT="${REGISTRY_PORT:-5001}"
FROM="${UPGRADE_FROM:-ghcr.io/samr037/crossplane-cloudflare-demo/provider-cloudflare:v0.1.0}"
TO="${UPGRADE_TO:-repack}"
export E2E_REPORT="${E2E_REPORT:-$ROOT/test/upgrade/report.md}"

cleanup() {
  if [ "${KEEP_CLUSTER:-0}" != 1 ]; then kind delete cluster --name "$CLUSTER_NAME"; fi
}
trap cleanup EXIT

PROVIDER_PACKAGE="$FROM" QUICKSTART_DEMO=0 "$ROOT/quickstart/kind.sh"

if [ "$TO" = repack ]; then
  printf '\n\033[1;34m==> %s\033[0m\n' "repackage $FROM with a new digest"
  if ! docker inspect "$REGISTRY_NAME" >/dev/null 2>&1; then
    docker run -d --restart=always --name "$REGISTRY_NAME" --network kind \
      -p "127.0.0.1:${REGISTRY_PORT}:5000" registry:2.8.3 >/dev/null
  fi
  REG_IP="$(docker inspect -f '{{(index .NetworkSettings.Networks "kind").IPAddress}}' "$REGISTRY_NAME")"
  # both platforms: Crossplane reads the package as linux/amd64 on any host;
  # no attestation manifests, they show up as extra index entries
  printf 'FROM %s\nLABEL io.crossplane.upgrade-test="%s"\n' "$FROM" "$(date +%s)" |
    docker buildx build -q --platform linux/amd64,linux/arm64 --provenance=false --sbom=false \
      -t "localhost:${REGISTRY_PORT}/provider-cloudflare:upgrade-test" --push - >/dev/null
  TO="${REG_IP}:5000/provider-cloudflare:upgrade-test"
fi

# A package served over plain HTTP from a private IP (local registry): let the
# nodes pull its image too.
TO_HOST="${TO%%/*}"
if [[ "$TO_HOST" =~ ^(10|172|192)\.[0-9.]+:[0-9]+$ ]]; then
  for node in $(kind get nodes --name "$CLUSTER_NAME"); do
    docker exec "$node" sh -c "mkdir -p /etc/containerd/certs.d/${TO_HOST} && \
      printf '[host.\"http://${TO_HOST}\"]\n' > /etc/containerd/certs.d/${TO_HOST}/hosts.toml"
  done
fi

status=0
E2E_UPGRADE_TO="$TO" python3 "$ROOT/test/e2e/e2e.py" || status=$?
echo "report: $E2E_REPORT"
exit "$status"

#!/usr/bin/env bash
# Delete what the quick start created: the Cloudflare objects first (so they
# are removed from your account), then the kind cluster and the registry.
# Imported objects (account, zone) are read-only and are never deleted.
set -euo pipefail
CLUSTER_NAME="${CLUSTER_NAME:-crossplane-cloudflare}"
REGISTRY_NAME="${REGISTRY_NAME:-crossplane-cloudflare-registry}"
NS=cloudflare

if kind get clusters | grep -qx "$CLUSTER_NAME"; then
  kubectl config use-context "kind-$CLUSTER_NAME" >/dev/null
  objs="$(kubectl get managed -n "$NS" -o name 2>/dev/null || true)"
  if [ -n "$objs" ]; then
    echo "==> deleting managed resources in namespace $NS (removes them from Cloudflare)"
    # shellcheck disable=SC2086
    kubectl delete -n "$NS" $objs --wait=true --timeout=5m
    left="$(kubectl get managed -n "$NS" -o name 2>/dev/null || true)"
    if [ -n "$left" ]; then
      echo "Some objects are still being deleted; keeping the cluster so nothing is orphaned:"
      echo "$left"; exit 1
    fi
  fi
  echo "==> deleting kind cluster $CLUSTER_NAME"
  kind delete cluster --name "$CLUSTER_NAME"
fi
if docker inspect "$REGISTRY_NAME" >/dev/null 2>&1; then
  echo "==> deleting registry $REGISTRY_NAME"
  docker rm -f "$REGISTRY_NAME" >/dev/null
fi
echo "done"

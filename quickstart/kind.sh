#!/usr/bin/env bash
# Quick start: a local kind cluster with Crossplane and the Cloudflare provider.
#
#   export CLOUDFLARE_API_TOKEN=...           # required to talk to Cloudflare
#   export CLOUDFLARE_ACCOUNT_ID=...          # optional: imports the account
#   export CLOUDFLARE_ZONE_ID=...             # optional, with ZONE_NAME:
#   export CLOUDFLARE_ZONE_NAME=example.com   #   creates two demo DNS records
#   ./quickstart/kind.sh
#
# Provider package: set PROVIDER_PACKAGE to a published package, e.g.
#   PROVIDER_PACKAGE=ghcr.io/<owner>/crossplane-cloudflare-demo/provider-cloudflare:v0.1.0
# Otherwise the provider is built from source (Go and Docker needed, about
# 10 minutes the first time) and served from a local registry.
#
# Remove everything with ./quickstart/cleanup.sh
set -euo pipefail

CLUSTER_NAME="${CLUSTER_NAME:-crossplane-cloudflare}"
CROSSPLANE_VERSION="${CROSSPLANE_VERSION:-2.5.0}"
REGISTRY_NAME="${REGISTRY_NAME:-crossplane-cloudflare-registry}"
REGISTRY_PORT="${REGISTRY_PORT:-5001}"
NS=cloudflare
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
GITOPS="$ROOT/gitops"

step() { printf '\n\033[1;34m==> %s\033[0m\n' "$*"; }
need() { command -v "$1" >/dev/null || { echo "missing: $1 ($2)"; exit 1; }; }

need docker "https://docs.docker.com/get-docker/"
need kind "https://kind.sigs.k8s.io/"
need kubectl "https://kubernetes.io/docs/tasks/tools/"
need helm "https://helm.sh/docs/intro/install/"

# ---------------------------------------------------------------- cluster
step "kind cluster '$CLUSTER_NAME'"
if kind get clusters | grep -qx "$CLUSTER_NAME"; then
  echo "already exists"
else
  kind create cluster --name "$CLUSTER_NAME" --wait 120s
fi
kubectl config use-context "kind-$CLUSTER_NAME" >/dev/null

# ---------------------------------------------------------------- package
if [ -z "${PROVIDER_PACKAGE:-}" ]; then
  need go "https://go.dev/dl/"
  need crossplane "https://docs.crossplane.io/latest/cli/"
  step "local registry '$REGISTRY_NAME' on the kind network"
  if ! docker inspect "$REGISTRY_NAME" >/dev/null 2>&1; then
    docker run -d --restart=always --name "$REGISTRY_NAME" --network kind \
      -p "127.0.0.1:${REGISTRY_PORT}:5000" registry:2.8.3 >/dev/null
  fi
  REG_IP="$(docker inspect -f '{{(index .NetworkSettings.Networks "kind").IPAddress}}' "$REGISTRY_NAME")"

  case "$(uname -m)" in arm64|aarch64) ARCH=arm64 ;; *) ARCH=amd64 ;; esac
  step "build the provider package (linux/$ARCH)"
  command -v goimports >/dev/null || go install golang.org/x/tools/cmd/goimports@v0.38.0
  GOBIN_DIR="$(go env GOPATH)/bin"; export PATH="$PATH:$GOBIN_DIR"
  ( cd "$ROOT/provider" && git submodule update --init --quiet \
      && make generate && make build PLATFORMS="linux_${ARCH}" VERSION=v0.0.0-dev )
  crossplane xpkg push \
    -f "$ROOT/provider/_output/xpkg/linux_${ARCH}/provider-cloudflare-v0.0.0-dev.xpkg" \
    "localhost:${REGISTRY_PORT}/provider-cloudflare:v0.0.0-dev"
  # Crossplane fetches packages itself; a private (RFC 1918) address is
  # reached over plain HTTP.
  PROVIDER_PACKAGE="${REG_IP}:5000/provider-cloudflare:v0.0.0-dev"
fi

# A package served over plain HTTP from a private IP (local registry): let the
# node pull its image too.
PKG_HOST="${PROVIDER_PACKAGE%%/*}"
if [[ "$PKG_HOST" =~ ^(10|172|192)\.[0-9.]+:[0-9]+$ ]]; then
  for node in $(kind get nodes --name "$CLUSTER_NAME"); do
    docker exec "$node" sh -c "mkdir -p /etc/containerd/certs.d/${PKG_HOST} && \
      printf '[host.\"http://${PKG_HOST}\"]\n' > /etc/containerd/certs.d/${PKG_HOST}/hosts.toml"
  done
fi

# ---------------------------------------------------------------- crossplane
step "Crossplane $CROSSPLANE_VERSION"
helm repo add crossplane-stable https://charts.crossplane.io/stable >/dev/null 2>&1 || true
helm repo update crossplane-stable >/dev/null
helm upgrade --install crossplane crossplane-stable/crossplane \
  --namespace crossplane-system --create-namespace --version "$CROSSPLANE_VERSION" \
  -f "$GITOPS/crossplane/values.yaml" --wait --timeout 5m >/dev/null
kubectl get pods -n crossplane-system

# ---------------------------------------------------------------- provider
step "provider $PROVIDER_PACKAGE"
kubectl apply -f "$GITOPS/cloudflare/namespace.yaml" -f "$GITOPS/cloudflare/activation-policy.yaml" \
  -f "$GITOPS/cloudflare/validation-ip.yaml" -f "$GITOPS/cloudflare/ownership.yaml" >/dev/null
sed "s#^  package: .*#  package: ${PROVIDER_PACKAGE}#" "$GITOPS/cloudflare/provider.yaml" | kubectl apply -f - >/dev/null
kubectl wait providers.pkg.crossplane.io/provider-cloudflare --for=condition=Healthy --timeout=10m
kubectl wait crd/providerconfigs.cloudflare.m.crossplane.io --for=condition=Established --timeout=5m
kubectl get providers.pkg.crossplane.io

# ---------------------------------------------------------------- credentials
if [ -z "${CLOUDFLARE_API_TOKEN:-}" ]; then
  step "no CLOUDFLARE_API_TOKEN: stopping before credentials"
  echo "Export CLOUDFLARE_API_TOKEN and run this script again to continue."
  exit 0
fi
step "credentials (Secret cloudflare-default, token not printed)"
printf '{"api_token":"%s"}' "$CLOUDFLARE_API_TOKEN" | \
  kubectl create secret generic cloudflare-default -n "$NS" \
    --from-file=credentials=/dev/stdin --dry-run=client -o yaml | kubectl apply -f - >/dev/null
# Only the default identity: the token-management identities need their own
# dashboard-created tokens (see gitops/cloudflare/providerconfigs.yaml).
awk 'BEGIN{RS="---"} /name: default,/{print}' "$GITOPS/cloudflare/providerconfigs.yaml" | kubectl apply -f - >/dev/null
kubectl get providerconfigs.cloudflare.m.crossplane.io -n "$NS"

# ---------------------------------------------------------------- demo
if [ "${QUICKSTART_DEMO:-1}" = 1 ] && [ -n "${CLOUDFLARE_ACCOUNT_ID:-}" ] && [ -n "${CLOUDFLARE_ZONE_ID:-}" ] && [ -n "${CLOUDFLARE_ZONE_NAME:-}" ]; then
  step "demo: import account and zone, create two DNS records on crossplane-quickstart.${CLOUDFLARE_ZONE_NAME}"
  for f in 00-account-and-zone.yaml 10-dns.yaml; do
    sed -e "s#<ACCOUNT_ID>#${CLOUDFLARE_ACCOUNT_ID}#g" \
        -e "s#<ZONE_ID>#${CLOUDFLARE_ZONE_ID}#g" \
        -e "s#demo\.example\.com#crossplane-quickstart.${CLOUDFLARE_ZONE_NAME}#g" \
        -e "s#example\.com#${CLOUDFLARE_ZONE_NAME}#g" \
        "$GITOPS/cloudflare/examples/$f" | kubectl apply -f -
  done
  kubectl wait dnsrecords.dns.cloudflare.m.crossplane.io --all -n "$NS" --for=condition=Ready --timeout=3m
  kubectl get managed -n "$NS"
  echo
  "$GITOPS/cloudflare/examples/dashboard-links.py" "$NS" || true
else
  step "skipping the demo (set CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_ZONE_ID and CLOUDFLARE_ZONE_NAME)"
fi

step "done"
cat <<EOF
  kubectl get managed -n $NS                    # everything Crossplane manages
  kubectl apply -f gitops/cloudflare/examples/  # more examples (edit IDs first)
  ./quickstart/cleanup.sh                       # delete demo objects and the cluster
EOF

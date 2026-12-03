#!/usr/bin/env bash
# Build the provider package for linux/amd64 and linux/arm64 and push it.
#
#   ./hack/release.sh v0.1.0                       # pushes to ghcr.io/<owner>/<repo>/provider-cloudflare
#   REGISTRY=registry.example.com/team ./hack/release.sh v0.1.0
#
# Linking the provider needs about 24 GB of RAM, more than GitHub's standard
# runners have, so releases are built on a workstation. Log in first:
#   gh auth refresh -s write:packages
#   gh auth token | docker login ghcr.io -u "$(gh api user --jq .login)" --password-stdin
set -euo pipefail
VERSION="${1:?usage: $0 <version, e.g. v0.1.0>}"
cd "$(dirname "$0")/.."

if [ -z "${REGISTRY:-}" ]; then
  remote="$(git config --get remote.origin.url)"
  slug="$(echo "$remote" | sed -E 's#(git@github.com:|https://github.com/)##; s#\.git$##' | tr '[:upper:]' '[:lower:]')"
  REGISTRY="ghcr.io/${slug}"
fi
PKG="${REGISTRY}/provider-cloudflare:${VERSION}"

[ -z "$(git status --porcelain -- .)" ] || { echo "uncommitted changes in provider/, commit first"; exit 1; }
command -v crossplane >/dev/null || { echo "missing: crossplane CLI"; exit 1; }
command -v goimports >/dev/null || go install golang.org/x/tools/cmd/goimports@v0.38.0

echo "==> generate"
make generate
[ -z "$(git status --porcelain -- . ':!go.sum')" ] || { echo "generated code differs from the commit"; exit 1; }

echo "==> build linux/amd64 + linux/arm64 ($VERSION)"
make build.all PLATFORMS="linux_amd64 linux_arm64" VERSION="$VERSION"

echo "==> push $PKG"
crossplane xpkg push \
  -f "_output/xpkg/linux_amd64/provider-cloudflare-${VERSION}.xpkg,_output/xpkg/linux_arm64/provider-cloudflare-${VERSION}.xpkg" \
  "$PKG"

echo "done: $PKG"
echo "Tag the commit: git tag $VERSION && git push origin $VERSION"

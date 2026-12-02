#!/usr/bin/env bash
# Vendor the Cloudflare Terraform provider source at TERRAFORM_PROVIDER_VERSION
# and expose its constructor, which lives in an internal/ package and cannot be
# imported from another module. Run after each provider version bump.
set -euo pipefail
VER="${1:?usage: $0 <terraform-provider-version, e.g. 5.29.0>}"
DIR="third_party/terraform-provider-cloudflare"
rm -rf "$DIR"
git clone -q --depth 1 --branch "v${VER}" https://github.com/cloudflare/terraform-provider-cloudflare.git "$DIR"
rm -rf "$DIR/.git" "$DIR/.github" "$DIR/docs" "$DIR/examples" "$DIR/templates"
find "$DIR" -name '*_test.go' -delete
mkdir -p "$DIR/exported"
cat > "$DIR/exported/provider.go" <<GO
// Package exported re-exports the provider constructor for upjet (added by hack/vendor-tf-provider.sh).
package exported

import (
	"github.com/hashicorp/terraform-plugin-framework/provider"

	"github.com/cloudflare/terraform-provider-cloudflare/internal"
)

// NewProvider returns the Cloudflare Plugin Framework provider factory.
func NewProvider(version string) func() provider.Provider { return internal.NewProvider(version) }
GO
echo "vendored terraform-provider-cloudflare v${VER} into ${DIR}"

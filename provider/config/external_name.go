package config

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"

	"github.com/crossplane/upjet/v2/pkg/config"
)

// ExternalNameConfigs holds the external-name configuration of every exposed
// resource. Generated entries are added by zz_autoconfig.go (hack/autoconfig.py);
// put hand-written exceptions in overrides.go.
var ExternalNameConfigs = map[string]config.ExternalName{}

// ExternalNameConfigurations applies the external name config of a resource.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			e.IsNotFoundDiagnosticFn = isMissingIDDiagnostic
			r.ExternalName = e
		}
	}
}

// ExternalNameConfigured returns the include list: every configured resource.
func ExternalNameConfigured() []string {
	l := make([]string, 0, len(ExternalNameConfigs))
	for name := range ExternalNameConfigs {
		l = append(l, name+"$")
	}
	return l
}

// importIDFromTemplate builds the Terraform import ID from the format given in
// the provider docs, e.g. "<account_id>/<member_id>". The last segment is the
// external name; the others come from the resource parameters.
func importIDFromTemplate(tmpl string) config.GetIDFn {
	return func(_ context.Context, externalName string, parameters map[string]any, _ map[string]any) (string, error) {
		if externalName == "" {
			return "", nil
		}
		segs := strings.Split(tmpl, "/")
		out := make([]string, 0, len(segs))
		for i, s := range segs {
			name := strings.Trim(s, "<>")
			switch {
			case i == len(segs)-1:
				out = append(out, externalName)
			case name == "{accounts|zones}":
				if v, ok := parameters["account_id"].(string); ok && v != "" {
					out = append(out, "accounts")
				} else {
					out = append(out, "zones")
				}
			case name == "{account_id|zone_id}":
				if v, ok := parameters["account_id"].(string); ok && v != "" {
					out = append(out, v)
				} else {
					v, _ := parameters["zone_id"].(string)
					out = append(out, v)
				}
			default:
				v, ok := parameters[name].(string)
				if !ok || v == "" {
					return "", fmt.Errorf("import ID needs parameter %q (format %s)", name, tmpl)
				}
				out = append(out, v)
			}
		}
		return strings.Join(out, "/"), nil
	}
}

// idOrNameConflict is config.IDAsExternalName with a useful error. Some
// Cloudflare resources (Workers scripts) are read by name: when an object with
// that name already exists outside Crossplane, the read before create finds it
// but returns no ID, and upjet's default only says "cannot find id in tfstate".
func idOrNameConflict(tfstate map[string]any) (string, error) {
	if id, ok := tfstate["id"].(string); ok && id != "" {
		return id, nil
	}
	return "", errors.New("Cloudflare already has an object with this name that this resource does not manage: " +
		"choose another name, or import the existing one with managementPolicies [\"Observe\"] " +
		"and the crossplane.io/external-name annotation")
}

// withImportID is IdentifierFromProvider with a composite import ID.
func withImportID(tmpl string) config.ExternalName {
	e := config.IdentifierFromProvider
	e.GetExternalNameFn = idOrNameConflict
	e.GetImportIDFn = importIDFromTemplate(tmpl)
	return e
}

// isMissingIDDiagnostic reports the Read failure of a resource that has no ID
// yet. Cloudflare v5 (Plugin Framework) resources fail with
// "missing required <x>_id parameter" instead of returning "not found" when
// called before Create; treat it as "does not exist" so Create runs.
func isMissingIDDiagnostic(diags []*tfprotov6.Diagnostic) bool {
	for _, d := range diags {
		msg := d.Summary + " " + d.Detail
		if strings.Contains(msg, "missing required") && strings.Contains(msg, "parameter") {
			return true
		}
	}
	return false
}

// settingsExternalName is for resources without an "id": settings attached
// to a parent (bucket CORS, zone DNS settings, ...). The external name is the
// composite of their key fields, e.g. "<account_id>/<bucket_name>", which is
// also the Terraform import ID of these resources.
func settingsExternalName(keys ...string) config.ExternalName {
	return config.ExternalName{
		SetIdentifierArgumentFn: config.NopSetIdentifierArgument,
		GetExternalNameFn: func(tfstate map[string]any) (string, error) {
			parts := make([]string, 0, len(keys))
			for _, k := range keys {
				if v, ok := tfstate[k].(string); ok && v != "" {
					parts = append(parts, v)
				}
			}
			if len(parts) == 0 {
				return "", fmt.Errorf("none of the key fields %v is set in the state", keys)
			}
			return strings.Join(parts, "/"), nil
		},
		GetIDFn: func(context.Context, string, map[string]any, map[string]any) (string, error) {
			return "", nil
		},
		GetImportIDFn: func(_ context.Context, externalName string, _ map[string]any, _ map[string]any) (string, error) {
			return externalName, nil
		},
		DisableNameInitializer: true,
	}
}

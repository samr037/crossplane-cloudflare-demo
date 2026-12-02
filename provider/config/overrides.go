package config

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// Overrides holds hand-written, per-resource adjustments. They run after the
// generated AutoConfigure, so they win. Keep this list short: every entry is
// something the Terraform schema alone does not tell us.
func Overrides(p *ujconfig.Provider) {
	// "List" collides with kubectl's own kind List (it unwraps it as a list of
	// objects), so these kinds cannot be applied with kubectl.
	p.AddResourceConfigurator("cloudflare_list", func(r *ujconfig.Resource) {
		r.Kind = "RuleList"
	})
	p.AddResourceConfigurator("cloudflare_list_item", func(r *ujconfig.Resource) {
		r.Kind = "RuleListItem"
	})
	// zone_setting.value is a Terraform "dynamic" value, which upjet cannot
	// type. Expose it as a string ("on", "off", "1.2", ...).
	p.AddResourceConfigurator("cloudflare_zone_setting", func(r *ujconfig.Resource) {
		if s, ok := r.TerraformResource.Schema["value"]; ok {
			s.Type = schema.TypeString
			s.Elem = nil
			return
		}
		r.TerraformResource.Schema["value"] = &schema.Schema{Type: schema.TypeString, Required: true}
	})
}

// stripDynamicValueConversion removes upjet's DynamicPseudoType conversion.
// It wraps values as {"type": ..., "value": ...}, the format of the in-process
// Plugin Framework client. This provider runs the Terraform CLI, which reads
// main.tf.json literally, so the wrapper reaches the API as an object.
func stripDynamicValueConversion(p *ujconfig.Provider) {
	for _, r := range p.Resources {
		keep := r.TerraformConversions[:0]
		for _, c := range r.TerraformConversions {
			if fmt.Sprintf("%T", c) != "config.dynamicValueConversion" {
				keep = append(keep, c)
			}
		}
		r.TerraformConversions = keep
	}
}

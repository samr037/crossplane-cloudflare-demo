package config

import (
	"context"
	"fmt"

	"github.com/crossplane/crossplane-runtime/v2/pkg/fieldpath"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
)

// managedMarkerPrefix starts the text written into the Cloudflare object, so
// that anyone looking at it in the dashboard sees that Kubernetes owns it.
const managedMarkerPrefix = "Managed by Crossplane"

// markManaged returns an initializer that fills a free-text field
// (comment, description, notes) with "Managed by Crossplane: <ns>/<name>"
// when the user left it empty. A value set by the user is never overwritten.
func markManaged(field string, maxLen int) ujconfig.NewInitializerFn {
	return func(kube client.Client) managed.Initializer {
		return managed.InitializerFn(func(ctx context.Context, mg resource.Managed) error {
			p, err := fieldpath.PaveObject(mg)
			if err != nil {
				return errors.Wrap(err, "cannot pave managed resource")
			}
			path := "spec.forProvider." + field
			if v, err := p.GetString(path); err == nil && v != "" {
				return nil
			}
			text := fmt.Sprintf("%s: %s/%s", managedMarkerPrefix, mg.GetNamespace(), mg.GetName())
			if maxLen > 0 && len(text) > maxLen {
				text = text[:maxLen]
			}
			if err := p.SetValue(path, text); err != nil {
				return errors.Wrapf(err, "cannot set %s", path)
			}
			if err := runtimeFromPaved(p, mg); err != nil {
				return err
			}
			return errors.Wrap(kube.Update(ctx, mg), "cannot write managed marker")
		})
	}
}

// runtimeFromPaved copies the paved object back into the typed managed resource.
func runtimeFromPaved(p *fieldpath.Paved, mg resource.Managed) error {
	return errors.Wrap(runtimeConverter(p.UnstructuredContent(), mg), "cannot convert paved object")
}

func runtimeConverter(u map[string]any, mg resource.Managed) error {
	return runtime.DefaultUnstructuredConverter.FromUnstructured(u, mg)
}

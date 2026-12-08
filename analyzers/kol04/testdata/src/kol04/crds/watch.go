// A direct Watch on an aliased list uses the CRD's declared resource.
package crds

import (
	"context"

	widgetv1 "example.com/kol04fixtures/src/kol04/api/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type watchWidgetList = widgetv1.WidgetList

type CustomWatchController struct{ client client.WithWatch }

// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=list
func (r *CustomWatchController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	stream, err := r.client.Watch(ctx, &watchWidgetList{}) // want "^kol04-reconcilerbac: missing RBAC permission: watch widgets.example.com/widget-configs"
	if err != nil {
		return ctrl.Result{}, err
	}
	stream.Stop()
	return ctrl.Result{}, nil
}

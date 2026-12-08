// With CRD coverage disabled, only the built-in operation is reported.
package builtinonly

import (
	"context"

	widgetv1 "example.com/kol04fixtures/src/kol04/api/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type Controller struct{ client.Client }

func (r *Controller) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if err := r.Create(ctx, &widgetv1.Widget{}); err != nil {
		return ctrl.Result{}, err
	}
	if err := r.Get(ctx, req.NamespacedName, &widgetv1.DefaultWidget{}); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.Create(ctx, &corev1.Pod{}) // want "^kol04-reconcilerbac: missing RBAC permission: create pods"
}

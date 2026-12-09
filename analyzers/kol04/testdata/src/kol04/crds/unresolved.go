package crds

import (
	"context"

	widgetv1 "example.com/kol04fixtures/src/kol04/api/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type UnresolvedResourceController struct{ client.Client }

// The unresolved operation suppresses unused grants, including the Pod grant.
// +kubebuilder:rbac:groups="",resources=pods,verbs=delete
func (r *UnresolvedResourceController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if err := r.Get(ctx, req.NamespacedName, &widgetv1.InvalidWidget{}); err != nil { // want "^kol04-reconcilerbac: could not analyze RBAC for CRD widgets.example.com/InvalidWidget.*spec[.]names[.]plural.*-reconcilerbac[.]disable-crds=true.*pkg[.]go[.]dev/.*/kol04#hdr-Unresolved_CRDs"
		return ctrl.Result{}, err
	}
	if err := r.List(ctx, &widgetv1.DefaultWidgetList{}); err != nil { // want "^kol04-reconcilerbac: missing RBAC permission: list widgets.example.com/defaultwidgets"
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.Create(ctx, &corev1.Pod{}) // want "^kol04-reconcilerbac: missing RBAC permission: create pods"
}

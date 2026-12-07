// An RBAC comment inside a function is not a file-level declaration.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type InnerMarkerController struct{ client.Client }

func (r *InnerMarkerController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	// +kubebuilder:rbac:groups="",resources=pods,verbs=create
	return ctrl.Result{}, r.Create(ctx, &corev1.Pod{}) // want "^kol04-rbacpermissions: missing RBAC permission: create pods;"
}

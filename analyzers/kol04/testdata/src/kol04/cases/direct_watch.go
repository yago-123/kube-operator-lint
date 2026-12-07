// A direct Watch API call in Reconcile differs from a builder registration.
// A list grant does not grant watch on the same resource.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// +kubebuilder:rbac:groups="",resources=pods,verbs=list

type DirectWatchController struct{ client client.WithWatch }

func (r *DirectWatchController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	stream, err := r.client.Watch(ctx, &corev1.PodList{}) // want "^kol04-rbacpermissions: missing RBAC permission: watch pods;"
	if err != nil {
		return ctrl.Result{}, err
	}
	stream.Stop()
	return ctrl.Result{}, nil
}

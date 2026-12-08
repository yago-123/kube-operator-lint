// The controller still lists pods. Only the unused delete verb is stale.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// want +1 "^kol04-reconcilerbac: RBAC permission unused by Reconcile: delete pods"
// +kubebuilder:rbac:groups="",resources=pods,verbs=list;delete

type RemovedDeleteController struct{ client.Client }

func (r *RemovedDeleteController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.List(ctx, &corev1.PodList{})
}

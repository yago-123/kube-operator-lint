// A same-name List method on a local object is outside Kubernetes RBAC.
// Reconcile needs no marker for this call.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
)

type inventory struct{}

func (inventory) List(context.Context, *corev1.PodList) error { return nil }

type LocalListController struct{ inventory inventory }

func (r *LocalListController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.inventory.List(ctx, &corev1.PodList{})
}

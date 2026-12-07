// Dead calls do not require a grant, even when they go through a local helper.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type UnreachableController struct{ client.Client }

func (r *UnreachableController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	const cleanupEnabled = false
	if cleanupEnabled && r.Update(ctx, &corev1.Pod{}) == nil {
		return ctrl.Result{}, nil
	}
	if cleanupEnabled {
		return ctrl.Result{}, deletePod(ctx, r.Client)
	}
	if !cleanupEnabled {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, r.Create(ctx, &corev1.Pod{})
}

func deletePod(ctx context.Context, c client.Client) error {
	return c.Delete(ctx, &corev1.Pod{})
}

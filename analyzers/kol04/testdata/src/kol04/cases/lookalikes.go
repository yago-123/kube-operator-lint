// A test double with the exact Write signature and a method with a pointer
// request argument must stay quiet, even when their names match real APIs.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type localWriter struct{}

func (localWriter) Update(context.Context, client.Object, ...client.UpdateOption) error {
	return nil
}

type LookalikeController struct{ writer localWriter }

func (r *LookalikeController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.writer.Update(ctx, &corev1.Pod{})
}

type PointerRequestController struct{ client.Client }

func (r *PointerRequestController) Reconcile(ctx context.Context, _ *ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.Update(ctx, &corev1.Pod{})
}

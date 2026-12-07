// An unresolved callback may use the declared permission. Withhold a stale
// finding while still reporting the directly observed, undeclared patch.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups="",resources=pods,verbs=delete

type UnknownHelperController struct {
	client.Client
	cleanup func(context.Context, client.Client) error
}

func (r *UnknownHelperController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	if err := r.cleanup(ctx, r.Client); err != nil {
		return ctrl.Result{}, err
	}
	pod := &corev1.Pod{}
	return ctrl.Result{}, r.Patch(ctx, pod, client.MergeFrom(pod.DeepCopy())) // want "^kol04-rbacpermissions: missing RBAC permission: patch pods"
}

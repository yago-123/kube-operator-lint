// Separate markers in a file combine to cover its reconciler's operations.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups="",resources=pods,verbs=list
// +kubebuilder:rbac:groups="",resources=pods,verbs=patch

type SplitGrantsController struct{ client.Client }

func (r *SplitGrantsController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	if err := r.List(ctx, &corev1.PodList{}); err != nil {
		return ctrl.Result{}, err
	}
	pod := &corev1.Pod{}
	return ctrl.Result{}, r.Patch(ctx, pod, client.MergeFrom(pod.DeepCopy()))
}

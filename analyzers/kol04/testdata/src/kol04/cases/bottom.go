// A marker at the bottom of the file also covers the reconciler's calls.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type BottomMarkerController struct{ client.Client }

func (r *BottomMarkerController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.Get(ctx, req.NamespacedName, &corev1.Pod{})
}

// +kubebuilder:rbac:groups="",resources=pods,verbs=get

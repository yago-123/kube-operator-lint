// This role has a resource name restriction. KOL04 leaves it alone until
// it can reason about which names the request can address.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups="",resources=pods,resourceNames=known-pod,verbs=delete

type ScopedGrantController struct{ client.Client }

func (r *ScopedGrantController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	pod := &corev1.Pod{}
	pod.Name, pod.Namespace = "known-pod", req.Namespace
	return ctrl.Result{}, r.Delete(ctx, pod)
}

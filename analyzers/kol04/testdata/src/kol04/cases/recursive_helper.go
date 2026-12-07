// Two local helpers call each other. The reachable patch should be reported
// once, even though Reconcile can reach it through either helper.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type RecursiveHelperController struct{ client.Client }

func (r *RecursiveHelperController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if err := r.firstPatch(ctx, req.Name); err != nil { // want "^kol04-rbacpermissions: missing RBAC permission: patch pods;"
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.secondPatch(ctx, "")
}

func (r *RecursiveHelperController) firstPatch(ctx context.Context, name string) error {
	return r.secondPatch(ctx, name)
}

func (r *RecursiveHelperController) secondPatch(ctx context.Context, name string) error {
	if name != "" {
		return r.firstPatch(ctx, "")
	}
	pod := &corev1.Pod{}
	return r.Patch(ctx, pod, client.MergeFrom(pod.DeepCopy()))
}

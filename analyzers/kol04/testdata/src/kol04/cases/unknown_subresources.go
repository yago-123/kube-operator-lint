// A saved subresource writer has no proven endpoint. An explicit scale writer
// also falls outside the status-specific check. Both calls leave stale grants
// alone because their permissions are not resolved.
package cases

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// +kubebuilder:rbac:groups=apps,resources=deployments/status,verbs=update

type UnknownSubresourceController struct {
	client.Client
	writer client.SubResourceWriter
}

func (r *UnknownSubresourceController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	deployment := &appsv1.Deployment{}
	if err := r.writer.Update(ctx, deployment); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.SubResource("scale").Update(ctx, deployment)
}

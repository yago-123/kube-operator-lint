// Patching status needs permission on deployments/status. A patch permission
// on the parent resource is stale here because no reconciler uses it.
package cases

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// want +1 "^kol04-reconcilerbac: RBAC permission unused by Reconcile: patch apps/deployments$"
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=patch

type StatusPatchController struct{ client.Client }

func (r *StatusPatchController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	deployment := &appsv1.Deployment{}
	patch := client.MergeFrom(deployment.DeepCopy())
	return ctrl.Result{}, r.Status().Patch(ctx, deployment, patch) // want "^kol04-reconcilerbac: missing RBAC permission: patch apps/deployments/status"
}

// A subresource wildcard covers status writes and is not reported as stale.
package cases

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups=apps,resources=*/status,verbs=*

type WildcardController struct{ client.Client }

func (r *WildcardController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.Status().Update(ctx, &appsv1.Deployment{})
}

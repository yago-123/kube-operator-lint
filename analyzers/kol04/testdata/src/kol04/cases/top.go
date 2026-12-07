// A file-level marker covers both reconcilers declared in this file, including
// a helper defined in another file of the package.
package cases

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=list;update

type ListingController struct{ client.Client }

func (r *ListingController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, listDeployments(ctx, r.Client)
}

type UpdatingController struct{ client.Client }

func (r *UpdatingController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.Update(ctx, &appsv1.Deployment{})
}

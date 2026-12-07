// Semicolon lists apply every specified verb to each group and resource.
package cases

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// +kubebuilder:rbac:groups=apps;batch,resources=deployments;jobs,verbs=get;list

type MultipleValuesController struct{ client.Client }

func (r *MultipleValuesController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if err := r.List(ctx, &appsv1.DeploymentList{}); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.Get(ctx, req.NamespacedName, &batchv1.Job{})
}

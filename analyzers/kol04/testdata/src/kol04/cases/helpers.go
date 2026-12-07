// This helper contributes its API call to the file of each Reconcile that
// calls it. There is no Reconcile or standalone marker requirement here.
package cases

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func listDeployments(ctx context.Context, c client.Client) error {
	return c.List(ctx, &appsv1.DeploymentList{})
}

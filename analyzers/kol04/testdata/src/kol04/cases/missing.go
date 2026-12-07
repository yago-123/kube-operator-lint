// A sibling file's marker does not fulfill this file's declaration. Report the
// indirect operation at the helper call in Reconcile.
package cases

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type MissingMarkerController struct{ client.Client }

func (r *MissingMarkerController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, listDeployments(ctx, r.Client) // want "^kol04-rbacpermissions: missing RBAC permission: list apps/deployments"
}

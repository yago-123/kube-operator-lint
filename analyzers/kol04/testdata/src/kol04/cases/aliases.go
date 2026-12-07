// Aliases and promoted methods do not change which Kubernetes API is called.
package cases

import (
	"context"

	kube "k8s.io/api/core/v1"
	kubeclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type RequestAlias = ctrl.Request
type ResultAlias = ctrl.Result
type PodAlias = kube.Pod

type AliasController struct{ kubeclient.Client }

func (r *AliasController) Reconcile(ctx context.Context, req RequestAlias) (ResultAlias, error) {
	var pod PodAlias
	return ResultAlias{}, r.Get(ctx, req.NamespacedName, &pod) // want "^kol04-rbacpermissions: missing RBAC permission: get pods;"
}

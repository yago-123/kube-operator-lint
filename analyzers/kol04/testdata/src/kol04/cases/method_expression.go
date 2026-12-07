// A method expression takes the client as its first argument. The resource
// argument stays identifiable, and a grant for another resource cannot cover it.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrl "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

// +kubebuilder:rbac:groups="",resources=services,verbs=get

type MethodExpressionController struct{ client.Client }

func (r *MethodExpressionController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, client.Reader.Get(r.Client, ctx, req.NamespacedName, &corev1.Pod{}) // want "^kol04-rbacpermissions: missing RBAC permission: get pods;"
}

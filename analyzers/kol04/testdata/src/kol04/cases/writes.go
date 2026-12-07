// Each direct write requires its own verb. DeleteAllOf uses Kubernetes'
// deletecollection verb, and a status update targets a separate subresource.
package cases

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type WritesController struct{ client.Client }

func (r *WritesController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	pod := &corev1.Pod{}
	pod.Name, pod.Namespace = req.Name, req.Namespace
	if err := r.Create(ctx, pod); err != nil { // want "^kol04-rbacpermissions: missing RBAC permission: create pods"
		return ctrl.Result{}, err
	}
	if err := r.Status().Update(ctx, pod); err != nil { // want "^kol04-rbacpermissions: missing RBAC permission: update pods/status"
		return ctrl.Result{}, err
	}
	if err := r.Delete(ctx, pod); err != nil { // want "^kol04-rbacpermissions: missing RBAC permission: delete pods;"
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.DeleteAllOf(ctx, &corev1.Pod{}, client.InNamespace(req.Namespace)) // want "^kol04-rbacpermissions: missing RBAC permission: deletecollection pods"
}

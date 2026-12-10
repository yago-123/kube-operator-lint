// A watch in a reachable return needs both grants when the file has no
// markers. The other branch and its Service watch are unreachable.
package cases

import (
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type branchReconciler struct {
	reconcile.Reconciler
	enabled bool
}

func (r *branchReconciler) SetupWithManager(mgr ctrl.Manager) error {
	if false {
		return ctrl.NewControllerManagedBy(mgr).For(&corev1.Service{}).Complete(r)
	}
	if r.enabled {
		return ctrl.NewControllerManagedBy(mgr).For(&corev1.Secret{}).Complete(r) // want "kol05-setupmanagerrbac: missing RBAC permission: list secrets" "kol05-setupmanagerrbac: missing RBAC permission: watch secrets"
	}
	return nil
}

// A namespaced marker needs deployment context to determine which manager
// it covers. KOL05 skips the file in that case.
package cases

import (
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type scopedReconciler struct{ reconcile.Reconciler }

// +kubebuilder:rbac:groups="",namespace=workloads,resources=pods,verbs=list;watch
func (r *scopedReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&corev1.Pod{}).Complete(r)
}

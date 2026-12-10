// Explicit, split, and wildcard grants can cover a watch. File-scope markers
// below SetupWithManager count as well. Extra grants are allowed.
package cases

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	crbuilder "sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type coveredReconciler struct{ reconcile.Reconciler }
type pod = corev1.Pod
type manager = ctrl.Manager

func (r *coveredReconciler) SetupWithManager(mgr manager) error {
	return crbuilder.ControllerManagedBy(mgr).
		For(&appsv1.Deployment{}).
		Owns(&pod{}).
		Complete(r)
}

// +kubebuilder:rbac:groups=apps,resources=*,verbs=*
// +kubebuilder:rbac:groups="",resources=pods;services,verbs=list
// +kubebuilder:rbac:groups="",resources=pods,verbs=watch;delete

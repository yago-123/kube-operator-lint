// A completed builder registers three watches. Partial grants cover only
// the declared verb, and repeated watches share the same RBAC requirement.
package cases

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	kube "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type missingReconciler struct{ reconcile.Reconciler }

// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=list
// +kubebuilder:rbac:groups="",resources=pods,verbs=watch
func (r *missingReconciler) SetupWithManager(mgr kube.Manager) error {
	return kube.NewControllerManagedBy(mgr).
		For(&appsv1.Deployment{}). // want "kol05-setupmanagerrbac: missing RBAC permission: watch apps/deployments"
		Owns(&corev1.Pod{}).       // want "kol05-setupmanagerrbac: missing RBAC permission: list pods"
		Watches(&corev1.Pod{}, &handler.EnqueueRequestForObject{}).
		Watches(&corev1.ConfigMap{}, &handler.EnqueueRequestForObject{}). // want "kol05-setupmanagerrbac: missing RBAC permission: list configmaps" "kol05-setupmanagerrbac: missing RBAC permission: watch configmaps"
		Complete(r)
}

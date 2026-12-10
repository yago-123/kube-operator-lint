// With CRD coverage disabled, only the built-in watch is reported.
package builtinonly

import (
	gadgetv1 "example.com/kol05fixtures/src/kol05/api/v1"
	"example.com/kol05fixtures/src/kol05/crds/nogroup"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type controller struct{ reconcile.Reconciler }

func (r *controller) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Pod{}). // want "^kol05-setupmanagerrbac: missing RBAC permission: list pods" "^kol05-setupmanagerrbac: missing RBAC permission: watch pods"
		Owns(&nogroup.Widget{}).
		Watches(&gadgetv1.Gadget{}, &handler.EnqueueRequestForObject{}).
		Complete(r)
}

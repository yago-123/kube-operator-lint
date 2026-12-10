// A watch of an imported CRD uses the resource path from its API package.
package crds

import (
	gadgetv1 "example.com/kol05fixtures/src/kol05/api/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type importedWatchController struct{ reconcile.Reconciler }

// +kubebuilder:rbac:groups=widgets.example.com,resources=gadget-registrations,verbs=list
func (r *importedWatchController) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		Named("imported-gadget").
		Watches(&gadgetv1.Gadget{}, &handler.EnqueueRequestForObject{}). // want "^kol05-setupmanagerrbac: missing RBAC permission: watch widgets.example.com/gadget-registrations"
		Complete(r)
}

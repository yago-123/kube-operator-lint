package filtered

import (
	gadgetv1 "example.com/kol05fixtures/src/kol05/api/v1"
	fixture "example.com/kol05fixtures/src/kol05/crds"
	nogroup "example.com/kol05fixtures/src/kol05/crds/nogroup"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type controller struct{ reconcile.Reconciler }

// +kubebuilder:rbac:groups=widgets.example.com,resources=gadget-registrations,verbs=list
func (r *controller) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&gadgetv1.Gadget{}). // want "^kol05-setupmanagerrbac: missing RBAC permission: watch widgets.example.com/gadget-registrations"
		Owns(&fixture.BackupPolicy{}).
		Owns(&nogroup.Widget{}).
		Owns(&corev1.Pod{}).
		Complete(r)
}

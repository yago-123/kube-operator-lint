// Separate markers can cover the two verbs required by a custom resource watch.
package crds

import (
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type splitGrantController struct{ reconcile.Reconciler }

// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=list
// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=watch
func (r *splitGrantController) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&Widget{}).Complete(r)
}

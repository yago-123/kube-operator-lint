// Missing watch permissions belong to a separate controller-setup check.
// The explicit Get below is covered, so KOL04 should stay quiet.
package cases

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch

type MissingWatchGrantController struct{ client.Client }

func (r *MissingWatchGrantController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.Get(ctx, req.NamespacedName, &corev1.Pod{})
}

func (r *MissingWatchGrantController) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Pod{}).
		Owns(&appsv1.Deployment{}).
		Complete(r)
}

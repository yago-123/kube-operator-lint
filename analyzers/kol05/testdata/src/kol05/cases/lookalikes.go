// Only real builder registrations in a correctly typed SetupWithManager
// method count. Unfinished builders and unresolved resource types are skipped.
package cases

import (
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type fakeBuilder struct{}

func (b fakeBuilder) For(client.Object) fakeBuilder { return b }
func (fakeBuilder) Complete() error                 { return nil }

type lookalikeReconciler struct{ reconcile.Reconciler }

func (r *lookalikeReconciler) SetupWithManager(mgr ctrl.Manager) error {
	_ = ctrl.NewControllerManagedBy(mgr).For(&corev1.Pod{})
	return fakeBuilder{}.For(&corev1.Pod{}).Complete()
}

func SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&corev1.Pod{}).Complete(&lookalikeReconciler{})
}

type unknownReconciler struct {
	reconcile.Reconciler
	object client.Object
}

func (r *unknownReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		Watches(r.object, &handler.EnqueueRequestForObject{}).
		Complete(r)
}

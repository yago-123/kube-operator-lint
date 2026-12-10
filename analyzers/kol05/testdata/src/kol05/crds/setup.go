// +groupName=widgets.example.com
package crds

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=widget-configs
type Widget struct {
	metav1.TypeMeta
	metav1.ObjectMeta
}

func (w *Widget) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ObjectMeta = *w.ObjectMeta.DeepCopy()
	return &copy
}

// +kubebuilder:resource:shortName=bp
type BackupPolicy struct {
	metav1.TypeMeta
	metav1.ObjectMeta
}

func (w *BackupPolicy) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ObjectMeta = *w.ObjectMeta.DeepCopy()
	return &copy
}

// A local embedded wrapper promotes Kubernetes methods but is a distinct type.
type ObjectMeta struct{ metav1.ObjectMeta }

type lookalike struct {
	metav1.TypeMeta
	ObjectMeta
}

func (w *lookalike) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ObjectMeta.ObjectMeta = *w.ObjectMeta.DeepCopy()
	return &copy
}

type customResourceReconciler struct{ client.Client }

func (r *customResourceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.Get(ctx, req.NamespacedName, &Widget{})
}

// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=list
func (r *customResourceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&Widget{}).         // want "^kol05-setupmanagerrbac: missing RBAC permission: watch widgets.example.com/widget-configs"
		Owns(&corev1.Pod{}).    // want "^kol05-setupmanagerrbac: missing RBAC permission: list pods" "^kol05-setupmanagerrbac: missing RBAC permission: watch pods"
		Owns(&BackupPolicy{}). // want "^kol05-setupmanagerrbac: missing RBAC permission: list widgets.example.com/backuppolicies" "^kol05-setupmanagerrbac: missing RBAC permission: watch widgets.example.com/backuppolicies"
		Owns(&BackupPolicy{}).
		Owns(&lookalike{}).
		Owns(&metav1.PartialObjectMetadata{}).
		Complete(r)
}

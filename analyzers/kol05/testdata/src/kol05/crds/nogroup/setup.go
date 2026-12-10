package nogroup

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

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

type controller struct{ reconcile.Reconciler }

func (r *controller) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&Widget{}). // want "^kol05-setupmanagerrbac: could not analyze RBAC for CRD .*Widget because spec[.]group.*-setupmanagerrbac[.]disable-crds=true.*pkg[.]go[.]dev/.*/kol05#hdr-Unresolved_CRDs"
		Complete(r)
}

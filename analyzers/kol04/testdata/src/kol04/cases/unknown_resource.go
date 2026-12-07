// A Go type alone does not establish a CRD's group or resource name. Its
// unresolved update may use the declared grant, so neither finding is safe.
package cases

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// +kubebuilder:rbac:groups=example.com,resources=widgets,verbs=update

type Widget struct {
	metav1.TypeMeta
	metav1.ObjectMeta
}

func (w *Widget) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ObjectMeta = *w.ObjectMeta.DeepCopy()
	return &copy
}

type UnknownResourceController struct{ client.Client }

func (r *UnknownResourceController) Reconcile(ctx context.Context, _ ctrl.Request) (ctrl.Result, error) {
	return ctrl.Result{}, r.Update(ctx, &Widget{})
}

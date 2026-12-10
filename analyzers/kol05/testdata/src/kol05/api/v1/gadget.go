// +groupName=widgets.example.com
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// +kubebuilder:object:root=true
// +kubebuilder:resource:path=gadget-registrations

// Gadget is registered under an explicit resource name.
type Gadget struct {
	metav1.TypeMeta
	metav1.ObjectMeta
}

func (g *Gadget) DeepCopyObject() runtime.Object {
	copy := *g
	copy.ObjectMeta = *g.ObjectMeta.DeepCopy()
	return &copy
}

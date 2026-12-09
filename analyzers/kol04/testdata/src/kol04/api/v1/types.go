// +groupName=widgets.example.com
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={all,tools},path="widget-configs"
// +kubebuilder:subresource:status

// Widget has a detached path override.
type Widget struct {
	metav1.TypeMeta
	metav1.ObjectMeta
}

func (w *Widget) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ObjectMeta = *w.ObjectMeta.DeepCopy()
	return &copy
}

// +kubebuilder:object:root=true
type WidgetList struct {
	metav1.TypeMeta
	metav1.ListMeta
	Items []Widget
}

func (w *WidgetList) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ListMeta = *w.ListMeta.DeepCopy()
	if w.Items != nil {
		copy.Items = make([]Widget, len(w.Items))
		for i := range w.Items {
			copy.Items[i] = *w.Items[i].DeepCopyObject().(*Widget)
		}
	}
	return &copy
}

// DefaultWidget uses controller-gen defaults.
type DefaultWidget struct {
	metav1.TypeMeta
	metav1.ObjectMeta
}

func (w *DefaultWidget) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ObjectMeta = *w.ObjectMeta.DeepCopy()
	return &copy
}

// +kubebuilder:object:root=true
type DefaultWidgetList struct {
	metav1.TypeMeta
	metav1.ListMeta
	Items []DefaultWidget
}

func (w *DefaultWidgetList) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ListMeta = *w.ListMeta.DeepCopy()
	if w.Items != nil {
		copy.Items = make([]DefaultWidget, len(w.Items))
		for i := range w.Items {
			copy.Items[i] = *w.Items[i].DeepCopyObject().(*DefaultWidget)
		}
	}
	return &copy
}

// +kubebuilder:resource:path=invalid/path
type InvalidWidget struct {
	metav1.TypeMeta
	metav1.ObjectMeta
}

func (w *InvalidWidget) DeepCopyObject() runtime.Object {
	copy := *w
	copy.ObjectMeta = *w.ObjectMeta.DeepCopy()
	return &copy
}

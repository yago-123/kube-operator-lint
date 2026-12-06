// Package v1 defines marked and unmarked API types so the controller fixtures
// can verify that KOL03 only assumes /status exists when it has evidence.
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type WidgetStatus struct {
	Ready bool
}

// +kubebuilder:subresource:status
type Widget struct { // want Widget:"status-subresource"
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Status            WidgetStatus `json:"status,omitempty"`
}

func (w *Widget) DeepCopyObject() runtime.Object {
	copy := *w
	return &copy
}

type LegacyWidget struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Status            WidgetStatus `json:"status,omitempty"`
}

func (w *LegacyWidget) DeepCopyObject() runtime.Object {
	copy := *w
	return &copy
}

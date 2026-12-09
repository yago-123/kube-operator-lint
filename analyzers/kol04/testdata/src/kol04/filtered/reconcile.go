package filtered

import (
	"context"
	widgetv1 "example.com/kol04fixtures/src/kol04/api/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type Controller struct{ client.Client }

// +kubebuilder:rbac:groups="",resources=pods,verbs=delete
// +kubebuilder:rbac:groups=widgets.example.com,resources=defaultwidgets,verbs=delete
// want +1 "^kol04-reconcilerbac: RBAC permission unused by Reconcile: delete widgets.example.com/widget-configs$"
// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=delete
func (r *Controller) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if err := r.Create(ctx, &corev1.Pod{}); err != nil {
		return ctrl.Result{}, err
	}
	if err := r.Update(ctx, &widgetv1.DefaultWidget{}); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.Create(ctx, &widgetv1.Widget{}) // want "^kol04-reconcilerbac: missing RBAC permission: create widgets.example.com/widget-configs"
}

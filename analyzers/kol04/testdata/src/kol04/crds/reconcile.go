package crds

import (
	"context"

	widgetv1 "example.com/kol04fixtures/src/kol04/api/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type CustomResourceController struct{ client.Client }

// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=get
// want +1 "^kol04-reconcilerbac: RBAC permission unused by Reconcile: delete widgets.example.com/widget-configs$"
// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=delete
// want +1 "^kol04-reconcilerbac: RBAC permission unused by Reconcile: delete pods$"
// +kubebuilder:rbac:groups="",resources=pods,verbs=delete
func (r *CustomResourceController) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	if err := r.List(ctx, &corev1.PodList{}); err != nil { // want "^kol04-reconcilerbac: missing RBAC permission: list pods"
		return ctrl.Result{}, err
	}
	if err := r.List(ctx, &widgetv1.WidgetList{}); err != nil { // want "^kol04-reconcilerbac: missing RBAC permission: list widgets.example.com/widget-configs"
		return ctrl.Result{}, err
	}
	widget := &widgetv1.Widget{}
	if err := r.Get(ctx, req.NamespacedName, widget); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.Status().Update(ctx, widget) // want "^kol04-reconcilerbac: missing RBAC permission: update widgets.example.com/widget-configs/status"
}

func (r *CustomResourceController) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).For(&widgetv1.Widget{}).Complete(r)
}

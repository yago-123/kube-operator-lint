// Keep the RBAC markers in a Reconcile file in sync with its Kubernetes API calls.
//
//	// Avoid: listing Deployments without declaring list permissions in this file.
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		return ctrl.Result{}, r.List(ctx, &appsv1.DeploymentList{}) // KOL04
//	}
//
//	// Prefer: declare the API group, resource, and verb in the same file.
//	// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=list
//
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		return ctrl.Result{}, r.List(ctx, &appsv1.DeploymentList{})
//	}
//
// # Other cases covered
//
// Markers can go anywhere at file scope and apply to every Reconcile in that
// file. KOL04 follows helpers in the same package and skips calls that cannot
// run because of a constant condition.
//
// KOL04 flags missing grants for known client calls on common built-in
// resources. For example, Status().Patch needs patch on deployments/status.
// Direct client Watch calls count. Watches registered in SetupWithManager
// are outside the check.
//
// KOL04 also flags extra write permissions as stale when it can account for
// all calls. For example, if a marker grants list and delete but the
// reconciler only lists Pods, delete is stale. Read grants may still be needed
// by the manager cache or watches.
package rbacpermissions

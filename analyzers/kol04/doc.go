// Keep the RBAC markers in a Reconcile file in sync with its Kubernetes API calls.
//
// # Missing permissions
//
// This Reconcile call needs list on apps/deployments.
//
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		return ctrl.Result{}, r.List(ctx, &appsv1.DeploymentList{})
//	}
//
// Declare the grant in the same file as Reconcile.
//
//	// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=list
//
// # Unused permissions
//
// KOL04 reports unused write grants when it can account for the calls from
// Reconcile. This controller only lists Pods.
//
//	// +kubebuilder:rbac:groups="",resources=pods,verbs=list;delete
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		return ctrl.Result{}, r.List(ctx, &corev1.PodList{})
//	}
//
// KOL04 reports delete pods as unused. If no other entry point needs that
// grant, keep just list.
//
//	// +kubebuilder:rbac:groups="",resources=pods,verbs=list
//
// The manager cache and setup watches can use list and watch grants.
// [KOL05] checks for both grants on resources registered in SetupWithManager.
//
// # CRD RBAC support
//
// KOL04 checks RBAC permissions for custom resources (CRDs) and native
// Kubernetes types by default. For a typical Kubebuilder API, it reads the
// group from the package’s +groupName marker and uses the same plural as
// controller-gen. For example, a Widget maps to widgets.
//
// If Widget declares a custom plural with +kubebuilder:resource:path=widget-configs,
// KOL04 uses that name. A call to r.Status().Update(ctx, widget) then needs
// update on widget-configs/status.
//
//	// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs/status,verbs=update
//
// # Reducing false positives
//
// If KOL04 reports a missing permission for widgets but your CRD calls them
// widget-configs, you can use Kubebuilder markers to tell KOL04 which group
// and resource name to check.
//
//	// Above the package declaration, use the group from spec.group.
//	// +groupName=widgets.example.com
//
//	// Above the Widget type, use the plural from spec.names.plural.
//	// +kubebuilder:resource:path=widget-configs
//
// # Unresolved CRDs
//
// KOL04 reports a recognized CRD as unresolved when Go markers leave the
// group unknown or declare an invalid or conflicting path. KOL04 reports
// once per type per file and withholds unused-grant findings for that file.
//
// Compare the reported field with the shipped CRD and its Go declarations.
//
// # Resource filters
//
// KOL04 runs by default in the standalone CLI and checks both native resources
// and CRDs. Each flag defaults to false.
//
//   - -reconcilerbac.disable-crds skips all CRDs.
//   - -reconcilerbac.disable-native-types skips native Kubernetes resources.
//   - -reconcilerbac.disable-crds-without-explicit-markers skips CRDs missing
//     the package’s +groupName or the type’s +kubebuilder:resource:path.
//
// To restrict CRD checks to types with both markers while also checking native types:
//
//	kube-operator-lint -reconcilerbac.disable-crds-without-explicit-markers ./...
//
// For the same filter in golangci-lint, set the unprefixed option under
// linters.settings.custom.kol04.settings.
//
//	disable-crds-without-explicit-markers: true
//
// # Other cases covered
//
// Markers can go anywhere at file scope and apply to every Reconcile in that
// file. KOL04 follows helpers in the same package and skips calls that cannot
// run because of a constant condition.
//
// KOL04 checks grants for direct List and Watch calls in Reconcile. For status
// writes, Status().Patch needs patch on the status subresource, such as
// deployments/status. KOL04 covers supported built-in and custom resources.
//
// [KOL05]: https://pkg.go.dev/github.com/yago-123/kube-operator-lint/analyzers/kol05
package reconcilerbac

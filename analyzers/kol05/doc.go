// Require list and watch RBAC markers for resources registered in SetupWithManager.
//
//	// Avoid: registering a Deployment watch with only list permission.
//	// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=list
//	func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
//		return ctrl.NewControllerManagedBy(mgr).For(&appsv1.Deployment{}).Complete(r) // KOL05
//	}
//
//	// Prefer: declare both verbs so the manager can populate and update its cache.
//	// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=list;watch
//	func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
//		return ctrl.NewControllerManagedBy(mgr).For(&appsv1.Deployment{}).Complete(r)
//	}
//
// # Scope
//
// KOL05 checks For, Owns, and Watches in a builder chain returned
// through Complete. It reads file-scope RBAC markers in the same file as
// SetupWithManager. Builders assembled across statements or helpers and
// dynamic sources are skipped. A marker with role, namespace, or resource-name
// restrictions makes the file ineligible for this check.
//
// # CRD RBAC support
//
// KOL05 checks list and watch permissions for custom resources (CRDs) and
// supported native Kubernetes types by default. For a typical Kubebuilder API,
// it reads the group from the package’s +groupName marker and uses the same
// plural as controller-gen. For example, Widget becomes widgets.
//
// If Widget declares a custom plural with +kubebuilder:resource:path=widget-configs,
// the controller needs list and watch on widget-configs. This marker grants
// list but leaves watch missing.
//
//	// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=list;delete
//	func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
//		return ctrl.NewControllerManagedBy(mgr).For(&widgetv1.Widget{}).Complete(r)
//	}
//
// KOL05 reports missing watch. If the controller only watches this CRD, use
// the following grant.
//
//	// +kubebuilder:rbac:groups=widgets.example.com,resources=widget-configs,verbs=list;watch
//
// Keep delete if Reconcile or another entry point uses it. KOL05 checks list
// and watch for registrations. KOL04 checks for unused write grants in Reconcile.
//
// # Reducing false positives
//
// If KOL05 reports a missing watch permission for widgets but your CRD uses
// widget-configs, you can use Kubebuilder markers to tell KOL05 which group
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
// If a recognized CRD has an unknown group or an invalid or conflicting path,
// KOL05 reports it at the watch registration once per type per file.
//
// Compare the reported field with the shipped CRD and its Go declarations.
//
// # Resource filters
//
// KOL05 runs by default in the standalone CLI and checks both native resources
// and CRDs. Each flag defaults to false.
//
//   - -setupmanagerrbac.disable-crds skips all CRDs.
//   - -setupmanagerrbac.disable-native-types skips native Kubernetes resources.
//   - -setupmanagerrbac.disable-crds-without-explicit-markers skips CRDs missing
//     the package’s +groupName or the type’s +kubebuilder:resource:path.
//
// To restrict CRD checks to types with both markers while also checking native types:
//
//	kube-operator-lint -setupmanagerrbac.disable-crds-without-explicit-markers ./...
//
// For the same filter in golangci-lint, set the unprefixed option under
// linters.settings.custom.kol05.settings.
//
//	disable-crds-without-explicit-markers: true
package setupmanagerrbac

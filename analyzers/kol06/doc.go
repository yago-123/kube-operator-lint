// KOL06 suggests combining RBAC markers that grant verbs on the same resources
// in the same Go file. The standalone CLI runs KOL06 by default. Pass
// -splitrbac=false to disable it. With golangci-lint, enable the kol06
// module plugin.
//
// These two Pod grants can share a marker:
//
//	// +kubebuilder:rbac:groups="",resources=pods,verbs=get
//	// +kubebuilder:rbac:groups="",resources=pods,verbs=list
//
// Keep both verbs in the combined grant:
//
//	// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list
//
// The groups, resources, namespace and resource names must match. For example,
// a grant on pods/status stays separate from a grant on pods. KOL06 skips
// non-resource URLs and unfamiliar marker syntax. KOL04 and KOL05 accept
// either style.
package splitrbac

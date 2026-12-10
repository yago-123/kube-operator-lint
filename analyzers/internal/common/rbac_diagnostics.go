package common

import (
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// RBACChecker carries the resource mappings and diagnostic context for a rule.
type RBACChecker struct {
	Resources ResourceResolver
	Prefix    string
	docsURL   string
}

// RequirePermission reports a permission if none of the file's grants covers it.
func (c RBACChecker) RequirePermission(pass *analysis.Pass, position token.Pos, grants []RBACGrant, permission RBACPermission) {
	if !rbacGrantsCover(grants, permission) {
		pass.Reportf(position, c.Prefix+"missing RBAC permission: %s; add it to this file's RBAC markers", permission)
	}
}

// ReportUnresolved reports a CRD once for each controller file. The caller
// shares seen across all its operations or watch registrations in that file.
func (c RBACChecker) ReportUnresolved(pass *analysis.Pass, seen map[*types.TypeName]bool, position token.Pos, resource APIResource) {
	if seen[resource.CRD] {
		return
	}
	seen[resource.CRD] = true
	kind := resource.CRD.Type().String()
	if resource.Group != "" {
		kind = resource.Group + "/" + resource.CRD.Name()
	}
	var field string
	switch {
	case resource.Group == "" && resource.Path == "":
		field = "spec.group and spec.names.plural"
	case resource.Group == "":
		field = "spec.group"
	default:
		field = "spec.names.plural"
	}
	pass.Reportf(
		position,
		c.Prefix+"could not analyze RBAC for CRD %s because %s could not be resolved from Go metadata. "+
			"Review the existing CRD declarations or disable CRD checks for this rule "+
			"(-%s.%s=true with the standalone binary, %s: true with the golangci-lint module plugin). "+
			"See %s",
		kind, field, pass.Analyzer.Name, disableCRDsFlag, disableCRDsFlag, c.docsURL,
	)
}

package common

import (
	"go/ast"
	"go/token"
	"strings"
)

const rbacMarker = "+kubebuilder:rbac:"

// RBACPermission identifies a Kubernetes API permission.
type RBACPermission struct {
	Group    string
	Resource string
	Verb     string
}

func (p RBACPermission) String() string {
	if p.Group == "" {
		return p.Verb + " " + p.Resource
	}
	return p.Verb + " " + p.Group + "/" + p.Resource
}

// RBACGrant pairs a permission with the marker that declares it.
type RBACGrant struct {
	Permission RBACPermission
	Position   token.Pos
}

// RBACGrantsCover checks whether a marker grants the requested permission.
func RBACGrantsCover(grants []RBACGrant, wanted RBACPermission) bool {
	for _, g := range grants {
		p := g.Permission
		_, subresource, hasSubresource := strings.Cut(wanted.Resource, "/")
		// */status covers the status endpoint of any resource in a matching group.
		resourceMatches := p.Resource == wanted.Resource || p.Resource == "*" ||
			(hasSubresource && p.Resource == "*/"+subresource)
		if resourceMatches && (p.Group == "*" || p.Group == wanted.Group) && (p.Verb == "*" || p.Verb == wanted.Verb) {
			return true
		}
	}
	return false
}

// FileRBACGrants reads top-level RBAC markers anywhere in the file. It returns
// false if a marker cannot be compared safely, for example when it applies
// only to a particular namespace.
func FileRBACGrants(file *ast.File) ([]RBACGrant, bool) {
	var grants []RBACGrant
	for _, group := range file.Comments {
		for _, comment := range group.List {
			text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
			text, isMarker := strings.CutPrefix(text, rbacMarker)
			if !isMarker || insideDeclaration(file, comment.Pos()) {
				continue
			}
			fields, understood := markerFields(text)
			if !understood {
				return nil, false
			}
			grants = append(grants, expandGrants(fields, comment.Pos())...)
		}
	}
	return grants, true
}

func insideDeclaration(file *ast.File, pos token.Pos) bool {
	for _, decl := range file.Decls {
		// A marker attached as a doc comment precedes the declaration's Pos.
		if decl.Pos() < pos && pos < decl.End() {
			return true
		}
	}
	return false
}

// markerFields reads the group, resource, and verb lists from an unscoped
// marker. A role, namespace, or resource name changes what the grant covers.
func markerFields(text string) (map[string][]string, bool) {
	fields := make(map[string][]string)
	for _, field := range strings.Split(text, ",") {
		key, value, ok := strings.Cut(field, "=")
		key = strings.TrimSpace(key)
		if !ok || fields[key] != nil {
			return nil, false
		}
		switch key {
		case "groups", "resources", "verbs":
			// The core API group is expressed as groups="".
			value = strings.Trim(strings.TrimSpace(value), "\"")
			fields[key] = strings.Split(value, ";")
		default:
			return nil, false
		}
	}
	return fields, len(fields) == 3 && fields["resources"][0] != "" && fields["verbs"][0] != ""
}

// expandGrants retains the marker location for every combination a marker grants.
func expandGrants(fields map[string][]string, pos token.Pos) []RBACGrant {
	var grants []RBACGrant
	for _, group := range fields["groups"] {
		for _, resource := range fields["resources"] {
			for _, verb := range fields["verbs"] {
				grants = append(grants, RBACGrant{RBACPermission{group, resource, verb}, pos})
			}
		}
	}
	return grants
}

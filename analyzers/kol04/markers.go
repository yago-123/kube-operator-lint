package rbacpermissions

import (
	"go/ast"
	"go/token"
	"strings"
)

const rbacMarker = "+kubebuilder:rbac:"

type permission struct {
	group    string
	resource string
	verb     string
}

func (p permission) String() string {
	if p.group == "" {
		return p.verb + " " + p.resource
	}
	return p.verb + " " + p.group + "/" + p.resource
}

// Reads can be needed by the manager cache and watches outside Reconcile.
// Wildcard grants are policy decisions, so stale checks leave them alone.
func (p permission) canBeStale() bool {
	switch p.verb {
	case "create", "delete", "deletecollection", "patch", "update":
		return p.group != "*" && !strings.Contains(p.resource, "*")
	}
	return false
}

type grant struct {
	permission permission
	position   token.Pos
}

func grantsCover(grants []grant, wanted permission) bool {
	for _, g := range grants {
		p := g.permission
		_, subresource, hasSubresource := strings.Cut(wanted.resource, "/")
		// */status covers the status endpoint of any resource in a matching group.
		resourceMatches := p.resource == wanted.resource || p.resource == "*" ||
			(hasSubresource && p.resource == "*/"+subresource)
		if resourceMatches && (p.group == "*" || p.group == wanted.group) && (p.verb == "*" || p.verb == wanted.verb) {
			return true
		}
	}
	return false
}

// fileGrants accepts top-level marker comments anywhere in the file.
// The boolean indicates whether all those markers can be compared safely.
func fileGrants(file *ast.File) ([]grant, bool) {
	var grants []grant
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
		if decl.Pos() < pos && pos < decl.End() {
			return true
		}
	}
	return false
}

// Only unscoped resource grants are compared. A role name, namespace, or
// resource name restriction changes what the declaration covers.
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
			value = strings.Trim(strings.TrimSpace(value), "\"")
			fields[key] = strings.Split(value, ";")
		default:
			return nil, false
		}
	}
	return fields, len(fields) == 3 && fields["resources"][0] != "" && fields["verbs"][0] != ""
}

// expandGrants retains the marker location for every combination it grants,
// so the stale check can point to the declaration of a single unused verb.
func expandGrants(fields map[string][]string, pos token.Pos) []grant {
	var grants []grant
	for _, group := range fields["groups"] {
		for _, resource := range fields["resources"] {
			for _, verb := range fields["verbs"] {
				grants = append(grants, grant{permission{group, resource, verb}, pos})
			}
		}
	}
	return grants
}

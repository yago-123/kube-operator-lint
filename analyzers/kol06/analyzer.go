package splitrbac

import (
	"go/token"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"
)

// Analyzer reports RBAC markers in a file whose verbs can be combined.
var Analyzer = &analysis.Analyzer{
	Name: "splitrbac",
	Doc:  "check for RBAC markers that can declare their verbs together",
	Run:  run,
}

type scope struct {
	groups, resources, resourceNames, namespace string
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		first := make(map[scope]token.Pos)
		for pos, fields := range common.FileRBACMarkers(file) {
			target, ok := markerScope(fields)
			if !ok {
				continue
			}
			if original, found := first[target]; found {
				pass.Reportf(pos, "kol06-splitrbac: combine the verbs for %s with the RBAC marker on line %d", target.resources, pass.Fset.Position(original).Line)
				continue
			}
			first[target] = pos
		}
	}
	return nil, nil
}

// markerScope compares complete target sets. Merging partially overlapping
// targets could give a resource a verb that neither original marker granted.
func markerScope(fields map[string]string) (scope, bool) {
	var target scope
	for key, raw := range fields {
		normalized, ok := normalizedValues(key, raw)
		if !ok {
			return scope{}, false
		}
		switch key {
		case "groups":
			target.groups = normalized
		case "resources":
			target.resources = normalized
		case "resourceNames":
			target.resourceNames = normalized
		case "namespace":
			if strings.Contains(raw, ";") {
				return scope{}, false
			}
			target.namespace = normalized
		case "verbs":
			// Only the verbs may differ between the markers.
		default:
			return scope{}, false
		}
	}
	return target, target.groups != "" && target.resources != "" && fields["verbs"] != ""
}

// normalizedValues compares semicolon-separated marker values as sets.
func normalizedValues(key, raw string) (string, bool) {
	values := strings.Split(raw, ";")
	for i, value := range values {
		value = strings.TrimSpace(value)
		if key == "groups" && value == `""` {
			values[i] = value
			continue
		}
		if unquoted, ok := strings.CutPrefix(value, `"`); ok {
			value, ok = strings.CutSuffix(unquoted, `"`)
			if !ok {
				return "", false
			}
		}
		if !markerValue.MatchString(value) {
			return "", false
		}
		values[i] = value
	}
	slices.Sort(values)
	return strings.Join(slices.Compact(values), ";"), true
}

var markerValue = regexp.MustCompile(`^[a-zA-Z0-9*/._-]+$`)

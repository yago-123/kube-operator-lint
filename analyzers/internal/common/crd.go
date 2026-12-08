package common

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
)

var (
	apiGroupPattern     = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)
	resourcePathPattern = regexp.MustCompile(`^[a-z]([a-z0-9-]*[a-z0-9])?$`)
	// A field value may contain commas inside quotes or a brace-delimited list.
	resourceMarkerField = regexp.MustCompile(`^\s*([a-zA-Z]+)\s*=\s*("(?:[^"\\]|\\.)*"|\{[^}]*\}|[^,"{}]*)\s*(?:,|$)`)
)

// crdResource identifies a custom API type even when its group or path is
// unresolved. The fact follows the type into importing packages.
type crdResource struct {
	Group string
	Path  string
}

func (*crdResource) AFact() {}

// ResourceResolver records the available metadata for known CRD API types.
type ResourceResolver map[*types.TypeName]crdResource

// HasResource checks whether the resolver contains the custom resource.
func (resources ResourceResolver) HasResource(group, path string) bool {
	for _, resource := range resources {
		if resource.Group == group && resource.Path == path {
			return true
		}
	}
	return false
}

// CRDResources supplies type-to-resource mappings to the custom RBAC checks.
//
//nolint:gochecknoglobals // A shared analyzer instance lets go/analysis reuse its results.
var CRDResources = &analysis.Analyzer{
	Name:       "crdresources",
	Doc:        "resolve custom resources using Kubebuilder markers",
	Run:        collectCRDResources,
	FactTypes:  []analysis.Fact{new(crdResource)},
	ResultType: reflect.TypeFor[ResourceResolver](),
}

func collectCRDResources(pass *analysis.Pass) (any, error) {
	if group, enabled := crdGroup(pass); enabled && !strings.HasPrefix(pass.Pkg.Path(), "k8s.io/api/") {
		for _, file := range pass.Files {
			if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.TYPE {
					exportCRDTypes(pass, gen, group)
				}
			}
		}
	}

	facts := pass.AllObjectFacts()
	resources := make(ResourceResolver, len(facts))
	for _, exported := range facts {
		name, _ := exported.Object.(*types.TypeName)
		resource, _ := exported.Fact.(*crdResource)
		if name != nil && resource != nil {
			resources[name] = *resource
		}
	}
	return resources, nil
}

type crdPackageMarkers struct {
	group          string
	ambiguousGroup bool
	skip           bool
}

// crdGroup reads package-level markers. An invalid or conflicting group
// leaves the mapping unresolved. A skip marker opts the package out.
func crdGroup(pass *analysis.Pass) (string, bool) {
	var markers crdPackageMarkers
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		markers.read(file)
		if markers.skip {
			return "", false
		}
	}
	if markers.ambiguousGroup {
		return "", true
	}
	return markers.group, true
}

func (markers *crdPackageMarkers) read(file *ast.File) {
	for _, comments := range file.Comments {
		if comments.Pos() >= file.Package {
			break
		}
		for _, comment := range comments.List {
			text := markerText(comment)
			if text == "+kubebuilder:skip" {
				markers.skip = true
				return
			}
			value, ok := strings.CutPrefix(text, "+groupName=")
			if !ok {
				continue
			}
			name := markerValue(value)
			if !apiGroupPattern.MatchString(name) || (markers.group != "" && markers.group != name) {
				markers.ambiguousGroup = true
			}
			markers.group = name
		}
	}
}

func exportCRDTypes(pass *analysis.Pass, decl *ast.GenDecl, group string) {
	for _, spec := range decl.Specs {
		apiType, isType := spec.(*ast.TypeSpec)
		if !isType {
			continue
		}
		comments := apiType.Doc
		if !decl.Lparen.IsValid() {
			comments = decl.Doc
		}
		path, resourceMarker := crdPath(comments)
		if !resourceMarker && !crdRoot(comments) {
			continue
		}
		name, ok := pass.TypesInfo.Defs[apiType.Name].(*types.TypeName)
		if !ok || name.IsAlias() {
			continue
		}
		if _, isStruct := name.Type().Underlying().(*types.Struct); isStruct {
			pass.ExportObjectFact(name, &crdResource{Group: group, Path: path})
		}
	}
}

// crdPath reads the REST path and reports whether a resource marker is present.
func crdPath(comments *ast.CommentGroup) (string, bool) {
	if comments == nil {
		return "", false
	}
	var path string
	var declared bool
	for _, comment := range comments.List {
		text := markerText(comment)
		if text == "+kubebuilder:resource" {
			declared = true
			continue
		}
		fields, ok := strings.CutPrefix(text, "+kubebuilder:resource:")
		if !ok {
			continue
		}
		declared = true
		for strings.TrimSpace(fields) != "" {
			match := resourceMarkerField.FindStringSubmatch(fields)
			if match == nil {
				return "", true
			}
			fields = fields[len(match[0]):]
			if match[1] != "path" {
				continue
			}
			name := markerValue(match[2])
			if !resourcePathPattern.MatchString(name) || (path != "" && path != name) {
				return "", true
			}
			path = name
		}
	}
	return path, declared
}

func crdRoot(comments *ast.CommentGroup) bool {
	if comments != nil {
		for _, comment := range comments.List {
			if markerText(comment) == "+kubebuilder:object:root=true" {
				return true
			}
		}
	}
	return false
}

func markerText(comment *ast.Comment) string {
	return strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))
}

func markerValue(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, `"`) {
		unquoted, err := strconv.Unquote(value)
		if err != nil {
			return ""
		}
		return unquoted
	}
	return value
}

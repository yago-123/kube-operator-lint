package common

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/third_party/flect"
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
	ExplicitMarkers bool
	Group           string
	Path            string
}

func (*crdResource) AFact() {}

// crdMappings is the shared, unfiltered result of CRD analysis.
type crdMappings map[*types.TypeName]crdResource

// CRDResources supplies type-to-resource mappings to the custom RBAC checks.
//
//nolint:gochecknoglobals // A shared analyzer instance lets go/analysis reuse its results.
var CRDResources = &analysis.Analyzer{
	Name:       "crdresources",
	Doc:        "resolve custom resources using Kubebuilder markers",
	Run:        collectCRDResources,
	FactTypes:  []analysis.Fact{new(crdResource)},
	ResultType: reflect.TypeFor[crdMappings](),
}

func collectCRDResources(pass *analysis.Pass) (any, error) {
	if group := crdGroup(pass); !group.skip && !strings.HasPrefix(pass.Pkg.Path(), "k8s.io/api/") && !strings.HasPrefix(pass.Pkg.Path(), "k8s.io/apimachinery/") {
		for _, file := range pass.Files {
			if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			previous := file.Name.End()
			for _, decl := range file.Decls {
				if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.TYPE {
					exportCRDTypes(pass, file, gen, previous, group)
				}
				previous = decl.End()
			}
		}
	}

	facts := pass.AllObjectFacts()
	resources := make(crdMappings, len(facts))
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
	declared       bool
	skip           bool
}

// crdGroup reads package-level markers. An invalid or conflicting group
// leaves the mapping unresolved. A skip marker opts the package out.
func crdGroup(pass *analysis.Pass) crdPackageMarkers {
	var markers crdPackageMarkers
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}
		markers.read(file)
		if markers.skip {
			return markers
		}
	}
	if markers.ambiguousGroup {
		markers.group = ""
	}
	return markers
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
			markers.declared = true
			name := markerValue(value)
			if !apiGroupPattern.MatchString(name) || (markers.group != "" && markers.group != name) {
				markers.ambiguousGroup = true
			}
			markers.group = name
		}
	}
}

// typeComments collects the doc comment and the nearest free-standing marker
// block between declarations, as supported by controller-gen.
func typeComments(fset *token.FileSet, file *ast.File, previous, start token.Pos, doc *ast.CommentGroup) []*ast.Comment {
	before := start
	var attached []*ast.Comment
	if doc != nil {
		before = doc.Pos()
		attached = doc.List
	}
	i := sort.Search(len(file.Comments), func(i int) bool { return file.Comments[i].Pos() >= before })
	if i > 0 {
		source := fset.File(previous)
		nearest := file.Comments[i-1]
		if nearest.Pos() > previous && source.Line(nearest.Pos()) > source.Line(previous) {
			return slices.Concat(nearest.List, attached)
		}
	}
	return attached
}

func exportCRDTypes(pass *analysis.Pass, file *ast.File, decl *ast.GenDecl, previous token.Pos, group crdPackageMarkers) {
	for _, spec := range decl.Specs {
		apiType, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		start, doc := decl.Pos(), decl.Doc
		if decl.Lparen.IsValid() {
			previous = max(previous, decl.Lparen)
			start, doc = apiType.Pos(), apiType.Doc
		}
		comments := typeComments(pass.Fset, file, previous, start, doc)
		previous = spec.End()
		name, _ := pass.TypesInfo.Defs[apiType.Name].(*types.TypeName)
		if name == nil || name.IsAlias() {
			continue
		}
		obj, ok := name.Type().Underlying().(*types.Struct)
		if !ok {
			continue
		}
		markers := readResourceMarkers(comments)
		object := embedsObjectMetadata(obj)
		if !markers.marked && (!group.declared || !object) {
			continue
		}
		pass.ExportObjectFact(name, &crdResource{
			Group: group.group, Path: markers.resourcePath(name.Name(), object),
			ExplicitMarkers: group.declared && markers.pathDeclared,
		})
	}
}

// embedsObjectMetadata checks the Go type identity of embedded fields.
func embedsObjectMetadata(obj *types.Struct) bool {
	var typeMeta, objectMeta bool
	for field := range obj.Fields() {
		if !field.Embedded() {
			continue
		}
		named, ok := types.Unalias(field.Type()).(*types.Named)
		if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "k8s.io/apimachinery/pkg/apis/meta/v1" {
			continue
		}
		switch named.Obj().Name() {
		case "TypeMeta":
			typeMeta = true
		case "ObjectMeta":
			objectMeta = true
		}
	}
	return typeMeta && objectMeta
}

type resourceMarkers struct {
	pathDeclared bool
	path         string
	marked       bool
	invalid      bool
}

func readResourceMarkers(comments []*ast.Comment) resourceMarkers {
	var markers resourceMarkers
	for _, comment := range comments {
		text := markerText(comment)
		if text == "+kubebuilder:object:root=true" || text == "+kubebuilder:resource" {
			markers.marked = true
		}
		if fields, ok := strings.CutPrefix(text, "+kubebuilder:resource:"); ok {
			markers.marked = true
			if !markers.readFields(fields) {
				markers.invalid = true
				markers.path = ""
				break
			}
		}
	}
	return markers
}

// resourcePath falls back to the generated plural only for recognized API objects.
func (markers resourceMarkers) resourcePath(kind string, object bool) string {
	if markers.path != "" || markers.invalid || !object {
		return markers.path
	}
	plural := strings.ToLower(flect.Pluralize(kind))
	if resourcePathPattern.MatchString(plural) {
		return plural
	}
	return ""
}

// readFields distinguishes an omitted path from an invalid override.
func (markers *resourceMarkers) readFields(fields string) bool {
	for strings.TrimSpace(fields) != "" {
		match := resourceMarkerField.FindStringSubmatch(fields)
		if match == nil {
			return false
		}
		fields = fields[len(match[0]):]
		if match[1] == "path" {
			markers.pathDeclared = true
			name := markerValue(match[2])
			if !resourcePathPattern.MatchString(name) || (markers.path != "" && markers.path != name) {
				return false
			}
			markers.path = name
		}
	}
	return true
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

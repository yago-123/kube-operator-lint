// Package statusupdate implements KOL03, which checks how controllers update
// status on resources with the status subresource enabled.
package statusupdate

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"

	"golang.org/x/tools/go/analysis"
)

const (
	diagnostic        = "kol03-statusupdate: status changed before ordinary client.Update; use client.Status().Update to update the status subresource"
	marker            = "+kubebuilder:subresource:status"
	controllerPath    = "sigs.k8s.io/controller-runtime/pkg/client"
	maxHelperDepth    = 32
	minimumUpdateArgs = 2
	statusFieldName   = "Status"
)

// statusSubresourceFact carries Kubebuilder marker information to packages
// that use API types declared elsewhere.
type statusSubresourceFact struct{}

func (*statusSubresourceFact) AFact() {}

func (*statusSubresourceFact) String() string { return "status-subresource" }

// Analyzer checks KOL03: status mutations followed by ordinary client updates.
var Analyzer = &analysis.Analyzer{
	Name:      "statusupdate",
	Doc:       "check for status changes sent through ordinary controller-runtime client updates",
	FactTypes: []analysis.Fact{new(statusSubresourceFact)},
	Run:       run,
}

// run exports status-subresource markers and checks each production Reconcile method.
func run(pass *analysis.Pass) (any, error) {
	functions, markedTypes := packageObjects(pass)

	for object := range markedTypes {
		pass.ExportObjectFact(object, new(statusSubresourceFact))
	}

	checker := &reconcileChecker{
		pass:        pass,
		functions:   functions,
		markedTypes: markedTypes,
		reported:    make(map[token.Pos]bool),
	}
	checkReconcileMethods(checker)
	return nil, nil
}

func packageObjects(pass *analysis.Pass) (map[*types.Func]*ast.FuncDecl, map[*types.TypeName]bool) {
	functions := make(map[*types.Func]*ast.FuncDecl)
	markedTypes := make(map[*types.TypeName]bool)
	for _, file := range pass.Files {
		filename := pass.Fset.File(file.Pos()).Name()
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			indexFunction(pass, decl, functions)
			indexMarkedTypes(pass, decl, markedTypes)
		}
	}
	return functions, markedTypes
}

// indexFunction maps a helper to its source declaration so the checker can follow
// calls across files. Generic instantiations share the original function body.
func indexFunction(pass *analysis.Pass, decl ast.Decl, functions map[*types.Func]*ast.FuncDecl) {
	fn, isFunction := decl.(*ast.FuncDecl)
	if !isFunction || fn.Body == nil {
		return
	}
	function, isTypedFunction := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if isTypedFunction {
		functions[function.Origin()] = fn
	}
}

func indexMarkedTypes(pass *analysis.Pass, decl ast.Decl, marked map[*types.TypeName]bool) {
	gen, isTypeDecl := decl.(*ast.GenDecl)
	if !isTypeDecl || gen.Tok != token.TYPE {
		return
	}
	for _, spec := range gen.Specs {
		typeSpec, isTypeSpec := spec.(*ast.TypeSpec)
		// Go can attach the marker to the type declaration or to a type inside a group.
		if !isTypeSpec || !hasStatusMarker(gen.Doc, typeSpec.Doc, typeSpec.Comment) {
			continue
		}
		typeName, isTypeName := pass.TypesInfo.Defs[typeSpec.Name].(*types.TypeName)
		if isTypeName {
			marked[typeName] = true
		}
	}
}

// checkReconcileMethods starts each Reconcile with fresh state so a status
// assignment in one controller cannot affect findings in another.
func checkReconcileMethods(checker *reconcileChecker) {
	for _, file := range checker.pass.Files {
		filename := checker.pass.Fset.File(file.Pos()).Name()
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, isFunction := decl.(*ast.FuncDecl)
			if !isFunction || fn.Body == nil {
				continue
			}
			object, _ := checker.pass.TypesInfo.Defs[fn.Name].(*types.Func)
			if common.IsReconcile(object) {
				// NoPos lets a direct Update report at its own line. The empty map
				// tracks active helper calls so recursion stops at a repeated function.
				checker.block(fn.Body, newState(), token.NoPos, make(map[*types.Func]bool), 0)
			}
		}
	}
}

func hasStatusMarker(groups ...*ast.CommentGroup) bool {
	for _, group := range groups {
		if group != nil && strings.Contains(group.Text(), marker) {
			return true
		}
	}
	return false
}

type reconcileChecker struct {
	pass        *analysis.Pass
	functions   map[*types.Func]*ast.FuncDecl
	markedTypes map[*types.TypeName]bool
	reported    map[token.Pos]bool
}

// isControllerRuntimeClientUpdate checks which interface declares Update.
// Client embeds Writer, while Status().Update belongs to SubResourceWriter.
func isControllerRuntimeClientUpdate(pass *analysis.Pass, call *ast.CallExpr) bool {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "Update" {
		return false
	}
	// For r.Update on an embedded client, this resolves the promoted method.
	selection := pass.TypesInfo.Selections[selector]
	if selection == nil {
		return false
	}
	method, ok := selection.Obj().(*types.Func)
	if !ok || method.Name() != "Update" || method.Pkg() == nil || method.Pkg().Path() != controllerPath {
		return false
	}
	writer := method.Pkg().Scope().Lookup("Writer")
	receiver := method.Signature().Recv()
	return writer != nil && receiver != nil && types.Identical(receiver.Type(), writer.Type())
}

// recordStatusMutation marks objects assigned through a real Status field on a marked API type.
func (c *reconcileChecker) recordStatusMutation(expressions []ast.Expr, state *flowState) {
	for _, expression := range expressions {
		// In widget.Status.Ready = true, walk past Ready to find widget.Status.
		ast.Inspect(expression, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok || selector.Sel.Name != statusFieldName || !c.isMarkedStatusField(selector) {
				return true
			}
			if object := c.identity(selector.X, state); object != nil {
				state.changed[object] = true
			}
			return true
		})
	}
}

// isMarkedStatusField checks the resource type for the Kubebuilder status marker.
// For an imported type, its API package supplies the marker as an analysis fact.
func (c *reconcileChecker) isMarkedStatusField(selector *ast.SelectorExpr) bool {
	selection := c.pass.TypesInfo.Selections[selector]
	if selection == nil {
		return false
	}
	field, ok := selection.Obj().(*types.Var)
	if !ok || !field.IsField() || field.Name() != statusFieldName {
		return false
	}
	resourceType := c.pass.TypesInfo.TypeOf(selector.X)
	// widget.Status can select the same field through Widget, *Widget, or an
	// alias. The marker belongs to the original Widget declaration.
	for {
		resourceType = types.Unalias(resourceType)
		pointer, isPointer := resourceType.(*types.Pointer)
		if !isPointer {
			break
		}
		resourceType = pointer.Elem()
	}
	named, ok := resourceType.(*types.Named)
	if !ok {
		return false
	}
	object := named.Obj()
	if c.markedTypes[object] {
		return true
	}
	return object.Pkg() != nil && object.Pkg() != c.pass.Pkg && c.pass.ImportObjectFact(object, new(statusSubresourceFact))
}

package setupmanagerrbac

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"
)

// Analyzer checks RBAC for watches registered in SetupWithManager.
var Analyzer = NewAnalyzer(true)

// NewAnalyzer creates KOL05 with optional CRD coverage.
func NewAnalyzer(checkCRDs bool) *analysis.Analyzer {
	return common.NewRBACAnalyzer(
		"kol05", "setupmanagerrbac", "check RBAC markers for Kubernetes watches registered in SetupWithManager",
		checkSetup, checkCRDs,
	)
}

const builderPackage = "sigs.k8s.io/controller-runtime/pkg/builder"

type watch struct {
	resource common.APIResource
	position token.Pos
}

// checkSetup checks each SetupWithManager against its file's RBAC markers.
func checkSetup(c common.RBACChecker, pass *analysis.Pass) {
	for _, file := range pass.Files {
		grants, understood := common.FileRBACGrants(file)
		if !understood {
			// A scoped grant may cover the watch, depending on how the manager is deployed.
			continue
		}
		checkSetups(c, pass, file, grants)
	}
}

// checkSetups shares one set of reported permissions across the setup methods
// in the file, since they all draw from the same markers.
func checkSetups(c common.RBACChecker, pass *analysis.Pass, file *ast.File, grants []common.RBACGrant) {
	seen := make(map[common.RBACPermission]bool)
	unresolved := make(map[*types.TypeName]bool)
	for _, decl := range file.Decls {
		fn, isFunction := decl.(*ast.FuncDecl)
		if !isFunction || fn.Body == nil {
			continue
		}
		manager := setupManager(pass.TypesInfo, fn)
		if manager == nil {
			continue
		}
		// Looking at reachable returns skips dead branches and avoids treating
		// a builder that was started and discarded as a registration.
		common.WalkReachable(pass.TypesInfo, fn.Body, func(node ast.Node) {
			ret, isReturn := node.(*ast.ReturnStmt)
			if !isReturn || len(ret.Results) != 1 {
				return
			}
			if call, isCall := ast.Unparen(ret.Results[0]).(*ast.CallExpr); isCall {
				checkWatches(c, pass, grants, seen, unresolved, builderWatches(pass.TypesInfo, c.Resources, call, manager))
			}
		})
	}
}

// checkWatches checks each verb independently so a marker that grants list
// still leaves watch to be checked, and vice versa.
func checkWatches(c common.RBACChecker, pass *analysis.Pass, grants []common.RBACGrant, seen map[common.RBACPermission]bool, unresolved map[*types.TypeName]bool, watches []watch) {
	for _, registered := range watches {
		resource := registered.resource
		if !resource.Resolved() {
			c.ReportUnresolved(pass, unresolved, registered.position, resource)
			continue
		}
		// The cache lists objects to build its initial state and watches for changes.
		for _, verb := range [...]string{"list", "watch"} {
			permission := common.RBACPermission{Group: resource.Group, Resource: resource.Path, Verb: verb}
			if !seen[permission] {
				c.RequirePermission(pass, registered.position, grants, permission)
				seen[permission] = true
			}
		}
	}
}

// setupManager returns the manager parameter of a method with the standard
// SetupWithManager signature. Its identity ties the builder to this setup.
func setupManager(info *types.Info, fn *ast.FuncDecl) *types.Var {
	if fn.Name.Name != "SetupWithManager" || fn.Recv == nil {
		return nil
	}
	object, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return nil
	}
	signature := object.Signature()
	if signature.Params().Len() != 1 || signature.Results().Len() != 1 ||
		!types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	param := signature.Params().At(0)
	named, ok := types.Unalias(param.Type()).(*types.Named)
	if ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "sigs.k8s.io/controller-runtime/pkg/manager" && named.Obj().Name() == "Manager" {
		return param
	}
	return nil
}

// builderWatches traces a returned Complete call back to the constructor.
// A builder stored in a variable may be changed elsewhere, so follow only
// calls in the same chain.
func builderWatches(info *types.Info, resources common.ResourceResolver, completed *ast.CallExpr, manager *types.Var) []watch {
	receiver, method := builderSelection(info, completed)
	if method != "Complete" {
		return nil
	}
	var watches []watch
	for {
		call, ok := ast.Unparen(receiver.X).(*ast.CallExpr)
		if !ok {
			return nil
		}
		if isManagerBuilder(info, call, manager) {
			// Report a repeated permission at its first registration in the chain.
			slices.Reverse(watches)
			return watches
		}
		receiver, method = builderSelection(info, call)
		if receiver == nil {
			return nil
		}
		switch method {
		case "For", "Owns", "Watches":
			// All three take the object first. Save the method's position so the
			// diagnostic points to this registration in a multi-line chain.
			resource := resources.KubernetesResource(info.TypeOf(call.Args[0]), false)
			if !resource.Skipped && (resource.Resolved() || resource.CRD != nil) {
				watches = append(watches, watch{resource: resource, position: receiver.Sel.Pos()})
			}
		}
	}
}

// builderSelection resolves the selected method to exclude lookalike builders.
func builderSelection(info *types.Info, call *ast.CallExpr) (*ast.SelectorExpr, string) {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	selection := info.Selections[selector]
	if selection == nil || selection.Kind() != types.MethodVal {
		return nil, ""
	}
	method := selection.Obj()
	if method.Pkg() == nil || method.Pkg().Path() != builderPackage {
		return nil, ""
	}
	return selector, method.Name()
}

// isManagerBuilder checks that the controller-runtime constructor receives
// this setup method's manager parameter, even if a different manager has the
// same type.
func isManagerBuilder(info *types.Info, call *ast.CallExpr, manager *types.Var) bool {
	callee := typeutil.Callee(info, call)
	if callee == nil || callee.Pkg() == nil || len(call.Args) != 1 {
		return false
	}
	arg, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok || info.Uses[arg] != manager {
		return false
	}
	switch callee.Pkg().Path() {
	case builderPackage:
		return callee.Name() == "ControllerManagedBy" || callee.Name() == "TypedControllerManagedBy"
	case "sigs.k8s.io/controller-runtime":
		// The root package re-exports this constructor as a function variable.
		return callee.Name() == "NewControllerManagedBy"
	}
	return false
}

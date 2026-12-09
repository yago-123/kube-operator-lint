package reconcilerbac

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"
)

// Analyzer checks KOL04 for missing grants and write grants unused by Reconcile.
var Analyzer = NewAnalyzer(true)

// NewAnalyzer creates KOL04 with optional CRD coverage.
func NewAnalyzer(checkCRDs bool) *analysis.Analyzer {
	return common.NewRBACAnalyzer(
		"kol04", "reconcilerbac", "check RBAC markers against Kubernetes API operations reached from Reconcile",
		checkReconcile, checkCRDs,
	)
}

type operation struct {
	skipped    bool
	permission common.RBACPermission
	unresolved common.APIResource
	position   token.Pos
}

type fileScan struct {
	info      *types.Info
	resources common.ResourceResolver
	bodies    map[*types.Func]*ast.BlockStmt
	visited   map[*types.Func]bool
	seen      map[common.RBACPermission]bool
	uses      []operation
	uncertain bool
}

// checkReconcile indexes the package before checking each Reconcile file, so
// calls to helpers in other files use the caller's markers.
func checkReconcile(c common.RBACChecker, pass *analysis.Pass) {
	bodies := make(map[*types.Func]*ast.BlockStmt)
	reconcilers := make(map[*ast.File][]*types.Func)
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		indexFunctions(file, pass.TypesInfo, bodies, reconcilers)
	}
	for _, file := range pass.Files {
		if roots := reconcilers[file]; len(roots) != 0 {
			checkReconcileFile(c, pass, file, roots, bodies)
		}
	}
}

// indexFunctions records helper bodies across the package and groups
// Reconcile methods by the file that owns their RBAC declarations.
func indexFunctions(file *ast.File, info *types.Info, bodies map[*types.Func]*ast.BlockStmt, reconcilers map[*ast.File][]*types.Func) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		object, _ := info.Defs[fn.Name].(*types.Func)
		if object == nil {
			continue
		}
		// Different instantiations of a generic helper share its declaration.
		bodies[object.Origin()] = fn.Body
		if common.IsReconcile(object) {
			reconcilers[file] = append(reconcilers[file], object.Origin())
		}
	}
}

// checkReconcileFile compares the operations of all reconcilers in the file
// with the grants declared there.
func checkReconcileFile(c common.RBACChecker, pass *analysis.Pass, file *ast.File, roots []*types.Func, bodies map[*types.Func]*ast.BlockStmt) {
	grants, understood := common.FileRBACGrants(file)
	if !understood {
		return
	}
	scan := fileScan{
		info: pass.TypesInfo, bodies: bodies,
		resources: c.Resources,
		visited:   make(map[*types.Func]bool), seen: make(map[common.RBACPermission]bool),
	}
	for _, root := range roots {
		scan.walk(root, token.NoPos)
	}
	unresolved := make(map[*types.TypeName]bool)
	for _, use := range scan.uses {
		if use.unresolved.CRD != nil {
			c.ReportUnresolved(pass, unresolved, use.position, use.unresolved)
		} else if !common.RBACGrantsCover(grants, use.permission) {
			c.ReportMissing(pass, use.position, use.permission)
		}
	}
	// A resolved call can still show a missing grant, but an opaque call could
	// be using any grant that appears stale.
	if scan.uncertain {
		return
	}
	for _, grant := range grants {
		_, used := scan.seen[grant.Permission]
		if canBeStale(c.Resources, grant.Permission) && !used {
			pass.Reportf(grant.Position, c.Prefix+"RBAC permission unused by Reconcile: %s", grant.Permission)
		}
	}
}

// walk visits each local helper once per file. An indirect operation is
// reported at the call that first led out of Reconcile.
func (s *fileScan) walk(fn *types.Func, caller token.Pos) {
	if s.visited[fn] {
		return
	}
	s.visited[fn] = true
	common.WalkReachable(s.info, s.bodies[fn], func(node ast.Node) {
		s.inspect(node, caller)
	})
}

// call records a client operation or follows a statically resolved helper.
// Calls with unknown effects prevent a finding about unused grants.
func (s *fileScan) call(call *ast.CallExpr, caller token.Pos) {
	position := caller
	if position == token.NoPos {
		position = call.Pos()
	}
	use, recognized := clientOperation(s.info, s.resources, call)
	if recognized {
		use.position = position
		s.record(&use)
		return
	}
	if callee := typeutil.StaticCallee(s.info, call); callee != nil && s.bodies[callee] != nil {
		s.walk(callee, position)
		return
	}
	// A conversion or known local-only operation cannot hide an API write.
	if !localOnlyCall(typeutil.Callee(s.info, call)) {
		s.uncertain = true
	}
}

// record counts calls to skipped API versions as uses of the same grant, while
// allowing a checked version to report a missing permission independently.
func (s *fileScan) record(use *operation) {
	if use.permission.Verb == "" {
		s.uncertain = true
		if !use.skipped && use.unresolved.CRD != nil {
			s.uses = append(s.uses, *use)
		}
		return
	}
	if !s.seen[use.permission] {
		s.seen[use.permission] = !use.skipped
		if !use.skipped {
			s.uses = append(s.uses, *use)
		}
	}
}

func localOnlyCall(callee types.Object) bool {
	switch callee := callee.(type) {
	case *types.TypeName, *types.Builtin:
		return true
	case *types.Func:
		if callee.Pkg() == nil {
			return false
		}
		path := callee.Pkg().Path()
		return (path == common.ClientPackage && (callee.Name() == "MergeFrom" || callee.Name() == "InNamespace" || callee.Name() == "Status")) ||
			(strings.HasPrefix(path, "k8s.io/api/") && callee.Name() == "DeepCopy")
	}
	return false
}

// Reads can be needed by the manager cache and watches outside Reconcile.
// Stale checks cover explicit writes to known resources.
func canBeStale(resources common.ResourceResolver, p common.RBACPermission) bool {
	switch p.Verb {
	case "create", "delete", "deletecollection", "patch", "update":
		if p.Group == "*" || strings.Contains(p.Resource, "*") {
			return false
		}
		resource, _, _ := strings.Cut(p.Resource, "/")
		return resources.HasResource(p.Group, resource)
	}
	return false
}

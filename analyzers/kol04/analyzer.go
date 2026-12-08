// Package reconcilerbac checks that a Reconcile file's RBAC markers agree
// with the Kubernetes API operations its reconcilers use.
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

const diagnosticPrefix = "kol04-reconcilerbac: "

// Analyzer checks KOL04 for missing grants and write grants unused by Reconcile.
var Analyzer = &analysis.Analyzer{
	Name: "reconcilerbac",
	Doc:  "check RBAC markers against Kubernetes API operations reached from Reconcile",
	Run:  run,
}

type operation struct {
	permission permission
	position   token.Pos
}

type fileScan struct {
	info      *types.Info
	bodies    map[*types.Func]*ast.BlockStmt
	visited   map[*types.Func]bool
	seen      map[permission]bool
	uses      []operation
	uncertain bool
}

func run(pass *analysis.Pass) (any, error) {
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
			checkFile(pass, file, roots, bodies)
		}
	}
	return nil, nil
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

// checkFile compares the combined operations of all reconcilers in the file
// with the grants declared there.
func checkFile(pass *analysis.Pass, file *ast.File, roots []*types.Func, bodies map[*types.Func]*ast.BlockStmt) {
	grants, understood := fileGrants(file)
	if !understood {
		return
	}
	scan := fileScan{
		info: pass.TypesInfo, bodies: bodies,
		visited: make(map[*types.Func]bool), seen: make(map[permission]bool),
	}
	for _, root := range roots {
		scan.walk(root, token.NoPos)
	}
	for _, use := range scan.uses {
		if !grantsCover(grants, use.permission) {
			pass.Reportf(use.position, diagnosticPrefix+"missing RBAC permission: %s; add it to this file's RBAC markers", use.permission)
		}
	}
	// A resolved call can still show a missing grant, but an opaque call could
	// be using any grant that appears stale.
	if scan.uncertain {
		return
	}
	for _, grant := range grants {
		if grant.permission.canBeStale() && !scan.seen[grant.permission] {
			pass.Reportf(grant.position, diagnosticPrefix+"RBAC permission unused by Reconcile: %s", grant.permission)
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
	s.walkBody(s.bodies[fn], caller)
}

func (s *fileScan) call(call *ast.CallExpr, caller token.Pos) {
	position := caller
	if position == token.NoPos {
		position = call.Pos()
	}
	p, recognized := clientOperation(s.info, call)
	if recognized {
		if p.verb == "" {
			s.uncertain = true
		} else if !s.seen[p] {
			s.seen[p] = true
			s.uses = append(s.uses, operation{permission: p, position: position})
		}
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

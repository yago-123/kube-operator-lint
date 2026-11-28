// Package unconditionalrequeue implements KOL02, which checks successful
// controller-runtime reconciliations for unconditional immediate requeues.
package unconditionalrequeue

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	diagnostic           = "kol02-unconditionalrequeue: successful Reconcile paths always request an immediate requeue; prefer event-driven reconciliation, or use a deliberate RequeueAfter when polling is required"
	nilIdentifier        = "nil"
	reconcileResultCount = 2
)

// Analyzer checks KOL02: unconditional immediate requeues on successful paths.
var Analyzer = &analysis.Analyzer{
	Name: "unconditionalrequeue",
	Doc:  "check for controller-runtime Reconcile methods that always requeue immediately",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		filename := pass.Fset.File(file.Pos()).Name()
		if strings.HasSuffix(filename, "_test.go") {
			continue
		}

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !isControllerRuntimeReconcile(pass, fn) {
				continue
			}

			checkReconcile(pass, fn.Body)
		}
	}
	return nil, nil
}

// The canonical signature identifies controller-runtime's Reconcile contract,
// independent of import aliases and local lookalike types.
func isControllerRuntimeReconcile(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Recv == nil || fn.Name.Name != "Reconcile" {
		return false
	}
	object, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return false
	}

	sig := object.Signature()
	params, results := sig.Params(), sig.Results()
	return params.Len() == 2 &&
		namedType(params.At(0).Type(), "context", "Context") &&
		namedType(params.At(1).Type(), "sigs.k8s.io/controller-runtime/pkg/reconcile", "Request") &&
		results.Len() == 2 &&
		namedType(results.At(0).Type(), "sigs.k8s.io/controller-runtime/pkg/reconcile", "Result") &&
		types.Identical(types.Unalias(results.At(1).Type()), types.Universe.Lookup("error").Type())
}

func namedType(t types.Type, packagePath, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	object := named.Obj()
	return object.Name() == name && object.Pkg() != nil && object.Pkg().Path() == packagePath
}

type successfulReturn struct {
	position token.Pos
	requeues bool
}

type returnAnalysis struct {
	pass    *analysis.Pass
	results []successfulReturn
	unknown bool
}

func checkReconcile(pass *analysis.Pass, body *ast.BlockStmt) {
	analysis := returnAnalysis{pass: pass}
	analysis.block(body, make(map[types.Object]bool))
	if analysis.unknown || len(analysis.results) == 0 {
		return
	}
	for _, result := range analysis.results {
		if !result.requeues {
			return
		}
	}
	for _, result := range analysis.results {
		pass.Reportf(result.position, diagnostic)
	}
}

// block follows ordinary statements and if branches. Loops and switches with
// returns are left unanalyzed because their execution paths need more reasoning.
func (a *returnAnalysis) block(block *ast.BlockStmt, guarded map[types.Object]bool) {
	currentGuards := cloneGuards(guarded)
	for _, stmt := range block.List {
		if a.unknown {
			return
		}
		a.stmt(stmt, currentGuards)
		nextGuards, terminates := fallthroughGuards(a.pass, stmt, currentGuards)
		currentGuards = nextGuards
		if terminates {
			return
		}
	}
}

func (a *returnAnalysis) stmt(stmt ast.Stmt, guarded map[types.Object]bool) {
	switch stmt := stmt.(type) {
	case *ast.BlockStmt:
		a.block(stmt, guarded)
	case *ast.ReturnStmt:
		a.returnStmt(stmt, guarded)
	case *ast.IfStmt:
		thenGuarded, elseGuarded := branchGuards(a.pass, stmt.Cond, guarded)
		a.block(stmt.Body, thenGuarded)
		if stmt.Else != nil {
			a.stmt(stmt.Else, elseGuarded)
		}
	default:
		if containsReturn(stmt) {
			a.unknown = true
		}
	}
}

func branchGuards(pass *analysis.Pass, condition ast.Expr, inherited map[types.Object]bool) (map[types.Object]bool, map[types.Object]bool) {
	thenGuarded := cloneGuards(inherited)
	elseGuarded := cloneGuards(inherited)
	object, nonNilInThen, ok := errorNilGuard(pass, condition)
	if !ok {
		return thenGuarded, elseGuarded
	}
	if nonNilInThen {
		thenGuarded[object] = true
		delete(elseGuarded, object)
	} else {
		delete(thenGuarded, object)
		elseGuarded[object] = true
	}
	return thenGuarded, elseGuarded
}

func errorNilGuard(pass *analysis.Pass, expr ast.Expr) (types.Object, bool, bool) {
	binary, ok := ast.Unparen(expr).(*ast.BinaryExpr)
	if !ok || (binary.Op != token.EQL && binary.Op != token.NEQ) {
		return nil, false, false
	}
	identifier, nilExpr := ast.Unparen(binary.X), ast.Unparen(binary.Y)
	if nilOnLeft, isIdentifier := identifier.(*ast.Ident); isIdentifier && nilOnLeft.Name == nilIdentifier {
		identifier, nilExpr = nilExpr, identifier
	}
	if nilOnRight, isIdentifier := nilExpr.(*ast.Ident); !isIdentifier || nilOnRight.Name != nilIdentifier {
		return nil, false, false
	}
	errIdent, isIdentifier := identifier.(*ast.Ident)
	if !isIdentifier {
		return nil, false, false
	}
	errObject, isVariable := pass.TypesInfo.Uses[errIdent].(*types.Var)
	if !isVariable || !types.AssignableTo(errObject.Type(), types.Universe.Lookup("error").Type()) {
		return nil, false, false
	}
	return errObject, binary.Op == token.NEQ, true
}

func cloneGuards(guards map[types.Object]bool) map[types.Object]bool {
	cloned := make(map[types.Object]bool, len(guards))
	for object := range guards {
		cloned[object] = true
	}
	return cloned
}

// fallthroughGuards carries a simple nil check beyond an if when one branch
// returns, as in "if err == nil { return ... }; return ..., err".
func fallthroughGuards(pass *analysis.Pass, stmt ast.Stmt, inherited map[types.Object]bool) (map[types.Object]bool, bool) {
	ifStmt, ok := stmt.(*ast.IfStmt)
	if !ok {
		return inherited, alwaysReturns(stmt)
	}
	thenReturns := alwaysReturns(ifStmt.Body)
	elseReturns := ifStmt.Else != nil && alwaysReturns(ifStmt.Else)
	if thenReturns && elseReturns {
		return inherited, true
	}
	if thenReturns == elseReturns {
		return inherited, false
	}

	object, nonNilInThen, ok := errorNilGuard(pass, ifStmt.Cond)
	if !ok {
		return inherited, false
	}
	guards := cloneGuards(inherited)
	fallthroughIsThen := elseReturns
	fallthroughNonNil := nonNilInThen == fallthroughIsThen
	if fallthroughNonNil {
		guards[object] = true
	} else {
		delete(guards, object)
	}
	return guards, false
}

func alwaysReturns(stmt ast.Stmt) bool {
	switch stmt := stmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BlockStmt:
		return len(stmt.List) > 0 && alwaysReturns(stmt.List[len(stmt.List)-1])
	case *ast.IfStmt:
		return stmt.Else != nil && alwaysReturns(stmt.Body) && alwaysReturns(stmt.Else)
	default:
		return false
	}
}

func (a *returnAnalysis) returnStmt(stmt *ast.ReturnStmt, guarded map[types.Object]bool) {
	if len(stmt.Results) != reconcileResultCount {
		a.unknown = true
		return
	}

	resultExpr, errorExpr := ast.Unparen(stmt.Results[0]), ast.Unparen(stmt.Results[1])
	if ident, isIdentifier := errorExpr.(*ast.Ident); isIdentifier && ident.Name == nilIdentifier {
		a.results = append(a.results, successfulReturn{
			position: requeuePosition(resultExpr),
			requeues: isLiteralImmediateRequeue(a.pass, resultExpr),
		})
		return
	}

	// Ignore a returned error only when a direct nil comparison proves that
	// this branch returns while that same error is non-nil.
	if ident, isIdentifier := errorExpr.(*ast.Ident); isIdentifier {
		object := a.pass.TypesInfo.Uses[ident]
		if guarded[object] {
			return
		}
	}
	a.unknown = true
}

func requeuePosition(expr ast.Expr) token.Pos {
	literal, ok := expr.(*ast.CompositeLit)
	if !ok {
		return expr.Pos()
	}
	for _, element := range literal.Elts {
		keyValue, isKeyValue := element.(*ast.KeyValueExpr)
		if !isKeyValue {
			continue
		}
		key, isIdentifier := keyValue.Key.(*ast.Ident)
		if isIdentifier && key.Name == "Requeue" {
			return keyValue.Value.Pos()
		}
	}
	return expr.Pos()
}

func isLiteralImmediateRequeue(pass *analysis.Pass, expr ast.Expr) bool {
	literal, ok := expr.(*ast.CompositeLit)
	if !ok || !namedType(pass.TypesInfo.TypeOf(literal), "sigs.k8s.io/controller-runtime/pkg/reconcile", "Result") {
		return false
	}
	for _, element := range literal.Elts {
		keyValue, isKeyValue := element.(*ast.KeyValueExpr)
		if !isKeyValue {
			continue
		}
		key, isIdentifier := keyValue.Key.(*ast.Ident)
		value, valueIsIdent := keyValue.Value.(*ast.Ident)
		if isIdentifier && key.Name == "Requeue" && valueIsIdent && value.Name == "true" {
			return true
		}
	}
	return false
}

func containsReturn(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(child ast.Node) bool {
		if child == nil || found {
			return false
		}
		if _, ok := child.(*ast.FuncLit); ok {
			return false
		}
		_, found = child.(*ast.ReturnStmt)
		return !found
	})
	return found
}

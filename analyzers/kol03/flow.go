package statusupdate

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
)

type flowState struct {
	// aliases joins pointer/interface variables that refer to the same object;
	// changed records objects whose status has been assigned.
	aliases map[types.Object]types.Object
	changed map[types.Object]bool
}

func newState() *flowState {
	return &flowState{
		aliases: make(map[types.Object]types.Object),
		changed: make(map[types.Object]bool),
	}
}

func (s *flowState) clone() *flowState {
	return &flowState{aliases: maps.Clone(s.aliases), changed: maps.Clone(s.changed)}
}

// block follows statements in order and keeps branch-only changes local to
// their branch. After branches join, it remembers changes from any continuing
// path because a later update can persist status on that path.
func (c *reconcileChecker) block(block *ast.BlockStmt, state *flowState, reportPosition token.Pos, stack map[*types.Func]bool, depth int) bool {
	for _, stmt := range block.List {
		if !c.statement(stmt, state, reportPosition, stack, depth) {
			return false
		}
	}
	return true
}

// statement updates the tracked objects and reports whether execution can reach the next statement.
func (c *reconcileChecker) statement(stmt ast.Stmt, state *flowState, reportPosition token.Pos, stack map[*types.Func]bool, depth int) bool {
	switch stmt := stmt.(type) {
	case *ast.BlockStmt:
		return c.block(stmt, state, reportPosition, stack, depth)
	case *ast.IfStmt:
		return c.ifStatement(stmt, state, reportPosition, stack, depth)
	case *ast.AssignStmt:
		c.assignment(stmt.Lhs, stmt.Rhs, state, reportPosition, stack, depth)
	case *ast.DeclStmt:
		c.declaration(stmt, state, reportPosition, stack, depth)
	case *ast.ExprStmt:
		c.expression(stmt.X, state, reportPosition, stack, depth)
	case *ast.ReturnStmt:
		for _, expr := range stmt.Results {
			c.expression(expr, state, reportPosition, stack, depth)
		}
		return false
	case *ast.IncDecStmt:
		c.recordStatusMutation([]ast.Expr{stmt.X}, state)
	}
	return true
}

// ifStatement analyzes branches independently, then carries forward possible changes on continuing paths.
func (c *reconcileChecker) ifStatement(stmt *ast.IfStmt, state *flowState, reportPosition token.Pos, stack map[*types.Func]bool, depth int) bool {
	if stmt.Init != nil && !c.statement(stmt.Init, state, reportPosition, stack, depth) {
		return false
	}
	c.expression(stmt.Cond, state, reportPosition, stack, depth)
	thenState := state.clone()
	thenContinues := c.block(stmt.Body, thenState, reportPosition, stack, depth)
	elseState := state.clone()
	elseContinues := stmt.Else == nil || c.statement(stmt.Else, elseState, reportPosition, stack, depth)
	if thenContinues && elseContinues {
		mergeStates(state, thenState, elseState)
		return true
	}
	if thenContinues {
		*state = *thenState
		return true
	}
	if elseContinues {
		*state = *elseState
		return true
	}
	return false
}

// assignment visits calls on the right before recording status writes and variable bindings on the left.
func (c *reconcileChecker) assignment(left, right []ast.Expr, state *flowState, reportPosition token.Pos, stack map[*types.Func]bool, depth int) {
	for _, expr := range right {
		c.expression(expr, state, reportPosition, stack, depth)
	}
	c.recordStatusMutation(left, state)
	c.recordAliases(left, right, state)
}

func (c *reconcileChecker) declaration(stmt *ast.DeclStmt, state *flowState, reportPosition token.Pos, stack map[*types.Func]bool, depth int) {
	declaration, isDeclaration := stmt.Decl.(*ast.GenDecl)
	if !isDeclaration {
		return
	}
	for _, spec := range declaration.Specs {
		valueSpec, isValueSpec := spec.(*ast.ValueSpec)
		if !isValueSpec {
			continue
		}
		for _, expr := range valueSpec.Values {
			c.expression(expr, state, reportPosition, stack, depth)
		}
		names := make([]ast.Expr, 0, len(valueSpec.Names))
		for _, name := range valueSpec.Names {
			names = append(names, name)
		}
		c.recordAliases(names, valueSpec.Values, state)
	}
}

// mergeStates combines possible status changes from branches that can reach the same update.
func mergeStates(destination, left, right *flowState) {
	// A later Update can see a status change from either branch.
	for object := range left.changed {
		destination.changed[object] = true
	}
	for object := range right.changed {
		destination.changed[object] = true
	}
	// If the branches point p at different objects, its target is now uncertain.
	for object := range destination.aliases {
		if left.aliases[object] != right.aliases[object] {
			delete(destination.aliases, object)
		}
	}
	for object, target := range left.aliases {
		if right.aliases[object] == target {
			destination.aliases[object] = target
		}
	}
}

// expression visits evaluated subexpressions in order and models short-circuit effects as possible.
func (c *reconcileChecker) expression(expr ast.Expr, state *flowState, reportPosition token.Pos, stack map[*types.Func]bool, depth int) {
	ast.Inspect(expr, func(node ast.Node) bool {
		switch child := node.(type) {
		case *ast.CallExpr:
			c.expression(child.Fun, state, reportPosition, stack, depth)
			for _, arg := range child.Args {
				c.expression(arg, state, reportPosition, stack, depth)
			}
			c.call(child, state, reportPosition, stack, depth)
		case *ast.BinaryExpr:
			if child.Op != token.LAND && child.Op != token.LOR {
				return true
			}
			c.expression(child.X, state, reportPosition, stack, depth)
			// In ready && markReady(obj), markReady runs only when ready is true.
			skipped, evaluated := state.clone(), state.clone()
			c.expression(child.Y, evaluated, reportPosition, stack, depth)
			mergeStates(state, skipped, evaluated)
		case *ast.CompositeLit:
			for _, element := range child.Elts {
				c.expression(element, state, reportPosition, stack, depth)
			}
		case *ast.TypeAssertExpr:
			c.expression(child.X, state, reportPosition, stack, depth)
		case *ast.UnaryExpr, *ast.ParenExpr, *ast.SelectorExpr, *ast.IndexExpr,
			*ast.IndexListExpr, *ast.SliceExpr, *ast.KeyValueExpr:
			return true
		}
		return false
	})
}

// recordAliases distinguishes pointer aliases from struct copies and snapshots multi-assignment identities.
func (c *reconcileChecker) recordAliases(left, right []ast.Expr, state *flowState) {
	// For p, q = q, p, resolve both targets before updating either variable.
	identities := make([]types.Object, len(right))
	for index, expression := range right {
		identities[index] = c.identity(expression, state)
	}
	for index, expression := range left {
		identifier, ok := expression.(*ast.Ident)
		if !ok || identifier.Name == "_" {
			continue
		}
		object := c.pass.TypesInfo.Defs[identifier]
		if object == nil {
			object = c.pass.TypesInfo.Uses[identifier]
		}
		if object == nil {
			continue
		}
		if index >= len(right) {
			delete(state.aliases, object)
			continue
		}
		target := identities[index]
		if target == nil || target == object {
			delete(state.aliases, object)
			continue
		}
		if isReferenceType(c.pass.TypesInfo.TypeOf(right[index])) {
			state.aliases[object] = target
			delete(state.changed, object)
		} else {
			delete(state.aliases, object)
			if state.changed[target] {
				state.changed[object] = true
			} else {
				delete(state.changed, object)
			}
		}
	}
}

// identity tracks local variables and simple pointers without conflating complex field paths.
func (c *reconcileChecker) identity(expr ast.Expr, state *flowState) types.Object {
	for {
		switch expression := ast.Unparen(expr).(type) {
		case *ast.Ident:
			object := c.pass.TypesInfo.Uses[expression]
			if object == nil {
				object = c.pass.TypesInfo.Defs[expression]
			}
			if object == nil {
				return nil
			}
			if target := state.aliases[object]; target != nil {
				object = target
			}
			return object
		case *ast.StarExpr:
			expr = expression.X
		case *ast.UnaryExpr:
			if expression.Op != token.AND {
				return nil
			}
			expr = expression.X
		default:
			return nil
		}
	}
}

package statusupdate

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// call reports updates of changed objects and follows statically resolved local helpers.
func (c *reconcileChecker) call(call *ast.CallExpr, state *flowState, reportPosition token.Pos, stack map[*types.Func]bool, depth int) {
	if isControllerRuntimeClientUpdate(c.pass, call) {
		if len(call.Args) < minimumUpdateArgs {
			return
		}
		object := c.identity(call.Args[1], state)
		if object == nil || !state.changed[object] {
			return
		}
		position := reportPosition
		if position == token.NoPos {
			position = call.Pos()
		}
		if !c.reported[position] {
			c.pass.Reportf(position, diagnostic)
			c.reported[position] = true
		}
		return
	}

	if depth >= maxHelperDepth {
		return
	}
	function := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if function == nil || stack[function] {
		return
	}
	declaration := c.functions[function]
	if declaration == nil || declaration.Body == nil {
		return
	}

	childState := state.clone()
	visibleObjects := c.bindArguments(declaration, call, state, childState)
	stack[function] = true
	// Nested helpers keep the position of the first call from Reconcile.
	// That points the diagnostic at the caller that triggered the update.
	childPosition := reportPosition
	if childPosition == token.NoPos {
		childPosition = call.Pos()
	}
	c.block(declaration.Body, childState, childPosition, stack, depth+1)
	delete(stack, function)
	// Only changes to objects passed into the helper can flow back to its caller.
	for object := range visibleObjects {
		if childState.changed[object] {
			state.changed[object] = true
		}
	}
}

// bindArguments sets up the helper's receiver and parameters and returns the caller objects to check after the call.
func (c *reconcileChecker) bindArguments(declaration *ast.FuncDecl, call *ast.CallExpr, caller, callee *flowState) map[types.Object]bool {
	visible := make(map[types.Object]bool)
	sig, isFunction := c.pass.TypesInfo.Defs[declaration.Name].(*types.Func)
	if !isFunction {
		return visible
	}
	c.bindReceiver(declaration, call, sig.Signature().Recv(), caller, callee, visible)
	c.bindParameters(declaration, call, sig.Signature().Params(), caller, callee, visible)
	return visible
}

// bindReceiver connects a method receiver to the object used at the call site, as in widget.setReady().
func (c *reconcileChecker) bindReceiver(declaration *ast.FuncDecl, call *ast.CallExpr, receiver *types.Var, caller, callee *flowState, visible map[types.Object]bool) {
	if declaration.Recv == nil || receiver == nil {
		return
	}
	methodCall, isMethodCall := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !isMethodCall {
		return
	}
	actual := c.identity(methodCall.X, caller)
	if actual == nil {
		return
	}
	visible[actual] = true
	c.bindObject(receiver, actual, isReferenceType(receiver.Type()), caller, callee)
}

// bindParameters matches each argument the checker can trace to its parameter in the helper body.
func (c *reconcileChecker) bindParameters(declaration *ast.FuncDecl, call *ast.CallExpr, params *types.Tuple, caller, callee *flowState, visible map[types.Object]bool) {
	paramIndex := 0
	for _, field := range declaration.Type.Params.List {
		// In func f(a, b *Widget), one AST field represents two call arguments.
		for range field.Names {
			if paramIndex >= params.Len() || paramIndex >= len(call.Args) {
				return
			}
			object := params.At(paramIndex)
			if actual := c.identity(call.Args[paramIndex], caller); actual != nil {
				visible[actual] = true
				c.bindObject(object, actual, isReferenceType(c.pass.TypesInfo.TypeOf(call.Args[paramIndex])), caller, callee)
			}
			paramIndex++
		}
	}
}

// bindObject preserves identity for references and copies the changed flag for struct values.
func (c *reconcileChecker) bindObject(local, actual types.Object, reference bool, caller, callee *flowState) {
	if reference {
		callee.aliases[local] = actual
		delete(callee.changed, local)
		return
	}
	delete(callee.aliases, local)
	if caller.changed[actual] {
		callee.changed[local] = true
	} else {
		delete(callee.changed, local)
	}
}

func isReferenceType(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.Pointer, *types.Interface:
		return true
	case *types.Named:
		_, isInterface := t.Underlying().(*types.Interface)
		return isInterface
	default:
		return false
	}
}

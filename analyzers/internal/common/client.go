package common

import (
	"go/ast"
	"go/types"
)

// ClientPackage is the import path of the controller-runtime client API.
const ClientPackage = "sigs.k8s.io/controller-runtime/pkg/client"

// ClientMethod resolves a call to a controller-runtime client interface method.
// The declaring interface also identifies promoted methods on embedded clients.
func ClientMethod(info *types.Info, call *ast.CallExpr) (*types.Selection, string) {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	selection := info.Selections[selector]
	if selection == nil {
		return nil, ""
	}
	method, ok := selection.Obj().(*types.Func)
	if !ok || method.Pkg() == nil || method.Pkg().Path() != ClientPackage {
		return nil, ""
	}
	receiver := method.Signature().Recv()
	if receiver == nil {
		return nil, ""
	}
	named, ok := types.Unalias(receiver.Type()).(*types.Named)
	if !ok || !types.IsInterface(named) {
		return nil, ""
	}
	return selection, named.Obj().Name()
}

// Package common identifies controller-runtime API types used by the analyzers.
package common

import "go/types"

// IsReconcile recognizes the controller-runtime method signature, including aliases.
func IsReconcile(fn *types.Func) bool {
	if fn == nil || fn.Name() != "Reconcile" || fn.Signature().Recv() == nil {
		return false
	}

	sig := fn.Signature()
	params, results := sig.Params(), sig.Results()
	return params.Len() == 2 &&
		namedType(params.At(0).Type(), "context", "Context") &&
		namedType(params.At(1).Type(), "sigs.k8s.io/controller-runtime/pkg/reconcile", "Request") &&
		results.Len() == 2 &&
		IsResult(results.At(0).Type()) &&
		types.Identical(types.Unalias(results.At(1).Type()), types.Universe.Lookup("error").Type())
}

// IsResult recognizes controller-runtime’s Result type, including type aliases.
func IsResult(t types.Type) bool {
	return namedType(t, "sigs.k8s.io/controller-runtime/pkg/reconcile", "Result")
}

// Package paths and type names stay the same when source imports use aliases.
func namedType(t types.Type, packagePath, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	object := named.Obj()
	return object.Name() == name && object.Pkg() != nil && object.Pkg().Path() == packagePath
}

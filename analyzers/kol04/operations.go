package reconcilerbac

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"
)

const (
	listVerb  = "list"
	watchVerb = "watch"
)

type apiOperation struct {
	verb string
	arg  int
}

// clientOperation returns recognized=true even when the object type or
// subresource is unknown, so an unresolved write cannot imply stale RBAC.
func clientOperation(info *types.Info, resources common.ResourceResolver, call *ast.CallExpr) (operation, bool) {
	selection, owner := common.ClientMethod(info, call)
	if selection == nil {
		return operation{}, false
	}
	spec, recognized := clientVerb(owner, selection.Obj().Name())
	if !recognized || spec.verb == "" {
		return operation{}, recognized
	}
	args := call.Args
	if selection.Kind() == types.MethodExpr {
		// client.Reader.Get(c, ctx, key, obj) passes c as an explicit receiver.
		args = args[1:]
	}
	if len(args) <= spec.arg {
		return operation{}, true
	}
	resource := resources.KubernetesResource(info.TypeOf(args[spec.arg]), spec.verb == listVerb || spec.verb == watchVerb)
	if !resource.Resolved() {
		return operation{unresolved: resource, skipped: resource.Skipped}, true
	}
	if owner == "SubResourceWriter" {
		if !statusReceiver(info, call) {
			return operation{}, true
		}
		resource.Path += "/status"
	}
	return operation{skipped: resource.Skipped, permission: common.RBACPermission{Group: resource.Group, Resource: resource.Path, Verb: spec.verb}}, true
}

// clientVerb maps the client method to its RBAC verb and object argument.
// A recognized method with an empty verb may still affect the unused-grant check.
func clientVerb(owner, method string) (apiOperation, bool) {
	switch owner {
	case "Reader":
		if method == "Get" {
			const getObjectArg = 2
			return apiOperation{verb: "get", arg: getObjectArg}, true
		}
		if method == "List" {
			return apiOperation{verb: listVerb, arg: 1}, true
		}
	case "Writer":
		switch method {
		case "Create", "Update", "Delete", "Patch":
			return apiOperation{verb: strings.ToLower(method), arg: 1}, true
		case "DeleteAllOf":
			return apiOperation{verb: "deletecollection", arg: 1}, true
		}
		return apiOperation{}, true
	case "SubResourceWriter", "SubResourceReader":
		switch method {
		case "Update", "Patch":
			return apiOperation{verb: strings.ToLower(method), arg: 1}, true
		}
		return apiOperation{}, true
	case "WithWatch":
		if method == "Watch" {
			return apiOperation{verb: watchVerb, arg: 1}, true
		}
	}
	return apiOperation{}, false
}

// Status and SubResource return related interfaces. The receiver call
// distinguishes the status endpoint from another Kubernetes subresource.
func statusReceiver(info *types.Info, call *ast.CallExpr) bool {
	selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	status, ok := ast.Unparen(selector.X).(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, owner := common.ClientMethod(info, status)
	return owner == "StatusClient" && sel.Obj().Name() == "Status"
}

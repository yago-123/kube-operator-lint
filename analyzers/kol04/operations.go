package rbacpermissions

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/yago-123/kube-operator-lint/analyzers/internal/common"
)

type apiOperation struct {
	verb string
	arg  int
}

// clientOperation returns recognized=true even when the object type or
// subresource is unknown, so an unresolved write cannot imply stale RBAC.
func clientOperation(info *types.Info, call *ast.CallExpr) (permission, bool) {
	selection, owner := common.ClientMethod(info, call)
	if selection == nil {
		return permission{}, false
	}
	spec, recognized := clientVerb(owner, selection.Obj().Name())
	if !recognized || spec.verb == "" {
		return permission{}, recognized
	}
	args := call.Args
	if selection.Kind() == types.MethodExpr {
		// client.Reader.Get(c, ctx, key, obj) passes c as an explicit receiver.
		args = args[1:]
	}
	if len(args) <= spec.arg {
		return permission{}, true
	}
	group, resource := resourceFor(info.TypeOf(args[spec.arg]), spec.verb == "list" || spec.verb == "watch")
	if resource == "" {
		return permission{}, true
	}
	if owner == "SubResourceWriter" {
		if !statusReceiver(info, call) {
			return permission{}, true
		}
		resource += "/status"
	}
	return permission{group: group, resource: resource, verb: spec.verb}, true
}

func clientVerb(owner, method string) (apiOperation, bool) {
	switch owner {
	case "Reader":
		if method == "Get" {
			const getObjectArg = 2
			return apiOperation{verb: "get", arg: getObjectArg}, true
		}
		if method == "List" {
			return apiOperation{verb: "list", arg: 1}, true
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
			return apiOperation{verb: "watch", arg: 1}, true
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

// Use known API identities. A custom type name alone cannot establish its
// REST resource, which can be set independently in the CRD.
func resourceFor(t types.Type, list bool) (string, string) {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return "", ""
	}
	kind := named.Obj().Name()
	if list {
		// List uses PodList in Go, while the API grants list on pods.
		var hasSuffix bool
		kind, hasSuffix = strings.CutSuffix(kind, "List")
		if !hasSuffix {
			return "", ""
		}
	}
	switch named.Obj().Pkg().Path() {
	case "k8s.io/api/core/v1":
		switch kind {
		case "ConfigMap", "Namespace", "Node", "Pod", "Secret", "Service", "ServiceAccount":
			return "", strings.ToLower(kind) + "s"
		}
	case "k8s.io/api/apps/v1":
		switch kind {
		case "DaemonSet", "Deployment", "ReplicaSet", "StatefulSet":
			return "apps", strings.ToLower(kind) + "s"
		}
	case "k8s.io/api/batch/v1":
		switch kind {
		case "CronJob", "Job":
			return "batch", strings.ToLower(kind) + "s"
		}
	}
	return "", ""
}

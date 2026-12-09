package common

import (
	"go/types"
	"slices"
	"strings"
)

// APIResource contains the REST mapping and the identity of a known CRD type.
type APIResource struct {
	Skipped bool
	Group   string
	Path    string
	CRD     *types.TypeName
}

// Resolved reports whether the group and name can be used to check RBAC.
func (resource APIResource) Resolved() bool {
	return resource.Path != "" && (resource.CRD == nil || resource.Group != "")
}

// ResourceResolver applies one rule's filters to the shared CRD mappings.
type ResourceResolver struct {
	crds          crdMappings
	disableNative bool
	explicitOnly  bool
}

// HasResource checks whether an unused grant is in scope for this rule.
func (resources ResourceResolver) HasResource(group, path string) bool {
	if HasBuiltInResource(group, path) {
		return !resources.disableNative
	}
	for _, resource := range resources.crds {
		if resource.Group == group && resource.Path == path && (!resources.explicitOnly || resource.ExplicitMarkers) {
			return true
		}
	}
	return false
}

// KubernetesResource finds the API metadata for a supported Go type.
// Pass list for an operation that takes a list type, such as PodList.
func (resources ResourceResolver) KubernetesResource(t types.Type, list bool) APIResource {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return APIResource{}
	}
	kind := named.Obj().Name()
	if list {
		// List uses PodList in Go, while the API grants list on pods.
		var hasSuffix bool
		kind, hasSuffix = strings.CutSuffix(kind, "List")
		if !hasSuffix {
			return APIResource{}
		}
	}
	if group, resource := builtInResource(named.Obj().Pkg().Path(), kind); resource != "" {
		return APIResource{Group: group, Path: resource, Skipped: resources.disableNative}
	}
	object := named.Obj()
	if list {
		object = crdListItem(named, kind)
	}
	if resource, found := resources.crds[object]; found {
		return APIResource{Group: resource.Group, Path: resource.Path, CRD: object, Skipped: resources.explicitOnly && !resource.ExplicitMarkers}
	}
	return APIResource{}
}

func builtInResource(pkg, kind string) (string, string) {
	var group string
	switch pkg {
	case "k8s.io/api/core/v1":
	case "k8s.io/api/apps/v1":
		group = "apps"
	case "k8s.io/api/batch/v1":
		group = "batch"
	default:
		return "", ""
	}
	if slices.Contains(builtInKinds(group), kind) {
		return group, strings.ToLower(kind) + "s"
	}
	return "", ""
}

// HasBuiltInResource checks whether this resource is in the built-in mapping.
func HasBuiltInResource(group, resource string) bool {
	for _, kind := range builtInKinds(group) {
		if strings.ToLower(kind)+"s" == resource {
			return true
		}
	}
	return false
}

func builtInKinds(group string) []string {
	switch group {
	case "":
		return []string{"ConfigMap", "Namespace", "Node", "Pod", "Secret", "Service", "ServiceAccount"}
	case "apps":
		return []string{"DaemonSet", "Deployment", "ReplicaSet", "StatefulSet"}
	case "batch":
		return []string{"CronJob", "Job"}
	}
	return nil
}

// crdListItem verifies that a list holds the matching API type before reusing
// the kind's resource path. A List suffix alone does not establish that link.
func crdListItem(list *types.Named, kind string) *types.TypeName {
	field, _, _ := types.LookupFieldOrMethod(list, false, nil, "Items")
	if field == nil {
		return nil
	}
	items, ok := types.Unalias(field.Type()).(*types.Slice)
	if !ok {
		return nil
	}
	item, ok := types.Unalias(items.Elem()).(*types.Named)
	if !ok || item.Obj().Pkg() != list.Obj().Pkg() || item.Obj().Name() != kind {
		return nil
	}
	return item.Obj()
}

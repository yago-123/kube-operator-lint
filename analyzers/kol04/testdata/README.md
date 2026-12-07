# KOL04 RBAC fixtures

A file's RBAC markers describe the API operations of its Reconcile methods.
Markers can appear before or after the reconciler. Several reconcilers in the
same file share the declarations. Calls to helpers in the same package count
toward the file that called them from Reconcile.

| Fixture | Expected behavior |
| --- | --- |
| `top.go`, `bottom.go` | Accept markers at either end of the file and combine calls from reconcilers that share a file. |
| `helpers.go`, `missing.go` | Follow the shared helper and report a missing declaration at the caller in the file that has no marker. |
| `writes.go` | Distinguish create, delete, deletecollection, and status update. |
| `stale.go` | Report the unused verb in a marker that also contains a used verb. |
| `status.go` | Report both a missing status permission and a stale permission on the parent resource. |
| `unknown.go` | Report an undeclared direct operation and withhold stale findings when a callback's operations are unknown. |
| `no_operations.go` | Leave a reconciler quiet when its only call is to a local method with a Kubernetes-like name. |
| `wildcard.go` | Accept a wildcard on the status subresource without reporting it as stale. |
| `scoped.go` | Leave a name-restricted grant alone when its request coverage is outside the check. |
| `unreachable.go` | Skip calls behind constant conditions, including a short-circuited call and a call after a guaranteed return. |
| `unknown_resource.go` | Leave an unknown resource alone and withhold a stale finding its update might invalidate. |
| `split_grants.go` | Combine grants across separate markers in one file. |
| `watch_grants.go` | Keep list and watch grants that can be used by a controller's watch. |
| `watch_missing.go` | Leave missing grants from `SetupWithManager` to a separate controller-setup check. |
| `direct_watch.go` | Report a missing `watch` grant for an explicit client call, even when `list` is granted. |
| `aliases.go` | Recognize resource and Reconcile type aliases and a promoted client method. |
| `method_expression.go` | Find the object argument in an explicit interface method call and reject a grant for another resource. |
| `recursive_helper.go` | Follow mutually recursive helpers and report the same operation once. |
| `unknown_subresources.go` | Leave unresolved subresource calls alone and withhold stale findings. |
| `lookalikes.go` | Ignore a matching local client method and a Reconcile with a pointer request parameter. |
| `marker_inside_body.go` | Ignore an RBAC marker inside the function body and report the missing file-level grant. |
| `multiple_marker_values.go` | Combine API groups, resources, and verbs listed in a single marker. |

The expected diagnostics are in `// want` comments. Missing permissions point
to the call from Reconcile, and stale permissions point to the marker. Both
checks can use the same traversal to collect operations and record unresolved
calls.

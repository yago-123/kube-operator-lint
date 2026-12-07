// Try to ensure status changes use the status subresource when it is enabled.
//
//	// Avoid: a regular Update does not write status when the CRD has /status.
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		var widget Widget
//		widget.Status.Ready = true
//		if err := r.Update(ctx, &widget); err != nil { // KOL03
//			return ctrl.Result{}, err
//		}
//		return ctrl.Result{}, nil
//	}
//
//	// Prefer: send the status change through /status.
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		var widget Widget
//		widget.Status.Ready = true
//		if err := r.Status().Update(ctx, &widget); err != nil {
//			return ctrl.Result{}, err
//		}
//		return ctrl.Result{}, nil
//	}
//
// For Kubebuilder-generated CRDs, `+kubebuilder:subresource:status` enables
// `/status`. Once enabled, the regular resource endpoint ignores status changes;
// `Status().Update` writes them through the separate status endpoint.
//
// # Other cases covered
//
// KOL03 follows local helpers and copies. It stays quiet for spec-only changes,
// other objects, updates before the status change, `Status().Update`, unrelated
// `Update` methods, and unmarked types. It does not inspect unsaved changes,
// external helpers, loops, switches, complex aliases, or Patch calls.
package statusupdate

// Try to ensure successful reconciliations do not immediately schedule
// themselves again on every pass.
//
// Avoid: every successful reconcile requests an immediate requeue.
//
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		return ctrl.Result{Requeue: true}, nil // KOL02
//	}
//
// Prefer event-driven reconciliation, or request a delay when periodic polling
// is intentional. For example, a controller may request one follow-up pass while
// status is catching up with a new generation:
//
//	func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
//		if obj.Status.ObservedGeneration < obj.Generation {
//			return ctrl.Result{Requeue: true}, nil
//		}
//		return ctrl.Result{}, nil
//	}
//
// KOL02 reports when every statically analyzed successful return in a
// controller-runtime Reconcile method uses the literal `Requeue: true`. Error
// retries are allowed: a `Requeue: true` returned with a non-nil error from a
// direct nil check is not treated as a successful path.
//
// # Other cases covered
//
// KOL02 recognizes import aliases and result type aliases. It leaves conditional
// requeues with a non-requeue success path, `RequeueAfter`, dynamic values,
// uncertain error returns, and methods declared in `_test.go` files alone.
// Returns inside loops and switches are also left unanalyzed.
package unconditionalrequeue

// Package cases verifies that KOL02 ignores a test-only fake with the exact
// controller-runtime Reconcile signature.
package cases

import (
	"context"

	rec "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type FakeReconciler struct{}

func (FakeReconciler) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	return rec.Result{Requeue: true}, nil
}

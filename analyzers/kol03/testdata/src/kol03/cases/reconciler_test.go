// Package cases verifies that a test-only fake reconciler with a matching
// signature does not produce a KOL03 finding.
package cases

import (
	"context"

	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type TestOnlyReconciler struct {
	client.Client
}

func (r *TestOnlyReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status.Ready = true
	if err := r.Update(ctx, &widget); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

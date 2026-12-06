// Package controllers verifies KOL03 across package boundaries: the marked
// API type should report, while the otherwise similar unmarked type stays
// quiet because its /status subresource is unknown.
package controllers

import (
	"context"

	v1 "example.com/kol03fixtures/src/kol03/api/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type Reconciler struct {
	client.Client
}

func (r *Reconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget v1.Widget
	widget.Status.Ready = true
	if err := r.Update(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}

	var legacy v1.LegacyWidget
	legacy.Status.Ready = true
	if err := r.Update(ctx, &legacy); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

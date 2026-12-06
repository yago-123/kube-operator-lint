// Package cases verifies that aliasing controller-runtime's client package
// does not hide an ordinary Update of a marked resource's changed status.
package cases

import (
	"context"

	kubeclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type RequestAlias = reconcile.Request
type ResultAlias = reconcile.Result

type AliasedReconciler struct {
	Client kubeclient.Client
}

func (r *AliasedReconciler) Reconcile(ctx context.Context, _ RequestAlias) (ResultAlias, error) {
	var widget Widget
	widget.Status.Ready = true
	if err := r.Client.Update(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type PointerRequestReconciler struct{ kubeclient.Client }

// The pointer parameter makes this a different method from controller-runtime's Reconcile.
func (r PointerRequestReconciler) Reconcile(ctx context.Context, _ *reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status.Ready = true
	return reconcile.Result{}, r.Update(ctx, &widget)
}

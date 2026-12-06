// Package cases covers direct and helper-mediated status updates. Marked
// resources sent through ordinary Update should report, including copied
// values; spec-only changes, unmarked resources, status updates, and unrelated
// client methods should stay quiet.
package cases

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type WidgetSpec struct {
	Replicas int32
}

type WidgetStatus struct {
	Ready bool
}

// +kubebuilder:subresource:status
type Widget struct { // want Widget:"status-subresource"
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              WidgetSpec   `json:"spec,omitempty"`
	Status            WidgetStatus `json:"status,omitempty"`
}

func (w *Widget) DeepCopyObject() runtime.Object {
	copy := *w
	return &copy
}

type WidgetReconciler struct {
	client.Client
}

// Reports because status is changed and the same resource is sent to Update.
func (r *WidgetReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status.Ready = true
	if err := r.Update(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type FieldReconciler struct {
	Client client.Client
}

// Reports when the whole Status field is replaced before an ordinary update.
func (r *FieldReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status = WidgetStatus{Ready: true}
	if err := r.Client.Update(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type ConditionalMutationReconciler struct {
	client.Client
}

// Reports because the ordinary update follows a branch that can change status.
func (r *ConditionalMutationReconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	if req.Name == "ready" {
		widget.Status.Ready = true
	}
	if err := r.Update(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

// UnmarkedResource has a Status field but no marker proving its CRD exposes
// /status, so KOL03 must not assume Status().Update is available.
type UnmarkedResource struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Status            WidgetStatus `json:"status,omitempty"`
}

func (r *UnmarkedResource) DeepCopyObject() runtime.Object {
	copy := *r
	return &copy
}

type UnmarkedReconciler struct {
	client.Client
}

// Stays quiet because the resource has no marker proving /status is enabled.
func (r *UnmarkedReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var resource UnmarkedResource
	resource.Status.Ready = true
	if err := r.Update(ctx, &resource); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type SpecOnlyReconciler struct {
	client.Client
}

// Stays quiet because this update changes Spec, not Status.
func (r *SpecOnlyReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Spec.Replicas = 3
	if err := r.Update(ctx, &widget); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type DifferentObjectReconciler struct {
	client.Client
}

// Stays quiet because the object with changed status is not the one updated.
func (r *DifferentObjectReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var changed, updated Widget
	changed.Status.Ready = true
	if err := r.Update(ctx, &updated); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type UpdateBeforeMutationReconciler struct {
	client.Client
}

// Stays quiet because the update happens first, so the status change is never
// sent to the API; KOL03 does not check for status changes that are not saved.
func (r *UpdateBeforeMutationReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	if err := r.Update(ctx, &widget); err != nil {
		return reconcile.Result{}, err
	}
	widget.Status.Ready = true
	return reconcile.Result{}, nil
}

type DeepCopyReconciler struct {
	client.Client
}

// Reports because the copy carries the changed status into the ordinary update.
func (r *DeepCopyReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status.Ready = true
	copy := widget
	if err := r.Update(ctx, &copy); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type CopyMutationReconciler struct {
	client.Client
}

// Stays quiet because the changed copy is not the object sent through Update.
func (r *CopyMutationReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	copy := widget
	copy.Status.Ready = true
	if err := r.Update(ctx, &widget); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type StatusSubresourceReconciler struct {
	client.Client
}

// Stays quiet because this uses the status subresource for the status change.
func (r *StatusSubresourceReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status.Ready = true
	if err := r.Status().Update(ctx, &widget); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

func markReady(widget *Widget) {
	widget.Status.Ready = true
}

func (widget *Widget) setReady() {
	widget.Status.Ready = true
}

type HelperMutationReconciler struct {
	client.Client
}

// Reports because the helper changes status on the object later sent to Update.
func (r *HelperMutationReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	markReady(&widget)
	if err := r.Update(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type MethodHelperMutationReconciler struct {
	client.Client
}

// Reports because the resource method changes status before the ordinary update.
func (r *MethodHelperMutationReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.setReady()
	if err := r.Update(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type MutateOrUpdateReconciler struct {
	client.Client
}

// Stays quiet because the status mutation and ordinary update are on opposite
// branches, so no path both changes status and sends it through Update.
func (r *MutateOrUpdateReconciler) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	if req.Name == "mutate" {
		markReady(&widget)
	} else if err := r.Update(ctx, &widget); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type HelperUpdateReconciler struct {
	client.Client
}

// Reports because the helper sends the already changed status through Update.
func (r *HelperUpdateReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status.Ready = true
	if err := r.updateWidget(ctx, &widget); err != nil { // want "kol03-statusupdate: status changed before ordinary client[.]Update; use client[.]Status[(][)][.]Update to update the status subresource"
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

func (r *HelperUpdateReconciler) updateWidget(ctx context.Context, widget client.Object) error {
	return r.Update(ctx, widget)
}

func setReplicas(widget *Widget) {
	widget.Spec.Replicas = 2
}

type HelperSpecMutationReconciler struct {
	client.Client
}

// Stays quiet because the helper changes only Spec before the ordinary update.
func (r *HelperSpecMutationReconciler) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	setReplicas(&widget)
	if err := r.Update(ctx, &widget); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

type LocalClient struct{}

func (LocalClient) Update(context.Context, *Widget) error { return nil }

type UnrelatedUpdateReconciler struct {
	client LocalClient
}

// Stays quiet because Update belongs to a local type, not controller-runtime.
func (r *UnrelatedUpdateReconciler) Reconcile(_ context.Context, _ reconcile.Request) (reconcile.Result, error) {
	var widget Widget
	widget.Status.Ready = true
	if err := r.client.Update(context.Background(), &widget); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{}, nil
}

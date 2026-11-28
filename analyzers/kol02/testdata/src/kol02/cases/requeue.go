// Package cases exercises KOL02's recognized successful and error paths.
package cases

import (
	"context"
	"errors"
	"time"

	rec "sigs.k8s.io/controller-runtime/pkg/reconcile"
)

type AlwaysRequeues struct{}

func (AlwaysRequeues) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	return rec.Result{Requeue: true}, nil // want "kol02-unconditionalrequeue: successful Reconcile paths always request an immediate requeue"
}

type ResultAlias = rec.Result

type RequeuesEverySuccessPath struct{}

func (RequeuesEverySuccessPath) Reconcile(_ context.Context, req rec.Request) (ResultAlias, error) {
	if req.Name == "first" {
		return rec.Result{Requeue: true}, nil // want "kol02-unconditionalrequeue: successful Reconcile paths always request an immediate requeue"
	}
	return rec.Result{Requeue: true}, nil // want "kol02-unconditionalrequeue: successful Reconcile paths always request an immediate requeue"
}

type GuardedErrorPath struct{}

func (GuardedErrorPath) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	err := errors.New("temporary failure")
	if err != nil {
		return rec.Result{}, err
	}
	return rec.Result{Requeue: true}, nil // want "kol02-unconditionalrequeue: successful Reconcile paths always request an immediate requeue"
}

type NilElseErrorPath struct{}

func (NilElseErrorPath) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	err := errors.New("temporary failure")
	if err == nil {
		return rec.Result{Requeue: true}, nil // want "kol02-unconditionalrequeue: successful Reconcile paths always request an immediate requeue"
	}
	return rec.Result{}, err
}

type ConditionalRequeue struct{}

func (ConditionalRequeue) Reconcile(_ context.Context, req rec.Request) (rec.Result, error) {
	if req.Name == "again" {
		return rec.Result{Requeue: true}, nil
	}
	return rec.Result{}, nil
}

type DelayedRequeue struct{}

func (DelayedRequeue) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	return rec.Result{RequeueAfter: time.Second}, nil
}

type DynamicRequeue struct {
	shouldRequeue bool
}

func (r DynamicRequeue) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	return rec.Result{Requeue: r.shouldRequeue}, nil
}

type ErrorRetry struct{}

func (ErrorRetry) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	err := errors.New("temporary failure")
	if err != nil {
		return rec.Result{Requeue: true}, err
	}
	return rec.Result{}, nil
}

type UnknownErrorResult struct{}

func (UnknownErrorResult) Reconcile(context.Context, rec.Request) (rec.Result, error) {
	return rec.Result{Requeue: true}, maybeError()
}

func maybeError() error { return nil }

type LookalikeResult struct{}

type Result struct{ Requeue bool }
type Request struct{}

func (LookalikeResult) Reconcile(context.Context, Request) (Result, error) {
	return Result{Requeue: true}, nil
}

func Reconcile(context.Context, rec.Request) (rec.Result, error) {
	return rec.Result{Requeue: true}, nil
}

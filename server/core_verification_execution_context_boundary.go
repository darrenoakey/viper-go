// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2020 ETH Zurich.

// Source: ViperServer src/main/scala/viper/server/core/VerificationExecutionContext.scala

package server

import (
	"context"
	"sync"
)

type VerificationExecutionContext interface {
	Is_VerificationExecutionContext()
	Execute(runnable func())
	ReportFailure(cause error)
	ExecutorService() ExecutorService
	ActorSystem() ActorSystem
	Submit(r func()) RunnableFuture
	// Terminate terminates the executor and actor system.
	Terminate(timeoutMSec int64)
	// Restart restarts the actor system.
	Restart() UnitFuture
}

// The following runtime types represent the original Akka and Java operations
// used at this boundary; their native implementation is separate from this file.
type RunnableFuture interface {
	Done() <-chan struct{}
	Cancel(mayInterruptIfRunning bool) bool
	Value() any
}

type UnitFuture interface {
	Done() <-chan struct{}
	Failure() any
}

type ActorSystem interface {
	ActorOf(ActorProps) ActorRef
	ActorOfNamed(ActorProps, string) ActorRef
	Terminate() UnitFuture
}

type ExecutorService interface {
	Execute(runnable func())
	ReportFailure(cause error)
	Submit(runnable func()) RunnableFuture
	Shutdown()
	AwaitTermination(timeoutMSec int64) bool
}

// Task-local Java-style interruption state. Blocking native edges that
// consume an interrupt clear it as Java InterruptedException does. Actual
// replayed verifier/prover code must honor the same token at its blocking
// edges; the Go runtime cannot arbitrarily interrupt another goroutine.
type nativeVerificationInterrupt struct {
	mu      sync.Mutex
	pending bool
	done    chan struct{}
}

func newNativeVerificationInterrupt() *nativeVerificationInterrupt {
	return &nativeVerificationInterrupt{done: make(chan struct{})}
}
func (t *nativeVerificationInterrupt) Done() <-chan struct{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.done
}
func (t *nativeVerificationInterrupt) Interrupt() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.pending {
		t.pending = true
		close(t.done)
	}
}
func (t *nativeVerificationInterrupt) Interrupted() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	pending := t.pending
	if pending {
		t.pending = false
		t.done = make(chan struct{})
	}
	return pending
}
func nativeTaskInterruptState[T any](future FutureTask[T]) *nativeVerificationInterrupt {
	if task, ok := future.(interface {
		InterruptState() *nativeVerificationInterrupt
	}); ok {
		return task.InterruptState()
	}
	return nil
}
func nativeInterruptibleValue[T any](future JobFuture[T], thread *nativeVerificationInterrupt) (T, error) {
	if thread == nil {
		return future.Value()
	}
	select {
	case <-future.Done():
		return future.Value()
	default:
	}
	select {
	case <-future.Done():
		return future.Value()
	case <-thread.Done():
		thread.Interrupted()
		var zero T
		return zero, context.Canceled
	}
}

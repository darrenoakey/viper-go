// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2020 ETH Zurich.

// Source: ViperServer src/main/scala/viper/server/vsi/MessageStreamingTask.scala

package server

import (
	"fmt"
	"sync"
	"time"

	"github.com/darrenoakey/viper-go/deps/logging"
	"github.com/darrenoakey/viper-go/rt"
)

// This class is a generic wrapper for a any sort of task a VerificationServer might
// work on.
//
// It has the following properties:
//
//   - implements callable and provides an artifact future that completes when the task terminates
//
//   - provides a reference to a queue actor.
//
//     The first serves the purpose of running the task concurrently. The second allows to
//     communicate from the verification process to the server.
type MessageStreamingTask[T, A any] interface {
	Post[A]
	Is_MessageStreamingTask()
	Call() T
	Artifact() JobFuture[T]
	FutureTask() FutureTask[T]
	CancelledBeforeStart() bool
	SetQueueActor(ActorRef)
	QueueActor() ActorRef
	EnqueueMessage(Envelope, *logging.Logger)
	RegisterTaskEnd(bool, *logging.Logger)
}

type MessageStreamingTaskBase[T, A any] struct {
	rt.SelfHolder
	artifactPromise rt.Lazy[*jobPromise[T]]
	futureTask      rt.Lazy[FutureTask[T]]
	// guards `callableStarted` and thereby synchronizes starting the task against `cancelledBeforeStart`
	startSync       sync.Mutex
	callableStarted bool // guarded by `startSync`
	queueActor      ActorRef
	hasEnded        bool

	newFutureTask func(func() T, func()) FutureTask[T]
}

func (m *MessageStreamingTaskBase[T, A]) InitMessageStreamingTask(self MessageStreamingTask[T, A], newFutureTask func(func() T, func()) FutureTask[T]) {
	m.InitSelf(self)
	m.newFutureTask = newFutureTask
}
func (*MessageStreamingTaskBase[T, A]) Is_MessageStreamingTask() {}
func (m *MessageStreamingTaskBase[T, A]) getArtifactPromise() *jobPromise[T] {
	return m.artifactPromise.Get(newJobPromise[T])
}
func (m *MessageStreamingTaskBase[T, A]) Artifact() JobFuture[T] { return m.getArtifactPromise() }
func (m *MessageStreamingTaskBase[T, A]) FutureTask() FutureTask[T] {
	return m.futureTask.Get(func() FutureTask[T] {
		return m.newFutureTask(func() T {
			func() {
				m.startSync.Lock()
				defer m.startSync.Unlock()
				// a `FutureTask` remains in its initial state while the callable is executing, i.e. a
				// successful `cancel` alone cannot tell a task that will never run apart from a task that is
				// running right now. This handshake makes that distinction: `cancelledBeforeStart` observing
				// a cancelled task without `callableStarted` under this lock guarantees that this check has
				// not run yet and will fail once it does, i.e. that `call()` will never be invoked.
				if m.FutureTask().IsCancelled() {
					panic(CancellationException{})
				}
				m.callableStarted = true
			}()
			return m.Self().(MessageStreamingTask[T, A]).Call()
		}, func() {
			p := m.getArtifactPromise()
			p.once.Do(func() {
				defer close(p.done)
				defer func() {
					if cause := recover(); cause != nil {
						p.err = rt.AsError(cause)
					}
				}()
				p.value, p.err = m.FutureTask().Value()
			})
		})
	})
}

// Returns true iff this task has been cancelled without its callable ever starting. A positive
// answer is stable: the callable is then guaranteed to never run. Callers may hence take over
// the cancelled task's cleanup duties that the callable would otherwise have performed, such as
// completing the task's message queue (see `JobActor`).
func (m *MessageStreamingTaskBase[T, A]) CancelledBeforeStart() bool {
	m.startSync.Lock()
	defer m.startSync.Unlock()
	return m.FutureTask().IsCancelled() && !m.callableStarted
}
func (m *MessageStreamingTaskBase[T, A]) SetQueueActor(actor ActorRef) {
	if m.queueActor != nil {
		panic(rt.NewIllegalStateException("cannot set queue actor - a queue actor has already been set"))
	}
	m.queueActor = actor
}

// the actor managing this task's message queue; null until `setQueueActor` has been called
func (m *MessageStreamingTaskBase[T, A]) QueueActor() ActorRef { return m.queueActor }

// Sends massage to the attached actor.
//
// The actor receiving this message offers it to a queue. This offering returns a Future,
// which  will eventually indicate whether or not the offer was successful. This method is
// blocking, as it waits for the successful completion of such an offer.
func (m *MessageStreamingTaskBase[T, A]) EnqueueMessage(msg Envelope, logger *logging.Logger) {
	if m.hasEnded {
		panic(rt.NewIllegalStateException("cannot enqueue message - message streaming task's end has already been registered"))
	}
	logger.Trace(fmt.Sprintf("enqueueMessage: %s", rt.Str(msg)))
	// answer is a future that will resolve with the actor's response to the BackendReport request
	answer := m.queueActor.(AskActorRef).Ask(NewBackendReport(msg), 5000*time.Millisecond)
	defer func() {
		if ex := recover(); ex != nil {
			logger.Error(fmt.Sprintf("exception in enqueueMessage occurred: %s", rt.Str(ex)))
			// rethrow exception:
			panic(ex)
		}
	}()
	thread := nativeTaskInterruptState(m.FutureTask())
	value, err := nativeInterruptibleValue(answer, thread)
	if err != nil {
		panic(err)
	}
	// currentOffer is the future that the actor will send in its response (assuming that no timeout occurred requesting it from the actor)
	// currentOffer will resolve when the message is dequeued from the queue
	currentOffer := value.(JobFuture[QueueOfferResult])
	// note that an exception is thrown if the currentOffer future fails, e.g. because the askTimeout occurred
	if _, err = nativeInterruptibleValue(currentOffer, thread); err != nil {
		panic(err)
	}
}

// Notify the queue actor that the task has come to an end
//
// The actor receiving this message will close the queue.
//
// @param success indicates whether or not the task has ended as successfully.
func (m *MessageStreamingTaskBase[T, A]) RegisterTaskEnd(success bool, logger *logging.Logger) {
	if m.hasEnded {
		panic(rt.NewIllegalStateException("cannot register task end - message streaming task's end has already been registered"))
	}
	m.hasEnded = true
	logger.Trace(fmt.Sprintf("registerTaskEnd: %t", success))
	m.queueActor.Tell(NewFinalBackendReport(success))
}

// Java FutureTask and Akka ask boundaries for the pending native runtime.
type FutureTask[T any] interface {
	JobFuture[T]
	IsCancelled() bool
	IsDone() bool
	Cancel(mayInterruptIfRunning bool) bool
	Run()
}
type AskActorRef interface {
	ActorRef
	Ask(msg any, timeout time.Duration) JobFuture[any]
}
type CancellationException struct{}

// Error is Throwable.toString for the exception without a message.
func (CancellationException) Error() string { return "java.util.concurrent.CancellationException" }

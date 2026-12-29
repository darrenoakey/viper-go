// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2020 ETH Zurich.

// Source: ViperServer src/main/scala/viper/server/core/VerificationExecutionContext.scala

package server

import (
	"context"
	"fmt"
	"math"
	"os"
	"runtime"
	"runtime/pprof"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/darrenoakey/viper-go/rt"
)

// The trait VerificationExecutionContext is declared in core_verification_execution_context_boundary.go.

type DefaultVerificationExecutionContextObjT struct{ minNumberOfThreads int }

var DefaultVerificationExecutionContextObj = &DefaultVerificationExecutionContextObjT{
	// at least 3 threads seem to be needed if the actor system is also using the same thread pool. Otherwise, if the actor
	// system is started using its own (default) executor, a different number of thread might be sufficient.
	// actor system with the default executor like `ActorSystem(actorSystemName)`)
	minNumberOfThreads: 3,
}

// MinNumberOfThreads is the minimum number of threads needed for the thread pool in the DefaultVerificationExecutionContext.
func (o *DefaultVerificationExecutionContextObjT) MinNumberOfThreads() int {
	return o.minNumberOfThreads
}

// DefaultVerificationExecutionContext provides a default verification execution context based on a fixed thread pool.
// The actor system is not using that thread pool but is using akka's default executor. (There have been issues starting
// the (default) akka logger in the unit tests because of some blocking behavior of the thread pool when sharing the same
// thread pool.)
// The thread pool uses as many threads as there are processors available (but at least 2). Each started thread
// gets a stack of 128MB.
// The purpose of a verification execution context is that it can be passed to ViperServer and ViperServer will
// use the provided verification execution context whenever an actor or any task requiring a separate thread is
// executed.
type DefaultVerificationExecutionContext struct {
	actorSystemName  string
	threadNamePrefix string
	threadPoolSize   rt.Option[int]
	nThreads         rt.Lazy[int]
	threadStackSize  rt.Lazy[int64]
	service          rt.Lazy[ExecutorService]
	context          rt.Lazy[ExecutorService]
	system           rt.Option[ActorSystem]
}

// NewDefaultVerificationExecutionContext has the original defaults "Actor_System", "thread" and None.
func NewDefaultVerificationExecutionContext(actorSystemName string, threadNamePrefix string, threadPoolSize rt.Option[int]) *DefaultVerificationExecutionContext {
	c := &DefaultVerificationExecutionContext{
		actorSystemName: actorSystemName, threadNamePrefix: threadNamePrefix, threadPoolSize: threadPoolSize,
	}
	c.system = rt.Some[ActorSystem](newNativeActorSystem(actorSystemName))
	return c
}

func (*DefaultVerificationExecutionContext) Is_VerificationExecutionContext() {}

func (c *DefaultVerificationExecutionContext) NThreads() int {
	return c.nThreads.Get(func() int {
		return c.threadPoolSize.GetOrElse(func() int {
			return max(DefaultVerificationExecutionContextObj.MinNumberOfThreads(), runtime.NumCPU())
		})
	})
}
func (c *DefaultVerificationExecutionContext) ThreadStackSize() int64 {
	return c.threadStackSize.Get(func() int64 {
		return 128 * 1024 * 1024 // 128M seems to consistently be recommended by Silicon and Carbon
	})
}

func (c *DefaultVerificationExecutionContext) ExecutorService() ExecutorService {
	return c.service.Get(func() ExecutorService {
		var mCount atomic.Int32
		mCount.Store(1)
		return newNativeFixedThreadPool(c.NThreads(), func(runnable func()) func() {
			threadName := fmt.Sprintf("%s-%d", c.threadNamePrefix, mCount.Add(1)-1)
			return nativeThread(threadName, runnable, c.ThreadStackSize())
		})
	})
}

// getContext is ExecutionContext.fromExecutorService(executorService), which only delegates.
func (c *DefaultVerificationExecutionContext) getContext() ExecutorService {
	return c.context.Get(c.ExecutorService)
}

func (c *DefaultVerificationExecutionContext) Execute(runnable func()) {
	c.getContext().Execute(runnable)
}

func (c *DefaultVerificationExecutionContext) ReportFailure(cause error) {
	c.getContext().ReportFailure(cause)
}

func (c *DefaultVerificationExecutionContext) ActorSystem() ActorSystem {
	if s, ok := c.system.Unpack(); ok {
		return s
	}
	panic(rt.NewIllegalStateException("actor system has been terminated"))
}

func (c *DefaultVerificationExecutionContext) Submit(r func()) RunnableFuture {
	return c.getContext().Submit(r)
}

// Terminate terminates executor and actor system. The original default of timeoutMSec is 1000.
func (c *DefaultVerificationExecutionContext) Terminate(timeoutMSec int64) {
	oldSystem := c.ActorSystem()
	c.system = rt.None[ActorSystem]()
	awaitReady(oldSystem.Terminate(), timeoutMSec)
	c.ExecutorService().Shutdown()
	c.ExecutorService().AwaitTermination(timeoutMSec)
}

// Restart restarts the actor system.
func (c *DefaultVerificationExecutionContext) Restart() UnitFuture {
	// the executor service stays untouched, i.e. only the actor system is restarted
	oldSystem := c.ActorSystem()
	c.system = rt.None[ActorSystem]()
	result := newUnitPromise()
	unitFutureOnComplete(c.Execute, oldSystem.Terminate(), func(failure any) {
		if failure != nil {
			result.tryComplete(rt.AsError(failure))
			return
		}
		_, thrown := rt.Try(func() struct{} {
			// set new actor system:
			c.system = rt.Some[ActorSystem](newNativeActorSystem(c.actorSystemName))
			return struct{}{}
		})
		result.tryComplete(thrown)
	})
	return result
}

// --- java.util.concurrent boundary ---

func newJavaThrowable(name, msg string) *rt.Throwable {
	t := rt.NewThrowable(name, msg)
	return &t
}

// nativeMilliseconds converts like TimeUnit.toNanos, i.e. saturating.
func nativeMilliseconds(ms int64) time.Duration {
	const limit = math.MaxInt64 / int64(time.Millisecond)
	if ms > limit {
		return math.MaxInt64
	}
	if ms < -limit {
		return math.MinInt64
	}
	return time.Duration(ms) * time.Millisecond
}

// awaitReady is Await.ready(f, FiniteDuration(timeoutMSec, MILLISECONDS)). It does not inspect the outcome of f.
func awaitReady(f UnitFuture, timeoutMSec int64) {
	if !awaitDone(f.Done(), timeoutMSec) {
		panic(newJavaThrowable("java.util.concurrent.TimeoutException", fmt.Sprintf("Future timed out after [%d milliseconds]", timeoutMSec)))
	}
}
func awaitDone(done <-chan struct{}, timeoutMSec int64) bool {
	select {
	case <-done:
		return true
	default:
	}
	timer := time.NewTimer(nativeMilliseconds(timeoutMSec))
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// nativeThread is new Thread(null, runnable, name, stackSize). The name becomes a goroutine label.
// The stack size is only a hint in Java too; goroutine stacks grow on demand beyond 128MB.
func nativeThread(name string, runnable func(), _ int64) func() {
	return func() {
		pprof.SetGoroutineLabels(pprof.WithLabels(context.Background(), pprof.Labels("thread", name)))
		runnable()
	}
}

// nativeFixedThreadPool is Executors.newFixedThreadPool: workers are started on demand up to size,
// further tasks wait in an unbounded queue.
type nativeFixedThreadPool struct {
	mu            sync.Mutex
	ready         *sync.Cond
	queue         []func()
	size          int
	workers       int
	threadFactory func(func()) func()
	shutdown      bool
	terminated    chan struct{}
}

func newNativeFixedThreadPool(size int, threadFactory func(func()) func()) *nativeFixedThreadPool {
	if size <= 0 {
		panic(rt.NewIllegalArgumentException(""))
	}
	p := &nativeFixedThreadPool{size: size, threadFactory: threadFactory, terminated: make(chan struct{})}
	p.ready = sync.NewCond(&p.mu)
	return p
}

func (p *nativeFixedThreadPool) worker(first func()) {
	p.runTask(first)
	for {
		p.mu.Lock()
		for len(p.queue) == 0 && !p.shutdown {
			p.ready.Wait()
		}
		if len(p.queue) == 0 {
			p.workers--
			if p.workers == 0 {
				close(p.terminated)
			}
			p.mu.Unlock()
			return
		}
		task := p.queue[0]
		p.queue[0] = nil
		p.queue = p.queue[1:]
		p.mu.Unlock()
		p.runTask(task)
	}
}

// runTask reports an exception escaping a task. Java replaces the thread in that case; the worker just goes on here.
func (p *nativeFixedThreadPool) runTask(task func()) {
	defer func() {
		if cause := recover(); cause != nil {
			p.ReportFailure(rt.AsError(cause))
		}
	}()
	task()
}

func (p *nativeFixedThreadPool) Execute(runnable func()) {
	if runnable == nil {
		panic(newJavaThrowable("java.lang.NullPointerException", ""))
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.shutdown {
		panic(newJavaThrowable("java.util.concurrent.RejectedExecutionException", "executor has been shut down"))
	}
	if p.workers < p.size {
		thread := p.threadFactory(func() { p.worker(runnable) })
		p.workers++
		go thread()
		return
	}
	p.queue = append(p.queue, runnable)
	p.ready.Signal()
}

// ReportFailure is ExecutionContext.defaultReporter.
func (*nativeFixedThreadPool) ReportFailure(cause error) { rt.PrintStackTrace(os.Stderr, cause) }

func (p *nativeFixedThreadPool) Submit(runnable func()) RunnableFuture {
	if runnable == nil {
		panic(newJavaThrowable("java.lang.NullPointerException", ""))
	}
	task := NewNativeFutureTask(func() any { runnable(); return nil }, nil)
	p.Execute(task.Run)
	return nativeRunnableFuture{task}
}

func (p *nativeFixedThreadPool) Shutdown() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.shutdown {
		return
	}
	p.shutdown = true
	if p.workers == 0 {
		close(p.terminated)
	}
	p.ready.Broadcast()
}

func (p *nativeFixedThreadPool) AwaitTermination(timeoutMSec int64) bool {
	return awaitDone(p.terminated, timeoutMSec)
}

type nativeRunnableFuture struct{ FutureTask[any] }

// Value is Future.get.
func (f nativeRunnableFuture) Value() any {
	result, err := f.FutureTask.Value()
	if err != nil {
		panic(err)
	}
	return result
}

type nativeFutureTaskState uint8

const (
	nativeTaskNew nativeFutureTaskState = iota
	nativeTaskSuccess
	nativeTaskFailed
	nativeTaskCancelled
)

// nativeFutureTask is java.util.concurrent.FutureTask; finished is its done() hook.
// Cancel(true) sets the interrupt state of the running task, which blocking code observes cooperatively.
type nativeFutureTask[T any] struct {
	mu        sync.Mutex
	callable  func() T
	finished  func()
	done      chan struct{}
	state     nativeFutureTaskState
	running   bool
	interrupt *nativeVerificationInterrupt
	value     T
	failure   error
}

func NewNativeFutureTask[T any](callable func() T, finished func()) FutureTask[T] {
	return &nativeFutureTask[T]{callable: callable, finished: finished, done: make(chan struct{}), interrupt: newNativeVerificationInterrupt()}
}
func (t *nativeFutureTask[T]) InterruptState() *nativeVerificationInterrupt { return t.interrupt }
func (t *nativeFutureTask[T]) Done() <-chan struct{}                        { return t.done }
func (t *nativeFutureTask[T]) IsCancelled() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state == nativeTaskCancelled
}
func (t *nativeFutureTask[T]) IsDone() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state != nativeTaskNew
}

// Value is FutureTask.get: a failure of the callable is the cause of an ExecutionException.
func (t *nativeFutureTask[T]) Value() (T, error) {
	<-t.done
	var zero T
	switch t.state {
	case nativeTaskSuccess:
		return t.value, nil
	case nativeTaskCancelled:
		return zero, CancellationException{}
	default:
		e := newJavaThrowable("java.util.concurrent.ExecutionException", rt.Str(t.failure))
		e.Cause = t.failure
		return zero, e
	}
}

// complete makes the outcome visible to waiters before it invokes the done() hook.
func (t *nativeFutureTask[T]) complete(state nativeFutureTaskState, value T, failure error) bool {
	t.mu.Lock()
	if t.state != nativeTaskNew {
		t.mu.Unlock()
		return false
	}
	t.state, t.value, t.failure = state, value, failure
	close(t.done)
	t.mu.Unlock()
	if t.finished != nil {
		t.finished()
	}
	return true
}
func (t *nativeFutureTask[T]) Cancel(mayInterruptIfRunning bool) bool {
	t.mu.Lock()
	interrupt := mayInterruptIfRunning && t.state == nativeTaskNew && t.running
	if interrupt {
		t.interrupt.Interrupt()
	}
	t.mu.Unlock()
	var zero T
	return t.complete(nativeTaskCancelled, zero, nil)
}
func (t *nativeFutureTask[T]) Run() {
	t.mu.Lock()
	if t.state != nativeTaskNew || t.running {
		t.mu.Unlock()
		return
	}
	t.running = true
	t.mu.Unlock()
	value, failure := rt.Try(t.callable)
	t.mu.Lock()
	t.running = false
	t.mu.Unlock()
	if failure != nil {
		t.complete(nativeTaskFailed, value, failure)
	} else {
		t.complete(nativeTaskSuccess, value, nil)
	}
}

// --- Akka boundary: ActorSystem, ActorRef, ask ---

// nativeActorSystem is ActorSystem(name) with the default dispatcher; every actor is a child of the user guardian.
type nativeActorSystem struct {
	name       string
	mu         sync.Mutex
	actors     map[string]*nativeActor
	nextName   uint64
	stopping   bool
	active     sync.WaitGroup
	terminated *unitPromise
}

func newNativeActorSystem(name string) *nativeActorSystem {
	valid := name != "" && name[0] != '-' && name[0] != '_'
	for i := 0; i < len(name); i++ {
		c := name[i]
		valid = valid && (nativeIsASCIIAlphanumeric(c) || c == '-' || c == '_')
	}
	if !valid {
		panic(rt.NewIllegalArgumentException(fmt.Sprintf(
			"invalid ActorSystem name [%s], must contain only word characters (i.e. [a-zA-Z0-9] plus non-leading '-' or '_')", name)))
	}
	return &nativeActorSystem{name: name, actors: map[string]*nativeActor{}, terminated: newUnitPromise()}
}
func nativeIsASCIIAlphanumeric(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

// ActorOf assigns a generated name: '$' followed by a base 64 number.
func (s *nativeActorSystem) ActorOf(props ActorProps) ActorRef {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+~"
	s.mu.Lock()
	defer s.mu.Unlock()
	name := "$"
	for n := s.nextName; ; {
		name += string(chars[n&63])
		if n >>= 6; n == 0 {
			break
		}
	}
	s.nextName++
	return s.start(props, name)
}
func (s *nativeActorSystem) ActorOfNamed(props ActorProps, name string) ActorRef {
	if name == "" {
		panic(newJavaThrowable("akka.actor.InvalidActorNameException", "Actor path element must not be empty "))
	}
	for i := 0; i < len(name); i++ {
		if c := name[i]; !nativeIsASCIIAlphanumeric(c) && (i == 0 && c == '$' || !strings.ContainsRune("-_.*$+:@&=,!~';", rune(c))) {
			panic(newJavaThrowable("akka.actor.InvalidActorNameException", fmt.Sprintf(
				"Invalid actor path element [%s], illegal character [%c] at position: %d. Actor paths MUST: not start with `$`, include only ASCII letters and can only contain these special characters: -_.*$+:@&=,!~';.", name, c, i)))
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.actors[name]; exists {
		panic(newJavaThrowable("akka.actor.InvalidActorNameException", fmt.Sprintf("actor name [%s] is not unique!", name)))
	}
	return s.start(props, name)
}

// start is called with s.mu held.
func (s *nativeActorSystem) start(props ActorProps, name string) ActorRef {
	if s.stopping {
		panic(rt.NewIllegalStateException("cannot create children while terminating or terminated"))
	}
	a := &nativeActor{system: s, name: name, props: props}
	s.actors[name] = a
	s.active.Add(1)
	return a
}
func (s *nativeActorSystem) Terminate() UnitFuture {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.stopping {
		s.stopping = true
		for _, a := range s.actors {
			// Execute asynchronously: an actor that is not running removes itself from s.actors.
			go a.stop()
		}
		go func() {
			s.active.Wait()
			s.terminated.tryComplete(nil)
		}()
	}
	return s.terminated
}

type nativeActorMessage struct {
	message any
	sender  ActorRef
}

// nativeActor processes its mailbox in arrival order, one message at a time.
type nativeActor struct {
	system   *nativeActorSystem
	name     string
	props    ActorProps
	mu       sync.Mutex
	mailbox  []nativeActorMessage
	running  bool
	stopping bool
	stopped  bool
	instance Actor // only accessed by the goroutine that set running
}

func (a *nativeActor) String() string {
	return fmt.Sprintf("Actor[akka://%s/user/%s]", a.system.name, a.name)
}
func (a *nativeActor) Self() ActorRef { return a }

func (a *nativeActor) Tell(message any) { a.send(message, nativeDeadLetters{}) }
func (a *nativeActor) send(message any, sender ActorRef) {
	if message == nil {
		panic(newJavaThrowable("akka.actor.InvalidMessageException", "Message is null"))
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopping {
		return // goes to the dead letters
	}
	a.mailbox = append(a.mailbox, nativeActorMessage{message, sender})
	if !a.running {
		a.running = true
		go a.run()
	}
}

// stop lets the actor finish its current message and drops the rest of the mailbox.
func (a *nativeActor) stop() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.stopping {
		return
	}
	a.stopping = true
	a.mailbox = nil
	if !a.running {
		a.running = true
		go a.run()
	}
}
func (a *nativeActor) run() {
	for {
		a.mu.Lock()
		if a.stopping {
			a.stopped = true
			a.mu.Unlock()
			a.system.mu.Lock()
			delete(a.system.actors, a.name)
			a.system.mu.Unlock()
			a.system.active.Done()
			return
		}
		if len(a.mailbox) == 0 {
			a.running = false
			a.mu.Unlock()
			return
		}
		next := a.mailbox[0]
		a.mailbox[0] = nativeActorMessage{}
		a.mailbox = a.mailbox[1:]
		a.mu.Unlock()

		if next.message == any(PoisonPill) {
			a.stop()
			continue
		}
		if a.instance == nil && !a.create() {
			a.stop()
			continue
		}
		if _, thrown := rt.Try(func() bool {
			return a.instance.Receive(nativeActorContext{self: a, sender: next.sender}, next.message)
		}); thrown != nil {
			// The default supervisor strategy restarts the actor on an Exception; the failing message is lost.
			rt.PrintStackTrace(os.Stderr, thrown)
			if !a.create() {
				a.stop()
			}
		}
	}
}

// create instantiates the actor; an ActorInitializationException stops it.
func (a *nativeActor) create() bool {
	instance, thrown := rt.Try(a.props.Create)
	if thrown != nil {
		rt.PrintStackTrace(os.Stderr, thrown)
		return false
	}
	a.instance = instance
	return true
}

// Ask is akka.pattern.ask.
func (a *nativeActor) Ask(message any, timeout time.Duration) JobFuture[any] {
	reply := &nativeAskReply{newJobPromise[any]()}
	a.mu.Lock()
	stopped := a.stopped
	a.mu.Unlock()
	if stopped {
		reply.promise.tryComplete(nil, NewAskTimeoutException(fmt.Sprintf("Recipient [%s] had already been terminated.", a)))
		return reply.promise
	}
	if timeout <= 0 {
		return jobFutureFailed[any](rt.NewIllegalArgumentException(fmt.Sprintf("Timeout length must be positive, question not sent to [%s].", a)))
	}
	timer := time.AfterFunc(timeout, func() {
		reply.promise.tryComplete(nil, NewAskTimeoutException(fmt.Sprintf(
			"Ask timed out on [%s] after [%d ms]. Message of type [%T]. A typical reason for `AskTimeoutException` is that the recipient actor didn't send a reply.",
			a, timeout.Milliseconds(), message)))
	})
	jobFutureOnComplete(onCallingThread, JobFuture[any](reply.promise), func(any, error) { timer.Stop() })
	a.send(message, reply)
	return reply.promise
}

type nativeActorContext struct{ self, sender ActorRef }

func (c nativeActorContext) Self() ActorRef   { return c.self }
func (c nativeActorContext) Sender() ActorRef { return c.sender }

type nativeDeadLetters struct{}

func (nativeDeadLetters) Tell(any) {}

// nativeAskReply is the PromiseActorRef that is the sender of an asked message.
type nativeAskReply struct{ promise *jobPromise[any] }

func (r *nativeAskReply) Tell(message any) {
	if failure, ok := message.(*StatusFailure); ok {
		r.promise.tryComplete(nil, failure.Cause())
		return
	}
	r.promise.tryComplete(message, nil)
}

// --- Akka boundary: Source.queue with OverflowStrategy.backpressure and Sink.asPublisher(false) ---

type nativeQueueOfferResult struct{ name string }

func (*nativeQueueOfferResult) Is_QueueOfferResult() {}
func (r *nativeQueueOfferResult) String() string     { return r.name }

var (
	nativeOfferEnqueued    = &nativeQueueOfferResult{"Enqueued"}
	nativeOfferDropped     = &nativeQueueOfferResult{"Dropped"}
	nativeOfferQueueClosed = &nativeQueueOfferResult{"QueueClosed"}
)

func (*nativeActorSystem) RunSourceQueue(bufferSize int) (SourceQueueWithComplete[Envelope], Publisher[Envelope]) {
	q := &nativeSourceQueue{capacity: bufferSize, completion: newUnitPromise()}
	q.changed = sync.NewCond(&q.mu)
	return q, q
}

// nativeSourceQueue is both ends of the stream. With a full buffer, one offer may wait for a free slot.
type nativeSourceQueue struct {
	mu         sync.Mutex
	changed    *sync.Cond
	capacity   int
	buffer     []Envelope
	pending    rt.Option[rt.Tuple2[Envelope, *jobPromise[QueueOfferResult]]]
	demand     int64
	completing bool
	closed     bool // no more elements will be delivered
	cancelled  bool
	failure    error // reported to the subscriber instead of its completion
	subscribed bool
	completion *unitPromise
}

func (q *nativeSourceQueue) Offer(envelope Envelope) JobFuture[QueueOfferResult] {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return jobFutureFailed[QueueOfferResult](newJavaThrowable("akka.stream.StreamDetachedException", "Stream is terminated. Materialized value is detached."))
	}
	if q.completing {
		return jobFutureSuccessful[QueueOfferResult](nativeOfferDropped)
	}
	if len(q.buffer) < q.capacity {
		q.buffer = append(q.buffer, envelope)
		q.changed.Broadcast()
		return jobFutureSuccessful[QueueOfferResult](nativeOfferEnqueued)
	}
	if q.pending.IsDefined() {
		return jobFutureFailed[QueueOfferResult](rt.NewIllegalStateException(
			"Too many concurrent offers. Specified maximum is 1. You have to wait for one previous future to be resolved to send another request"))
	}
	promise := newJobPromise[QueueOfferResult]()
	q.pending = rt.Some(rt.T2(envelope, promise))
	return promise
}
func (q *nativeSourceQueue) Complete() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.completing = true
	q.closeIfDrained()
}
func (q *nativeSourceQueue) WatchCompletion() UnitFuture { return q.completion }

func (q *nativeSourceQueue) closeIfDrained() {
	if q.completing && len(q.buffer) == 0 && q.pending.IsEmpty() {
		q.close(nil)
	}
}

// close ends the stream. The queue itself completes normally even if the subscriber gets a failure.
func (q *nativeSourceQueue) close(failure error) {
	if q.closed {
		return
	}
	q.closed, q.failure, q.buffer = true, failure, nil
	if pending, ok := q.pending.Unpack(); ok {
		pending.F2.tryComplete(nativeOfferQueueClosed, nil)
		q.pending = rt.None[rt.Tuple2[Envelope, *jobPromise[QueueOfferResult]]]()
	}
	q.completion.tryComplete(nil)
	q.changed.Broadcast()
}

func (q *nativeSourceQueue) Subscribe(subscriber Subscriber[Envelope]) {
	q.mu.Lock()
	second := q.subscribed
	q.subscribed = true
	q.mu.Unlock()
	if second {
		subscriber.OnSubscribe(nativeCancelledSubscription{})
		subscriber.OnError(rt.NewIllegalStateException("ActorOutputBoundary only supports one subscriber (which is allowed, see reactive-streams specification, rule 1.12)"))
		return
	}
	subscriber.OnSubscribe(nativeQueueSubscription{q})
	go q.deliver(subscriber)
}

// deliver hands over elements on demand, followed by the termination signal.
func (q *nativeSourceQueue) deliver(subscriber Subscriber[Envelope]) {
	for {
		q.mu.Lock()
		for !q.closed && (q.demand == 0 || len(q.buffer) == 0) {
			q.changed.Wait()
		}
		if q.closed {
			cancelled, failure := q.cancelled, q.failure
			q.mu.Unlock()
			if cancelled {
				return
			}
			if failure != nil {
				subscriber.OnError(failure)
			} else {
				subscriber.OnComplete()
			}
			return
		}
		next := q.buffer[0]
		q.buffer[0] = nil
		q.buffer = q.buffer[1:]
		if q.demand != math.MaxInt64 {
			q.demand--
		}
		if pending, ok := q.pending.Unpack(); ok {
			q.buffer = append(q.buffer, pending.F1)
			q.pending = rt.None[rt.Tuple2[Envelope, *jobPromise[QueueOfferResult]]]()
			pending.F2.tryComplete(nativeOfferEnqueued, nil)
		}
		q.closeIfDrained()
		q.mu.Unlock()
		subscriber.OnNext(next)
	}
}

type nativeQueueSubscription struct{ queue *nativeSourceQueue }

func (s nativeQueueSubscription) Request(n int64) {
	q := s.queue
	q.mu.Lock()
	defer q.mu.Unlock()
	if n <= 0 {
		q.close(rt.NewIllegalArgumentException("The number of requested elements must be > 0 (see reactive-streams specification, rule 3.9)"))
		return
	}
	if n > math.MaxInt64-q.demand {
		q.demand = math.MaxInt64
	} else {
		q.demand += n
	}
	q.changed.Broadcast()
}
func (s nativeQueueSubscription) Cancel() {
	q := s.queue
	q.mu.Lock()
	defer q.mu.Unlock()
	q.cancelled = true
	q.close(nil)
}

type nativeCancelledSubscription struct{}

func (nativeCancelledSubscription) Request(int64) {}
func (nativeCancelledSubscription) Cancel()       {}

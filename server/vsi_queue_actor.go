// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2020 ETH Zurich.

// Source: ViperServer src/main/scala/viper/server/vsi/QueueActor.scala

package server

// --- Actor: MessageActor ---

type QueueActorObjT struct{ _ byte }

var QueueActorObj = &QueueActorObjT{}

func (*QueueActorObjT) Props(queue SourceQueueWithComplete[Envelope]) ActorProps {
	return ActorProps{Create: func() Actor { return NewQueueActor(queue) }}
}

type QueueActor struct {
	queue SourceQueueWithComplete[Envelope]
}

func NewQueueActor(queue SourceQueueWithComplete[Envelope]) *QueueActor {
	return &QueueActor{queue: queue}
}

func (a *QueueActor) Receive(ctx ActorContext, msg any) bool {
	switch m := msg.(type) {
	case *BackendReport:
		offerStatus := a.queue.Offer(m.Msg())
		ctx.Sender().Tell(offerStatus)
	case *FinalBackendReport:
		a.queue.Complete()
		ctx.Self().Tell(PoisonPill)
	default:
	}
	return true
}

// Narrow actor and stream contracts required by the original queue code.
// The corresponding native Akka runtime binding is separate.
type Actor interface{ Receive(ActorContext, any) bool }
type ActorRef interface{ Tell(any) }
type ActorContext interface {
	Sender() ActorRef
	Self() ActorRef
}
type ActorProps struct{ Create func() Actor }
type poisonPillT struct{ _ byte }

var PoisonPill = &poisonPillT{}

type SourceQueueWithComplete[T any] interface {
	Offer(T) JobFuture[QueueOfferResult]
	Complete()
}
type QueueOfferResult interface{ Is_QueueOfferResult() }
type Publisher[T any] interface{ Subscribe(Subscriber[T]) }
type Subscriber[T any] interface {
	OnSubscribe(Subscription)
	OnNext(T)
	OnError(error)
	OnComplete()
}
type Subscription interface {
	Request(int64)
	Cancel()
}

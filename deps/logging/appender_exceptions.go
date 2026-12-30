// SPDX-License-Identifier: EPL-1.0
// Copyright (C) 1999-2015, QOS.ch. All rights reserved.
// Go port of the parts Viper uses, changed from the original: ch.qos.logback:logback-core:1.2.3.
// See THIRD_PARTY.md and licenses/.

// Source: scoped Logback core 1.2.3 UnsynchronizedAppenderBase.doAppend.

package logging

import (
	"runtime"

	"github.com/darrenoakey/viper-go/rt"
)

// WithDispatchExceptionStatus is the catch (Exception) branch for an unnamed
// client appender. It does not implement Logback's thread-local reentry guard.
func (a *AppenderBase) WithDispatchExceptionStatus(origin any, originName string, dispatch func()) {
	defer func() {
		value := recover()
		if value == nil {
			return
		}
		cause, ok := appenderException(value)
		if !ok {
			panic(value)
		}
		a.recordDispatchException(origin, originName, cause)
	}()
	dispatch()
}

// Go errors raised explicitly and known translated Exception types can be
// recorded. A bare translated Throwable does not encode JVM class membership.
func appenderException(value any) (error, bool) {
	err, ok := value.(error)
	if !ok {
		return nil, false
	}
	switch err.(type) {
	case *rt.Exception, *rt.RuntimeException, *rt.IllegalArgumentException,
		*rt.IllegalStateException, *rt.ClassCastException, *rt.NoSuchElementException,
		*rt.IOException:
		return err, true
	case runtime.Error, interface{ GetMessage() string }:
		return nil, false
	default:
		return err, true
	}
}

func (a *AppenderBase) recordDispatchException(origin any, originName string, cause error) {
	s := &a.dispatchStatus
	s.mu.Lock()
	if s.appendErrors == 3 {
		s.mu.Unlock()
		return
	}
	s.appendErrors++
	s.mu.Unlock()
	status := newAppenderStatus(StatusError, "Appender [null] failed to append.", origin, originName)
	status.throwable = cause
	a.publishDispatchStatus(status)
}

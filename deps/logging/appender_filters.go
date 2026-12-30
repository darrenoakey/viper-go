// SPDX-License-Identifier: EPL-1.0
// Copyright (C) 1999-2015, QOS.ch. All rights reserved.
// Go port of the parts Viper uses, changed from the original: ch.qos.logback:logback-core:1.2.3.
// See THIRD_PARTY.md and licenses/.

// Source: scoped Logback core 1.2.3 FilterAttachableImpl boundary.

package logging

import (
	"fmt"
	"slices"
	"sync"
)

// FilterReply is the outcome of one appender filter. The values are Logback's
// enum order: deny, neutral, accept.
type FilterReply uint8

const (
	FilterDeny FilterReply = iota
	FilterNeutral
	FilterAccept
)

// Filter makes an appender-local decision for an already admitted log event.
// Any filter-specific lifecycle checks belong in its Decide method.
type Filter interface {
	Decide(*LoggingEvent) FilterReply
}

type appenderFilters struct {
	mu   sync.Mutex
	list []Filter
}

// AddFilter puts a new entry at the end of this appender's chain. Unlike
// appender attachment, adding the same filter twice is not deduplicated.
func (a *AppenderBase) AddFilter(filter Filter) {
	a.filters.mu.Lock()
	defer a.filters.mu.Unlock()
	a.filters.list = append(a.filters.list, filter)
}

// ClearAllFilters removes the chain for subsequent dispatches.
func (a *AppenderBase) ClearAllFilters() {
	a.filters.mu.Lock()
	defer a.filters.mu.Unlock()
	a.filters.list = nil
}

// GetCopyOfAttachedFiltersList returns an independent, ordered list snapshot.
func (a *AppenderBase) GetCopyOfAttachedFiltersList() []Filter {
	a.filters.mu.Lock()
	defer a.filters.mu.Unlock()
	return slices.Clone(a.filters.list)
}

// GetFilterChainDecision returns the first ACCEPT or DENY, or NEUTRAL when
// no filter decides. Callbacks run after the list lock has been released.
func (a *AppenderBase) GetFilterChainDecision(event *LoggingEvent) FilterReply {
	return filterChainDecision(a.GetCopyOfAttachedFiltersList(), event)
}

func filterChainDecision(filters []Filter, event *LoggingEvent) FilterReply {
	for _, filter := range filters {
		reply := filter.Decide(event)
		if reply == FilterDeny || reply == FilterAccept {
			return reply
		}
	}
	return FilterNeutral
}

type appenderDispatchStatus struct {
	mu              sync.Mutex
	stoppedWarnings int
	appendErrors    int
	noContextWarned bool
}

// CheckStartedForDispatch is the stopped branch of Logback's doAppend for an
// unnamed client appender. Its first three stopped attempts produce statuses.
func (a *AppenderBase) CheckStartedForDispatch(origin any, originName string) bool {
	if a.IsStarted() {
		return true
	}
	s := &a.dispatchStatus
	s.mu.Lock()
	if s.stoppedWarnings == 3 {
		s.mu.Unlock()
		return false
	}
	s.stoppedWarnings++
	s.mu.Unlock()
	a.publishDispatchStatus(newAppenderStatus(StatusWarn, "Attempted to append to non started appender [null].", origin, originName))
	return false
}

func (a *AppenderBase) publishDispatchStatus(status *Status) {
	ctx := a.GetContext()
	if ctx != nil {
		ctx.GetStatusManager().add(status)
		return
	}
	s := &a.dispatchStatus
	s.mu.Lock()
	warn := !s.noContextWarned
	s.noContextWarned = true
	s.mu.Unlock()
	if warn {
		fmt.Println("LOGBACK: No context given for " + status.originName)
	}
}

// appendWithFilters checks an explicit appender dispatch gate before filters.
// Other appenders retain the existing empty-chain and lifecycle behavior.
func appendWithFilters(a Appender, event *LoggingEvent) {
	if client, ok := a.(interface{ LogbackDispatchWithExceptionStatus(func()) }); ok {
		client.LogbackDispatchWithExceptionStatus(func() { appendFiltered(a, event) })
		return
	}
	appendFiltered(a, event)
}

func appendFiltered(a Appender, event *LoggingEvent) {
	gate, gated := a.(interface{ AdmitLogbackDispatch() bool })
	if gated && !gate.AdmitLogbackDispatch() {
		return
	}
	if filtered, ok := a.(interface {
		IsStarted() bool
		GetCopyOfAttachedFiltersList() []Filter
	}); ok {
		filters := filtered.GetCopyOfAttachedFiltersList()
		if len(filters) != 0 && ((!gated && !filtered.IsStarted()) || filterChainDecision(filters, event) == FilterDeny) {
			return
		}
	}
	a.Append(event)
}

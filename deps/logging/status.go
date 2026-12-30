// SPDX-License-Identifier: EPL-1.0
// Copyright (C) 1999-2015, QOS.ch. All rights reserved.
// Go port of the parts Viper uses, changed from the original: ch.qos.logback:logback-core:1.2.3.
// See THIRD_PARTY.md and licenses/.

// Source: scoped Logback core 1.2.3 status boundary for Viper's console appender.

package logging

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// StatusLevel is an internal Logback status severity, not a logger event level.
type StatusLevel int

const (
	StatusInfo StatusLevel = iota
	StatusWarn
	StatusError
)

// Status is one appender configuration status and its optional child statuses.
type Status struct {
	level      StatusLevel
	message    string
	origin     any
	originName string
	throwable  error
	date       int64
	children   []*Status
}

func newConsoleStatus(level StatusLevel, message string, origin *ConsoleAppender) *Status {
	return newAppenderStatus(level, message, origin, "ch.qos.logback.core.ConsoleAppender[null]")
}

func newAppenderStatus(level StatusLevel, message string, origin any, originName string) *Status {
	return &Status{level: level, message: message, origin: origin, originName: originName, date: time.Now().UnixMilli()}
}

func (s *Status) Level() StatusLevel  { return s.level }
func (s *Status) Message() string     { return s.message }
func (s *Status) Origin() any         { return s.origin }
func (s *Status) Throwable() error    { return s.throwable }
func (s *Status) Date() int64         { return s.date }
func (s *Status) Children() []*Status { return slices.Clone(s.children) }

// EffectiveLevel is the highest severity of this status and all its children.
func (s *Status) EffectiveLevel() StatusLevel {
	level := s.level
	for _, child := range s.children {
		level = max(level, child.EffectiveLevel())
	}
	return level
}

// String renders the Logback status line without its time or tree prefix.
func (s *Status) String() string {
	var level string
	switch s.EffectiveLevel() {
	case StatusInfo:
		level = "INFO"
	case StatusWarn:
		level = "WARN"
	case StatusError:
		level = "ERROR"
	}
	if s.origin != nil {
		level += " in " + s.originName + " -"
	}
	line := level + " " + s.message
	if s.throwable != nil {
		line += " " + s.throwable.Error()
	}
	return line
}

const statusWindow = 150

// StatusManager retains the first 150 and latest 150 top-level statuses.
// Its zero value is ready to use. It never sends logger events.
type StatusManager struct {
	mu        sync.Mutex
	count     int
	level     StatusLevel
	header    []*Status
	tail      []*Status
	tailStart int
	listeners []func(*Status)
}

// AddListener registers a status callback. Each addition uses the listener
// list as it stood when that status was submitted.
func (m *StatusManager) AddListener(listener func(*Status)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listeners = append(m.listeners, listener)
}

func (m *StatusManager) add(status *Status) {
	m.mu.Lock()
	listeners := slices.Clone(m.listeners)
	m.mu.Unlock()
	for _, listener := range listeners {
		listener(status)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.count++
	m.level = max(m.level, status.Level())
	switch {
	case len(m.header) < statusWindow:
		m.header = append(m.header, status)
	case len(m.tail) < statusWindow:
		m.tail = append(m.tail, status)
	default:
		m.tail[m.tailStart] = status
		m.tailStart = (m.tailStart + 1) % statusWindow
	}
}

// Count returns the number of submitted top-level statuses, including evictions.
func (m *StatusManager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.count
}

// Level returns the highest submitted top-level severity.
func (m *StatusManager) Level() StatusLevel {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.level
}

// Statuses returns a snapshot of the retained statuses in storage order.
func (m *StatusManager) Statuses() []*Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]*Status, 0, len(m.header)+len(m.tail))
	out = append(out, m.header...)
	out = append(out, m.tail[m.tailStart:]...)
	return append(out, m.tail[:m.tailStart]...)
}

// RenderStatuses returns the text StatusPrinter prints for retained appender
// statuses at or after thresholdMillis. It does not emit a logger event or write
// to a stream. The final line separator is the one added by println.
func (m *StatusManager) RenderStatuses(thresholdMillis int64) string {
	lineEnd := "\n"
	if runtime.GOOS == "windows" {
		lineEnd = "\r\n"
	}
	var out strings.Builder
	for _, status := range m.Statuses() {
		if status.Date() >= thresholdMillis {
			renderStatus(&out, status, "", lineEnd)
		}
	}
	out.WriteString(lineEnd)
	return out.String()
}

func renderStatus(out *strings.Builder, status *Status, indent, lineEnd string) {
	out.WriteString(time.UnixMilli(status.Date()).Local().Format("15:04:05,000"))
	out.WriteByte(' ')
	out.WriteString(indent)
	if len(status.children) != 0 {
		out.WriteString("+ ")
	} else {
		out.WriteString("|-")
	}
	out.WriteString(status.String())
	out.WriteString(lineEnd)
	if status.throwable != nil {
		renderStatusThrowable(out, status.throwable, lineEnd)
	}
	for _, child := range status.children {
		renderStatus(out, child, indent+"  ", lineEnd)
	}
}

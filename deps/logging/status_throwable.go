// SPDX-License-Identifier: EPL-1.0
// Copyright (C) 1999-2015, QOS.ch. All rights reserved.
// Go port of the parts Viper uses, changed from the original: ch.qos.logback:logback-core:1.2.3.
// See THIRD_PARTY.md and licenses/.

// Source: scoped Logback core 1.2.3 ThrowableToStringArray and StatusPrinter.

package logging

import (
	"errors"
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const statusCausePrefix = "Caused by: "

// renderStatusThrowable uses frames captured on the actual error. In
// particular, it must not acquire frames from the goroutine rendering it.
func renderStatusThrowable(out *strings.Builder, cause error, lineEnd string) {
	var parent []string
	prefix := ""
	seen := make(map[error]struct{})
	for cause != nil {
		if reflect.ValueOf(cause).Comparable() {
			if _, already := seen[cause]; already {
				return
			}
			seen[cause] = struct{}{}
		}
		var frames []string
		if traced, ok := cause.(interface{ StackTrace() []string }); ok {
			frames = traced.StackTrace()
		}
		writeStatusThrowableLine(out, prefix+cause.Error(), lineEnd)
		common := commonStatusFrames(frames, parent)
		for _, frame := range frames[:len(frames)-common] {
			writeStatusThrowableLine(out, "\tat "+frame, lineEnd)
		}
		if common != 0 {
			writeStatusThrowableLine(out, "\t... "+strconv.Itoa(common)+" common frames omitted", lineEnd)
		}
		parent = frames
		prefix = statusCausePrefix
		cause = errors.Unwrap(cause)
	}
}

func commonStatusFrames(frames, parent []string) int {
	common := 0
	for common < min(len(frames), len(parent)) && frames[len(frames)-1-common] == parent[len(parent)-1-common] {
		common++
	}
	return common
}

func writeStatusThrowableLine(out *strings.Builder, line, lineEnd string) {
	first, _ := utf8.DecodeRuneInString(line)
	switch {
	case strings.HasPrefix(line, statusCausePrefix):
	case first <= 0xffff && unicode.IsDigit(first):
		out.WriteString("\t... ")
	default:
		// In 1.2.3 this also prefixes the converted frame/omission lines,
		// which already begin with a tab. Do not normalize the two layers.
		out.WriteString("\tat ")
	}
	out.WriteString(line)
	out.WriteString(lineEnd)
}

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/plugin/standard/termination/TerminationErrors.scala

package silver

/*
  All Errors and Reasons concerning termination checks
  and factories for such reasons.
*/

// AbstractTerminationError is the error for all termination related failed assertions.
type AbstractTerminationError interface {
	ExtensionAbstractVerificationError
	Is_AbstractTerminationError()
}

type AbstractTerminationErrorBase struct{ AbstractVerificationErrorBase }

func (*AbstractTerminationErrorBase) Is_AbstractTerminationError()           {}
func (*AbstractTerminationErrorBase) Is_ExtensionAbstractVerificationError() {}
func (*AbstractTerminationErrorBase) Is_ErrorMessage()                       {}
func (b *AbstractTerminationErrorBase) IsExpected() bool {
	return errorMessageIsExpected(b.Self().(ErrorMessage))
}
func (*AbstractTerminationErrorBase) Id() string { return "termination.failed" }

type TerminationErrorReason interface {
	ExtensionAbstractErrorReason
	Is_TerminationErrorReason()
}

type TerminationErrorReasonBase struct{ AbstractErrorReasonBase }

func (*TerminationErrorReasonBase) Is_TerminationErrorReason()       {}
func (*TerminationErrorReasonBase) Is_ExtensionAbstractErrorReason() {}
func (*TerminationErrorReasonBase) Is_ErrorReason()                  {}
func (*TerminationErrorReasonBase) Is_ErrorMessage()                 {}
func (b *TerminationErrorReasonBase) IsExpected() bool {
	return errorMessageIsExpected(b.Self().(ErrorMessage))
}

type FunctionTerminationError struct {
	AbstractTerminationErrorBase
	offendingNode ErrorNode
	reason        ErrorReason
	cached        bool
}

func NewFunctionTerminationError(offendingNode ErrorNode, reason ErrorReason, cached bool) *FunctionTerminationError {
	x := &FunctionTerminationError{offendingNode: offendingNode, reason: reason, cached: cached}
	x.InitSelf(x)
	return x
}
// NewFunctionTerminationErrorDefault applies the original cached=false argument default.
func NewFunctionTerminationErrorDefault(offendingNode ErrorNode, reason ErrorReason) *FunctionTerminationError {
	return NewFunctionTerminationError(offendingNode, reason, false)
}

func (x *FunctionTerminationError) OffendingNode() ErrorNode { return x.offendingNode }
func (x *FunctionTerminationError) Reason() ErrorReason      { return x.reason }
func (x *FunctionTerminationError) Cached() bool             { return x.cached }
func (*FunctionTerminationError) Text() string               { return "Function might not terminate." }
func (x *FunctionTerminationError) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewFunctionTerminationError(x.offendingNode, x.reason, x.cached)
}
// WithNodeDefault applies the original this.offendingNode argument default.
func (x *FunctionTerminationError) WithNodeDefault() ErrorMessage {
	return x.WithNode(x.offendingNode)
}
func (x *FunctionTerminationError) WithReason(r ErrorReason) AbstractVerificationError {
	return NewFunctionTerminationError(x.offendingNode, r, x.cached)
}
func (*FunctionTerminationError) ProductPrefix() string { return "FunctionTerminationError" }
func (x *FunctionTerminationError) ProductElements() []any {
	return []any{x.offendingNode, x.reason, x.cached}
}

type MethodTerminationError struct {
	AbstractTerminationErrorBase
	offendingNode ErrorNode
	reason        ErrorReason
	cached        bool
}

func NewMethodTerminationError(offendingNode ErrorNode, reason ErrorReason, cached bool) *MethodTerminationError {
	x := &MethodTerminationError{offendingNode: offendingNode, reason: reason, cached: cached}
	x.InitSelf(x)
	return x
}
// NewMethodTerminationErrorDefault applies the original cached=false argument default.
func NewMethodTerminationErrorDefault(offendingNode ErrorNode, reason ErrorReason) *MethodTerminationError {
	return NewMethodTerminationError(offendingNode, reason, false)
}

func (x *MethodTerminationError) OffendingNode() ErrorNode { return x.offendingNode }
func (x *MethodTerminationError) Reason() ErrorReason      { return x.reason }
func (x *MethodTerminationError) Cached() bool             { return x.cached }
func (*MethodTerminationError) Text() string               { return "Method might not terminate." }
func (x *MethodTerminationError) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewMethodTerminationError(x.offendingNode, x.reason, x.cached)
}
// WithNodeDefault applies the original this.offendingNode argument default.
func (x *MethodTerminationError) WithNodeDefault() ErrorMessage {
	return x.WithNode(x.offendingNode)
}
func (x *MethodTerminationError) WithReason(r ErrorReason) AbstractVerificationError {
	return NewMethodTerminationError(x.offendingNode, r, x.cached)
}
func (*MethodTerminationError) ProductPrefix() string { return "MethodTerminationError" }
func (x *MethodTerminationError) ProductElements() []any {
	return []any{x.offendingNode, x.reason, x.cached}
}

type LoopTerminationError struct {
	AbstractTerminationErrorBase
	offendingNode ErrorNode
	reason        ErrorReason
	cached        bool
}

func NewLoopTerminationError(offendingNode ErrorNode, reason ErrorReason, cached bool) *LoopTerminationError {
	x := &LoopTerminationError{offendingNode: offendingNode, reason: reason, cached: cached}
	x.InitSelf(x)
	return x
}
// NewLoopTerminationErrorDefault applies the original cached=false argument default.
func NewLoopTerminationErrorDefault(offendingNode ErrorNode, reason ErrorReason) *LoopTerminationError {
	return NewLoopTerminationError(offendingNode, reason, false)
}

func (x *LoopTerminationError) OffendingNode() ErrorNode { return x.offendingNode }
func (x *LoopTerminationError) Reason() ErrorReason      { return x.reason }
func (x *LoopTerminationError) Cached() bool             { return x.cached }
func (*LoopTerminationError) Text() string               { return "Loop might not terminate." }
func (x *LoopTerminationError) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewLoopTerminationError(x.offendingNode, x.reason, x.cached)
}
// WithNodeDefault applies the original this.offendingNode argument default.
func (x *LoopTerminationError) WithNodeDefault() ErrorMessage {
	return x.WithNode(x.offendingNode)
}
func (x *LoopTerminationError) WithReason(r ErrorReason) AbstractVerificationError {
	return NewLoopTerminationError(x.offendingNode, r, x.cached)
}
func (*LoopTerminationError) ProductPrefix() string { return "LoopTerminationError" }
func (x *LoopTerminationError) ProductElements() []any {
	return []any{x.offendingNode, x.reason, x.cached}
}

/*
 Reasons for all termination related failed assertions.
*/

type TerminationConditionFalse struct {
	TerminationErrorReasonBase
	offendingNode ErrorNode
}

func NewTerminationConditionFalse(offendingNode ErrorNode) *TerminationConditionFalse {
	x := &TerminationConditionFalse{offendingNode: offendingNode}
	x.InitSelf(x)
	return x
}
func (*TerminationConditionFalse) Id() string { return "termination.condition.false" }
func (*TerminationConditionFalse) ReadableMessage() string {
	return "Required termination condition might not hold."
}
func (x *TerminationConditionFalse) OffendingNode() ErrorNode { return x.offendingNode }
func (*TerminationConditionFalse) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewTerminationConditionFalse(offendingNode)
}
func (*TerminationConditionFalse) ProductPrefix() string    { return "TerminationConditionFalse" }
func (x *TerminationConditionFalse) ProductElements() []any { return []any{x.offendingNode} }

type TupleConditionFalse struct {
	TerminationErrorReasonBase
	offendingNode ErrorNode
}

func NewTupleConditionFalse(offendingNode ErrorNode) *TupleConditionFalse {
	x := &TupleConditionFalse{offendingNode: offendingNode}
	x.InitSelf(x)
	return x
}
func (*TupleConditionFalse) Id() string { return "tuple.condition.false" }
func (*TupleConditionFalse) ReadableMessage() string {
	return "Required tuple condition might not hold."
}
func (x *TupleConditionFalse) OffendingNode() ErrorNode { return x.offendingNode }
func (*TupleConditionFalse) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewTupleConditionFalse(offendingNode)
}
func (*TupleConditionFalse) ProductPrefix() string    { return "TupleConditionFalse" }
func (x *TupleConditionFalse) ProductElements() []any { return []any{x.offendingNode} }

type TupleSimpleFalse struct {
	TerminationErrorReasonBase
	offendingNode ErrorNode
}

func NewTupleSimpleFalse(offendingNode ErrorNode) *TupleSimpleFalse {
	x := &TupleSimpleFalse{offendingNode: offendingNode}
	x.InitSelf(x)
	return x
}
func (*TupleSimpleFalse) Id() string { return "tuple.false" }
func (*TupleSimpleFalse) ReadableMessage() string {
	return "Termination measure might not decrease or might not be bounded."
}
func (x *TupleSimpleFalse) OffendingNode() ErrorNode { return x.offendingNode }
func (*TupleSimpleFalse) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewTupleSimpleFalse(offendingNode)
}
func (*TupleSimpleFalse) ProductPrefix() string    { return "TupleSimpleFalse" }
func (x *TupleSimpleFalse) ProductElements() []any { return []any{x.offendingNode} }

type TupleDecreasesFalse struct {
	TerminationErrorReasonBase
	offendingNode ErrorNode
}

func NewTupleDecreasesFalse(offendingNode ErrorNode) *TupleDecreasesFalse {
	x := &TupleDecreasesFalse{offendingNode: offendingNode}
	x.InitSelf(x)
	return x
}
func (*TupleDecreasesFalse) Id() string { return "tuple.false" }
func (*TupleDecreasesFalse) ReadableMessage() string {
	return "Termination measure might not decrease."
}
func (x *TupleDecreasesFalse) OffendingNode() ErrorNode { return x.offendingNode }
func (*TupleDecreasesFalse) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewTupleDecreasesFalse(offendingNode)
}
func (*TupleDecreasesFalse) ProductPrefix() string    { return "TupleDecreasesFalse" }
func (x *TupleDecreasesFalse) ProductElements() []any { return []any{x.offendingNode} }

type TupleBoundedFalse struct {
	TerminationErrorReasonBase
	offendingNode ErrorNode
}

func NewTupleBoundedFalse(offendingNode ErrorNode) *TupleBoundedFalse {
	x := &TupleBoundedFalse{offendingNode: offendingNode}
	x.InitSelf(x)
	return x
}
func (*TupleBoundedFalse) Id() string                 { return "tuple.false" }
func (*TupleBoundedFalse) ReadableMessage() string    { return "Termination measure might not bounded." }
func (x *TupleBoundedFalse) OffendingNode() ErrorNode { return x.offendingNode }
func (*TupleBoundedFalse) WithNode(offendingNode ErrorNode) ErrorMessage {
	return NewTupleBoundedFalse(offendingNode)
}
func (*TupleBoundedFalse) ProductPrefix() string    { return "TupleBoundedFalse" }
func (x *TupleBoundedFalse) ProductElements() []any { return []any{x.offendingNode} }

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2026 ETH Zurich.

// Source: Silicon src/main/scala/debugger/package.scala

package silicon

// AnyDebugNode is DebugNode[_]. The self type parameters of the debug node traits have no Go form.
type AnyDebugNode = DebugNode

// These are constructors which are used in decider.assume, where terms are later attached to DebugAssumptions
type (
	PreDebugAssumption = func(Term) DebugAssumptionNode
	PreDebugGroup      = func(*InsertionOrderedSet[AnyDebugNode]) DebugGroupNode
)

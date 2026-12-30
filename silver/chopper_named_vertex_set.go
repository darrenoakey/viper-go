// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Source boundary: pinned Chopper.scala, ViperGraphs.setOfIdsToProgram.
// This adapter covers named vertices, Always, and scoped domain keys.

package silver

import "github.com/darrenoakey/viper-go/rt"

func chopperProjectVertices(ids rt.Set[int], toVertex func(int) Vertex) rt.Set[Vertex] {
	ordered, exact := rt.ScalaIntSetMapNamedCases(ids, func(id int) (Vertex, rt.ScalaNamedCaseKey, bool) {
		v := toVertex(id)
		key, ok := chopperNamedVertexKey(v)
		return v, key, ok
	})
	if !exact {
		// Preserve the prior adapter for a source outside this closed family;
		// do not partially reorder the vertices around unmodeled keys.
		return ids.Map(toVertex)
	}
	// Vertices_Inverse reads ToSeq on entry. Replay the pinned order into
	// that existing view; do not change the later collect/group factories.
	return rt.SetOf(ordered...)
}

func chopperNamedVertexKey(v Vertex) (rt.ScalaNamedCaseKey, bool) {
	var class, name string
	switch x := v.(type) {
	case *MethodSpec:
		class, name = "MethodSpec", x.methodName
	case *Vertices_Method:
		class, name = "Method", x.methodName
	case *FunctionSpec:
		class, name = "FunctionSpec", x.functionName
	case *Vertices_Function:
		class, name = "Function", x.functionName
	case *PredicateSig:
		class, name = "PredicateSig", x.predicateName
	case *PredicateBody:
		class, name = "PredicateBody", x.predicateName
	case *Vertices_Field:
		class, name = "Field", x.fieldName
	case *DomainFunction:
		class, name = "DomainFunction", x.funcName
	case *Vertices_DomainType:
		return chopperDomainTypeVertexKey(x.v)
	case *Vertices_DomainAxiom:
		if key, ok := chopperGeneratedTerminationAxiomKey(x); ok {
			return key, true
		}
		if key, ok := chopperScalarTerminationAxiomKey(x); ok {
			return key, true
		}
		return chopperLiteralDomainAxiomKey(x)
	case *AlwaysT:
		return rt.ScalaNamedCaseKey{Class: "Always"}, true
	default:
		return rt.ScalaNamedCaseKey{}, false
	}
	return rt.ScalaNamedCaseKey{Class: class, Name: rt.Some(name)}, true
}

func chopperDomainTypeVertexKey(t *DomainType) (rt.ScalaNamedCaseKey, bool) {
	if t == nil {
		return rt.ScalaNamedCaseKey{}, false
	}
	partial := t.PartialTypVarsMap()
	if partial.IsEmpty() {
		return rt.ScalaEmptyDomainTypeVertexKey(t.DomainName()), true
	}
	bindings := make(map[string]string, partial.Len())
	for _, entry := range partial.Entries() {
		value, ok := entry.F2.(*TypeVar)
		if !ok || entry.F1 == nil || value == nil {
			return rt.ScalaNamedCaseKey{}, false
		}
		name := entry.F1.Name()
		if _, duplicate := bindings[name]; duplicate {
			// Read only finalized maps: do not guess an update order here.
			return rt.ScalaNamedCaseKey{}, false
		}
		bindings[name] = value.Name()
	}
	return rt.ScalaTypeVarDomainTypeVertexKey(t.DomainName(), bindings), true
}

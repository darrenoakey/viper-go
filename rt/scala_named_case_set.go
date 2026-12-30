// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped Scala 2.13.18 immutable Int Set projection to typed Chopper keys.

package rt

import (
	"maps"
	"math/bits"
	"unicode/utf8"
)

// ScalaNamedCaseKey describes a closed key family: a String-field case
// class, a case object, or a scoped domain type or domain axiom.
// Class identifies one case type within that family.
type ScalaNamedCaseKey struct {
	Class       string
	Name        Option[string]
	domainType  bool
	bindings    map[string]string
	axiom       Option[scalaLiteralDomainAxiom]
	termination *scalaTerminationAxiomVertex
	scalar      *scalaScalarTerminationVertex
}

// ScalaEmptyDomainTypeVertexKey represents Vertices.DomainType wrapping
// ast.DomainType(domainName, Map.empty). The caller must prove the map empty.
func ScalaEmptyDomainTypeVertexKey(domainName string) ScalaNamedCaseKey {
	return ScalaNamedCaseKey{Class: "DomainType", Name: Some(domainName), domainType: true}
}

// ScalaSingletonTypeVarDomainTypeVertexKey represents a DomainType vertex
// whose AST partial map contains just TypeVar(key) -> TypeVar(value).
func ScalaSingletonTypeVarDomainTypeVertexKey(domainName, key, value string) ScalaNamedCaseKey {
	return ScalaTypeVarDomainTypeVertexKey(domainName, map[string]string{key: value})
}

// ScalaTypeVarDomainTypeVertexKey accepts the final partial map of a
// DomainType whose keys and values are all TypeVars. The map is a snapshot
// of names in their respective key and value roles, not a sequence of pairs.
func ScalaTypeVarDomainTypeVertexKey(domainName string, bindings map[string]string) ScalaNamedCaseKey {
	result := ScalaEmptyDomainTypeVertexKey(domainName)
	result.bindings = maps.Clone(bindings)
	return result
}

// ScalaIntSetMapNamedCases returns the iterator order of an immutable Scala
// Int set mapped to the closed family described by ScalaNamedCaseKey.
// False means the source factory or at least one key is unsupported;
// no partial order is returned. This does not change generic Set or Hash.
func ScalaIntSetMapNamedCases[V any](source Set[int], project func(int) (V, ScalaNamedCaseKey, bool)) ([]V, bool) {
	if source.m.order != scalaIntSmallMapOrder && source.m.order != scalaIntCHAMPOrder {
		return nil, false
	}
	entries := make([]entry[ScalaNamedCaseKey, V], 0, source.Len())
	seen := make(map[scalaNamedCaseIdentity][]int, source.Len())
	for _, n := range source.ToSeq() {
		value, key, ok := project(n)
		name, named := key.Name.Unpack()
		if !ok || key.Class == "" || !utf8.ValidString(key.Class) || !utf8.ValidString(name) {
			return nil, false
		}
		for lhs, rhs := range key.bindings {
			if !utf8.ValidString(lhs) || !utf8.ValidString(rhs) {
				return nil, false
			}
		}
		if axiom, ok := key.axiom.Unpack(); ok && !utf8.ValidString(axiom.name.GetOrNil()) {
			return nil, false
		}
		identity := scalaNamedCaseIdentity{key.Class, name, named, key.domainType, key.axiom, key.termination != nil, key.scalar != nil}
		duplicate := false
		for _, index := range seen[identity] {
			other := entries[index].k
			if maps.Equal(other.bindings, key.bindings) && equalScalaTerminationAxiomVertices(other.termination, key.termination) && equalScalaScalarVertices(other.scalar, key.scalar) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			seen[identity] = append(seen[identity], len(entries))
			entries = append(entries, entry[ScalaNamedCaseKey, V]{k: key, v: value, seq: uint64(len(entries))})
		}
	}
	// HashSet.map uses its HashSet factory even if deduplication leaves a
	// small result. A small source uses the general Set factory instead.
	if source.m.order == scalaIntCHAMPOrder || len(entries) > 4 {
		entries = scalaCHAMPEntries(entries, scalaNamedCaseCHAMPHash)
	}
	out := make([]V, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.v)
	}
	return out, true
}

type scalaNamedCaseIdentity struct {
	class       string
	name        string
	named       bool
	domainType  bool
	axiom       Option[scalaLiteralDomainAxiom]
	termination bool
	scalar      bool
}

func scalaNamedCaseCHAMPHash(key ScalaNamedCaseKey) uint32 {
	classHash := scalaStringMapHash(key.Class)
	name, named := key.Name.Unpack()
	if !named {
		return improveScalaCHAMPHash(classHash)
	}
	seed := scalaSCCMix(0xcafebabe, classHash)
	if axiom, ok := key.axiom.Unpack(); ok {
		return improveScalaCHAMPHash(scalaSingletonLiteralDomainVertexHash(seed, name, axiom))
	}
	if key.termination != nil {
		return improveScalaCHAMPHash(scalaTerminationAxiomVertexHash(seed, name, key.termination))
	}
	if key.scalar != nil {
		return improveScalaCHAMPHash(scalaScalarVertexHash(name, key.scalar))
	}
	fieldHash := scalaStringMapHash(name)
	if key.domainType {
		// The inner ast.DomainType has arity two: name and the partial
		// type-variable map. The outer Vertices.DomainType has arity one.
		inner := scalaSCCMix(seed, fieldHash)
		fieldHash = scalaSCCAvalanche(scalaSCCMix(inner, scalaDomainTypePartialMapHash(key.bindings)) ^ 2)
	}
	return improveScalaCHAMPHash(scalaSCCAvalanche(scalaSCCMix(seed, fieldHash) ^ 1))
}

func scalaTypeVarNameHash(name string) uint32 {
	seed := scalaSCCMix(0xcafebabe, scalaStringMapHash("TypeVar"))
	return scalaSCCAvalanche(scalaSCCMix(seed, scalaStringMapHash(name)) ^ 1)
}

// The empty-map accumulators are (sum, xor, product, count) = (0,0,1,0).
// Map1 through Map4 and CHAMP HashMap use the same unordered accumulators.
func scalaDomainTypePartialMapHash(bindings map[string]string) uint32 {
	var sum, xor uint32
	product := uint32(1)
	seed := scalaSCCMix(0xcafebabe, scalaStringMapHash("Tuple2"))
	for key, value := range bindings {
		pair := scalaSCCAvalanche(scalaSCCMix(scalaSCCMix(seed, scalaTypeVarNameHash(key)), scalaTypeVarNameHash(value)) ^ 2)
		sum += pair
		xor ^= pair
		product *= pair | 1
	}
	h := scalaSCCMix(scalaSCCMix(scalaStringMapHash("Map"), sum), xor)
	// mixLast(h, product), followed by finalizeHash with entry count.
	k := bits.RotateLeft32(product*0xcc9e2d51, 15) * 0x1b873593
	return scalaSCCAvalanche(h ^ k ^ uint32(len(bindings)))
}

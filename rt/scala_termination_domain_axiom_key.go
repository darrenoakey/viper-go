// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped Scala 2.13.18 key for Gobra-generated termination-domain axioms.

package rt

import (
	"math/bits"
	"slices"
	"unicode/utf8"
)

// ScalaTerminationDomainApp is a DomainFuncApp product with ordered arguments
// and either no substitution or one TypeVar -> empty-map DomainType binding.
// Metadata and the second parameter list are not part of this case-class key.
type ScalaTerminationDomainApp struct {
	name    string
	args    []ScalaTerminationDomainApp
	binding Option[Tuple2[string, string]]
}

// NewScalaTerminationDomainApp snapshots the ordered arguments. The optional
// binding carries the TypeVar name and the empty-partial-map DomainType name.
func NewScalaTerminationDomainApp(name string, args []ScalaTerminationDomainApp, binding Option[Tuple2[string, string]]) (ScalaTerminationDomainApp, bool) {
	pair, _ := binding.Unpack()
	if !utf8.ValidString(name) || !utf8.ValidString(pair.F1) || !utf8.ValidString(pair.F2) {
		return ScalaTerminationDomainApp{}, false
	}
	return ScalaTerminationDomainApp{name, slices.Clone(args), binding}, true
}

type scalaTerminationAxiomVertex struct {
	selected ScalaTerminationDomainApp
	axioms   [3]ScalaTerminationDomainApp
}

// ScalaGeneratedTerminationAxiomVertexKey represents a selected anonymous
// axiom and its enclosing domain with three ordered anonymous application
// axioms. The caller must check that the other Domain fields are empty/None.
func ScalaGeneratedTerminationAxiomVertexKey(domain string, selected ScalaTerminationDomainApp, axioms [3]ScalaTerminationDomainApp) (ScalaNamedCaseKey, bool) {
	if !slices.ContainsFunc(axioms[:], func(ax ScalaTerminationDomainApp) bool { return equalScalaTerminationApps(ax, selected) }) {
		return ScalaNamedCaseKey{}, false
	}
	return ScalaNamedCaseKey{
		Class: "DomainAxiom", Name: Some(domain),
		termination: &scalaTerminationAxiomVertex{selected, axioms},
	}, true
}

func equalScalaTerminationApps(a, b ScalaTerminationDomainApp) bool {
	return a.name == b.name && a.binding == b.binding && slices.EqualFunc(a.args, b.args, equalScalaTerminationApps)
}

func equalScalaTerminationAxiomVertices(a, b *scalaTerminationAxiomVertex) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return equalScalaTerminationApps(a.selected, b.selected) && slices.EqualFunc(a.axioms[:], b.axioms[:], equalScalaTerminationApps)
}

func scalaTerminationAxiomVertexHash(seed uint32, domain string, vertex *scalaTerminationAxiomVertex) uint32 {
	var axioms [3]uint32
	for i, ax := range vertex.axioms {
		axioms[i] = scalaTerminationAnonymousAxiomHash(ax)
	}
	emptySeq := scalaTerminationSeqHash(nil)
	domainHash := scalaTerminationProductHash("Domain", scalaStringMapHash(domain), emptySeq,
		scalaTerminationSeqHash(axioms[:]), emptySeq, scalaStringMapHash("None"))
	return scalaSCCAvalanche(scalaSCCMix(scalaSCCMix(seed, scalaTerminationAnonymousAxiomHash(vertex.selected)), domainHash) ^ 2)
}

func scalaTerminationAnonymousAxiomHash(app ScalaTerminationDomainApp) uint32 {
	return scalaTerminationProductHash("AnonymousDomainAxiom", scalaTerminationAppHash(app))
}

func scalaTerminationAppHash(app ScalaTerminationDomainApp) uint32 {
	args := make([]uint32, len(app.args))
	for i, arg := range app.args {
		args[i] = scalaTerminationAppHash(arg)
	}
	return scalaTerminationProductHash("DomainFuncApp", scalaStringMapHash(app.name),
		scalaTerminationSeqHash(args), scalaTerminationSubstitutionHash(app.binding))
}

func scalaTerminationSubstitutionHash(binding Option[Tuple2[string, string]]) uint32 {
	empty := scalaDomainTypePartialMapHash(nil)
	b, ok := binding.Unpack()
	if !ok {
		return empty
	}
	value := scalaTerminationProductHash("DomainType", scalaStringMapHash(b.F2), empty)
	pair := scalaTerminationProductHash("Tuple2", scalaTypeVarNameHash(b.F1), value)
	// Map1: sum=pair, xor=pair, product=pair|1, count=1.
	h := scalaSCCMix(scalaSCCMix(scalaStringMapHash("Map"), pair), pair)
	k := bits.RotateLeft32((pair|1)*0xcc9e2d51, 15) * 0x1b873593
	return scalaSCCAvalanche(h ^ k ^ 1)
}

func scalaTerminationProductHash(class string, fields ...uint32) uint32 {
	h := scalaSCCMix(0xcafebabe, scalaStringMapHash(class))
	for _, field := range fields {
		h = scalaSCCMix(h, field)
	}
	return scalaSCCAvalanche(h ^ uint32(len(fields)))
}

// Seq.hashCode over the element universal hashes. The pinned List, indexed
// and general Seq paths all use rangeHash for two elements, or for a longer
// progression with nonzero, constant 32-bit difference.
func scalaTerminationSeqHash(elements []uint32) uint32 {
	seed := scalaStringMapHash("Seq")
	if len(elements) >= 2 {
		step := elements[1] - elements[0]
		isRange := true
		for i := 2; i < len(elements); i++ {
			if step == 0 || elements[i]-elements[i-1] != step {
				isRange = false
				break
			}
		}
		if isRange {
			return scalaSCCAvalanche(scalaSCCMix(scalaSCCMix(scalaSCCMix(seed, elements[0]), step), elements[len(elements)-1]))
		}
	}
	for _, h := range elements {
		seed = scalaSCCMix(seed, h)
	}
	return scalaSCCAvalanche(seed ^ uint32(len(elements)))
}

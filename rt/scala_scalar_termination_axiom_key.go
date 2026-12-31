// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped Scala structural products for the imported scalar termination axioms.
package rt

import (
	"math/bits"
	"slices"
	"unicode/utf8"
)

// ScalaScalarTerminationTerm describes the supported first-list AST fields.
// Class is the decoded Scala product name. Names, primitive types, ordered
// children, binders and trigger groups are kept separately for equality.
type ScalaScalarTerminationTerm struct {
	Class, Name, Primitive string
	Children, Binders      []ScalaScalarTerminationTerm
	Triggers               [][]ScalaScalarTerminationTerm
	TypeVar                Option[string] // DomainFuncApp singleton substitution key
}

// ScalaScalarTerminationAxiom is a named axiom and its structural expression.
type ScalaScalarTerminationAxiom struct {
	Name string
	Term ScalaScalarTerminationTerm
}

type scalaScalarTerminationVertex struct {
	selected ScalaScalarTerminationAxiom
	axioms   [2]ScalaScalarTerminationAxiom
}

// ScalaImportedScalarAxiomKey describes a selected axiom and its two-axiom
// domain, with all other Domain collections empty and interpretations None.
// The Silver adapter checks the original AST shape before constructing it.
func ScalaImportedScalarAxiomKey(domain string, selected ScalaScalarTerminationAxiom, axioms [2]ScalaScalarTerminationAxiom) (ScalaNamedCaseKey, bool) {
	if !utf8.ValidString(selected.Name) || !utf8.ValidString(axioms[0].Name) || !utf8.ValidString(axioms[1].Name) ||
		!slices.ContainsFunc(axioms[:], func(ax ScalaScalarTerminationAxiom) bool { return equalScalaScalarAxioms(ax, selected) }) {
		return ScalaNamedCaseKey{}, false
	}
	return ScalaNamedCaseKey{Class: "DomainAxiom", Name: Some(domain), scalar: &scalaScalarTerminationVertex{selected, axioms}}, true
}

func equalScalaScalarTerms(a, b ScalaScalarTerminationTerm) bool {
	return a.Class == b.Class && a.Name == b.Name && a.Primitive == b.Primitive && a.TypeVar == b.TypeVar &&
		slices.EqualFunc(a.Children, b.Children, equalScalaScalarTerms) && slices.EqualFunc(a.Binders, b.Binders, equalScalaScalarTerms) &&
		slices.EqualFunc(a.Triggers, b.Triggers, func(a, b []ScalaScalarTerminationTerm) bool {
			return slices.EqualFunc(a, b, equalScalaScalarTerms)
		})
}

func equalScalaScalarAxioms(a, b ScalaScalarTerminationAxiom) bool {
	return a.Name == b.Name && equalScalaScalarTerms(a.Term, b.Term)
}

func equalScalaScalarVertices(a, b *scalaScalarTerminationVertex) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return equalScalaScalarAxioms(a.selected, b.selected) && slices.EqualFunc(a.axioms[:], b.axioms[:], equalScalaScalarAxioms)
}

func scalaScalarVertexHash(domain string, v *scalaScalarTerminationVertex) uint32 {
	empty := scalaTerminationSeqHash(nil)
	axioms := scalaTerminationSeqHash([]uint32{scalaScalarAxiomHash(v.axioms[0]), scalaScalarAxiomHash(v.axioms[1])})
	enclosing := scalaTerminationProductHash("Domain", scalaStringMapHash(domain), empty, axioms, empty, scalaStringMapHash("None"))
	return scalaTerminationProductHash("DomainAxiom", scalaScalarAxiomHash(v.selected), enclosing)
}

func scalaScalarAxiomHash(ax ScalaScalarTerminationAxiom) uint32 {
	return scalaTerminationProductHash("NamedDomainAxiom", scalaStringMapHash(ax.Name), scalaScalarTermHash(ax.Term))
}

func scalaScalarTermsHash(terms []ScalaScalarTerminationTerm) uint32 {
	hashes := make([]uint32, len(terms))
	for i, term := range terms {
		hashes[i] = scalaScalarTermHash(term)
	}
	return scalaTerminationSeqHash(hashes)
}

func scalaScalarTermHash(term ScalaScalarTerminationTerm) uint32 {
	switch term.Class {
	case "TrueLit", "FalseLit", "NullLit":
		return scalaStringMapHash(term.Class) // no first-list fields
	case "IntLit":
		return scalaTerminationProductHash(term.Class, 0) // only BigInt(0) admitted
	case "LocalVar", "LocalVarDecl":
		return scalaTerminationProductHash(term.Class, scalaStringMapHash(term.Name), scalaStringMapHash(term.Primitive))
	case "Forall":
		triggers := make([]uint32, len(term.Triggers))
		for i, trigger := range term.Triggers {
			triggers[i] = scalaTerminationProductHash("Trigger", scalaScalarTermsHash(trigger))
		}
		return scalaTerminationProductHash(term.Class, scalaScalarTermsHash(term.Binders), scalaTerminationSeqHash(triggers), scalaScalarTermHash(term.Children[0]))
	case "DomainFuncApp":
		return scalaTerminationProductHash(term.Class, scalaStringMapHash(term.Name), scalaScalarTermsHash(term.Children),
			scalaScalarSubstitutionHash(term.TypeVar.Get(), term.Primitive))
	case "Implies", "LtCmp", "GeCmp", "NeCmp":
		return scalaTerminationProductHash(term.Class, scalaScalarTermHash(term.Children[0]), scalaScalarTermHash(term.Children[1]))
	default:
		panic(NewIllegalArgumentException("unsupported scalar termination product"))
	}
}

func scalaScalarSubstitutionHash(key, primitive string) uint32 {
	pair := scalaTerminationProductHash("Tuple2", scalaTypeVarNameHash(key), scalaStringMapHash(primitive))
	h := scalaSCCMix(scalaSCCMix(scalaStringMapHash("Map"), pair), pair)
	k := bits.RotateLeft32((pair|1)*0xcc9e2d51, 15) * 0x1b873593
	return scalaSCCAvalanche(h ^ k ^ 1)
}

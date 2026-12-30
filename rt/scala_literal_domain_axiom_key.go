// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped Scala 2.13.18 key for a Chopper singleton literal-axiom domain.

package rt

type scalaLiteralDomainAxiom struct {
	name  Option[string]
	value bool
}

// ScalaSingletonLiteralDomainAxiomVertexKey describes DomainAxiom(ax, d)
// where d's sole axiom is structurally equal to ax and is a Boolean literal.
// The caller must check that d has no functions, type parameters, or
// interpretations. None is an anonymous axiom, distinct from Some("").
func ScalaSingletonLiteralDomainAxiomVertexKey(domain string, name Option[string], value bool) ScalaNamedCaseKey {
	return ScalaNamedCaseKey{
		Class: "DomainAxiom", Name: Some(domain),
		axiom: Some(scalaLiteralDomainAxiom{name: name, value: value}),
	}
}

func scalaSingletonLiteralDomainVertexHash(outerSeed uint32, domain string, ax scalaLiteralDomainAxiom) uint32 {
	literalHash := scalaStringMapHash("FalseLit") // zero first-list fields
	if ax.value {
		literalHash = scalaStringMapHash("TrueLit")
	}
	var axHash uint32
	if name, named := ax.name.Unpack(); named {
		h := scalaSCCMix(0xcafebabe, scalaStringMapHash("NamedDomainAxiom"))
		axHash = scalaSCCAvalanche(scalaSCCMix(scalaSCCMix(h, scalaStringMapHash(name)), literalHash) ^ 2)
	} else {
		h := scalaSCCMix(0xcafebabe, scalaStringMapHash("AnonymousDomainAxiom"))
		axHash = scalaSCCAvalanche(scalaSCCMix(h, literalHash) ^ 1)
	}

	seqSeed := scalaStringMapHash("Seq")
	emptySeq := scalaSCCAvalanche(seqSeed)
	singleAxiomSeq := scalaSCCAvalanche(scalaSCCMix(seqSeed, axHash) ^ 1)
	h := scalaSCCMix(0xcafebabe, scalaStringMapHash("Domain"))
	h = scalaSCCMix(h, scalaStringMapHash(domain))
	h = scalaSCCMix(h, emptySeq)       // functions
	h = scalaSCCMix(h, singleAxiomSeq) // axioms
	h = scalaSCCMix(h, emptySeq)       // typVars
	h = scalaSCCMix(h, scalaStringMapHash("None"))
	domainHash := scalaSCCAvalanche(h ^ 5)
	return scalaSCCAvalanche(scalaSCCMix(scalaSCCMix(outerSeed, axHash), domainHash) ^ 2)
}

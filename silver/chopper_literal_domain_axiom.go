// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Source boundary: Silver Chopper.scala and Program.scala domain axiom keys.

package silver

import "github.com/darrenoakey/viper-go/rt"

func chopperLiteralDomainAxiomKey(v *Vertices_DomainAxiom) (rt.ScalaNamedCaseKey, bool) {
	if v == nil || v.d == nil {
		return rt.ScalaNamedCaseKey{}, false
	}
	d := v.d
	if len(d.functions) != 0 || len(d.axioms) != 1 || len(d.typVars) != 0 || d.interpretations.IsDefined() {
		return rt.ScalaNamedCaseKey{}, false
	}
	name, value, ok := chopperLiteralDomainAxiom(v.v)
	soleName, soleValue, soleOK := chopperLiteralDomainAxiom(d.axioms[0])
	if !ok || !soleOK || name != soleName || value != soleValue {
		return rt.ScalaNamedCaseKey{}, false
	}
	return rt.ScalaSingletonLiteralDomainAxiomVertexKey(d.name, name, value), true
}

func chopperLiteralDomainAxiom(ax DomainAxiom) (rt.Option[string], bool, bool) {
	name := rt.None[string]()
	var expr Exp
	switch x := ax.(type) {
	case *NamedDomainAxiom:
		if x != nil {
			name, expr = rt.Some(x.Name()), x.Exp()
		}
	case *AnonymousDomainAxiom:
		if x != nil {
			expr = x.Exp()
		}
	}
	switch lit := expr.(type) {
	case *TrueLit:
		return name, true, lit != nil
	case *FalseLit:
		return name, false, lit != nil
	default:
		return name, false, false
	}
}

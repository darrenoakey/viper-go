// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Source boundary: pinned Silver import/decreases/{int,bool,ref}.vpr.
package silver

import (
	"unicode/utf8"

	"github.com/darrenoakey/viper-go/rt"
)

func chopperScalarTerminationAxiomKey(v *Vertices_DomainAxiom) (rt.ScalaNamedCaseKey, bool) {
	if v == nil || v.d == nil {
		return rt.ScalaNamedCaseKey{}, false
	}
	d := v.d
	switch d.name {
	case "IntWellFoundedOrder", "BoolWellFoundedOrder", "RefWellFoundedOrder":
	default:
		return rt.ScalaNamedCaseKey{}, false
	}
	if len(d.axioms) != 2 || len(d.functions) != 0 || len(d.typVars) != 0 || d.interpretations.IsDefined() {
		return rt.ScalaNamedCaseKey{}, false
	}
	selected, ok := chopperScalarTerminationAxiom(v.v)
	if !ok {
		return rt.ScalaNamedCaseKey{}, false
	}
	var axioms [2]rt.ScalaScalarTerminationAxiom
	for i, ax := range d.axioms {
		value, ok := chopperScalarTerminationAxiom(ax)
		if !ok {
			return rt.ScalaNamedCaseKey{}, false
		}
		axioms[i] = value
	}
	return rt.ScalaImportedScalarAxiomKey(d.name, selected, axioms)
}

func chopperScalarTerminationAxiom(ax DomainAxiom) (rt.ScalaScalarTerminationAxiom, bool) {
	a, ok := ax.(*NamedDomainAxiom)
	if !ok || a == nil {
		return rt.ScalaScalarTerminationAxiom{}, false
	}
	term, ok := chopperScalarTerm(a.Exp(), make(map[Exp]bool))
	return rt.ScalaScalarTerminationAxiom{Name: a.Name(), Term: term}, ok
}

func chopperScalarPrimitive(t Type) (string, bool) {
	switch t {
	case Int:
		return "Int", true
	case Bool:
		return "Bool", true
	case Ref:
		return "Ref", true
	default:
		return "", false
	}
}

func chopperScalarTerms(exps []Exp, visiting map[Exp]bool) ([]rt.ScalaScalarTerminationTerm, bool) {
	out := make([]rt.ScalaScalarTerminationTerm, len(exps))
	for i, e := range exps {
		term, ok := chopperScalarTerm(e, visiting)
		if !ok {
			return nil, false
		}
		out[i] = term
	}
	return out, true
}

func chopperScalarTerm(exp Exp, visiting map[Exp]bool) (rt.ScalaScalarTerminationTerm, bool) {
	var term rt.ScalaScalarTerminationTerm
	// Check the closed set of pointer types before using Exp as a map key.
	switch x := exp.(type) {
	case *TrueLit:
		return rt.ScalaScalarTerminationTerm{Class: "TrueLit"}, x != nil
	case *FalseLit:
		return rt.ScalaScalarTerminationTerm{Class: "FalseLit"}, x != nil
	case *NullLit:
		return rt.ScalaScalarTerminationTerm{Class: "NullLit"}, x != nil
	case *IntLit:
		return rt.ScalaScalarTerminationTerm{Class: "IntLit"}, x != nil && x.I() != nil && x.I().Sign() == 0
	case *LocalVar:
		if x == nil || !utf8.ValidString(x.Name()) {
			return term, false
		}
		primitive, ok := chopperScalarPrimitive(x.Typ())
		return rt.ScalaScalarTerminationTerm{Class: "LocalVar", Name: x.Name(), Primitive: primitive}, ok
	case *Forall, *DomainFuncApp, *Implies, *LtCmp, *GeCmp, *NeCmp:
	default:
		return term, false
	}
	if visiting[exp] {
		return term, false
	}
	visiting[exp] = true
	defer delete(visiting, exp)
	switch x := exp.(type) {
	case *Forall:
		return chopperScalarForall(x, visiting)
	case *DomainFuncApp:
		return chopperScalarApp(x, visiting)
	case *Implies:
		if x != nil {
			return chopperScalarBinary("Implies", x.Left(), x.Right(), visiting)
		}
	case *LtCmp:
		if x != nil {
			return chopperScalarBinary("LtCmp", x.Left(), x.Right(), visiting)
		}
	case *GeCmp:
		if x != nil {
			return chopperScalarBinary("GeCmp", x.Left(), x.Right(), visiting)
		}
	case *NeCmp:
		if x != nil {
			return chopperScalarBinary("NeCmp", x.Left(), x.Right(), visiting)
		}
	}
	return term, false
}

func chopperScalarBinary(class string, left, right Exp, visiting map[Exp]bool) (rt.ScalaScalarTerminationTerm, bool) {
	children, ok := chopperScalarTerms([]Exp{left, right}, visiting)
	return rt.ScalaScalarTerminationTerm{Class: class, Children: children}, ok
}

func chopperScalarApp(x *DomainFuncApp, visiting map[Exp]bool) (rt.ScalaScalarTerminationTerm, bool) {
	var term rt.ScalaScalarTerminationTerm
	if x == nil || !utf8.ValidString(x.Funcname()) || x.TypVarMap().Len() != 1 {
		return term, false
	}
	e := x.TypVarMap().Entries()[0]
	primitive, ok := chopperScalarPrimitive(e.F2)
	if !ok || e.F1 == nil || !utf8.ValidString(e.F1.Name()) {
		return term, false
	}
	args, ok := chopperScalarTerms(x.Args(), visiting)
	return rt.ScalaScalarTerminationTerm{Class: "DomainFuncApp", Name: x.Funcname(), Children: args, Primitive: primitive, TypeVar: rt.Some(e.F1.Name())}, ok
}

func chopperScalarForall(x *Forall, visiting map[Exp]bool) (rt.ScalaScalarTerminationTerm, bool) {
	term := rt.ScalaScalarTerminationTerm{Class: "Forall"}
	if x == nil {
		return term, false
	}
	for _, binder := range x.Variables() {
		if binder == nil || !utf8.ValidString(binder.Name()) {
			return term, false
		}
		primitive, ok := chopperScalarPrimitive(binder.Typ())
		if !ok {
			return term, false
		}
		term.Binders = append(term.Binders, rt.ScalaScalarTerminationTerm{Class: "LocalVarDecl", Name: binder.Name(), Primitive: primitive})
	}
	for _, trigger := range x.Triggers() {
		if trigger == nil {
			return term, false
		}
		exps, ok := chopperScalarTerms(trigger.Exps(), visiting)
		if !ok {
			return term, false
		}
		term.Triggers = append(term.Triggers, exps)
	}
	body, ok := chopperScalarTerm(x.Exp(), visiting)
	term.Children = []rt.ScalaScalarTerminationTerm{body}
	return term, ok
}

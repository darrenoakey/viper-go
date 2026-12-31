// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Source boundary: Silver Chopper.scala. It recognizes the axioms that Gobra's termination encoding generates.

package silver

import "github.com/darrenoakey/viper-go/rt"

const generatedTerminationDomainName = "TerminationDomainWellFoundedOrder"

func chopperGeneratedTerminationAxiomKey(v *Vertices_DomainAxiom) (rt.ScalaNamedCaseKey, bool) {
	if v == nil || v.d == nil {
		return rt.ScalaNamedCaseKey{}, false
	}
	d := v.d
	if d.name != generatedTerminationDomainName || len(d.functions) != 0 || len(d.axioms) != 3 || len(d.typVars) != 0 || d.interpretations.IsDefined() {
		return rt.ScalaNamedCaseKey{}, false
	}
	selected, ok := chopperGeneratedTerminationAxiom(v.v)
	if !ok {
		return rt.ScalaNamedCaseKey{}, false
	}
	var axioms [3]rt.ScalaTerminationDomainApp
	for i, ax := range d.axioms {
		app, ok := chopperGeneratedTerminationAxiom(ax)
		if !ok {
			return rt.ScalaNamedCaseKey{}, false
		}
		axioms[i] = app
	}
	return rt.ScalaGeneratedTerminationAxiomVertexKey(d.name, selected, axioms)
}

func chopperGeneratedTerminationAxiom(ax DomainAxiom) (rt.ScalaTerminationDomainApp, bool) {
	a, ok := ax.(*AnonymousDomainAxiom)
	if !ok || a == nil {
		return rt.ScalaTerminationDomainApp{}, false
	}
	return chopperGeneratedTerminationApp(a.Exp(), make(map[*DomainFuncApp]bool))
}

func chopperGeneratedTerminationApp(exp Exp, visiting map[*DomainFuncApp]bool) (rt.ScalaTerminationDomainApp, bool) {
	app, ok := exp.(*DomainFuncApp)
	if !ok || app == nil || visiting[app] {
		return rt.ScalaTerminationDomainApp{}, false
	}
	visiting[app] = true
	defer delete(visiting, app)
	binding, ok := chopperGeneratedTerminationBinding(app.TypVarMap())
	if !ok {
		return rt.ScalaTerminationDomainApp{}, false
	}
	args := make([]rt.ScalaTerminationDomainApp, len(app.Args()))
	for i, arg := range app.Args() {
		a, ok := chopperGeneratedTerminationApp(arg, visiting)
		if !ok {
			return rt.ScalaTerminationDomainApp{}, false
		}
		args[i] = a
	}
	return rt.NewScalaTerminationDomainApp(app.Funcname(), args, binding)
}

func chopperGeneratedTerminationBinding(partial rt.Map[*TypeVar, Type]) (rt.Option[rt.Tuple2[string, string]], bool) {
	noBinding := rt.None[rt.Tuple2[string, string]]()
	switch partial.Len() {
	case 0:
		return noBinding, true
	case 1:
		e := partial.Entries()[0]
		domain, ok := e.F2.(*DomainType)
		if ok && e.F1 != nil && domain != nil && domain.PartialTypVarsMap().IsEmpty() {
			return rt.Some(rt.T2(e.F1.Name(), domain.DomainName())), true
		}
	}
	return noBinding, false
}

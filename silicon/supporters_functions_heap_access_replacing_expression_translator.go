// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2021 ETH Zurich.

// Source: Silicon src/main/scala/supporters/functions/HeapAccessReplacingExpressionTranslator.scala

package silicon

import (
	"github.com/darrenoakey/viper-go/deps/logging"
	"github.com/darrenoakey/viper-go/rt"
	"github.com/darrenoakey/viper-go/silver"
)

// HeapAccessReplacingExpressionTranslator is the class of the same name.
type HeapAccessReplacingExpressionTranslator struct {
	ExpressionTranslatorBase
	logger                   *logging.Logger
	symbolConverter          SymbolConverter
	freshFn                  func(string, Sort, rt.Option[silver.PType]) *Var
	resolutionFailureMessage func(silver.Positioned, *FunctionData) string
	stopOnResolutionFailure  func(silver.Positioned, *FunctionData) bool
	reporter                 silver.Reporter
	functionEncoding         FunctionEncoding

	program                *silver.Program
	func_                  *silver.Function // @unused
	data                   *FunctionData
	ignoreAccessPredicates bool
	failed                 bool
	context                []ExpContext
	checkInnerContexts     bool
	functionData           rt.Map[string, *FunctionData]
}

func NewHeapAccessReplacingExpressionTranslator(symbolConverter SymbolConverter,
	fresh func(string, Sort, rt.Option[silver.PType]) *Var,
	resolutionFailureMessage func(silver.Positioned, *FunctionData) string,
	stopOnResolutionFailure func(silver.Positioned, *FunctionData) bool,
	reporter silver.Reporter,
	functionEncoding FunctionEncoding) *HeapAccessReplacingExpressionTranslator {

	x := &HeapAccessReplacingExpressionTranslator{
		symbolConverter:          symbolConverter,
		freshFn:                  fresh,
		resolutionFailureMessage: resolutionFailureMessage,
		stopOnResolutionFailure:  stopOnResolutionFailure,
		reporter:                 reporter,
		functionEncoding:         functionEncoding,
		context:                  []ExpContext{},
		logger:                   logging.GetLogger("viper.silicon.supporters.functions.HeapAccessReplacingExpressionTranslator"),
	}
	x.InitExpressionTranslator(x)
	return x
}

func (x *HeapAccessReplacingExpressionTranslator) FunctionData() rt.Map[string, *FunctionData] {
	return x.functionData
}
func (x *HeapAccessReplacingExpressionTranslator) SetFunctionData(v rt.Map[string, *FunctionData]) {
	x.functionData = v
}

func (x *HeapAccessReplacingExpressionTranslator) Translate2(program *silver.Program, func_ *silver.Function, data *FunctionData) rt.Option[Term] {
	x.func_ = func_
	x.program = program
	x.data = data
	x.failed = false

	var result rt.Option[Term]
	if body, ok := func_.Body().Unpack(); ok {
		result = rt.Some(x.translateExp(body))
	} else {
		result = rt.None[Term]()
	}

	if x.failed {
		return rt.None[Term]()
	}
	return result
}

func (x *HeapAccessReplacingExpressionTranslator) self() ExpressionTranslator {
	return x.Self().(ExpressionTranslator)
}

// translateExp is the private def translate(exp: ast.Exp): Term.
func (x *HeapAccessReplacingExpressionTranslator) translateExp(exp silver.Exp) Term {
	/* Attention: This method is reentrant (via private translate) */
	return x.self().Translate(x.symbolConverter.ToSort, exp)
}

func (x *HeapAccessReplacingExpressionTranslator) TranslatePostcondition(program *silver.Program, posts []silver.Exp, data *FunctionData) []Term {
	x.program = program
	x.data = data
	x.failed = false

	out := []Term{}
	for _, p := range posts {
		out = append(out, x.self().Translate(x.symbolConverter.ToSort, p.WhenInhaling()))
	}
	return out
}

func (x *HeapAccessReplacingExpressionTranslator) TranslatePrecondition(program *silver.Program, pres []silver.Exp, data *FunctionData) []Term {
	x.program = program
	x.data = data
	x.ignoreAccessPredicates = true
	x.failed = false

	out := []Term{}
	for _, p := range pres {
		out = append(out, x.self().Translate(x.symbolConverter.ToSort, p.WhenExhaling()))
	}
	return out
}

/* Attention: Expects some fields, e.g., `program` and `locToSnap`, to be
 * set, depending on which kind of translation is performed.
 * See public `translate` methods.
 */
func (x *HeapAccessReplacingExpressionTranslator) Translate(toSort func(silver.Type) Sort, e silver.Exp) Term {
	f := func(e silver.Exp) Term { return x.self().Translate(toSort, e) }

	switch q := e.(type) {
	case silver.AccessPredicate, *silver.MagicWand:
		if x.ignoreAccessPredicates {
			return TrueObj
		}
	case *silver.Forall:
		if !q.IsPure() && x.ignoreAccessPredicates {
			return TrueObj
		}
	}

	switch exp := e.(type) {
	case *silver.Result:
		return x.data.FormalResult()

	case *silver.Let:
		lvd, bound, body := exp.Variable(), exp.Exp(), exp.Body()
		bvar := f(lvd.LocalVar())
		tE := f(bound)
		x.context = rt.Append[ExpContext](x.context, NewLetContext(exp))
		tBody := f(body)
		x.context = rt.Init(x.context)
		return LetObj.Apply2(rt.As[*Var](bvar), tE, tBody)

	case silver.AbstractLocalVar:
		if t, ok := x.data.FormalArgs().Lookup(exp); ok {
			return t
		}
		return VarObj.Apply(rt.T3(IdentifierObj.Apply(exp.Name()), toSort(exp.Typ()), false))

	case silver.QuantifiedExp:
		/* Local variables that are not parameters of the function itself, i.e. quantified
		 * and let-bound variables, are translated as-is, e.g. 'x' will be translated to 'x',
		 * not to some 'x@i'. If a local variable occurs in a term that was recorded during
		 * the well-definedness checking & verification of a function, e.g. a mapping such as
		 * 'e.f |-> lookup(...)' from field access to snapshot, the recorded term potentially
		 * contains occurrences of such local variables. However, recorded terms contain
		 * occurrences where the local variables *are* suffixed, i.e. of the form 'x@i'.
		 * Hence, the body of a quantifier is processed after being translated, and each
		 * occurrence of 'x@i' is replaced by 'x', for all variables 'x@i' where the prefix
		 * 'x' is bound by the surrounding quantifier.
		 */
		x.context = rt.Append[ExpContext](x.context, NewQuantifierContext(exp))
		oldCheckInnerContext := x.checkInnerContexts
		x.checkInnerContexts = true
		tQuant := rt.As[*Quantification](x.ExpressionTranslatorBase.Translate(x.symbolConverter.ToSort, exp))
		var names []string
		for _, v := range tQuant.Vars() {
			names = append(names, v.Id().Name())
		}

		pre := func(t Term) (Term, bool) {
			v, ok := t.(*Var)
			if !ok {
				return nil, false
			}
			if sid, ok := v.Id().(*SuffixedIdentifier); ok && rt.Contains(names, sid.Prefix().Name()) {
				return VarObj.Apply(rt.T3[Identifier](NewSimpleIdentifier(sid.Prefix().Name()), v.Sort(), false)), true
			}
			return v, true
		}
		// The original default recursion predicate asks only whether the Var
		// case is defined; constructing its replacement is the application.
		res := tQuant.Transform(pre, func(t Term) bool { _, ok := t.(*Var); return !ok }, rt.EmptyPF[Term, Term]())
		x.context = rt.Init(x.context)
		x.checkInnerContexts = oldCheckInnerContext
		return res

	case silver.LocationAccess:
		locToSnap, context, sort := x.data.LocToSnap(), x.context, toSort(exp.Typ())
		ptype := rt.None[silver.PType]()
		if VerifierObj.Config().EnableDebugging().Apply() {
			ptype = rt.Some(Ast.ExtractPTypeFromExp(exp))
		}
		return x.GetOrFail(locToSnap, exp, context, sort, ptype)

	case *silver.Unfolding:
		return f(exp.Body())

	case *silver.Applying:
		return f(exp.Body())

	case *silver.Asserting:
		return f(exp.Body())

	case *silver.FuncApp:
		silverFunc := x.program.FindFunction(exp.Funcname())
		funcAnn, funcAnnIsAnn := silver.Info_GetUniqueInfo[*silver.AnnotationInfo](silverFunc.Info()).Unpack()
		callerHeight := x.data.Height()
		calleeHeight := x.functionData.Apply(exp.Funcname()).Height()
		funDefined := x.symbolConverter.ToFunction3(silverFunc, x.program)
		var funDefault *HeapDepFun
		if callerHeight < calleeHeight {
			funDefault = funDefined
		} else {
			funDefault = FunctionSupporter.LimitedVersion(funDefined)
		}
		fun := funDefault
		if funcAnnIsAnn && funcAnn.Values().Contains("opaque") {
			if funcAppAnn, ok := silver.Info_GetUniqueInfo[*silver.AnnotationInfo](exp.Info()).Unpack(); ok && funcAppAnn.Values().Contains("reveal") {
				fun = funDefault
			} else {
				fun = FunctionSupporter.LimitedVersion(funDefined)
			}
		}
		args := rt.Map1(exp.Args(), x.translateExp)
		fappToSnap, context, sort := x.data.FappToSnap(), x.context, Snap
		ptype := rt.None[silver.PType]()
		if VerifierObj.Config().EnableDebugging().Apply() {
			ptype = rt.Some[silver.PType](silver.NewPUnknown())
		}
		snap := x.GetOrFail(fappToSnap, exp, context, sort, ptype)
		return x.functionEncoding.TranslateFunctionApp(fun, snap, args, silverFunc, x.program)
	}
	return x.ExpressionTranslatorBase.Translate(x.symbolConverter.ToSort, e)
}

func (x *HeapAccessReplacingExpressionTranslator) GetOrFail[K silver.Positioned](map_ rt.Map[rt.Tuple2[K, []ExpContext], Term], key K, ctx []ExpContext, sort Sort, pType rt.Option[silver.PType]) Term {
	if s, ok := map_.Lookup(rt.T2(key, ctx)); ok {
		return s.Convert(sort)
	}
	if x.checkInnerContexts {
		// Sometimes, we also want to check if the expression can be found in some nested context inside
		// the current one, so we check for any contexts in the map that start with the current one.
		// See issue #967.
		for _, kv := range map_.Entries() {
			if rt.Equal(kv.F1.F1, key) && expContextSeqStartsWith(kv.F1.F2, ctx) {
				return kv.F2.Convert(sort)
			}
		}
	}

	if !x.failed && len(x.data.VerificationFailures()) == 0 {
		msg := x.resolutionFailureMessage(key, x.data)
		x.reporter.Report(silver.NewInternalWarningMessage(msg))
		x.logger.Warn(msg)
	}

	x.failed = x.failed || x.stopOnResolutionFailure(key, x.data)

	/* TODO: Fresh symbol $unresolved must be a function of all currently quantified variables,
	 *       including the formal arguments of a function, if the unresolved expression is from
	 *       a function body.
	 */
	return x.freshFn("$unresolved", sort, pType)
}

// expContextSeqStartsWith is Scala's Seq.startsWith.
func expContextSeqStartsWith(a, prefix []ExpContext) bool {
	if len(prefix) > len(a) {
		return false
	}
	for i := range prefix {
		if !rt.Equal(a[i], prefix[i]) {
			return false
		}
	}
	return true
}

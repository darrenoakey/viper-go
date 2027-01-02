// Source: Silicon src/main/scala/state/FunctionPreconditionTransformer.scala

package silicon

import (
	"github.com/darrenoakey/viper-go/rt"
	"github.com/darrenoakey/viper-go/silver"
)

// FunctionPreconditionTransformerT: object FunctionPreconditionTransformer
//
// Given a term t, returns a new term tr(t) that expresses that all applications of heap-dependent functions are
// well-defined (in particular, that the abstract functions that represent their preconditions hold).
// In general, after checking that t is well-defined, it is sound to assume tr(t).
//
// I.e., given
//
//	fun(e1, ..., en)
//
// where fun is a heap-dependent function with a precondition, it returns
//
//	tr(e1) && ... && tr(en) && fun%precondition(e1, ..., en)
//
// where the tr(ei) terms express that all function applications in the argument terms are well-defined.
//
// For &&, ||, and ==>, the transformation takes into account short-circuit semantics:
// If A && B is well-defined, that means that A is well-defined, and if A is true, then B is well-defined as well.
// Thus, the transformation of A && B is tr(A) && (A ==> tr(B)).
type FunctionPreconditionTransformerT struct{ _ byte }

var FunctionPreconditionTransformer = &FunctionPreconditionTransformerT{}

// Transform: def transform(t: Term, p: ast.Program): Term
func (*FunctionPreconditionTransformerT) Transform(t Term, p *silver.Program) Term {
	switch x := t.(type) {
	case Literal:
		return TrueObj
	case *And:
		ts := x.Ts()
		return AndObj.Apply(
			FunctionPreconditionTransformer.Transform(ts[0], p),
			ImpliesObj.Apply(rt.Tuple2[Term, Term]{
				F1: ts[0],
				F2: FunctionPreconditionTransformer.Transform(AndObj.Apply2(ts[1:]), p),
			}),
		)
	case *Or:
		ts := x.Ts()
		return AndObj.Apply(
			FunctionPreconditionTransformer.Transform(ts[0], p),
			ImpliesObj.Apply(rt.Tuple2[Term, Term]{
				F1: NotObj.Apply(ts[0]),
				F2: FunctionPreconditionTransformer.Transform(OrObj.Apply2(ts[1:]), p),
			}),
		)
	case *Implies:
		t0, t1 := x.P0(), x.P1()
		return AndObj.Apply(
			FunctionPreconditionTransformer.Transform(t0, p),
			ImpliesObj.Apply(rt.Tuple2[Term, Term]{
				F1: t0,
				F2: FunctionPreconditionTransformer.Transform(t1, p),
			}),
		)
	case *Ite:
		t0, t1, t2 := x.T0(), x.T1(), x.T2()
		return AndObj.Apply(
			FunctionPreconditionTransformer.Transform(t0, p),
			IteObj.Apply(rt.Tuple3[Term, Term, Term]{
				F1: t0,
				F2: FunctionPreconditionTransformer.Transform(t1, p),
				F3: FunctionPreconditionTransformer.Transform(t2, p),
			}),
		)
	case *Let:
		bindings, body := x.Bindings(), x.Body()
		mapped := []Term{}
		for _, e := range bindings.Entries() {
			mapped = append(mapped, FunctionPreconditionTransformer.Transform(e.F2, p))
		}
		return AndObj.Apply(
			AndObj.Apply2(mapped),
			LetObj.Apply(rt.Tuple2[rt.Map[*Var, Term], Term]{F1: bindings, F2: FunctionPreconditionTransformer.Transform(body, p)}),
		)
	case *Quantification:
		members := QuantificationObj.Unapply(x).Get()
		tBody := FunctionPreconditionTransformer.Transform(members.body, p)
		if rt.Equal(tBody, TrueObj) {
			return tBody
		}
		// We assume well-definedness for *all* possible values even for existential quantifiers
		// (since that is also what we check).
		return QuantificationObj.Apply6(Forall, members.vars, tBody, members.triggers, members.name, members.isGlobal, members.weight)
	case *App:
		applicable, args := x.Applicable(), x.Args()
		if hdf, ok := applicable.(*HeapDepFun); ok {
			conjuncts := []Term{}
			for _, a := range args {
				conjuncts = append(conjuncts, FunctionPreconditionTransformer.Transform(a, p))
			}
			conjuncts = append(conjuncts, AppObj.Apply2(FunctionSupporter.PreconditionVersion(hdf), args))
			return AndObj.Apply2(conjuncts)
		}
		subs := []Term{}
		for _, s := range t.Subterms() {
			subs = append(subs, FunctionPreconditionTransformer.Transform(s, p))
		}
		return AndObj.Apply2(subs)
	default:
		subs := []Term{}
		for _, s := range x.Subterms() {
			subs = append(subs, FunctionPreconditionTransformer.Transform(s, p))
		}
		return AndObj.Apply2(subs)
	}
}

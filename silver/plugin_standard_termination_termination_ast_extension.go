// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/plugin/standard/termination/TerminationASTExtension.scala

package silver

import (
	"slices"

	"github.com/darrenoakey/viper-go/rt"
)

// DecreasesClause is the sealed trait DecreasesClause extends ExtensionExp with Node:
// node used to define all possible decreases clauses; can be used e.g. to filter for decreases clauses.
type DecreasesClause interface {
	ExtensionExp
	Is_DecreasesClause()
	Condition() rt.Option[Exp]
	GetCondition() Exp
}

// DecreasesClauseBase holds the shared members of the trait DecreasesClause.
type DecreasesClauseBase struct {
	expBase
	condition    rt.Option[Exp]
	getCondition rt.Lazy[Exp]
	prettyPrint  rt.Lazy[Cont]
	check        rt.Lazy[[]*ConsistencyError]
}

func (*DecreasesClauseBase) Is_DecreasesClause() {}
func (*DecreasesClauseBase) Is_ExtensionExp()    {}
func (x *DecreasesClauseBase) Pos() Position     { return x.pos }
func (x *DecreasesClauseBase) Info() Info        { return x.info }
func (x *DecreasesClauseBase) ErrT() ErrorTrafo  { return x.errT }

// Condition is val condition: Option[Exp] = None: condition when the decreases clause should be considered.
// None means true and is the default.
func (x *DecreasesClauseBase) Condition() rt.Option[Exp] { return x.condition }

// VerifyExtExp is override def verifyExtExp(): VerificationResult.
func (x *DecreasesClauseBase) VerifyExtExp() VerificationResult {
	rt.Assert(false, func() string { return "DecreasesClause: verifyExtExp has not been implemented." })
	return NewFailure([]AbstractError{NewConsistencyError("DecreasesClause: verifyExtExp has not been implemented.", x.pos)})
}

// GetCondition is lazy val getCondition: Exp = condition.getOrElse(TrueLit()(pos, NoInfo, NoTrafos)): effective condition of the decreases clause (None means true and is the default).
func (x *DecreasesClauseBase) GetCondition() Exp {
	return x.getCondition.Get(func() Exp {
		return x.condition.GetOrElse(func() Exp { return NewTrueLit(x.pos, NoInfo, NoTrafos) })
	})
}

func (*DecreasesClauseBase) ExtensionIsValidTrigger() bool       { return false }
func (*DecreasesClauseBase) ExtensionIsForbiddenInTrigger() bool { return true }

// DecreasesTuple is the case class DecreasesTuple(tupleExpressions: Seq[Exp] = Nil, condition: Option[Exp] = None) extends DecreasesClause:
// decreases clause defining a tuple as termination measure, potentially with a condition.
//
// @param tupleExpressions expressions defining the termination measure
// @param condition        of the decreases clause
type DecreasesTuple struct {
	DecreasesClauseBase
	tupleExpressions []Exp
}

func NewDecreasesTuple(tupleExpressions []Exp, condition rt.Option[Exp], pos Position, info Info, errT ErrorTrafo) *DecreasesTuple {
	x := &DecreasesTuple{tupleExpressions: slices.Clone(tupleExpressions)}
	x.condition = condition
	x.pos, x.info, x.errT = pos, info, errT
	x.InitSelf(x)
	return x
}

// NewDecreasesTupleMetadataDefault applies the original secondary metadata defaults.
func NewDecreasesTupleMetadataDefault(tupleExpressions []Exp, condition rt.Option[Exp]) *DecreasesTuple {
	return NewDecreasesTuple(tupleExpressions, condition, NoPosition, NoInfo, NoTrafos)
}

// NewDecreasesTupleDefault applies the original defaults in both argument lists.
func NewDecreasesTupleDefault() *DecreasesTuple {
	return NewDecreasesTupleMetadataDefault(nil, rt.None[Exp]())
}
func (x *DecreasesTuple) TupleExpressions() []Exp { return slices.Clone(x.tupleExpressions) }

// ExtensionIsPure is override val extensionIsPure: Boolean = true.
func (*DecreasesTuple) ExtensionIsPure() bool { return true }

// Typ is override val typ: Type = Bool.
func (*DecreasesTuple) Typ() Type { return Bool }

// PrettyPrint is override lazy val prettyPrint = text("decreases") <> (space <> ssep(...) if tupleExpressions.nonEmpty) <> (space <> "if" <+> ... if condition.nonEmpty).
func (x *DecreasesTuple) PrettyPrint() Cont {
	return x.prettyPrint.Get(func() Cont {
		tupleDoc := FastPrettyPrinter.Nil()
		if len(x.tupleExpressions) > 0 {
			tupleDoc = NewContOps(FastPrettyPrinter.Space()).LtGt(FastPrettyPrinter.Ssep(
				rt.Map1(x.tupleExpressions, func(e Exp) Cont { return FastPrettyPrinter.ToParenDoc(e) }),
				NewContOps(FastPrettyPrinter.Char(',')).LtGt(FastPrettyPrinter.Space())))
		}
		condDoc := FastPrettyPrinter.Nil()
		if x.condition.NonEmpty() {
			condDoc = NewContOps(NewContOps(FastPrettyPrinter.Space()).LtGt(FastPrettyPrinter.Text("if"))).LtPlusGt(FastPrettyPrinter.ToParenDoc(x.condition.Get()))
		}
		return NewContOps(NewContOps(FastPrettyPrinter.Text("decreases")).LtGt(tupleDoc)).LtGt(condDoc)
	})
}

// ExtensionSubnodes is override val extensionSubnodes: Seq[Node] = tupleExpressions ++ condition.
func (x *DecreasesTuple) ExtensionSubnodes() []Node {
	return rt.Concat(rt.Up[Node](x.tupleExpressions), rt.Up[Node](x.condition.ToSeq()))
}

// Check is override lazy val check: Seq[ConsistencyError] = (tupleExpressions ++ condition).flatMap(Consistency.checkPure): allow only pure expressions in the tuple and condition.
func (x *DecreasesTuple) Check() []*ConsistencyError {
	return x.check.Get(func() []*ConsistencyError {
		return rt.FlatMap(rt.Concat(x.tupleExpressions, x.condition.ToSeq()), func(e Exp) []*ConsistencyError { return Consistency.CheckPure(e) })
	})
}

func (*DecreasesTuple) ProductPrefix() string    { return "DecreasesTuple" }
func (x *DecreasesTuple) ProductElements() []any { return []any{slices.Clone(x.tupleExpressions), x.condition} }
func (x *DecreasesTuple) ConstructFrom(args []any) any {
	return NewDecreasesTuple(rt.CastSeq[Exp](args[0]), rt.CastOption[Exp](args[1]), rt.As[Position](args[2]), rt.As[Info](args[3]), rt.As[ErrorTrafo](args[4]))
}

// DecreasesWildcard is the case class DecreasesWildcard(condition: Option[Exp] = None) extends DecreasesClause:
// decreases clause defining assumed termination.
//
// @param condition of the decreases wildcard
type DecreasesWildcard struct {
	DecreasesClauseBase
}

func NewDecreasesWildcard(condition rt.Option[Exp], pos Position, info Info, errT ErrorTrafo) *DecreasesWildcard {
	x := &DecreasesWildcard{}
	x.condition = condition
	x.pos, x.info, x.errT = pos, info, errT
	x.InitSelf(x)
	return x
}

// NewDecreasesWildcardMetadataDefault applies the original secondary metadata defaults.
func NewDecreasesWildcardMetadataDefault(condition rt.Option[Exp]) *DecreasesWildcard {
	return NewDecreasesWildcard(condition, NoPosition, NoInfo, NoTrafos)
}

// NewDecreasesWildcardDefault applies the original defaults in both argument lists.
func NewDecreasesWildcardDefault() *DecreasesWildcard {
	return NewDecreasesWildcardMetadataDefault(rt.None[Exp]())
}

// ExtensionIsPure is override val extensionIsPure: Boolean = true.
func (*DecreasesWildcard) ExtensionIsPure() bool { return true }

// Typ is override val typ: Type = Bool.
func (*DecreasesWildcard) Typ() Type { return Bool }

// PrettyPrint is override lazy val prettyPrint = text("decreases _") <> (space <> "if" <+> ... if condition.nonEmpty).
func (x *DecreasesWildcard) PrettyPrint() Cont {
	return x.prettyPrint.Get(func() Cont {
		condDoc := FastPrettyPrinter.Nil()
		if x.condition.NonEmpty() {
			condDoc = NewContOps(NewContOps(FastPrettyPrinter.Space()).LtGt(FastPrettyPrinter.Text("if"))).LtPlusGt(FastPrettyPrinter.ToParenDoc(x.condition.Get()))
		}
		return NewContOps(FastPrettyPrinter.Text("decreases _")).LtGt(condDoc)
	})
}

// ExtensionSubnodes is override val extensionSubnodes: Seq[Node] = condition.toSeq.
func (x *DecreasesWildcard) ExtensionSubnodes() []Node { return rt.Up[Node](x.condition.ToSeq()) }

// Check is override lazy val check: Seq[ConsistencyError] = condition.toSeq.flatMap(Consistency.checkPure): allow only pure expression as condition.
func (x *DecreasesWildcard) Check() []*ConsistencyError {
	return x.check.Get(func() []*ConsistencyError {
		return rt.FlatMap(x.condition.ToSeq(), func(e Exp) []*ConsistencyError { return Consistency.CheckPure(e) })
	})
}

func (*DecreasesWildcard) ProductPrefix() string    { return "DecreasesWildcard" }
func (x *DecreasesWildcard) ProductElements() []any { return []any{x.condition} }
func (x *DecreasesWildcard) ConstructFrom(args []any) any {
	return NewDecreasesWildcard(rt.CastOption[Exp](args[0]), rt.As[Position](args[1]), rt.As[Info](args[2]), rt.As[ErrorTrafo](args[3]))
}

// DecreasesStar is the case class DecreasesStar() extends DecreasesClause:
// expression representing the decreases star option (possibly non terminating).
type DecreasesStar struct {
	DecreasesClauseBase
}

func NewDecreasesStar(pos Position, info Info, errT ErrorTrafo) *DecreasesStar {
	x := &DecreasesStar{}
	x.condition = rt.None[Exp]()
	x.pos, x.info, x.errT = pos, info, errT
	x.InitSelf(x)
	return x
}

// NewDecreasesStarDefault applies the original secondary metadata defaults.
func NewDecreasesStarDefault() *DecreasesStar {
	return NewDecreasesStar(NoPosition, NoInfo, NoTrafos)
}

// ExtensionIsPure is override val extensionIsPure: Boolean = true.
func (*DecreasesStar) ExtensionIsPure() bool { return true }

// ExtensionSubnodes is override val extensionSubnodes: Seq[Node] = Nil.
func (*DecreasesStar) ExtensionSubnodes() []Node { return nil }

// Typ is override val typ: Type = Bool.
func (*DecreasesStar) Typ() Type { return Bool }

// PrettyPrint is override lazy val prettyPrint = text("decreases *").
func (x *DecreasesStar) PrettyPrint() Cont {
	return x.prettyPrint.Get(func() Cont { return FastPrettyPrinter.Text("decreases *") })
}

func (*DecreasesStar) ProductPrefix() string    { return "DecreasesStar" }
func (x *DecreasesStar) ProductElements() []any { return []any{} }
func (x *DecreasesStar) ConstructFrom(args []any) any {
	return NewDecreasesStar(rt.As[Position](args[0]), rt.As[Info](args[1]), rt.As[ErrorTrafo](args[2]))
}

// DecreasesSpecification is the case class DecreasesSpecification(tuple: Option[DecreasesTuple], wildcard: Option[DecreasesWildcard], star: Option[DecreasesStar]) extends Info:
// a decreases specification can contain at most one of each possible decreases clause; can be appended to an AST node as info (metadata).
//
// @param tuple    optional decreases tuple
// @param wildcard optional decreases wildcard
// @param star     optional decreases star
type DecreasesSpecification struct {
	plainInfo
	tuple    rt.Option[*DecreasesTuple]
	wildcard rt.Option[*DecreasesWildcard]
	star     rt.Option[*DecreasesStar]

	comment                 rt.Lazy[[]string]
	getTerminationCondition rt.Lazy[Exp]
	getTupleCondition       rt.Lazy[Exp]
}

func NewDecreasesSpecification(tuple rt.Option[*DecreasesTuple], wildcard rt.Option[*DecreasesWildcard], star rt.Option[*DecreasesStar]) *DecreasesSpecification {
	return &DecreasesSpecification{tuple: tuple, wildcard: wildcard, star: star}
}
func (*DecreasesSpecification) Is_Info()                                  {}
func (x *DecreasesSpecification) Tuple() rt.Option[*DecreasesTuple]       { return x.tuple }
func (x *DecreasesSpecification) Wildcard() rt.Option[*DecreasesWildcard] { return x.wildcard }
func (x *DecreasesSpecification) Star() rt.Option[*DecreasesStar]         { return x.star }

// Comment is override lazy val comment: Seq[String] = (tuple ++ wildcard ++ star).map(_.toString).toSeq: the comment of this metadata are the provided decreases clauses.
func (x *DecreasesSpecification) Comment() []string {
	return slices.Clone(x.comment.Get(x.computeComment))
}

func (x *DecreasesSpecification) computeComment() []string {
	var out []string
	if x.tuple.IsDefined() {
		out = append(out, x.tuple.Get().String())
	}
	if x.wildcard.IsDefined() {
		out = append(out, x.wildcard.Get().String())
	}
	if x.star.IsDefined() {
		out = append(out, x.star.Get().String())
	}
	return out
}

// IsCached is override val isCached: Boolean = false.
func (*DecreasesSpecification) IsCached() bool           { return false }
func (*DecreasesSpecification) ProductPrefix() string    { return "DecreasesSpecification" }
func (x *DecreasesSpecification) ProductElements() []any { return []any{x.tuple, x.wildcard, x.star} }

// GetTerminationCondition is lazy val getTerminationCondition: Exp: condition for which termination is proven or assumed (the disjunction of the tuple's and wildcard's condition).
func (x *DecreasesSpecification) GetTerminationCondition() Exp {
	return x.getTerminationCondition.Get(x.computeTerminationCondition)
}

func (x *DecreasesSpecification) computeTerminationCondition() Exp {
	if x.tuple.IsDefined() && x.wildcard.IsDefined() {
		var tc Exp = NewTrueLit(NoPosition, NoInfo, NoTrafos)
		if x.tuple.Get().Condition().IsDefined() {
			tc = x.tuple.Get().Condition().Get()
		}
		var wc Exp = NewTrueLit(NoPosition, NoInfo, NoTrafos)
		if x.wildcard.Get().Condition().IsDefined() {
			wc = x.wildcard.Get().Condition().Get()
		}
		return NewOr(tc, wc, NoPosition, NoInfo, NoTrafos)
	}
	if x.tuple.IsDefined() {
		if x.tuple.Get().Condition().IsDefined() {
			return x.tuple.Get().Condition().Get()
		}
		return NewTrueLit(NoPosition, NoInfo, NoTrafos)
	}
	if x.wildcard.IsDefined() {
		if x.wildcard.Get().Condition().IsDefined() {
			return x.wildcard.Get().Condition().Get()
		}
		return NewTrueLit(NoPosition, NoInfo, NoTrafos)
	}
	return NewFalseLit(NoPosition, NoInfo, NoTrafos)
}

// GetTupleCondition is lazy val getTupleCondition: Exp: condition for which the tuple is proven to decrease (the default for a tuple without condition is true; if no tuple is given false).
func (x *DecreasesSpecification) GetTupleCondition() Exp {
	return x.getTupleCondition.Get(x.computeTupleCondition)
}

func (x *DecreasesSpecification) computeTupleCondition() Exp {
	if x.tuple.IsDefined() {
		if x.tuple.Get().Condition().IsDefined() {
			return x.tuple.Get().Condition().Get()
		}
		return NewTrueLit(NoPosition, NoInfo, NoTrafos)
	}
	return NewFalseLit(NoPosition, NoInfo, NoTrafos)
}

// AppendToFunction is def appendToFunction(f: Function): Function: copy of f with this (Info) appended to.
func (x *DecreasesSpecification) AppendToFunction(f *Function) *Function {
	newInfo := MakeInfoPair.Apply(x, f.Info())
	return NewFunction(f.Name(), f.formalArgs, f.Typ(), f.Pres(), f.Posts(), f.Body(), f.Pos(), newInfo, f.ErrT())
}

// AppendToMethod is def appendToMethod(m: Method): Method: copy of m with this (Info) appended to.
func (x *DecreasesSpecification) AppendToMethod(m *Method) *Method {
	newInfo := MakeInfoPair.Apply(x, m.Info())
	return NewMethod(m.Name(), m.formalArgs, m.FormalReturns(), m.Pres(), m.Posts(), m.Body(), m.Pos(), newInfo, m.ErrT())
}

// AppendToWhile is def appendToWhile(w: While): While: copy of w with this (Info) appended to.
func (x *DecreasesSpecification) AppendToWhile(w *While) *While {
	newInfo := MakeInfoPair.Apply(x, w.Info())
	return NewWhile(w.Cond(), w.Invs(), w.Body(), w.Pos(), newInfo, w.ErrT())
}

// DecreasesSpecificationObjT is the object DecreasesSpecification.
type DecreasesSpecificationObjT struct{ _ byte }

// DecreasesSpecificationObj is the singleton object DecreasesSpecification.
var DecreasesSpecificationObj = &DecreasesSpecificationObjT{}

// Apply is def apply(): DecreasesSpecification = DecreasesSpecification(None, None, None): an empty DecreasesSpecification (without any decreases clause specified).
func (*DecreasesSpecificationObjT) Apply() *DecreasesSpecification {
	return NewDecreasesSpecification(rt.None[*DecreasesTuple](), rt.None[*DecreasesWildcard](), rt.None[*DecreasesStar]())
}

// FromNode is def fromNode(n: Node): DecreasesSpecification: DecreasesSpecification attached to n (if exists), otherwise, an empty DecreasesSpecification.
func (*DecreasesSpecificationObjT) FromNode(n Node) *DecreasesSpecification {
	if i, ok := n.(Infoed); ok {
		if spec := Info_GetUniqueInfo[*DecreasesSpecification](i.Info()); spec.IsDefined() {
			return spec.Get()
		}
	}
	return DecreasesSpecificationObj.Apply()
}

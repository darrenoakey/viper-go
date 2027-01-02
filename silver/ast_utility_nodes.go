// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/ast/utility/Nodes.scala

package silver

import (
	"fmt"

	"github.com/darrenoakey/viper-go/rt"
)

// NodesT is the Scala object Nodes: utility methods for AST nodes.
type NodesT struct{ _ byte }

// Nodes is the singleton value of object Nodes.
var Nodes = &NodesT{}

// Subnodes returns a list of all direct sub-nodes of this node. The type of nodes is
// included in this list only for declarations (but not for expressions, for
// instance).
//
// Furthermore, pointers to declarations are not included either (e.g., the
// `field` (which is of type `Node`) of a `FieldAccess`), and neither are
// non-`Node` children (e.g., the `predicateName` (a `String`) of a
// `PredicateAccess`).
//
// As a consequence, it is not sufficient to compare the subnodes of two
// nodes for equality if one has to compare those two nodes for equality.
func (*NodesT) Subnodes(n Node) []Node {
	var subnodesWithType []Node
	switch n := n.(type) {
	case *Trigger:
		subnodesWithType = rt.Up[Node](n.Exps())
	case *Program:
		subnodesWithType = rt.Concat(
			rt.Up[Node](n.Domains()),
			rt.Up[Node](n.Fields()),
			rt.Up[Node](n.Functions()),
			rt.Up[Node](n.Predicates()),
			rt.Up[Node](n.Methods()),
			rt.Up[Node](n.Extensions()))
	case Member:
		switch m := m_(n).(type) {
		case *Field:
			subnodesWithType = nil
		case *Function:
			subnodesWithType = rt.Concat(
				rt.Up[Node](m.FormalArgs()),
				rt.Up[Node](m.Pres()),
				rt.Up[Node](m.Posts()),
				rt.Up[Node](m.Body().ToSeq()))
		case *Method:
			subnodesWithType = rt.Concat(
				rt.Up[Node](m.FormalArgs()),
				rt.Up[Node](m.FormalReturns()),
				rt.Up[Node](m.Pres()),
				rt.Up[Node](m.Posts()),
				rt.Up[Node](m.Body().ToSeq()))
		case *Predicate:
			subnodesWithType = rt.Concat(
				rt.Up[Node](m.FormalArgs()),
				rt.Up[Node](m.Body().ToSeq()))
		case *Domain:
			subnodesWithType = rt.Concat(
				rt.Up[Node](m.Functions()),
				rt.Up[Node](m.Axioms()),
				rt.Up[Node](m.TypVars()))
		case ExtensionMember:
			subnodesWithType = m.ExtensionSubnodes()
		default:
			panic(rt.NewMatchError(m))
		}
	case DomainMember:
		switch dm := dm_(n).(type) {
		case DomainAxiom:
			subnodesWithType = []Node{dm.Exp()}
		case *DomainFunc:
			subnodesWithType = rt.Up[Node](dm.FormalArgs())
		default:
			panic(rt.NewMatchError(dm))
		}
	case Stmt:
		switch s := n.(type) {
		case *NewStmt:
			subnodesWithType = append([]Node{s.Lhs()}, rt.Up[Node](s.Fields())...)
		case *LocalVarAssign:
			subnodesWithType = []Node{s.Lhs(), s.Rhs()}
		case *FieldAssign:
			subnodesWithType = []Node{s.Lhs(), s.Rhs()}
		case *Fold:
			subnodesWithType = []Node{s.Acc()}
		case *Unfold:
			subnodesWithType = []Node{s.Acc()}
		case *Package:
			subnodesWithType = []Node{s.Wand(), s.ProofScript()}
		case *Apply:
			subnodesWithType = []Node{s.Exp()}
		case *Inhale:
			subnodesWithType = []Node{s.Exp()}
		case *Exhale:
			subnodesWithType = []Node{s.Exp()}
		case *Assert:
			subnodesWithType = []Node{s.Exp()}
		case *Assume:
			subnodesWithType = []Node{s.Exp()}
		case *MethodCall:
			subnodesWithType = rt.Concat(rt.Up[Node](s.Args()), rt.Up[Node](s.Targets()))
		case *Seqn:
			subnodesWithType = rt.Concat(rt.Up[Node](s.Ss()), localVarDeclsOf(s.ScopedSeqnDeclarations()))
		case *While:
			subnodesWithType = rt.Concat([]Node{s.Cond()}, rt.Up[Node](s.Invs()), []Node{s.Body()})
		case *If:
			subnodesWithType = []Node{s.Cond(), s.Thn(), s.Els()}
		case *Label:
			subnodesWithType = rt.Up[Node](s.Invs())
		case *Goto:
			subnodesWithType = nil
		case *LocalVarDeclStmt:
			subnodesWithType = []Node{s.Decl()}
		case *Quasihavoc:
			subnodesWithType = rt.Append[Node](rt.Up[Node](s.Lhs().ToSeq()), s.Exp())
		case *Quasihavocall:
			subnodesWithType = rt.Append[Node](rt.Concat(rt.Up[Node](s.Vars()), rt.Up[Node](s.Lhs().ToSeq())), s.Exp())
		case ExtensionStmt:
			subnodesWithType = s.ExtensionSubnodes()
		default:
			panic(rt.NewMatchError(s))
		}
	case *LocalVarDecl:
		subnodesWithType = nil
	case *UnnamedLocalVarDecl:
		subnodesWithType = nil
	case Exp:
		// Note: If you have to update this pattern match to make it exhaustive, it
		// might also be necessary to update the PrettyPrinter.toParenDoc method.
		switch e := n.(type) {
		case Literal:
			subnodesWithType = nil
		case AbstractLocalVar:
			subnodesWithType = nil
		case *FieldAccess:
			subnodesWithType = []Node{e.Rcv()}
		case *PredicateAccess:
			subnodesWithType = rt.Up[Node](e.Args2())
		case *PredicateAccessPredicate:
			subnodesWithType = rt.Concat([]Node{e.Loc()}, rt.Up[Node](e.PermExp().ToSeq()))
		case *Unfolding:
			subnodesWithType = []Node{e.Acc(), e.Body()}
		case *Applying:
			subnodesWithType = []Node{e.Wand(), e.Body()}
		case *Asserting:
			subnodesWithType = []Node{e.A(), e.Body()}
		case *Old:
			subnodesWithType = []Node{e.Exp()}
		case *CondExp:
			subnodesWithType = []Node{e.Cond(), e.Thn(), e.Els()}
		case *Let:
			subnodesWithType = []Node{e.Variable(), e.Exp(), e.Body()}
		case *Exists:
			subnodesWithType = rt.Concat(rt.Up[Node](e.Variables()), rt.Up[Node](e.Triggers()), []Node{e.Exp()})
		case *Forall:
			subnodesWithType = rt.Concat(rt.Up[Node](e.Variables()), rt.Up[Node](e.Triggers()), []Node{e.Exp()})
		case *ForPerm:
			subnodesWithType = rt.Concat(rt.Up[Node](e.Variables()), []Node{e.Resource(), e.Body()})
		case *InhaleExhaleExp:
			subnodesWithType = []Node{e.In(), e.Ex()}
		case *WildcardPerm:
			subnodesWithType = nil
		case *FullPerm:
			subnodesWithType = nil
		case *NoPerm:
			subnodesWithType = nil
		case *EpsilonPerm:
			subnodesWithType = nil
		case *CurrentPerm:
			subnodesWithType = []Node{e.Res()}
		case *FractionalPerm:
			subnodesWithType = []Node{e.Left(), e.Right()}
		case *MagicWand:
			subnodesWithType = []Node{e.Left(), e.Right()}
		// [2018-10-09 Malte] Only here since a MagicWand is a Resource ("location "), a
		// ResourceAccess and an AccessPredicate. If the latter case were matched here, then
		// accessPredicate.loc would be accessPredicate again, and we would have an infinite
		// recursion here.
		case AccessPredicate:
			subnodesWithType = []Node{e.Loc(), e.Perm()}
		case BinExp:
			subnodesWithType = []Node{e.Left(), e.Right()}
		case UnExp:
			subnodesWithType = []Node{e.Exp()}
		case *FuncApp:
			subnodesWithType = rt.Up[Node](e.Args())
		case *DomainFuncApp:
			typVarMap := rt.ScalaMapEntries(e.TypVarMap())
			subnodesWithType = rt.Concat(rt.Up[Node](e.Args()),
				rt.Map1(typVarMap, func(kv rt.Tuple2[*TypeVar, Type]) Node { return kv.F1 }),
				rt.Map1(typVarMap, func(kv rt.Tuple2[*TypeVar, Type]) Node { return kv.F2 }))
		case *BackendFuncApp:
			subnodesWithType = rt.Up[Node](e.Args())

		case *EmptySeq:
			subnodesWithType = []Node{e.ElemTyp()}
		case *ExplicitSeq:
			subnodesWithType = rt.Up[Node](e.Elems())
		case *RangeSeq:
			subnodesWithType = []Node{e.Low(), e.High()}
		case *SeqAppend:
			subnodesWithType = []Node{e.Left(), e.Right()}
		case *SeqIndex:
			subnodesWithType = []Node{e.S(), e.Idx()}
		case *SeqTake:
			subnodesWithType = []Node{e.S(), e.N()}
		case *SeqDrop:
			subnodesWithType = []Node{e.S(), e.N()}
		case *SeqContains:
			subnodesWithType = []Node{e.Elem(), e.S()}
		case *SeqUpdate:
			subnodesWithType = []Node{e.S(), e.Idx(), e.Elem()}
		case *SeqLength:
			subnodesWithType = []Node{e.S()}

		case *EmptySet:
			subnodesWithType = []Node{e.ElemTyp()}
		case *ExplicitSet:
			subnodesWithType = rt.Up[Node](e.Elems())
		case *EmptyMultiset:
			subnodesWithType = []Node{e.ElemTyp()}
		case *ExplicitMultiset:
			subnodesWithType = rt.Up[Node](e.Elems())

		case *EmptyMap:
			subnodesWithType = []Node{e.KeyType(), e.ValueType()}
		case *ExplicitMap:
			subnodesWithType = rt.Up[Node](e.Elems())
		case *Maplet:
			subnodesWithType = []Node{e.Key(), e.Value()}
		case *MapUpdate:
			subnodesWithType = []Node{e.Base(), e.Key(), e.Value()}
		case *MapLookup:
			subnodesWithType = []Node{e.Base(), e.Key()}
		case *MapContains:
			subnodesWithType = []Node{e.Key(), e.Base()}
		case *MapCardinality:
			subnodesWithType = []Node{e.Base()}
		case *MapDomain:
			subnodesWithType = []Node{e.Base()}
		case *MapRange:
			subnodesWithType = []Node{e.Base()}

		case ExtensionExp:
			subnodesWithType = e.ExtensionSubnodes()
		default:
			panic(rt.NewMatchError(e))
		}
	case Type:
		subnodesWithType = nil
	default:
		panic(rt.NewMatchError(n))
	}
	if t, ok := n.(Typed); ok {
		return append(append([]Node{}, subnodesWithType...), t.Typ())
	}
	return subnodesWithType
}

// Children returns a pair `(xs, ys)` of sequences, where `xs` are the subnodes
// returned by [[Nodes.subnodes()]], and where `ys` are all other relevant
// children of the given `node`.
//
// "Relevant" is best described by the following use-case for `children`:
// Assume a verification in process, and two `FieldAccess` nodes, e.g.,
// `FieldAccess(e1, f1)` and `FieldAccess(e2, f2)`, where `e1` and `e2` are
// expressions denoting the receivers, and where `f1` and `f2` denote
// fields.
// The task is to compare both nodes for semantic equality, i.e.,
// they are equal if (i) the values of `e1` and `e2` are semantically
// equivalent (in some state, say, the current one), and if `f1` and `f2`
// denote the same field, i.e., if they are equivalent in the sense of
// object equality.
// This type of equality can be implemented by using the verifier to decide
// equality between the subnodes (`xs` from above), and object equality to
// decide equality between the other relevant children (`ys` from above).
//
// In order to support this use-case, `ys` thus neither includes positional
// information, nor comments or other meta-data.
func (*NodesT) Children(node Node) ([]Node, []any) {
	// This match is only exhaustive if all concrete instances of `Node` extend
	// `Product`, which, for example, is the case for case classes.
	//
	// Elements of the productIterator that are `Traversable`s but not `Node`s
	// themselves are effectively flattened (cannot call `t.flatten` directly
	// because of a missing implicit).
	p, ok := node.(interface{ ProductElements() []any })
	if !ok {
		panic(rt.NewMatchError(node))
	}
	var relevantChildren []any
	for _, e := range p.ProductElements() {
		if xs, isIterable := rt.AsIterable(e); isIterable {
			if _, isNode := e.(Node); !isNode {
				relevantChildren = append(relevantChildren, xs...)
				continue
			}
		}
		relevantChildren = append(relevantChildren, e)
	}
	var xs []Node
	var ys []any
	for _, c := range relevantChildren {
		if cn, isNode := c.(Node); isNode {
			xs = append(xs, cn)
		} else {
			ys = append(ys, c)
		}
	}
	return xs, ys
}

// MemberReferencingNodes returns all subnodes of `root` that reference (other) Silver member.
// The returned sequence may contain `root` itself, and it may contain
// duplicates.
func (*NodesT) MemberReferencingNodes(root Node) []Node {
	var collected []Node

	// root visit { ... }
	Visitor.VisitDefined(root, Nodes.Subnodes, func(n Node) bool {
		switch n.(type) {
		case *MethodCall, *FuncApp, *Unfolding, *Unfold, *Fold:
			return true
		}
		return false
	}, func(n Node) struct{} {
		switch n.(type) {
		case *MethodCall, *FuncApp, *Unfolding, *Unfold, *Fold:
			collected = append(collected, n)
			return struct{}{}
		}
		panic(rt.NewMatchError(n))
	})

	return collected
}

// ReferencedMembers returns all members that are referenced from inside `root`.
// The returned sequence may contain `root` itself, and it it duplicate-free.
func (*NodesT) ReferencedMembers(root Node, program *Program) []Member {
	var mapped []Member
	for _, n := range Nodes.MemberReferencingNodes(root) {
		switch n := n.(type) {
		case *MethodCall:
			mapped = append(mapped, program.FindMethod(n.MethodName()))
		case *FuncApp:
			mapped = append(mapped, program.FindFunction(n.Funcname()))
		case *Unfolding:
			mapped = append(mapped, program.FindPredicate(rt.As[*PredicateAccess](n.Acc().Loc()).PredicateName()))
		case *Unfold:
			mapped = append(mapped, program.FindPredicate(rt.As[*PredicateAccess](n.Acc().Loc()).PredicateName()))
		case *Fold:
			mapped = append(mapped, program.FindPredicate(rt.As[*PredicateAccess](n.Acc().Loc()).PredicateName()))
		default:
			panic(rt.NewRuntimeException(fmt.Sprintf("Unexpected node %s", rt.Str(n))))
		}
	}
	return rt.Distinct(mapped)
}

// m_ and dm_ re-type a value already matched by an outer case, so that the
// inner type switch has the same static type as the Scala inner match.
func m_(n Node) Member        { return n.(Member) }
func dm_(n Node) DomainMember { return n.(DomainMember) }

// localVarDeclsOf is `scopedDecls.collect { case l: LocalVarDecl => l }`.
func localVarDeclsOf(ds []Declaration) []Node {
	var out []Node
	for _, d := range ds {
		if l, ok := d.(*LocalVarDecl); ok {
			out = append(out, l)
		}
	}
	return out
}

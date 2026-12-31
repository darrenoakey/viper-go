// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.

// Tests of the debug nodes that Silicon 0ca1f3f262b8501cd31179cf82f9a72108b75fc9 (viperproject/silicon#1040) introduced.
// Upstream has no tests for them. The expected values follow from DebugExp.scala, PathConditions.scala and Utils.scala.

package silicon

import (
	"slices"
	"strings"
	"testing"

	"github.com/darrenoakey/viper-go/rt"
	"github.com/darrenoakey/viper-go/silver"
)

func debugTestConfig(t *testing.T) {
	t.Helper()
	config := NewConfig([]string{"--enableDebugging", "--ignoreFile", "none.vpr"})
	if message, failed := config.Error().Unpack(); failed {
		t.Fatal(message)
	}
	before := VerifierObj.Config()
	VerifierObj.SetConfig(config)
	t.Cleanup(func() { VerifierObj.SetConfig(before) })
}

func boolVar(name string) *Var {
	return VarObj.Apply(rt.T3[Identifier, Sort, bool](IdentifierObj.Apply(name), Bool, false))
}

func boolExp(name string) silver.Exp {
	return silver.NewLocalVar(name, silver.Bool, silver.NoPosition, silver.NoInfo, silver.NoTrafos)
}

func debugLeaf(name string, internal bool) *DebugExp {
	return DebugExpObj.Apply(rt.None[string](), internal, boolVar(name), rt.Some(boolExp(name)), rt.Some(boolExp(name)))
}

func terms(names ...string) *InsertionOrderedSet[Term] {
	out := InsertionOrderedSetObj_Empty[Term]()
	for _, name := range names {
		out = out.Incl(boolVar(name))
	}
	return out
}

func wantTerms(t *testing.T, got, want *InsertionOrderedSet[Term]) {
	t.Helper()
	if !rt.Equal(got, want) {
		t.Errorf("terms %v, want %v", got, want)
	}
}

func TestDebugGroupTermsAndRemoval(t *testing.T) {
	debugTestConfig(t)
	a, b, c := debugLeaf("a", false), debugLeaf("b", false), debugLeaf("c", true)
	againA := debugLeaf("a", false)
	inner := DebugGroupObj.Apply2("inner", []AnyDebugNode{againA, c})
	outer := DebugGroupObj.Apply2("outer", []AnyDebugNode{a, b, inner})
	wantTerms(t, outer.ActualTerms(), terms("a", "b", "c"))

	// The decider replaces the terms of a group by those it assumed. The children stay as they are.
	assumed := outer.WithTerms(terms("a", "c"))
	wantTerms(t, assumed.ActualTerms(), terms("a", "c"))
	if assumed.Id() != outer.Id() || assumed.Children().Len() != 3 {
		t.Errorf("WithTerms changed the group: %v", assumed)
	}

	// b goes with its node; a stays, because another child still contributes it.
	removed := outer.RemoveChildrenById([]int{a.Id(), b.Id()})
	wantTerms(t, removed.ActualTerms(), terms("a", "c"))
	wantTerms(t, removed.RemoveChildrenById([]int{againA.Id()}).ActualTerms(), terms("c"))

	find := func(id int) rt.Option[AnyDebugNode] { return outer.GetNodeWithId(id, debugNodeSet{}) }
	if got, ok := find(c.Id()).Unpack(); !ok || got.Id() != c.Id() {
		t.Errorf("node %d not found", c.Id())
	}
	if find(-1).IsDefined() {
		t.Error("found a node that does not exist")
	}
	if inner.IsInternal() || !DebugGroupObj.Apply2("all internal", []AnyDebugNode{c}).IsInternal() {
		t.Error("a group is internal exactly if all its children are")
	}
}

func TestDebugNodeStrings(t *testing.T) {
	debugTestConfig(t)
	config := NewDebugPrintConfiguration()
	shown, hidden := debugLeaf("x", false), debugLeaf("y", true)
	group := DebugGroupObj.Apply2("G", []AnyDebugNode{shown, hidden})
	text := group.String3(config)
	if !strings.Contains(text, "] G:\n") || !strings.HasSuffix(text, "] x") {
		t.Errorf("without internal nodes: %q", text)
	}
	config.SetIsPrintInternalEnabled(true)
	if text := group.String3(config); !strings.HasSuffix(text, "] y") {
		t.Errorf("with internal nodes: %q", text)
	}
	config.SetNChildrenToShow(1)
	if text := group.String3(config); !strings.HasSuffix(text, "] x\n\t\t[...]") {
		t.Errorf("with one child shown: %q", text)
	}
	for _, c := range []struct {
		description rt.Option[string]
		internal    bool
		exp         rt.Option[silver.Exp]
		want        string
	}{
		{rt.Some("D"), false, rt.Some(boolExp("x")), "D: x"},
		{rt.Some("D"), false, rt.None[silver.Exp](), "D"},
		{rt.Some("D"), true, rt.None[silver.Exp](), "D (internal)"},
		{rt.None[string](), false, rt.Some(boolExp("x")), "x"},
		{rt.None[string](), false, rt.None[silver.Exp](), "Assumption (no expression)"},
		{rt.None[string](), true, rt.None[silver.Exp](), "Internal assumption"},
	} {
		if got := DebugExpObj.Apply(c.description, c.internal, boolVar("x"), c.exp, c.exp).Display(NewDebugPrintConfiguration()); got != c.want {
			t.Errorf("Display() = %q, want %q", got, c.want)
		}
	}
}

func TestDebugNodesOfPathConditions(t *testing.T) {
	debugTestConfig(t)
	pcs := NewLayeredPathConditionStack()
	assume := func(name string) {
		pcs.Add(boolVar(name), rt.None[int]())
		pcs.AddDebugNode(debugLeaf(name, false))
	}
	assume("before")
	pcs.PushScope()
	pcs.SetCurrentBranchCondition(boolVar("c"), rt.T2(boolExp("c"), rt.Some(boolExp("c"))))
	assume("c")
	assume("p")

	// The implication holds p but not the branch condition itself, and records the term that Conditionalized assumes.
	var implications []*DebugImplication
	for _, node := range pcs.ConditionalizedExp() {
		if implication, ok := node.(*DebugImplication); ok {
			implications = append(implications, implication)
		}
	}
	if len(implications) != 1 {
		t.Fatalf("%d implications in %v, want 1", len(implications), pcs.ConditionalizedExp())
	}
	wantTerms(t, DebugGroupNodeObj.TermsOf(implications[0].Children().Iterator()), terms("p"))
	for _, term := range implications[0].ActualTerms().Iterator() {
		if !slices.ContainsFunc(pcs.Conditionalized(), func(x Term) bool { return rt.Equal(x, term) }) {
			t.Errorf("recorded %v, but Conditionalized() = %v", term, pcs.Conditionalized())
		}
	}

	// Every quantified node records a quantification that Quantified creates.
	q := boolVar("q")
	_, quantifications := pcs.Quantified(Forall, []*Var{q}, nil, "name", false, TrueObj)
	_, nodes := pcs.QuantifiedExp(Forall, []silver.Exp{boolExp("q")}, []*Var{q}, nil, nil, "name", false, TrueObj)
	if nodes.Len() != len(quantifications) {
		t.Fatalf("%d nodes for %d quantifications", nodes.Len(), len(quantifications))
	}
	for i, node := range nodes.Iterator() {
		wantTerms(t, node.(*DebugQuantifier).ActualTerms(), InsertionOrderedSetObj_Apply2[Term](quantifications[i]))
	}
}

func TestReferenceDisjointnessExpressions(t *testing.T) {
	debugTestConfig(t)
	ref := func(name string) *Var {
		return VarObj.Apply(rt.T3[Identifier, Sort, bool](IdentifierObj.Apply(name), Ref, false))
	}
	refExp := func(name string) silver.AbstractLocalVar {
		return silver.NewLocalVar(name, silver.Ref, silver.NoPosition, silver.NoInfo, silver.NoTrafos)
	}
	// Two names for one term give one assumption, and an entry with an expression wins over one without.
	store := StoreObj.Apply().
		Plus(rt.T2(refExp("u"), rt.T2[Term](ref("y"), rt.None[silver.Exp]()))).
		Plus(rt.T2(refExp("v"), rt.T2[Term](ref("y"), rt.Some[silver.Exp](refExp("y"))))).
		Plus(rt.T2(refExp("x"), rt.T2[Term](ref("x"), rt.Some[silver.Exp](refExp("x")))))
	s := newStateFrom(StateFields{g: store, h: HeapObj.Apply()})
	got := UtilsPkgObj.ComputeReferenceDisjointnesses(s, ref("x"), rt.Some[silver.Exp](refExp("x")), rt.Some("label"))
	if len(got) != 1 || !rt.Equal(got[0].F1, ref("x").BangEqEq(ref("y"))) {
		t.Fatalf("got %v, want only x != y", got)
	}
	if e, ok := got[0].F2.Unpack(); !ok || e.String() != "x != y" {
		t.Errorf("expression %v, want x != y", got[0].F2)
	}
	if got := UtilsPkgObj.ComputeReferenceDisjointnesses(s, ref("x"), rt.None[silver.Exp](), rt.None[string]()); len(got) != 1 || got[0].F2.IsDefined() {
		t.Errorf("outside debug mode: %v, want one term without an expression", got)
	}
}

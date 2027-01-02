// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2026 ETH Zurich.

// Source: Silicon src/main/scala/debugger/DebugExp.scala

package silicon

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	silver "github.com/darrenoakey/viper-go/silver"

	"github.com/darrenoakey/viper-go/rt"
)

// DebugCounterT is the object DebugCounter.
type DebugCounterT struct {
	idCounter atomic.Int32
}

var DebugCounter = &DebugCounterT{}

func (o *DebugCounterT) Next() int { return int(o.idCounter.Add(1) - 1) }

/* -------------------------------------------------------------------------------------------- *
 * Traits                                                                                       *
 * -------------------------------------------------------------------------------------------- */

// debugNodeSet is the Go stand-in for mutable.HashSet[AnyDebugNode] (passed by reference).
type debugNodeSet = map[AnyDebugNode]bool

// DebugNode is the sealed trait DebugNode[Self].
//
// A node is either a single assumption of a particular type, or a DebugGroupNode with children.
// Group nodes should not have terms or expressions themselves, but only with respect to their children.
type DebugNode interface {
	Is_DebugNode()
	Id() int
	Description() rt.Option[string]
	IsInternal() bool
	IsGlobal() bool

	GetNodeWithId(soughtId int, visited debugNodeSet) rt.Option[AnyDebugNode]

	// The string forms are used by the debugger, and include indents, newlines and ids.

	// String2 is toString(currDepth: Int, maxDepth: Int, config: DebugPrintConfiguration).
	String2(currDepth int, maxDepth int, config *DebugPrintConfiguration) string
	// String3 is toString(config: DebugPrintConfiguration).
	String3(config *DebugPrintConfiguration) string
	String() string
}

// DebugAssumptionNode is the sealed trait DebugAssumptionNode[Self].
//
// A leaf node holding a single assumption. DebugAssumptions need to be passed into 'Decider.assume'
// before the final term is known, so all extensions should implement 'awaitTerm' to delay construction.
type DebugAssumptionNode interface {
	DebugNode
	Is_DebugAssumptionNode()
	Term() Term
	FinalExp() rt.Option[silver.Exp]
	OriginalExp() rt.Option[silver.Exp]
	// Display is only the content of the node.
	Display(config *DebugPrintConfiguration) string
}

// DebugAssumptionNodeBase holds the state shared by all assumptions and the concrete members of DebugAssumptionNode.
type DebugAssumptionNodeBase struct {
	rt.SelfHolder
	id       int
	term     Term
	isGlobal rt.Lazy[bool]
}

func (b *DebugAssumptionNodeBase) this() DebugAssumptionNode { return b.Self().(DebugAssumptionNode) }

func (*DebugAssumptionNodeBase) Is_DebugNode()                      {}
func (*DebugAssumptionNodeBase) Is_DebugAssumptionNode()            {}
func (b *DebugAssumptionNodeBase) Id() int                          { return b.id }
func (b *DebugAssumptionNodeBase) Term() Term                       { return b.term }
func (*DebugAssumptionNodeBase) FinalExp() rt.Option[silver.Exp]    { return rt.None[silver.Exp]() }
func (*DebugAssumptionNodeBase) OriginalExp() rt.Option[silver.Exp] { return rt.None[silver.Exp]() }

func (b *DebugAssumptionNodeBase) IsGlobal() bool {
	return b.isGlobal.Get(func() bool { return PathConditions.IsGlobal(b.this().Term()) })
}

func (b *DebugAssumptionNodeBase) GetNodeWithId(soughtId int, visited debugNodeSet) rt.Option[AnyDebugNode] {
	if b.id == soughtId {
		return rt.Some[AnyDebugNode](b.this())
	}
	return rt.None[AnyDebugNode]()
}

// debugIndentTabs represents the original Scala StringOps.* on one tab.
func debugIndentTabs(count int32) string {
	if count <= 0 {
		return ""
	}
	return strings.Repeat("\t", int(count))
}

func (b *DebugAssumptionNodeBase) String2(currDepth int, maxDepth int, config *DebugPrintConfiguration) string {
	return debugIndentTabs(int32(currDepth)) + "\t[" + strconv.Itoa(b.id) + "] " + b.this().Display(config)
}

func (b *DebugAssumptionNodeBase) String3(config *DebugPrintConfiguration) string {
	return "\t[" + strconv.Itoa(b.id) + "] " + b.this().Display(config)
}

func (b *DebugAssumptionNodeBase) String() string {
	return b.this().String2(0, 6, NewDebugPrintConfiguration())
}

// DebugGroupNode is the sealed trait DebugGroupNode[Self]: a group of assumptions categorised together.
type DebugGroupNode interface {
	DebugNode
	Is_DebugGroupNode()
	Children() *InsertionOrderedSet[AnyDebugNode]
	// ActualTerms are the terms that were actually assumed for this group, which might not directly match children
	// because 'Decider.assume' filters known terms. Use actualTerms for verification, but children for display.
	ActualTerms() *InsertionOrderedSet[Term]
	RemoveChildrenById(ids []int) DebugGroupNode
	WithChildren(newChildren *InsertionOrderedSet[AnyDebugNode]) DebugGroupNode
	WithTerms(newTerms *InsertionOrderedSet[Term]) DebugGroupNode
	// HeaderString is the description or implication, etc.
	HeaderString(config *DebugPrintConfiguration) string
}

// DebugGroupNodeBase holds the state shared by all groups and the concrete members of DebugGroupNode.
type DebugGroupNodeBase struct {
	rt.SelfHolder
	id          int
	children    *InsertionOrderedSet[AnyDebugNode]
	actualTerms *InsertionOrderedSet[Term]
	isGlobal    rt.Lazy[bool]
}

func (b *DebugGroupNodeBase) this() DebugGroupNode { return b.Self().(DebugGroupNode) }

func (*DebugGroupNodeBase) Is_DebugNode()                                  {}
func (*DebugGroupNodeBase) Is_DebugGroupNode()                             {}
func (b *DebugGroupNodeBase) Id() int                                      { return b.id }
func (b *DebugGroupNodeBase) Children() *InsertionOrderedSet[AnyDebugNode] { return b.children }
func (b *DebugGroupNodeBase) ActualTerms() *InsertionOrderedSet[Term]      { return b.actualTerms }

// IsGlobal is based on the terms actually assumed (which the debugger replays), not on the children.
func (b *DebugGroupNodeBase) IsGlobal() bool {
	return b.isGlobal.Get(func() bool { return rt.Forall(b.actualTerms.Iterator(), PathConditions.IsGlobal) })
}

// RemoveChildrenById returns a copy of the group with any children matching 'ids' removed.
// The terms of removed children are removed from this group's terms. A removed child whose terms
// only occur as part of a larger term of this group (e.g. inside an implication) cannot be removed
// from that term; see SiliconDebugger.removeAssumptions, which reports such children.
func (b *DebugGroupNodeBase) RemoveChildrenById(ids []int) DebugGroupNode {
	newChildren := []AnyDebugNode{}
	for _, c := range b.children.Iterator() {
		if rt.Contains(ids, c.Id()) {
			continue
		}
		if group, ok := c.(DebugGroupNode); ok {
			newChildren = append(newChildren, group.RemoveChildrenById(ids))
		} else {
			newChildren = append(newChildren, c)
		}
	}
	return b.withRemainingChildren(InsertionOrderedSetObj_Apply4(newChildren))
}

// withRemainingChildren returns a copy with the given children, which replace the current ones, and without the terms
// that only the replaced children contributed.
func (b *DebugGroupNodeBase) withRemainingChildren(newChildren *InsertionOrderedSet[AnyDebugNode]) DebugGroupNode {
	removedTerms := insertionOrderedSetMinusMinus(DebugGroupNodeObj.TermsOf(b.children.Iterator()), DebugGroupNodeObj.TermsOf(newChildren.Iterator()))
	return b.this().WithChildren(newChildren).WithTerms(insertionOrderedSetMinusMinus(b.actualTerms, removedTerms))
}

// insertionOrderedSetMinusMinus is `a -- b`.
func insertionOrderedSetMinusMinus[E any](a, b *InsertionOrderedSet[E]) *InsertionOrderedSet[E] {
	for _, e := range b.Iterator() {
		a = a.Excl(e)
	}
	return a
}

func (b *DebugGroupNodeBase) GetNodeWithId(soughtId int, visited debugNodeSet) rt.Option[AnyDebugNode] {
	this := b.this()
	if visited[this] {
		return rt.None[AnyDebugNode]()
	}

	visited[this] = true
	if b.id == soughtId {
		return rt.Some[AnyDebugNode](this)
	}

	toSearch := b.children.Iterator()
	found := rt.None[AnyDebugNode]()
	for i := 0; found.IsEmpty() && i < len(toSearch); i++ {
		found = toSearch[i].GetNodeWithId(soughtId, visited)
	}
	return found
}

func (b *DebugGroupNodeBase) childrenToString(currDepth int, maxDepth int, config *DebugPrintConfiguration) string {
	printableChildren := rt.Filter(b.children.Iterator(), func(de AnyDebugNode) bool {
		return config.IsPrintInternalEnabled() || !de.IsInternal()
	})
	if len(printableChildren) == 0 {
		return ""
	}
	if maxDepth <= currDepth {
		return "\n" + debugIndentTabs(int32(currDepth) + 2) + "[...]"
	}
	resBuilder := &strings.Builder{}
	childrenToPrint := printableChildren
	if config.NChildrenToShow() > 0 {
		n := config.NChildrenToShow()
		childrenToPrint = printableChildren[:max(0, min(n, len(printableChildren)))]
	}
	for _, de := range childrenToPrint {
		resBuilder.WriteString("\n" + de.String2(int(int32(currDepth)+1), maxDepth, config))
	}
	if len(childrenToPrint) < len(printableChildren) {
		resBuilder.WriteString("\n\t" + debugIndentTabs(int32(currDepth) + 1) + "[...]")
	}
	return resBuilder.String()
}

func (b *DebugGroupNodeBase) String2(currDepth int, maxDepth int, config *DebugPrintConfiguration) string {
	this := b.this()
	if this.IsInternal() && !config.IsPrintInternalEnabled() {
		return ""
	}
	header := "\t" + debugIndentTabs(int32(currDepth)) + "[" + strconv.Itoa(b.id) + "] " + this.HeaderString(config)
	m := max(maxDepth, config.NodeToHierarchyLevelMap().GetOrElse(b.id, func() int { return 0 }))
	return header + b.childrenToString(currDepth, m, config)
}

func (b *DebugGroupNodeBase) String3(config *DebugPrintConfiguration) string {
	return b.this().String2(0, config.PrintHierarchyLevel(), config)
}

func (b *DebugGroupNodeBase) String() string {
	return b.this().String2(0, 6, NewDebugPrintConfiguration())
}

// DebugGroupNodeObjT is the companion object DebugGroupNode.
type DebugGroupNodeObjT struct{ _ byte }

var DebugGroupNodeObj = &DebugGroupNodeObjT{}

// TermsOf returns the terms recorded by the given nodes (for groups, their recorded terms, not those of their children).
func (*DebugGroupNodeObjT) TermsOf(nodes []AnyDebugNode) *InsertionOrderedSet[Term] {
	return InsertionOrderedSetObj_Apply4(rt.FlatMap(nodes, func(node AnyDebugNode) []Term {
		switch n := node.(type) {
		case DebugGroupNode:
			return n.ActualTerms().Iterator()
		case DebugAssumptionNode:
			return []Term{n.Term()}
		default:
			panic(rt.NewMatchError(node))
		}
	}))
}

func (o *DebugGroupNodeObjT) TermsOf2(node AnyDebugNode) *InsertionOrderedSet[Term] {
	return o.TermsOf([]AnyDebugNode{node})
}

/* -------------------------------------------------------------------------------------------- *
 * Assumptions                                                                                  *
 * -------------------------------------------------------------------------------------------- */

// debugSimplify is Simplifier.simplify(_, assumeWelldefinedness = true).
func debugSimplify(e silver.Exp) silver.Exp { return silver.Simplifier.Simplify(e, true) }

// DebugExp is the generic assumption type.
type DebugExp struct {
	DebugAssumptionNodeBase
	description rt.Option[string]
	isInternal  bool
	originalExp rt.Option[silver.Exp]
	finalExp    rt.Option[silver.Exp]
}

func NewDebugExp(id int, description rt.Option[string], isInternal bool, term Term, originalExp rt.Option[silver.Exp],
	finalExp rt.Option[silver.Exp]) *DebugExp {
	x := &DebugExp{description: description, isInternal: isInternal, originalExp: originalExp, finalExp: finalExp}
	x.id, x.term = id, term
	x.InitSelf(x)
	return x
}

func (x *DebugExp) Description() rt.Option[string]     { return x.description }
func (x *DebugExp) IsInternal() bool                   { return x.isInternal }
func (x *DebugExp) OriginalExp() rt.Option[silver.Exp] { return x.originalExp }
func (x *DebugExp) FinalExp() rt.Option[silver.Exp]    { return x.finalExp }

func (x *DebugExp) Display(config *DebugPrintConfiguration) string {
	d, hasDescription := x.description.Unpack()
	e, hasExp := x.finalExp.Unpack()
	switch {
	case hasDescription && config.PrintInternalTermRepresentation():
		return d + ": " + rt.Str(x.term)
	case hasDescription && hasExp:
		return d + ": " + rt.Str(e)
	case hasDescription:
		if x.isInternal {
			return d + " (internal)"
		}
		return d
	case config.PrintInternalTermRepresentation():
		return rt.Str(x.term)
	case hasExp:
		return rt.Str(e)
	case x.isInternal:
		return "Internal assumption"
	default:
		return "Assumption (no expression)"
	}
}

// DebugExpObjT is the companion object DebugExp.
type DebugExpObjT struct{ _ byte }

var DebugExpObj = &DebugExpObjT{}

func (*DebugExpObjT) Apply(description rt.Option[string], isInternal bool, term Term, originalExp rt.Option[silver.Exp],
	finalExp rt.Option[silver.Exp]) *DebugExp {
	originalExpSimplified := originalExp.Map(debugSimplify)
	finalExpSimplified := finalExp.Map(debugSimplify)
	return NewDebugExp(DebugCounter.Next(), description, isInternal, term, originalExpSimplified, finalExpSimplified)
}

func (o *DebugExpObjT) Apply2(term Term, originalExp rt.Option[silver.Exp], finalExp rt.Option[silver.Exp], isInternal bool) *DebugExp {
	return o.Apply(rt.None[string](), isInternal, term, originalExp, finalExp)
}

func (o *DebugExpObjT) AwaitTerm(description string, isInternal bool) PreDebugAssumption {
	return func(term Term) DebugAssumptionNode {
		return o.Apply(rt.Some(description), isInternal, term, rt.None[silver.Exp](), rt.None[silver.Exp]())
	}
}

func (o *DebugExpObjT) AwaitTerm2(originalExp silver.Exp, finalExp silver.Exp) PreDebugAssumption {
	return func(term Term) DebugAssumptionNode {
		return o.Apply(rt.None[string](), false, term, rt.Some(originalExp), rt.Some(finalExp))
	}
}

func (o *DebugExpObjT) AwaitTerm3(originalExp rt.Option[silver.Exp], finalExp rt.Option[silver.Exp]) PreDebugAssumption {
	return func(term Term) DebugAssumptionNode {
		return o.Apply(rt.None[string](), false, term, originalExp, finalExp)
	}
}

func (o *DebugExpObjT) AwaitTerm4(description string, originalExp silver.Exp, finalExp silver.Exp, isInternal bool) PreDebugAssumption {
	return func(term Term) DebugAssumptionNode {
		return o.Apply(rt.Some(description), isInternal, term, rt.Some(originalExp), rt.Some(finalExp))
	}
}

type DebugPrecondition struct {
	DebugAssumptionNodeBase
	funExp    *silver.FuncApp
	finalArgs rt.Option[[]silver.Exp]
	heapLabel HeapLabel
}

func cloneDebugPreconditionArgs(args rt.Option[[]silver.Exp]) rt.Option[[]silver.Exp] {
	if values, ok := args.Unpack(); ok {
		return rt.Some(slices.Clone(values))
	}
	return rt.None[[]silver.Exp]()
}

func NewDebugPrecondition(id int, term Term, funExp *silver.FuncApp, finalArgs rt.Option[[]silver.Exp], heapLabel HeapLabel) *DebugPrecondition {
	x := &DebugPrecondition{funExp: funExp, finalArgs: cloneDebugPreconditionArgs(finalArgs), heapLabel: heapLabel}
	x.id, x.term = id, term
	x.InitSelf(x)
	return x
}

func (x *DebugPrecondition) FunExp() *silver.FuncApp            { return x.funExp }
func (x *DebugPrecondition) FinalArgs() rt.Option[[]silver.Exp] { return cloneDebugPreconditionArgs(x.finalArgs) }
func (x *DebugPrecondition) HeapLabel() HeapLabel               { return x.heapLabel }

func (x *DebugPrecondition) Description() rt.Option[string] {
	return rt.Some("Precondition of " + x.funExp.Funcname() + "(" + rt.MkString(x.funExp.Args(), "", ", ", "") + ") holds")
}

func (*DebugPrecondition) IsInternal() bool { return true }

func (x *DebugPrecondition) OriginalExp() rt.Option[silver.Exp] {
	return rt.Some[silver.Exp](x.funExp)
}

func (x *DebugPrecondition) Display(config *DebugPrintConfiguration) string {
	if config.PrintInternalTermRepresentation() {
		return x.Description().Get() + ": " + rt.Str(x.term)
	}
	return x.Description().Get()
}

// DebugPreconditionObjT is the companion object DebugPrecondition.
type DebugPreconditionObjT struct{ _ byte }

var DebugPreconditionObj = &DebugPreconditionObjT{}

func (*DebugPreconditionObjT) Apply(term Term, funExp *silver.FuncApp, finalArgs rt.Option[[]silver.Exp], heapLabel HeapLabel) *DebugPrecondition {
	return NewDebugPrecondition(DebugCounter.Next(), term, funExp, finalArgs, heapLabel)
}

func (o *DebugPreconditionObjT) AwaitTerm(fun *silver.FuncApp, finalArgs rt.Option[[]silver.Exp], heapLabel HeapLabel) PreDebugAssumption {
	finalArgs = cloneDebugPreconditionArgs(finalArgs)
	return func(term Term) DebugAssumptionNode { return o.Apply(term, fun, finalArgs, heapLabel) }
}

type FreshVarDefinition struct {
	DebugAssumptionNodeBase
	targetName   string      // The name of the assigned local variable or field.
	targetType   silver.Type // The type of the assigned local variable or field.
	freshVarTerm *Var        // The fresh variable, as a term.
	freshVar     *silver.LocalVarWithVersion
	rhs          silver.Exp
	rhsNew       silver.Exp
}

func NewFreshVarDefinition(id int, term Term, targetName string, targetType silver.Type, freshVarTerm *Var,
	freshVar *silver.LocalVarWithVersion, rhs silver.Exp, rhsNew silver.Exp) *FreshVarDefinition {
	x := &FreshVarDefinition{targetName: targetName, targetType: targetType, freshVarTerm: freshVarTerm, freshVar: freshVar, rhs: rhs, rhsNew: rhsNew}
	x.id, x.term = id, term
	x.InitSelf(x)
	return x
}

func (x *FreshVarDefinition) TargetName() string                    { return x.targetName }
func (x *FreshVarDefinition) TargetType() silver.Type               { return x.targetType }
func (x *FreshVarDefinition) FreshVarTerm() *Var                    { return x.freshVarTerm }
func (x *FreshVarDefinition) FreshVar() *silver.LocalVarWithVersion { return x.freshVar }
func (x *FreshVarDefinition) Rhs() silver.Exp                       { return x.rhs }
func (x *FreshVarDefinition) RhsNew() silver.Exp                    { return x.rhsNew }

func (*FreshVarDefinition) Description() rt.Option[string] {
	return rt.Some("Definition of fresh var")
}

func (*FreshVarDefinition) IsInternal() bool { return false }

func (x *FreshVarDefinition) OriginalExp() rt.Option[silver.Exp] {
	target := silver.NewLocalVar(x.targetName, x.targetType, silver.NoPosition, silver.NoInfo, silver.NoTrafos)
	return rt.Some[silver.Exp](silver.NewEqCmp(target, x.rhs, x.rhs.Pos(), x.rhs.Info(), x.rhs.ErrT()))
}

func (x *FreshVarDefinition) FinalExp() rt.Option[silver.Exp] {
	return rt.Some[silver.Exp](silver.NewEqCmp(x.freshVar, x.rhsNew, silver.NoPosition, silver.NoInfo, silver.NoTrafos))
}

func (x *FreshVarDefinition) Display(config *DebugPrintConfiguration) string {
	if config.PrintInternalTermRepresentation() {
		return x.Description().Get() + ": " + rt.Str(x.term)
	}
	return x.Description().Get() + ": " + rt.Str(x.freshVar) + " == " + rt.Str(x.rhsNew)
}

// FreshVarDefinitionObjT is the companion object FreshVarDefinition.
type FreshVarDefinitionObjT struct{ _ byte }

var FreshVarDefinitionObj = &FreshVarDefinitionObjT{}

func (*FreshVarDefinitionObjT) Apply(term Term, targetName string, targetType silver.Type, freshVarTerm *Var,
	freshVar *silver.LocalVarWithVersion, rhs silver.Exp, rhsNew silver.Exp) *FreshVarDefinition {
	rhsSimplified := debugSimplify(rhs)
	rhsNewSimplified := debugSimplify(rhsNew)
	return NewFreshVarDefinition(DebugCounter.Next(), term, targetName, targetType, freshVarTerm, freshVar, rhsSimplified, rhsNewSimplified)
}

func (o *FreshVarDefinitionObjT) AwaitTerm(targetName string, targetType silver.Type, freshVarTerm *Var,
	freshVar *silver.LocalVarWithVersion, rhs silver.Exp, rhsNew silver.Exp) PreDebugAssumption {
	return func(term Term) DebugAssumptionNode {
		return o.Apply(term, targetName, targetType, freshVarTerm, freshVar, rhs, rhsNew)
	}
}

/* -------------------------------------------------------------------------------------------- *
 * Groups                                                                                       *
 * -------------------------------------------------------------------------------------------- */

// DebugGroup is a generic group of assumptions.
type DebugGroup struct {
	DebugGroupNodeBase
	groupDescription string
	isInternal       bool
}

func NewDebugGroup(id int, groupDescription string, children *InsertionOrderedSet[AnyDebugNode], actualTerms *InsertionOrderedSet[Term]) *DebugGroup {
	x := &DebugGroup{groupDescription: groupDescription}
	x.id, x.children, x.actualTerms = id, children, actualTerms
	x.InitSelf(x)
	x.isInternal = rt.Forall(children.Iterator(), func(c AnyDebugNode) bool { return c.IsInternal() })
	return x
}

func (x *DebugGroup) GroupDescription() string       { return x.groupDescription }
func (x *DebugGroup) Description() rt.Option[string] { return rt.Some(x.groupDescription) }
func (x *DebugGroup) IsInternal() bool               { return x.isInternal }

func (x *DebugGroup) WithChildren(newChildren *InsertionOrderedSet[AnyDebugNode]) DebugGroupNode {
	return NewDebugGroup(x.id, x.groupDescription, newChildren, x.actualTerms)
}

func (x *DebugGroup) WithTerms(newTerms *InsertionOrderedSet[Term]) DebugGroupNode {
	return NewDebugGroup(x.id, x.groupDescription, x.children, newTerms)
}

func (x *DebugGroup) HeaderString(config *DebugPrintConfiguration) string {
	return x.Description().GetOrElse(func() string { return "Group" }) + ":"
}

// DebugGroupObjT is the companion object DebugGroup.
type DebugGroupObjT struct{ _ byte }

var DebugGroupObj = &DebugGroupObjT{}

/* The group's terms default to the terms recorded by its children, which is correct for a group that
 * only collects separately assumed nodes. A group passed to Decider.assume is given the assumed terms. */
func (*DebugGroupObjT) Apply(description string, children *InsertionOrderedSet[AnyDebugNode]) *DebugGroup {
	return NewDebugGroup(DebugCounter.Next(), description, children, DebugGroupNodeObj.TermsOf(children.Iterator()))
}

func (o *DebugGroupObjT) Apply2(description string, children []AnyDebugNode) *DebugGroup {
	return o.Apply(description, InsertionOrderedSetObj_Apply4(children))
}

func (o *DebugGroupObjT) AwaitChildren(description string) PreDebugGroup {
	return func(children *InsertionOrderedSet[AnyDebugNode]) DebugGroupNode {
		return o.Apply(description, children)
	}
}

type DebugImplication struct {
	DebugGroupNodeBase // actualTerms: The assumed implication(s)
	description        rt.Option[string]
	isInternal         bool
	condTerm           Term // Antecedent of the implication
	originalExp        rt.Option[silver.Exp]
	finalExp           rt.Option[silver.Exp]
}

func NewDebugImplication(id int, description rt.Option[string], isInternal bool, condTerm Term, originalExp rt.Option[silver.Exp],
	finalExp rt.Option[silver.Exp], children *InsertionOrderedSet[AnyDebugNode], actualTerms *InsertionOrderedSet[Term]) *DebugImplication {
	x := &DebugImplication{description: description, isInternal: isInternal, condTerm: condTerm, originalExp: originalExp, finalExp: finalExp}
	x.id, x.children, x.actualTerms = id, children, actualTerms
	x.InitSelf(x)
	return x
}

func (x *DebugImplication) Description() rt.Option[string]     { return x.description }
func (x *DebugImplication) IsInternal() bool                   { return x.isInternal }
func (x *DebugImplication) CondTerm() Term                     { return x.condTerm }
func (x *DebugImplication) OriginalExp() rt.Option[silver.Exp] { return x.originalExp }
func (x *DebugImplication) FinalExp() rt.Option[silver.Exp]    { return x.finalExp }

func (x *DebugImplication) WithChildren(newChildren *InsertionOrderedSet[AnyDebugNode]) DebugGroupNode {
	return NewDebugImplication(x.id, x.description, x.isInternal, x.condTerm, x.originalExp, x.finalExp, newChildren, x.actualTerms)
}

func (x *DebugImplication) WithTerms(newTerms *InsertionOrderedSet[Term]) DebugGroupNode {
	return NewDebugImplication(x.id, x.description, x.isInternal, x.condTerm, x.originalExp, x.finalExp, x.children, newTerms)
}

func (x *DebugImplication) HeaderString(config *DebugPrintConfiguration) string {
	if config.PrintInternalTermRepresentation() {
		return rt.Str(x.condTerm) + " ==>"
	}
	if exp, ok := x.finalExp.Unpack(); ok {
		return rt.Str(exp) + " ==>"
	}
	if exp, ok := x.originalExp.Unpack(); ok {
		return rt.Str(exp) + " ==>"
	}
	return "No antecedent exp"
}

// DebugImplicationObjT is the companion object DebugImplication.
type DebugImplicationObjT struct{ _ byte }

var DebugImplicationObj = &DebugImplicationObjT{}

func (*DebugImplicationObjT) Apply(description rt.Option[string], isInternal bool, condTerm Term, originalExp rt.Option[silver.Exp],
	finalExp rt.Option[silver.Exp], children *InsertionOrderedSet[AnyDebugNode], assumptionTerms *InsertionOrderedSet[Term]) *DebugImplication {
	originalExpSimp := originalExp.Map(debugSimplify)
	finalExpSimp := finalExp.Map(debugSimplify)
	return NewDebugImplication(DebugCounter.Next(), description, isInternal, condTerm, originalExpSimp, finalExpSimp, children, assumptionTerms)
}

type DebugQuantifier struct {
	DebugGroupNodeBase // actualTerms: The assumed quantification(s)
	description        rt.Option[string]
	isInternal         bool
	quantifier         Quantifier
	qvars              []silver.Exp
	tQvars             []*Var
	triggers           []*silver.Trigger
	tTriggers          []*Trigger
}

func NewDebugQuantifier(id int, description rt.Option[string], isInternal bool, quantifier Quantifier, qvars []silver.Exp, tQvars []*Var,
	triggers []*silver.Trigger, tTriggers []*Trigger, children *InsertionOrderedSet[AnyDebugNode], actualTerms *InsertionOrderedSet[Term]) *DebugQuantifier {
	x := &DebugQuantifier{description: description, isInternal: isInternal, quantifier: quantifier, qvars: slices.Clone(qvars), tQvars: slices.Clone(tQvars),
		triggers: slices.Clone(triggers), tTriggers: slices.Clone(tTriggers)}
	x.id, x.children, x.actualTerms = id, children, actualTerms
	x.InitSelf(x)
	return x
}

func (x *DebugQuantifier) Description() rt.Option[string] { return x.description }
func (x *DebugQuantifier) IsInternal() bool               { return x.isInternal }
func (x *DebugQuantifier) Quantifier() Quantifier         { return x.quantifier }
func (x *DebugQuantifier) Qvars() []silver.Exp            { return slices.Clone(x.qvars) }
func (x *DebugQuantifier) TQvars() []*Var                 { return slices.Clone(x.tQvars) }
func (x *DebugQuantifier) Triggers() []*silver.Trigger    { return slices.Clone(x.triggers) }
func (x *DebugQuantifier) TTriggers() []*Trigger          { return slices.Clone(x.tTriggers) }

func (x *DebugQuantifier) WithChildren(newChildren *InsertionOrderedSet[AnyDebugNode]) DebugGroupNode {
	return NewDebugQuantifier(x.id, x.description, x.isInternal, x.quantifier, x.qvars, x.tQvars, x.triggers, x.tTriggers, newChildren, x.actualTerms)
}

func (x *DebugQuantifier) WithTerms(newTerms *InsertionOrderedSet[Term]) DebugGroupNode {
	return NewDebugQuantifier(x.id, x.description, x.isInternal, x.quantifier, x.qvars, x.tQvars, x.triggers, x.tTriggers, x.children, newTerms)
}

func (x *DebugQuantifier) HeaderString(config *DebugPrintConfiguration) string {
	if config.PrintInternalTermRepresentation() {
		return rt.Str(x.quantifier) + " " + rt.MkString(x.tQvars, "", ", ", "") + " ::"
	}
	return x.quantifier.FullName() + " " + rt.MkString(x.qvars, "", ", ", "") + " ::"
}

// DebugQuantifierObjT is the companion object DebugQuantifier.
type DebugQuantifierObjT struct{ _ byte }

var DebugQuantifierObj = &DebugQuantifierObjT{}

func (*DebugQuantifierObjT) Apply(description rt.Option[string], isInternal bool, quantifier Quantifier, qvars []silver.Exp, tQvars []*Var,
	triggers []*silver.Trigger, tTriggers []*Trigger, children *InsertionOrderedSet[AnyDebugNode], terms *InsertionOrderedSet[Term]) *DebugQuantifier {
	return NewDebugQuantifier(DebugCounter.Next(), description, isInternal, quantifier, qvars, tQvars, triggers, tTriggers, children, terms)
}

type DebugInvariant struct {
	DebugGroupNodeBase
	loopPos silver.Position
}

func NewDebugInvariant(id int, loopPos silver.Position, children *InsertionOrderedSet[AnyDebugNode], actualTerms *InsertionOrderedSet[Term]) *DebugInvariant {
	x := &DebugInvariant{loopPos: loopPos}
	x.id, x.children, x.actualTerms = id, children, actualTerms
	x.InitSelf(x)
	return x
}

func (x *DebugInvariant) LoopPos() silver.Position     { return x.loopPos }
func (*DebugInvariant) Description() rt.Option[string] { return rt.Some("Loop invariants") }
func (*DebugInvariant) IsInternal() bool               { return false }

func (x *DebugInvariant) WithChildren(newChildren *InsertionOrderedSet[AnyDebugNode]) DebugGroupNode {
	return NewDebugInvariant(x.id, x.loopPos, newChildren, x.actualTerms)
}

func (x *DebugInvariant) WithTerms(newTerms *InsertionOrderedSet[Term]) DebugGroupNode {
	return NewDebugInvariant(x.id, x.loopPos, x.children, newTerms)
}

func (x *DebugInvariant) HeaderString(config *DebugPrintConfiguration) string {
	return "Loop invariants (at " + rt.Str(x.loopPos) + "):"
}

// DebugInvariantObjT is the companion object DebugInvariant.
type DebugInvariantObjT struct{ _ byte }

var DebugInvariantObj = &DebugInvariantObjT{}

// Apply: as for DebugGroup, the terms default to those of the children until the invariant group is assumed.
func (*DebugInvariantObjT) Apply(loopPos silver.Position, children *InsertionOrderedSet[AnyDebugNode]) *DebugInvariant {
	return NewDebugInvariant(DebugCounter.Next(), loopPos, children, DebugGroupNodeObj.TermsOf(children.Iterator()))
}

/* -------------------------------------------------------------------------------------------- *
 * Configuration                                                                                *
 * -------------------------------------------------------------------------------------------- */

// DebugPrintConfiguration holds the flags controlling debug node printing.
type DebugPrintConfiguration struct {
	isPrintInternalEnabled          bool
	nChildrenToShow                 int
	printHierarchyLevel             int
	nodeToHierarchyLevelMap         rt.Map[int, int]
	isPrintAxiomsEnabled            bool
	printInternalTermRepresentation bool
	printOldHeaps                   bool
}

// NewDebugPrintConfiguration constructs a DebugPrintConfiguration with the Scala defaults.
func NewDebugPrintConfiguration() *DebugPrintConfiguration {
	return &DebugPrintConfiguration{
		isPrintInternalEnabled:  false,
		nChildrenToShow:         5,
		printHierarchyLevel:     2,
		nodeToHierarchyLevelMap: rt.EmptyMap[int, int](),
		isPrintAxiomsEnabled:    false,
	}
}

func (c *DebugPrintConfiguration) IsPrintInternalEnabled() bool     { return c.isPrintInternalEnabled }
func (c *DebugPrintConfiguration) SetIsPrintInternalEnabled(v bool) { c.isPrintInternalEnabled = v }
func (c *DebugPrintConfiguration) NChildrenToShow() int             { return c.nChildrenToShow }
func (c *DebugPrintConfiguration) SetNChildrenToShow(v int)         { c.nChildrenToShow = v }
func (c *DebugPrintConfiguration) PrintHierarchyLevel() int         { return c.printHierarchyLevel }
func (c *DebugPrintConfiguration) SetPrintHierarchyLevelVal(v int)  { c.printHierarchyLevel = v }
func (c *DebugPrintConfiguration) NodeToHierarchyLevelMap() rt.Map[int, int] {
	return c.nodeToHierarchyLevelMap
}
func (c *DebugPrintConfiguration) SetNodeToHierarchyLevelMap(v rt.Map[int, int]) {
	c.nodeToHierarchyLevelMap = v
}
func (c *DebugPrintConfiguration) IsPrintAxiomsEnabled() bool { return c.isPrintAxiomsEnabled }
func (c *DebugPrintConfiguration) SetIsPrintAxiomsEnabled(v bool) {
	c.isPrintAxiomsEnabled = v
}
func (c *DebugPrintConfiguration) PrintInternalTermRepresentation() bool {
	return c.printInternalTermRepresentation
}
func (c *DebugPrintConfiguration) SetPrintInternalTermRepresentation(v bool) {
	c.printInternalTermRepresentation = v
}
func (c *DebugPrintConfiguration) PrintOldHeaps() bool     { return c.printOldHeaps }
func (c *DebugPrintConfiguration) SetPrintOldHeaps(v bool) { c.printOldHeaps = v }

// SetPrintHierarchyLevel sets printHierarchyLevel from "full", "top" or a number.
func (c *DebugPrintConfiguration) SetPrintHierarchyLevel(level string) {
	switch level {
	case "full":
		c.printHierarchyLevel = 100
	case "top":
		c.printHierarchyLevel = 0
	default:
		if v, ok := debugExpParseIntOption(level); ok {
			c.printHierarchyLevel = v
		}
	}
}

func (c *DebugPrintConfiguration) AddHierarchyLevelForId(str string) {
	strSplit := strings.Split(str, "->")
	if len(strSplit) < 2 {
		fmt.Println("invalid input")
		return
	}
	level, ok := debugExpParseIntOption(rt.JavaTrim(strSplit[1]))
	if !ok {
		fmt.Println("invalid input")
		return
	}
	for _, sId := range strings.Split(strSplit[0], ",") {
		if value, ok := debugExpParseIntOption(rt.JavaTrim(sId)); ok {
			c.nodeToHierarchyLevelMap = c.nodeToHierarchyLevelMap.Updated(value, level)
		}
	}
}

func (c *DebugPrintConfiguration) String() string {
	return "  isPrintInternalEnabled = " + strconv.FormatBool(c.isPrintInternalEnabled) + "\n" +
		"  printInternalTermReps  = " + strconv.FormatBool(c.printInternalTermRepresentation) + "\n" +
		"  nChildrenToShow        = " + strconv.Itoa(c.nChildrenToShow) + "\n" +
		"  printHierarchyLevel    = " + strconv.Itoa(c.printHierarchyLevel) + "\n" +
		"  hierarchy per id       = " + rt.Str(c.nodeToHierarchyLevelMap) + "\n" +
		"  printOldHeaps          = " + strconv.FormatBool(c.printOldHeaps) + "\n" +
		"  isPrintAxiomsEnabled   = " + strconv.FormatBool(c.isPrintAxiomsEnabled) + "\n"
}

// debugExpParseIntOption is Scala's String.toIntOption.
func debugExpParseIntOption(s string) (int, bool) {
	n, err := strconv.ParseInt(s, 10, 32)
	return int(n), err == nil
}

// DebugAxiom is a description with its terms.
type DebugAxiom struct {
	description string
	terms       *InsertionOrderedSet[Term]
}

// NewDebugAxiom constructs a DebugAxiom.
func NewDebugAxiom(description string, terms *InsertionOrderedSet[Term]) *DebugAxiom {
	return &DebugAxiom{description: description, terms: terms}
}

func (a *DebugAxiom) Description() string               { return a.description }
func (a *DebugAxiom) Terms() *InsertionOrderedSet[Term] { return a.terms }
func (a *DebugAxiom) String() string {
	return a.description + ":\n\t\t" + rt.MkString(a.terms.Iterator(), "", "\n\t\t", "") + "\n"
}

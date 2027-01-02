// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/ast/utility/rewriter/Rewritable.scala

package silver

import (
	"fmt"
	"slices"

	"github.com/darrenoakey/viper-go/rt"
)

type HasExtraValList interface {
	GetExtraVals() []any
}
type HasExtraVars interface {
	CopyExtraVars(from any)
}

// Constructible replaces the reflective access to a class's primary constructor
// (upstream: RewritableObj.primaryConstructors). args are the arguments of all
// parameter lists, flattened.
type Constructible interface {
	ConstructFrom(args []any) any
}

// RewritableObjT is the companion of Rewritable. Its reflection mirror and
// constructor cache are replaced by the static Constructible interface.
type RewritableObjT struct{ _ byte }

var RewritableObj = &RewritableObjT{}

func (*RewritableObjT) primaryConstructors(x Rewritable) func(args []any) any {
	c, ok := x.(Constructible)
	if !ok {
		panic(rt.NewRuntimeException(fmt.Sprintf("no primary constructor for %T", x)))
	}
	return c.ConstructFrom
}

// Rewritable provides an interface that specifies which methods are required for the rewriter to work with.
// For classes that implement product (especially case classes) everything is already implemented here and
// one only has to extend this base class.
type Rewritable interface {
	rt.Product
	Is_Rewritable()
	Children() []any
	WithChildren(children []any, pos rt.Option[rt.Tuple2[Position, Position]], forceRewrite bool) Rewritable
	Meta() rt.Tuple3[Position, Info, ErrorTrafo]
	WithMeta(posInfoTrafo rt.Tuple3[Position, Info, ErrorTrafo]) Rewritable
	InitProperties()
}

type RewritableBase struct {
	rt.SelfHolder
	children rt.Lazy[[]any]
}

func (*RewritableBase) Is_Rewritable() {}

func (b *RewritableBase) Children() []any {
	return slices.Clone(b.children.Get(func() []any { return slices.Clone(b.Self().(rt.Product).ProductElements()) }))
}

func (b *RewritableBase) WithChildren(children []any, pos rt.Option[rt.Tuple2[Position, Position]], forceRewrite bool) Rewritable {
	self := b.Self().(Rewritable)
	if !forceRewrite && rt.Equal(self.Children(), children) && !pos.IsDefined() {
		return self
	}
	// Singleton objects shouldn't be rewritten, preserving their singularity
	if _, ok := self.(AtomicType); ok {
		return self
	}
	// Infer constructor from type
	constructorMirror := RewritableObj.primaryConstructors(self)

	// Add additional arguments to constructor call, besides children
	firstArgList := children
	var secondArgList []any
	switch x := self.(type) {
	// TODO (upstream): remove the following cases by implementing `HasExtraValList` on the respective classes
	case *DomainType:
		secondArgList = []any{x.TypeParameters()}
	case DomainAxiom:
		secondArgList = []any{x.Pos(), x.Info(), x.DomainName(), x.ErrT()}
	case *FuncApp:
		secondArgList = []any{x.Pos(), x.Info(), x.Typ(), x.ErrT()}
	case *DomainFunc:
		secondArgList = []any{x.Pos(), x.Info(), x.DomainName(), x.ErrT()}
	case *DomainFuncApp:
		secondArgList = []any{x.Pos(), x.Info(), x.Typ(), x.DomainName(), x.ErrT()}
	case *BackendFuncApp:
		secondArgList = []any{x.Pos(), x.Info(), x.Typ(), x.Interpretation(), x.ErrT()}
	case Node:
		secondArgList = x.GetMetadata()
	case HasExtraValList:
		secondArgList = rt.Map1(x.GetExtraVals(), func(ev any) any {
			// Replace positions with the new one
			_, isPosPair := ev.(rt.Tuple2[Position, Position])
			if pos.IsDefined() && isPosPair {
				return pos.Get()
			}
			return ev
		})
	}

	// Call constructor
	newNode := rt.TryCatch(func() any {
		return constructorMirror(rt.Concat(firstArgList, secondArgList))
	}, func(error) (any, bool) {
		if p, ok := self.(PNode); ok {
			panic(NewParseTreeDuplicationError(p, children))
		}
		return nil, false
	}, nil)

	// Copy member values, as they aren't in the parameters' list.
	if ev, ok := newNode.(HasExtraVars); ok {
		ev.CopyExtraVars(self)
	}

	return newNode.(Rewritable)
}

func (b *RewritableBase) Meta() rt.Tuple3[Position, Info, ErrorTrafo] {
	n, ok := b.Self().(Node)
	rt.Assert(ok, func() string { return "Only descendants of class 'Node' have metadata" })

	metadata := n.GetMetadata()
	return rt.T3(metadata[0].(Position), metadata[1].(Info), metadata[2].(ErrorTrafo))
}

func (b *RewritableBase) WithMeta(posInfoTrafo rt.Tuple3[Position, Info, ErrorTrafo]) Rewritable {
	self := b.Self().(Rewritable)
	_, isNode := self.(Node)
	rt.Assert(isNode, func() string { return "Only descendants of class 'Node' have metadata" })

	pos, info, trafo := posInfoTrafo.F1, posInfoTrafo.F2, posInfoTrafo.F3

	// Singleton objects shouldn't be rewritten, preserving their singularity
	if _, ok := self.(AtomicType); ok {
		return self
	}
	// Infer constructor from type
	constructorMirror := RewritableObj.primaryConstructors(self)

	var second []any
	switch d := self.(type) {
	case *FuncApp:
		second = []any{pos, info, d.Typ(), trafo}
	case *DomainFuncApp:
		second = []any{pos, info, d.Typ(), d.DomainName(), trafo}
	case *BackendFuncApp:
		second = []any{pos, info, d.Typ(), d.Interpretation(), trafo}
	case DomainMember:
		second = []any{pos, info, d.DomainName(), trafo}
	case *AdtDiscriminatorApp:
		second = []any{pos, info, d.AdtName(), trafo}
	case *AdtConstructor:
		second = []any{pos, info, d.Typ(), d.AdtName(), trafo}
	case *AdtConstructorApp:
		second = []any{pos, info, d.Typ(), d.AdtName(), trafo}
	case *AdtDestructorApp:
		second = []any{pos, info, d.Typ(), d.AdtName(), trafo}
	default:
		second = []any{pos, info, trafo}
	}

	// Call constructor
	return constructorMirror(rt.Concat(self.Children(), second)).(Rewritable)
}

func (*RewritableBase) InitProperties() {}

type ParseTreeDuplicationError struct {
	*rt.RuntimeException
	original    PNode
	newChildren []any
}

func NewParseTreeDuplicationError(original PNode, newChildren []any) *ParseTreeDuplicationError {
	newChildren = slices.Clone(newChildren)
	return &ParseTreeDuplicationError{
		rt.NewRuntimeException(fmt.Sprintf("Cannot duplicate %s with new children %s", rt.Str(original), rt.Str(newChildren))),
		original, newChildren}
}
func (e *ParseTreeDuplicationError) Original() PNode        { return e.original }
func (e *ParseTreeDuplicationError) NewChildren() []any     { return slices.Clone(e.newChildren) }
func (*ParseTreeDuplicationError) ProductPrefix() string    { return "ParseTreeDuplicationError" }
func (e *ParseTreeDuplicationError) ProductElements() []any { return []any{e.original, slices.Clone(e.newChildren)} }

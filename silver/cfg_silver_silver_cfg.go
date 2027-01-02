// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// Source: Silver src/main/scala/viper/silver/cfg/silver/SilverCfg.scala

package silver

import (
	"slices"

	"github.com/darrenoakey/viper-go/rt"
)

type (
	SilverBlock         = Block[Stmt, Exp]
	SilverLoopHeadBlock = LoopHeadBlock[Stmt, Exp]
	SilverEdge          = Edge[Stmt, Exp]
)

// A silver control flow graph.
type SilverCfg struct {
	CfgBase[Stmt, Exp]
	blocks     []SilverBlock
	edges      []SilverEdge
	entry      SilverBlock
	exit       rt.Option[SilverBlock]
	cache_     *rt.MutMap[*SilverLoopHeadBlock, []*LocalVar]
	joinPoints rt.Lazy[rt.Map[SilverBlock, SilverBlock]]
}

func NewSilverCfg(blocks []SilverBlock, edges []SilverEdge, entry SilverBlock, exit rt.Option[SilverBlock]) *SilverCfg {
	x := &SilverCfg{blocks: slices.Clone(blocks), edges: slices.Clone(edges), entry: entry, exit: exit}
	x.InitSelf(x)
	x.InitCfg()
	x.cache_ = rt.NewMutMap[*SilverLoopHeadBlock, []*LocalVar]()
	return x
}

func (x *SilverCfg) Blocks() []SilverBlock        { return slices.Clone(x.blocks) }
func (x *SilverCfg) Edges() []SilverEdge          { return slices.Clone(x.edges) }
func (x *SilverCfg) Entry() SilverBlock           { return x.entry }
func (x *SilverCfg) Exit() rt.Option[SilverBlock] { return x.exit }

// Computes all local variables that are written to in the loop with the
// given basic block as loop head.
//
// @param loop The basic block at the head of the loop.
// @return The list of written variables.
func (x *SilverCfg) WrittenVars(loop *SilverLoopHeadBlock) []*LocalVar {
	if cached, ok := x.cache_.Lookup(loop); ok {
		return slices.Clone(cached)
	}
	visited := rt.NewMutSet[SilverBlock]()
	queue := rt.NewBuffer[rt.Tuple2[SilverBlock, int]]()
	list := rt.NewBuffer[*LocalVar]()
	queue.Append(rt.T2[SilverBlock](loop, 0))
	visited.Add(loop)
	for queue.NonEmpty() {
		// get current block
		next := queue.Dequeue()
		block, depth := next.F1, next.F2
		// extract written variables
		written := rt.FlatMap(block.Elements(), func(e rt.Either[Stmt, Exp]) []*LocalVar {
			if e.IsLeft() {
				return e.LeftGet().WrittenVars()
			}
			return nil
		})
		list.Append(written...)
		// process successors
		for _, edge := range x.OutEdges(block) {
			// get depth of successor
			successorDepth := depth
			switch edge.Kind() {
			case Kind.In():
				successorDepth = depth + 1
			case Kind.Out():
				successorDepth = depth - 1
			}
			successor := edge.Target()
			// add successors to the queue if we are still inside the loop (i.e.
			// the depth is non-negative) and the successor has not been visited.
			if successorDepth >= 0 && !visited.Contains(successor) {
				queue.Append(rt.T2(successor, successorDepth))
				visited.Add(successor)
			}
		}
	}
	// remember result
	result := rt.Distinct(list.ToSeq())
	x.cache_.Put(loop, result)

	// return result
	return slices.Clone(result)
}

func (x *SilverCfg) Copy(blocks []SilverBlock, edges []SilverEdge, entry SilverBlock, exit rt.Option[SilverBlock]) Cfg[Stmt, Exp] {
	return SilverCfgObj.Apply(blocks, edges, entry, exit)
}

// CopyDefault applies the original copy defaults in their declared order.
func (x *SilverCfg) CopyDefault() Cfg[Stmt, Exp] {
	return Cfg_CopyDefault[Stmt, Exp](x)
}

// Only loop heads that the search can reach and stop at affect the cache key.
func (x *SilverCfg) cutLoopHeads(start []SilverBlock,
	loopHeads *rt.MutSet[SilverBlock],
	getNext func(SilverBlock) []SilverBlock) rt.Set[SilverBlock] {
	if loopHeads.IsEmpty() {
		return rt.SetOf[SilverBlock]()
	}
	cut := rt.NewMutSet[SilverBlock]()
	seen := rt.NewMutSet[SilverBlock]()
	stack := rt.Append(start)
	for len(stack) > 0 {
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if loopHeads.Contains(curr) {
			cut.Add(curr)
		} else if seen.Add(curr) {
			stack = append(stack, getNext(curr)...)
		}
	}
	return cut.ToSet()
}

// joinPointKey is (SilverBlock, Set[SilverBlock]): a branch point and the loop heads at which its search stops.
type joinPointKey = rt.Tuple2[SilverBlock, rt.Set[SilverBlock]]

// joinPointResult is (Option[SilverBlock], mutable.Map[SilverBlock, SilverBlock]), the result of findJoinPoint.
type joinPointResult = rt.Tuple2[rt.Option[SilverBlock], *rt.MutMap[SilverBlock, SilverBlock]]

// Recursively finds the next join point to a branch point.
//
// @param queueInit     Used to initialize the BFS queue with blocks that are yet to be visited.
// @param visitedInit   Used to initialize list of visited nodes.
// @param loopHeadsSeen All the loop heads that were visited so far.
// @param getNext       function which returns the successor nodes.
// @return (jp, m) where jp is the next join point,
//
//	and m maps all branch points which have been already found
//	to their join points.
func (x *SilverCfg) findJoinPoint(queueInit []SilverBlock,
	visitedInit []SilverBlock,
	// We never enqueue loopHeads which we already have seen.
	// This would lead to non-termination.
	loopHeadsSeen []SilverBlock,
	getNext func(SilverBlock) []SilverBlock,
	memo *rt.MutMap[joinPointKey, joinPointResult]) (rt.Option[SilverBlock], *rt.MutMap[SilverBlock, SilverBlock]) {
	queue := rt.NewBuffer(queueInit...)
	visited := rt.NewMutSet(visitedInit...)
	map_ := rt.NewMutMap[SilverBlock, SilverBlock]()
	loopHeads := rt.NewMutSet(loopHeadsSeen...)
	notLoopHead := func(b SilverBlock) bool { return !loopHeads.Contains(b) }

	// BFS traversal of CFG.
	for queue.NonEmpty() {
		curr := queue.Dequeue()

		if visited.Contains(curr) {
			return rt.Some(curr), map_
		}
		visited.Add(curr)

		if _, ok := curr.(*SilverLoopHeadBlock); ok {
			// If current block is loop head, add it to set of seen loopheads.
			loopHeads.Add(curr)
		}

		var visitNext []SilverBlock
		out := getNext(curr)
		switch len(out) {
		case 0, 1:
			visitNext = out
		case 2:
			// New branch point found, start findJoinPoint procedure
			// recursively to find the corresponding join point.
			found := memo.GetOrElseUpdate(rt.T2(curr, x.cutLoopHeads(out, loopHeads, getNext)), func() joinPointResult {
				return rt.T2(x.findJoinPoint(rt.Filter(out, notLoopHead), []SilverBlock{curr}, loopHeads.ToSeq(), getNext, memo))
			})
			joinPoint, innerMap := found.F1, found.F2
			// Add the join points found to the map of all join points.
			map_.PutAll(innerMap.Entries())
			joinPoint.Foreach(func(jp SilverBlock) { map_.Put(curr, jp) })
			// Continue BFS traversal from join point.
			visitNext = joinPoint.ToSeq()
		default:
			panic(rt.NewRuntimeException("At most two outgoing edges expected."))
		}

		// Avoid re-visiting already seen loop heads.
		queue.Append(rt.Filter(visitNext, notLoopHead)...)
	}

	return rt.None[SilverBlock](), map_
}

// Computes a mapping from all branch points to their corresponding join points.
//
// @return Mapping from all branch points to join points.
func (x *SilverCfg) JoinPoints() rt.Map[SilverBlock, SilverBlock] {
	return x.joinPoints.Get(func() rt.Map[SilverBlock, SilverBlock] {
		jp, map_ := x.findJoinPoint([]SilverBlock{x.entry}, nil, nil, x.Successors, rt.NewMutMap[joinPointKey, joinPointResult]())

		rt.Assert(jp.IsEmpty(), nil)
		return map_.ToMap()
	})
}

type SilverCfgObjT struct{ _ byte }

var SilverCfgObj = &SilverCfgObjT{}

func (*SilverCfgObjT) Apply(blocks []SilverBlock, edges []SilverEdge, entry SilverBlock, exit rt.Option[SilverBlock]) *SilverCfg {
	return NewSilverCfg(blocks, edges, entry, exit)
}

func (*SilverCfgObjT) Unapply(cfg *SilverCfg) rt.Option[rt.Tuple4[[]SilverBlock, []SilverEdge, SilverBlock, rt.Option[SilverBlock]]] {
	return rt.Some(rt.T4(cfg.Blocks(), cfg.Edges(), cfg.Entry(), cfg.Exit()))
}

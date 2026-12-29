// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2019 ETH Zurich.

// joinPointsWithoutMemo is SilverCfg.findJoinPoint as in Silver 0fc31d20b3e1ed40fc0bc39680f97e594be1dc74
// src/main/scala/viper/silver/cfg/silver/SilverCfg.scala, before its results were memoized.

package silver

import (
	"math/rand/v2"
	"testing"

	"github.com/darrenoakey/viper-go/rt"
)

func joinPointsWithoutMemo(queueInit, visitedInit, loopHeadsSeen []SilverBlock,
	getNext func(SilverBlock) []SilverBlock) (rt.Option[SilverBlock], *rt.MutMap[SilverBlock, SilverBlock]) {
	queue := rt.NewBuffer(queueInit...)
	visited := rt.NewMutSet(visitedInit...)
	map_ := rt.NewMutMap[SilverBlock, SilverBlock]()
	loopHeads := rt.NewMutSet(loopHeadsSeen...)
	notLoopHead := func(b SilverBlock) bool { return !loopHeads.Contains(b) }

	for queue.NonEmpty() {
		curr := queue.Dequeue()
		if visited.Contains(curr) {
			return rt.Some(curr), map_
		}
		visited.Add(curr)
		if _, ok := curr.(*SilverLoopHeadBlock); ok {
			loopHeads.Add(curr)
		}
		visitNext := getNext(curr)
		if len(visitNext) == 2 {
			joinPoint, innerMap := joinPointsWithoutMemo(rt.Filter(visitNext, notLoopHead), []SilverBlock{curr}, loopHeads.ToSeq(), getNext)
			map_.PutAll(innerMap.Entries())
			joinPoint.Foreach(func(jp SilverBlock) { map_.Put(curr, jp) })
			visitNext = joinPoint.ToSeq()
		}
		queue.Append(rt.Filter(visitNext, notLoopHead)...)
	}
	return rt.None[SilverBlock](), map_
}

// testCfg builds a graph from successor lists. Block 0 is the entry.
func testCfg(next [][]int, loopHead func(int) bool) *SilverCfg {
	blocks := make([]SilverBlock, len(next))
	for i := range blocks {
		if loopHead(i) {
			blocks[i] = LoopHeadBlockObj.Apply[Stmt, Exp](nil, nil, rt.None[int]())
		} else {
			blocks[i] = StatementBlockObj.Apply[Stmt, Exp](nil)
		}
	}
	var edges []SilverEdge
	for i, targets := range next {
		for _, target := range targets {
			edges = append(edges, NewUnconditionalEdge(blocks[i], blocks[target], Kind.Normal()))
		}
	}
	return NewSilverCfg(blocks, edges, blocks[0], rt.None[SilverBlock]())
}

// TestJoinPointsMatchUnmemoizedSearch uses random graphs in which every cycle passes through a loop head. Some of their
// loops can be entered past the head, which Viper's own graphs do not have. There the search can end with a join point
// that belongs to no branch, and JoinPoints would reject the graph, so the test compares the results of the search.
func TestJoinPointsMatchUnmemoizedSearch(t *testing.T) {
	random := rand.New(rand.NewPCG(949, 1))
	joins, loops, rejected := 0, 0, 0
	for range 3000 {
		n := 2 + random.IntN(11)
		next := make([][]int, n)
		heads := map[int]bool{}
		for i := range next {
			for range random.IntN(3) {
				target := random.IntN(n)
				if target <= i {
					if target == 0 || random.IntN(2) == 0 {
						continue
					}
					heads[target] = true
				}
				next[i] = append(next[i], target)
			}
			if len(next[i]) == 2 && next[i][0] == next[i][1] {
				next[i] = next[i][:1]
			}
		}
		cfg := testCfg(next, func(i int) bool { return heads[i] })
		entry := []SilverBlock{cfg.Entry()}
		wantLast, want := joinPointsWithoutMemo(entry, nil, nil, cfg.Successors)
		last, got := cfg.findJoinPoint(entry, nil, nil, cfg.Successors, rt.NewMutMap[joinPointKey, joinPointResult]())
		if !rt.Equal(last, wantLast) || !rt.Equal(got.ToMap(), want.ToMap()) {
			t.Fatalf("graph %v, loop heads %v:\n got %v, %v\nwant %v, %v", next, heads, last, got, wantLast, want)
		}
		if wantLast.IsDefined() {
			rejected++
		} else if !rt.Equal(cfg.JoinPoints(), want.ToMap()) {
			t.Fatalf("graph %v, loop heads %v: JoinPoints() = %v, want %v", next, heads, cfg.JoinPoints(), want)
		}
		joins += want.Len()
		loops += len(heads)
	}
	if joins == 0 || loops == 0 {
		t.Fatalf("the graphs have %d join points and %d loop heads", joins, loops)
	}
	t.Logf("%d join points, %d loop heads, %d graphs that JoinPoints rejects", joins, loops, rejected)
}

// TestJoinPointsOfSharedBranches: both blocks of a layer branch to both blocks of the next one, so that the search
// without memoization visits 2^layers paths.
func TestJoinPointsOfSharedBranches(t *testing.T) {
	const layers = 60
	next := [][]int{{1, 2}}
	for i := range layers {
		next = append(next, []int{2*i + 3, 2*i + 4}, []int{2*i + 3, 2*i + 4})
	}
	end := len(next) + 2
	next = append(next, []int{end}, []int{end}, nil)
	cfg := testCfg(next, func(int) bool { return false })
	steps := 0
	jp, found := cfg.findJoinPoint([]SilverBlock{cfg.Entry()}, nil, nil, func(b SilverBlock) []SilverBlock {
		steps++
		return cfg.Successors(b)
	}, rt.NewMutMap[joinPointKey, joinPointResult]())
	if jp.IsDefined() || found.Len() != 2*layers+1 {
		t.Fatalf("join point %v and %d branch points, want none and %d", jp, found.Len(), 2*layers+1)
	}
	for i := range 2*layers + 1 {
		if got := found.Get(cfg.Blocks()[i]); !rt.Same(got.Get(), cfg.Blocks()[end]) {
			t.Fatalf("block %d joins at %v, want the last block", i, got)
		}
	}
	if steps > 10*len(next) {
		t.Errorf("the search looked up successors %d times for %d blocks", steps, len(next))
	}
}

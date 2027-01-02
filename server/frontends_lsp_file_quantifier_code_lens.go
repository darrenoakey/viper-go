// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2024 ETH Zurich.

// Source: ViperServer src/main/scala/viper/server/frontends/lsp/file/QuantifierCodeLens.scala

package server

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf16"

	"github.com/darrenoakey/viper-go/rt"
	"github.com/darrenoakey/viper-go/silver"
)

type QuantifierCodeLens interface {
	ProjectAware
	Is_QuantifierCodeLens()
	quantifierCodeLensMixin() *QuantifierCodeLensMixin
	Ec() VerificationExecutionContext
	QuantToPos(quantifier string) rt.Option[*RangePosition]
	HandleQuantifierInstantiations(quantifier string, instantiations int, maxGen int, maxCost int)
	SetQIsInFile(m *LeafManager, pos *RangePosition, instantiations int, maxGen int, maxCost int)
}

// QuantifierCodeLensMixin is the state of trait QuantifierCodeLens. The upstream ActorSystem("codeLensRefresher") is
// used only for its scheduler, which is time.AfterFunc here, as for VerificationManager_Delay.
type QuantifierCodeLensMixin struct {
	// locker is the monitor of the private object Locker.
	locker sync.Mutex
	// Quantifier chosen triggers
	quantifierMap *rt.MutMap[*RangePosition, rt.Tuple4[rt.Tuple2[int, int], int, int, int]]
	changed       quantifierRefreshURIs
	lastRefresh   int64
	refreshRate   int64
}

// quantifierRefreshURIs keeps the Scala 2.13.18 mutable.HashSet[String]
// traversal used by doRefresh. All access is under the mixin's locker.
type quantifierRefreshURIs struct {
	uris     []string
	hashes   map[string]int32
	capacity int
}

func (s *quantifierRefreshURIs) add(uri string) {
	if s.capacity == 0 {
		s.capacity = 16
		s.hashes = make(map[string]int32)
	}
	// HashSet.add may grow even for a duplicate; clear retains the capacity.
	if len(s.uris)+1 >= 3*s.capacity/4 {
		s.capacity *= 2
	}
	if _, exists := s.hashes[uri]; !exists {
		s.hashes[uri] = quantifierURIHash(uri)
		s.uris = append(s.uris, uri)
	}
}

func (s *quantifierRefreshURIs) inBucketOrder() []string {
	out := slices.Clone(s.uris)
	slices.SortStableFunc(out, func(a, b string) int {
		ha, hb := s.hashes[a], s.hashes[b]
		ba, bb := uint32(ha)&uint32(s.capacity-1), uint32(hb)&uint32(s.capacity-1)
		switch {
		case ba < bb || (ba == bb && ha < hb):
			return -1
		case ba > bb || (ba == bb && ha > hb):
			return 1
		default:
			return 0 // equal hashes retain their insertion order within a bucket
		}
	})
	return out
}

func quantifierURIHash(uri string) int32 {
	var hash uint32
	for _, unit := range utf16.Encode([]rune(uri)) {
		hash = 31*hash + uint32(unit) // String.hashCode
	}
	return int32(hash ^ (hash >> 16)) // HashSet.improveHash
}

func (s *quantifierRefreshURIs) clear() {
	clear(s.hashes)
	s.uris = nil
}

// InitQuantifierCodeLens runs the trait body.
func (q *QuantifierCodeLensMixin) InitQuantifierCodeLens(_ QuantifierCodeLens) {
	q.quantifierMap = rt.NewMutMap[*RangePosition, rt.Tuple4[rt.Tuple2[int, int], int, int, int]]()
	q.changed = quantifierRefreshURIs{}
	q.lastRefresh = 0
	q.refreshRate = 1000
}
func (*QuantifierCodeLensMixin) Is_QuantifierCodeLens()                              {}
func (q *QuantifierCodeLensMixin) quantifierCodeLensMixin() *QuantifierCodeLensMixin { return q }

func QuantifierCodeLens_QuantToPos(self QuantifierCodeLens, quantifier string) rt.Option[*RangePosition] {
	filePos := rt.JavaSplit(strings.TrimPrefix(quantifier, "prog."), "@")
	if len(filePos) != 5 {
		return rt.None[*RangePosition]()
	}
	startLine, ok1 := commonJavaTryParseInt(filePos[1])
	startCol, ok2 := commonJavaTryParseInt(filePos[2])
	endLine, ok3 := commonJavaTryParseInt(filePos[3])
	endCol, ok4 := commonJavaTryParseInt(filePos[4])
	if ok1 && ok2 && ok3 && ok4 {
		path := rt.NewNioPath(filePos[0])
		pos := NewRangePosition(path, silver.NewLineColumnPosition(startLine, startCol), silver.NewLineColumnPosition(endLine, endCol))
		return rt.Some(pos)
	}
	return rt.None[*RangePosition]()
}

func QuantifierCodeLens_HandleQuantifierInstantiations(self QuantifierCodeLens, quantifier string, instantiations int, maxGen int, maxCost int) {
	pos, ok := self.QuantToPos(quantifier).Unpack()
	if !ok {
		self.Coordinator().Logger().Error(fmt.Sprintf("Got QIs, but unknown quantifier: %s", quantifier))
		return
	}
	uri := commonPathToUri(pos.File())
	self.GetInProjectOpt(uri).Foreach(func(m *LeafManager) { self.SetQIsInFile(m, pos, instantiations, maxGen, maxCost) })
}

func QuantifierCodeLens_SetQIsInFile(self QuantifierCodeLens, m *LeafManager, pos *RangePosition, instantiations int, maxGen int, maxCost int) {
	q := self.quantifierCodeLensMixin()
	newCl := func() *CodeLens {
		return NewCodeLens(pos, fmt.Sprintf("Instantiations %d, Max generation %d, Max cost %d", instantiations, maxGen, maxCost))
	}
	q.locker.Lock()
	defer q.locker.Unlock()
	var idx rt.Tuple2[int, int]
	old, exists := q.quantifierMap.Lookup(pos)
	switch {
	case !exists:
		idx = m.CodeLensContainer().Receive(false, newCl())
	case instantiations == old.F2 && maxGen == old.F3 && maxCost == old.F4:
		return
	default:
		idx = old.F1
		updated := m.CodeLensContainer().Update(false, idx, func(*CodeLens) *CodeLens { return newCl() })
		if !updated {
			idx = m.CodeLensContainer().Receive(false, newCl())
		}
	}
	q.quantifierMap.Put(pos, rt.T4(idx, instantiations, maxGen, maxCost))
	q.scheduleRefresh(self, commonPathToUri(pos.File()))
}

func (q *QuantifierCodeLensMixin) doRefresh(self QuantifierCodeLens) {
	q.locker.Lock()
	defer q.locker.Unlock()
	q.doRefreshLocked(self)
}

// doRefreshLocked is the body of doRefresh; Scala monitors are re-entrant and scheduleRefresh already holds the lock.
func (q *QuantifierCodeLensMixin) doRefreshLocked(self QuantifierCodeLens) {
	for _, uri := range q.changed.inBucketOrder() {
		self.GetInProject(uri).CodeLensContainer().OnUpdate()()
	}
	q.changed.clear()
	q.lastRefresh = time.Now().UnixMilli()
}

// scheduleRefresh must be called with the lock held.
func (q *QuantifierCodeLensMixin) scheduleRefresh(self QuantifierCodeLens, uri string) {
	wasEmpty := len(q.changed.uris) == 0
	q.changed.add(uri)
	if wasEmpty {
		delta := time.Now().UnixMilli() - q.lastRefresh
		if delta > q.refreshRate {
			q.doRefreshLocked(self)
		} else {
			time.AfterFunc(time.Duration(q.refreshRate-delta)*time.Millisecond, func() {
				self.Ec().Execute(func() { q.doRefresh(self) })
			})
		}
	}
}

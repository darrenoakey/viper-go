// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// Copyright (c) 2011-2022 ETH Zurich.

// Source boundary: pinned Chopper.scala, Vertices.inverse.
// Its collects run on an immutable Set. If that is a HashSet, then each result
// is a HashSet as well, ordered by the hashes of the collected AST nodes.

package silver

import "github.com/darrenoakey/viper-go/rt"

// chopperScalaHasher computes the synthetic Scala ## of AST case classes. An
// instance serves one call of Vertices.inverse and remembers domain hashes,
// because every collected domain member is paired with its whole domain.
type chopperScalaHasher struct {
	domains map[*Domain]uint32
}

func newChopperScalaHasher() *chopperScalaHasher {
	return &chopperScalaHasher{domains: make(map[*Domain]uint32)}
}

// node is false if n contains a value without a modeled Scala hash.
func (h *chopperScalaHasher) node(n Node) (uint32, bool) {
	domain, isDomain := n.(*Domain)
	if !isDomain {
		return rt.ScalaHash(n)
	}
	if known, ok := h.domains[domain]; ok {
		return known, true
	}
	result, ok := rt.ScalaHash(domain)
	if ok {
		h.domains[domain] = result
	}
	return result, ok
}

// chopperDomainMember is the hash of the pair (member, domain).
func chopperDomainMember[M Node](h *chopperScalaHasher) func(rt.Tuple2[M, *Domain]) (uint32, bool) {
	return func(t rt.Tuple2[M, *Domain]) (uint32, bool) {
		member, ok1 := h.node(t.F1)
		domain, ok2 := h.node(t.F2)
		return rt.ScalaProductHash("Tuple2", member, domain), ok1 && ok2
	}
}

func chopperNode[N Node](h *chopperScalaHasher) func(N) (uint32, bool) {
	return func(n N) (uint32, bool) { return h.node(n) }
}

// chopperSetOrder is the iteration order of a Set with the distinct elements
// xs. A small Set keeps insertion order. So does, as a fallback, a HashSet with
// an element whose hash is not modeled: it is never ordered in part.
func chopperSetOrder[T any](xs []T, hashSet bool, hash func(T) (uint32, bool)) []T {
	if !hashSet || len(xs) < 2 {
		return xs
	}
	if ordered, ok := rt.ScalaHashSetOrder(xs, hash); ok {
		return ordered
	}
	return xs
}

// chopperGroupKeys is the order of the keys of _.groupMap(_._2)(_._1), for any
// kind of source Set. It has the same fallback as chopperSetOrder.
func chopperGroupKeys(domains []*Domain, h *chopperScalaHasher) []*Domain {
	if len(domains) < 2 {
		return domains
	}
	if ordered, ok := rt.ScalaGroupMapKeyOrder(domains, chopperNode[*Domain](h)); ok {
		return ordered
	}
	return domains
}

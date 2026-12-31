// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped source adapter for Scala 2.13.18 immutable Map[Int, V] iteration.

package rt

import (
	"math/bits"
	"slices"
)

type mapIterationOrder uint8

const (
	insertionMapOrder mapIterationOrder = iota
	scalaIntSmallMapOrder
	scalaIntCHAMPOrder
	scalaStringSmallMapOrder
	scalaStringCHAMPOrder
)

// EmptyScalaIntMap starts a pinned Scala Map.empty[Int, V] iteration history.
// Use Updated or Removed to retain that history. This opt-in does not change
// the key equality, lookup, or aggregate hash of any runtime map. Only keys
// representable as a Scala Int are admitted; other key types are not modeled.
func EmptyScalaIntMap[V any]() Map[int, V] {
	return Map[int, V]{order: scalaIntSmallMapOrder}
}

func scalaIntMapKey(key any) int32 {
	k := key.(int) // only EmptyScalaIntMap can select this ordering
	if int(int32(k)) != k {
		panic(NewIllegalArgumentException("Map key is outside Scala Int range"))
	}
	return int32(k)
}

// All steps are modulo 2^32, with unsigned shifts as in Hashing.improve.
func improveScalaCHAMPHash(h uint32) uint32 {
	h += ^(h << 9)
	h ^= h >> 14
	h += h << 4
	return h ^ (h >> 10)
}

type scalaCHAMPEntry[K, V any] struct {
	entry entry[K, V]
	hash  uint32
}

func scalaIntCHAMPEntries[K, V any](entries []entry[K, V]) []entry[K, V] {
	return scalaCHAMPEntries(entries, func(k K) uint32 {
		return improveScalaCHAMPHash(uint32(scalaIntMapKey(any(k)))) // Int.##
	})
}

func scalaCHAMPEntries[K, V any](entries []entry[K, V], hash func(K) uint32) []entry[K, V] {
	items := make([]scalaCHAMPEntry[K, V], 0, len(entries))
	for _, e := range entries {
		items = append(items, scalaCHAMPEntry[K, V]{e, hash(e.k)})
	}
	return appendScalaCHAMPNode(entries[:0], items, 0)
}

// Compact CHAMP nodes emit their single-entry buckets before visiting any
// child. At the full-hash boundary a collision node is a payload vector.
func appendScalaCHAMPNode[K, V any](out []entry[K, V], items []scalaCHAMPEntry[K, V], shift uint) []entry[K, V] {
	if shift >= 32 {
		// Reconstruct only the collision vector, not a global key order:
		// insertion appends, replacement keeps its slot and removal deletes it.
		slices.SortFunc(items, func(a, b scalaCHAMPEntry[K, V]) int {
			if a.entry.seq < b.entry.seq {
				return -1
			}
			if a.entry.seq > b.entry.seq {
				return 1
			}
			return 0
		})
		for _, item := range items {
			out = append(out, item.entry)
		}
		return out
	}
	var buckets [32][]scalaCHAMPEntry[K, V]
	var payloads, children uint32
	for _, item := range items {
		i := (item.hash >> shift) & 31
		bit := uint32(1) << i
		if len(buckets[i]) == 0 {
			payloads |= bit
		} else {
			payloads &^= bit
			children |= bit
		}
		buckets[i] = append(buckets[i], item)
	}
	for ; payloads != 0; payloads &= payloads - 1 {
		out = append(out, buckets[bits.TrailingZeros32(payloads)][0].entry)
	}
	for ; children != 0; children &= children - 1 {
		out = appendScalaCHAMPNode(out, buckets[bits.TrailingZeros32(children)], shift+5)
	}
	return out
}

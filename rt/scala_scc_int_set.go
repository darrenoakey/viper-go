// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped Scala 2.13.18 Set[Component[Int]].flatMap for Silver's SCC lists.

package rt

import (
	"math/bits"
	"slices"
)

// ScalaSCCIntSetFlatMap models components.toSet.flatMap(_.nodes) for
// Component[Int] values produced with Scala List[Int] nodes. The slices are
// the single case-class field, in list order; the proxy is not a field.
func ScalaSCCIntSetFlatMap(components [][]int) Set[int] {
	items := make([]scalaCHAMPEntry[[]int, struct{}], 0, len(components))
	seen := make(map[uint32][][]int)
	for _, nodes := range components {
		h := improveScalaCHAMPHash(scalaSCCIntComponentHash(nodes))
		if slices.ContainsFunc(seen[h], func(earlier []int) bool { return slices.Equal(earlier, nodes) }) {
			continue
		}
		seen[h] = append(seen[h], nodes)
		items = append(items, scalaCHAMPEntry[[]int, struct{}]{
			entry: entry[[]int, struct{}]{k: nodes, seq: uint64(len(items))},
			hash:  h,
		})
	}

	out := Set[int]{m: EmptyScalaIntMap[struct{}]()}
	if len(items) <= 4 {
		for _, item := range items {
			out = out.PlusAll(item.entry.k)
		}
		return out
	}

	// HashSet.flatMap builds a HashSet, not the general small-Set factory.
	out.m.order = scalaIntCHAMPOrder
	for _, component := range appendScalaCHAMPNode(nil, items, 0) {
		out = out.PlusAll(component.k)
	}
	return out
}

func scalaSCCIntComponentHash(nodes []int) uint32 {
	// Scala 2.13.18 SyntheticMethods.productHashCode mixes the decoded
	// case-class name into productSeed, then hashes the one accessor.
	seed := scalaSCCMix(0xcafebabe, scalaStringMapHash("Component"))
	return scalaSCCAvalanche(scalaSCCMix(seed, scalaSCCIntListHash(nodes)) ^ 1)
}

func scalaSCCIntListHash(nodes []int) uint32 {
	// Seq.hashCode dispatches to MurmurHash3.listHash for a List. That hash
	// has a range fast path, including a two-element constant sequence.
	seed := scalaStringMapHash("Seq")
	h := seed
	var first, previous, step uint32
	isRange := len(nodes) >= 2
	for i, node := range nodes {
		x := uint32(scalaIntMapKey(any(node)))
		h = scalaSCCMix(h, x)
		switch i {
		case 0:
			first = x
		case 1:
			step = x - previous
		default:
			if step == 0 || x-previous != step {
				isRange = false
			}
		}
		previous = x
	}
	if isRange {
		return scalaSCCAvalanche(scalaSCCMix(scalaSCCMix(scalaSCCMix(seed, first), step), previous))
	}
	return scalaSCCAvalanche(h ^ uint32(len(nodes)))
}

func scalaSCCMix(hash, data uint32) uint32 {
	k := bits.RotateLeft32(data*0xcc9e2d51, 15) * 0x1b873593
	return bits.RotateLeft32(hash^k, 13)*5 + 0xe6546b64
}

func scalaSCCAvalanche(h uint32) uint32 {
	h ^= h >> 16
	h *= 0x85ebca6b
	h ^= h >> 13
	h *= 0xc2b2ae35
	return h ^ (h >> 16)
}

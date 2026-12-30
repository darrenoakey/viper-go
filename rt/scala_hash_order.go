// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped Scala 2.13.18 structural hashes and hash-ordered traversals.
// They do not change Hash, Equal, or the order of any existing collection.

package rt

import (
	"encoding/binary"
	"math/big"
	"math/bits"
	"reflect"
	"slices"
	"strconv"
	"unicode/utf8"
)

// ScalaStringHash is String.##. False means s has no exact Java String.
func ScalaStringHash(s string) (uint32, bool) {
	if !utf8.ValidString(s) {
		return 0, false
	}
	return scalaStringMapHash(s), true
}

// ScalaBooleanHash is Boolean.##.
func ScalaBooleanHash(b bool) uint32 {
	if b {
		return 1231
	}
	return 1237
}

// ScalaBigIntHash is BigInt.##: the value in the Int range, Long.## in the
// Long range, and java.math.BigInteger.hashCode otherwise.
func ScalaBigIntHash(x *big.Int) uint32 {
	if x.IsInt64() {
		v := x.Int64()
		if int64(int32(v)) == v {
			return uint32(int32(v))
		}
		return uint32(uint64(v) ^ uint64(v)>>32)
	}
	// The magnitude is folded as big-endian 32-bit words, then signed.
	words := x.FillBytes(make([]byte, (x.BitLen()+31)/32*4))
	var h uint32
	for ; len(words) > 0; words = words[4:] {
		h = 31*h + binary.BigEndian.Uint32(words)
	}
	if x.Sign() < 0 {
		return -h
	}
	return h
}

// ScalaProductHash is MurmurHash3.caseClassHash over the hashes of the
// first-list fields. Without fields it is the hash of the class name.
// The class name must be valid UTF-8.
func ScalaProductHash(class string, fields ...uint32) uint32 {
	if len(fields) == 0 {
		return scalaStringMapHash(class)
	}
	return scalaTerminationProductHash(class, fields...)
}

// ScalaSeqHash is Seq.hashCode over the element hashes.
func ScalaSeqHash(elements []uint32) uint32 { return scalaTerminationSeqHash(elements) }

// ScalaMapHash is MurmurHash3.mapHash over the Tuple2 hashes of the entries.
func ScalaMapHash(pairs []uint32) uint32 { return scalaUnorderedHash("Map", pairs) }

// ScalaSetHash is MurmurHash3.setHash over the element hashes.
func ScalaSetHash(elements []uint32) uint32 { return scalaUnorderedHash("Set", elements) }

func scalaUnorderedHash(seed string, hashes []uint32) uint32 {
	var sum, xor uint32
	product := uint32(1)
	for _, h := range hashes {
		sum += h
		xor ^= h
		product *= h | 1
	}
	h := scalaSCCMix(scalaSCCMix(scalaStringMapHash(seed), sum), xor)
	// mixLast(h, product), followed by finalizeHash with the element count.
	k := bits.RotateLeft32(product*0xcc9e2d51, 15) * 0x1b873593
	return scalaSCCAvalanche(h ^ k ^ uint32(len(hashes)))
}

// ScalaHashed is implemented by types whose Scala class defines hashCode itself.
// False means that the value has no reproducible Scala hash.
type ScalaHashed interface{ ScalaHashCode() (uint32, bool) }

// ScalaHash is x.## for strings, Booleans, Ints, BigInts, options, tuples, sequences, sets, maps, and
// instances of case classes with the synthetic hashCode. False means that v is or contains something else.
func ScalaHash(v any) (uint32, bool) {
	if r := reflect.ValueOf(v); !r.IsValid() || r.Kind() == reflect.Pointer && r.IsNil() {
		return 0, false
	}
	switch x := v.(type) {
	case ScalaHashed:
		return x.ScalaHashCode()
	case string:
		return ScalaStringHash(x)
	case bool:
		return ScalaBooleanHash(x), true
	case int:
		return uint32(int32(x)), int(int32(x)) == x
	case *big.Int:
		return ScalaBigIntHash(x), true
	case AnyOption:
		inner, defined := x.AnyGet()
		if !defined {
			return ScalaProductHash("None"), true
		}
		field, ok := ScalaHash(inner)
		return ScalaProductHash("Some", field), ok
	case AnySet:
		elements, ok := scalaHashAll(x.AnyElems())
		return ScalaSetHash(elements), ok
	case AnyMap:
		entries := x.AnyEntries()
		pairs := make([]uint32, len(entries))
		for i, e := range entries {
			pair, ok := scalaHashAll([]any{e.F1, e.F2})
			if !ok {
				return 0, false
			}
			pairs[i] = ScalaProductHash("Tuple2", pair...)
		}
		return ScalaMapHash(pairs), true
	case Product:
		class, elements := x.ProductPrefix(), x.ProductElements()
		if class == "" { // the prefix of all rt tuples
			class = "Tuple" + strconv.Itoa(len(elements))
		}
		if !utf8.ValidString(class) {
			return 0, false
		}
		fields, ok := scalaHashAll(elements)
		if !ok {
			return 0, false
		}
		return ScalaProductHash(class, fields...), true
	}
	if xs, ok := AsSeq(v); ok {
		elements, ok := scalaHashAll(xs)
		return ScalaSeqHash(elements), ok
	}
	return 0, false
}

func scalaHashAll(vs []any) ([]uint32, bool) {
	out := make([]uint32, len(vs))
	for i, v := range vs {
		h, ok := ScalaHash(v)
		if !ok {
			return nil, false
		}
		out[i] = h
	}
	return out, true
}

// ScalaIntSetIsHashSet reports whether the immutable Scala Set[Int] behind s is
// a HashSet rather than one of the small insertion-ordered sets. Results of
// map and collect keep that choice, even if they have fewer than five elements.
// A set without a recorded Scala history is classified by its size.
func ScalaIntSetIsHashSet(s Set[int]) bool {
	switch s.m.order {
	case scalaIntCHAMPOrder:
		return true
	case scalaIntSmallMapOrder:
		return false
	}
	return s.Len() > 4
}

// ScalaHashSetOrder lists the distinct elements xs in the iteration order of
// an immutable.HashSet to which they were added in the given order. The hash is
// the unimproved ##. False means that some hash is unknown; no order is returned.
func ScalaHashSetOrder[T any](xs []T, hash func(T) (uint32, bool)) ([]T, bool) {
	hashes, ok := scalaHashes(xs, hash)
	if !ok {
		return nil, false
	}
	return scalaHashedValues(scalaCHAMPEntries(hashes, improveScalaCHAMPHash)), true
}

// ScalaSetOrder lists the distinct elements xs, given in insertion order, in the iteration order of an
// immutable Set. A HashSet results if hashSet is set, as for a set derived from another HashSet, or if
// there are more than four elements. An element without a known hash leaves the whole order unchanged.
func ScalaSetOrder[T any](xs []T, hashSet bool) []T {
	if len(xs) > 1 && (hashSet || len(xs) > 4) {
		if ordered, ok := ScalaHashSetOrder(xs, scalaHashOf[T]); ok {
			return ordered
		}
	}
	return xs
}

func scalaHashOf[T any](x T) (uint32, bool) { return ScalaHash(x) }

// ScalaMutableHashSetOrder lists the elements of a mutable.HashSet, or the keys of a mutable.HashMap, in
// iteration order. The argument lists all calls of add or put, including those for elements that were
// already contained, since each of them can enlarge the table. The table starts with 16 buckets, and
// nothing was removed from it. False means that some hash is unknown; no order is returned.
func ScalaMutableHashSetOrder[T any](added []T, hash func(T) (uint32, bool)) ([]T, bool) {
	tableLength := 16
	seen := NewMutSet[T]()
	for _, x := range added {
		if seen.Len()+1 >= tableLength/4*3 {
			tableLength *= 2
		}
		seen.Add(x)
	}
	hashes, ok := scalaHashes(seen.ToSeq(), hash)
	if !ok {
		return nil, false
	}
	mask := uint32(tableLength - 1)
	// Within a bucket, nodes are sorted by their signed improved hash.
	slices.SortStableFunc(hashes, func(a, b entry[uint32, T]) int {
		ha, hb := a.k^a.k>>16, b.k^b.k>>16
		if ha&mask != hb&mask {
			return int(ha&mask) - int(hb&mask)
		}
		return int(int64(int32(ha)) - int64(int32(hb)))
	})
	return scalaHashedValues(hashes), true
}

// ScalaGroupMapKeyOrder lists the distinct keys of Iterable.groupMap in the
// iteration order of its result. The keys are given in order of appearance.
// groupMap fills a mutable.HashMap and copies its entries to an immutable.Map.
func ScalaGroupMapKeyOrder[K any](keys []K, hash func(K) (uint32, bool)) ([]K, bool) {
	ordered, ok := ScalaMutableHashSetOrder(keys, hash)
	if !ok || len(ordered) <= 4 {
		return ordered, ok
	}
	return ScalaHashSetOrder(ordered, hash)
}

// ScalaGroupByEntries lists the entries of Iterable.groupBy in iteration order. Other than groupMap,
// groupBy always results in an immutable.HashMap. Keys without a known hash keep the order of groups,
// which is their order of appearance.
func ScalaGroupByEntries[K, V any](groups Map[K, V]) []Tuple2[K, V] {
	keys, ok := ScalaMutableHashSetOrder(groups.Keys(), scalaHashOf[K])
	if ok {
		keys, ok = ScalaHashSetOrder(keys, scalaHashOf[K])
	}
	if !ok {
		return groups.Entries()
	}
	return Map1(keys, func(k K) Tuple2[K, V] { return T2(k, groups.Apply(k)) })
}

// ScalaMapEntries lists the entries of an immutable Map that was built up in the order of m: by insertion
// for up to four entries and as a HashMap for more. Keys without a known hash keep the order of m.
func ScalaMapEntries[K, V any](m Map[K, V]) []Tuple2[K, V] {
	if m.Len() <= 4 {
		return m.Entries()
	}
	return Map1(ScalaSetOrder(m.Keys(), false), func(k K) Tuple2[K, V] { return T2(k, m.Apply(k)) })
}

func scalaHashes[T any](xs []T, hash func(T) (uint32, bool)) ([]entry[uint32, T], bool) {
	out := make([]entry[uint32, T], len(xs))
	for i, x := range xs {
		h, ok := hash(x)
		if !ok {
			return nil, false
		}
		out[i] = entry[uint32, T]{k: h, v: x, seq: uint64(i)}
	}
	return out, true
}

func scalaHashedValues[T any](entries []entry[uint32, T]) []T {
	out := make([]T, len(entries))
	for i, e := range entries {
		out[i] = e.v
	}
	return out
}

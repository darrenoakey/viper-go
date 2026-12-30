// SPDX-License-Identifier: Apache-2.0
// Copyright EPFL and Lightbend, Inc. dba Akka
// Go port of the parts Viper uses, changed from the original: org.scala-lang:scala-library:2.13.18.
// See THIRD_PARTY.md and licenses/.

// Scoped source adapter for Scala 2.13.18 immutable Map[String, V] iteration.

package rt

import "unicode/utf8"

// EmptyScalaStringMap starts the Scala Map.empty[String, V] iteration history
// for valid UTF-8 Go strings. Updated and Removed preserve that history. The
// Java key hash is used for traversal only; storage equality is unchanged.
func EmptyScalaStringMap[V any]() Map[string, V] {
	return Map[string, V]{order: scalaStringSmallMapOrder}
}

func checkScalaStringMapKey(key string) {
	if !utf8.ValidString(key) {
		panic(NewIllegalArgumentException("Scala String map key is not valid UTF-8"))
	}
}

// scalaStringMapHash is String.##: Java String.hashCode over UTF-16 code
// units, with 32-bit overflow. The key was checked on insertion.
func scalaStringMapHash(key string) uint32 {
	var h uint32
	for _, r := range key {
		if r <= 0xffff {
			h = 31*h + uint32(r)
			continue
		}
		cp := uint32(r) - 0x10000
		h = 31*h + (0xd800 + (cp >> 10))
		h = 31*h + (0xdc00 + (cp & 0x3ff))
	}
	return h
}

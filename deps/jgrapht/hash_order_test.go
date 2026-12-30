// SPDX-License-Identifier: MPL-2.0

package jgrapht

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
)

func identity(k int) int32 { return int32(k) }

// tableOf adds keys, hashed by their own value, to a new table.
func tableOf(initialCapacity int, keys ...int) *hashTable[int] {
	t := newHashTable(cmp.Compare[int], initialCapacity)
	for _, k := range keys {
		t.add(k, identity(k))
	}
	return t
}

// multiples returns 0, step, 2*step, ... (n values).
func multiples(n, step int) []int {
	keys := make([]int, n)
	for i := range keys {
		keys[i] = i * step
	}
	return keys
}

func bucketKeys(b bucket[int]) []int {
	var keys []int
	for _, n := range b.order {
		keys = append(keys, n.key)
	}
	return keys
}

func wantKeys(t *testing.T, got, want []int) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSmallTables(t *testing.T) {
	for _, tc := range []struct {
		name       string
		capacity   int
		keys, want []int
	}{
		{"empty", defaultInitialCapacity, nil, nil},
		{"duplicates", defaultInitialCapacity, []int{3, 1, 3, 1, 2}, []int{1, 2, 3}},
		{"capacity 0 is one bucket", 0, []int{1, 0}, []int{0, 1}},
		{"capacity 3 rounds to 4", 3, []int{5, 1, 4}, []int{4, 5, 1}},
		{"capacity 5 rounds to 8", 5, []int{9, 1, 8, 0}, []int{8, 0, 9, 1}},
		{"high bits are mixed in", defaultInitialCapacity, []int{2, 1 << 16, 0}, []int{0, 1 << 16, 2}},
		{"12 of 16 is not too full", defaultInitialCapacity,
			[]int{16, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			[]int{16, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}},
		{"13 of 16 doubles", defaultInitialCapacity,
			[]int{16, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
			[]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 16}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantKeys(t, hashMapOrder(tc.keys, identity, cmp.Compare[int], tc.capacity), tc.want)
		})
	}
}

func TestSpreadUsesLogicalShift(t *testing.T) {
	if got := spread(-1); got != -1<<16 {
		t.Errorf("spread(-1) = %#x, want %#x", got, -1<<16)
	}
}

func TestCrowdedBucket(t *testing.T) {
	for _, tc := range []struct {
		name     string
		keys     []int
		wantLen  int
		wantTree bool
	}{
		{"8 keys", multiples(8, 256), 16, false},
		{"9 keys double", multiples(9, 256), 32, false},
		{"10 keys double again", multiples(10, 256), 64, false},
		{"11 keys become a tree", multiples(11, 256), 64, true},
		{"9th key is also 13th of table", append([]int{1, 2, 3, 4}, multiples(9, 256)...), 32, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			table := tableOf(defaultInitialCapacity, tc.keys...)
			if got := len(table.buckets); got != tc.wantLen {
				t.Errorf("table length %d, want %d", got, tc.wantLen)
			}
			if got := table.buckets[0].root != nil; got != tc.wantTree {
				t.Errorf("tree bucket: %v, want %v", got, tc.wantTree)
			}
		})
	}
}

func TestSplitTreeBucket(t *testing.T) {
	t.Run("small halves become plain", func(t *testing.T) {
		table := tableOf(64, multiples(9, 64)...)
		wantKeys(t, bucketKeys(table.buckets[0]), []int{192, 0, 64, 128, 256, 320, 384, 448, 512})
		table.double()
		wantKeys(t, bucketKeys(table.buckets[0]), []int{0, 128, 256, 384, 512})
		wantKeys(t, bucketKeys(table.buckets[64]), []int{192, 64, 320, 448})
		if table.buckets[0].root != nil || table.buckets[64].root != nil {
			t.Error("halves are not plain")
		}
	})
	t.Run("large half is converted again", func(t *testing.T) {
		table := tableOf(64, append(multiples(7, 128), 832, 960)...)
		wantKeys(t, bucketKeys(table.buckets[0]), []int{384, 0, 128, 256, 512, 640, 768, 832, 960})
		table.double()
		wantKeys(t, bucketKeys(table.buckets[0]), []int{128, 384, 0, 256, 512, 640, 768})
		wantKeys(t, bucketKeys(table.buckets[64]), []int{832, 960})
		checkTable(t, table)
	})
	t.Run("undivided bucket is unchanged", func(t *testing.T) {
		table := tableOf(64, multiples(9, 128)...)
		root, order := table.buckets[0].root, bucketKeys(table.buckets[0])
		table.double()
		wantKeys(t, bucketKeys(table.buckets[0]), order)
		if table.buckets[0].root != root {
			t.Error("root changed")
		}
		checkTable(t, table)
	})
}

// TestEqualHashes puts keys 101, 102, ... with equal hashes into bucket 40 of
// a table of 64 buckets that also holds the keys 0 to 19.
func TestEqualHashes(t *testing.T) {
	hash := func(k int) int32 {
		if k >= 100 {
			return 40
		}
		return int32(k)
	}
	nine := []int{101, 102, 103, 104, 105, 106, 107, 108, 109}
	for _, tc := range []struct {
		name       string
		keys, want []int
	}{
		{"conversion", nine, []int{104, 101, 102, 103, 105, 106, 107, 108, 109}},
		{"new key follows its tree parent", append(slices.Clone(nine), 100),
			[]int{104, 101, 100, 102, 103, 105, 106, 107, 108, 109}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fill := multiples(20, 1)
			got := hashMapOrder(slices.Concat(fill, tc.keys), hash, cmp.Compare[int], 64)
			wantKeys(t, got, slices.Concat(fill, tc.want))
		})
	}
}

// TestTreeComparesSignedHashes adds nine keys to one bucket in ascending signed
// but not ascending unsigned hash order.
func TestTreeComparesSignedHashes(t *testing.T) {
	keys := multiples(9, 1)
	hash := func(k int) int32 {
		if k < 4 {
			return -1<<31 + int32(k)<<22
		}
		return int32(k) << 22
	}
	got := hashMapOrder(keys, hash, cmp.Compare[int], 64)
	wantKeys(t, got, []int{3, 0, 1, 2, 4, 5, 6, 7, 8})
}

func TestRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	trees := 0
	for range 100 {
		// Few distinct hashes that agree in their low bits crowd the buckets.
		hashes := make([]int32, 1+rng.IntN(40))
		for i := range hashes {
			hashes[i] = int32(rng.Uint32()&^0x007f_007f | rng.Uint32N(3)<<5)
		}
		hash := func(k int) int32 { return hashes[k%len(hashes)] }

		keys := make([]int, 300)
		for i := range keys {
			keys[i] = rng.IntN(400)
		}
		capacity := rng.IntN(130)
		table := newHashTable(cmp.Compare[int], capacity)
		for _, k := range keys {
			table.add(k, hash(k))
			trees += checkTable(t, table)
		}

		got := hashMapOrder(keys, hash, cmp.Compare[int], capacity)
		wantKeys(t, got, table.keys())
		slices.Sort(got)
		slices.Sort(keys)
		wantKeys(t, got, slices.Compact(keys))
		if t.Failed() {
			return
		}
	}
	if trees == 0 {
		t.Error("no tree bucket was exercised")
	}
}

// checkTable checks the placement of all keys and the invariants of all tree
// buckets, and returns the number of tree buckets.
func checkTable(t *testing.T, table *hashTable[int]) (trees int) {
	t.Helper()
	size := 0
	for i, b := range table.buckets {
		size += len(b.order)
		for _, n := range b.order {
			if int(uint32(n.hash))%len(table.buckets) != i {
				t.Fatalf("key %d is in wrong bucket %d", n.key, i)
			}
		}
		if b.root == nil {
			continue
		}
		trees++
		if b.root.red || b.root.parent != nil {
			t.Fatal("root is red or has a parent")
		}
		if b.order[0] != b.root {
			t.Fatal("root is not first in bucket order")
		}
		var inTree []*node[int]
		checkSubtree(t, b.root, &inTree)
		if !slices.IsSortedFunc(inTree, table.compare) {
			t.Fatal("tree is not a search tree")
		}
		if !slices.Equal(inTree, slices.SortedFunc(slices.Values(b.order), table.compare)) {
			t.Fatal("tree and bucket order hold different nodes")
		}
	}
	if size != table.size {
		t.Fatalf("size is %d, but buckets hold %d keys", table.size, size)
	}
	return trees
}

// checkSubtree checks links and colours below n, appends its nodes in order to
// nodes, and returns its black height.
func checkSubtree(t *testing.T, n *node[int], nodes *[]*node[int]) int {
	t.Helper()
	if n == nil {
		return 0
	}
	for _, child := range []*node[int]{n.left, n.right} {
		if child == nil {
			continue
		}
		if child.parent != n {
			t.Fatalf("child %d has wrong parent link", child.key)
		}
		if n.red && child.red {
			t.Fatalf("red node %d has red child %d", n.key, child.key)
		}
	}
	left := checkSubtree(t, n.left, nodes)
	*nodes = append(*nodes, n)
	right := checkSubtree(t, n.right, nodes)
	if left != right {
		t.Fatalf("black heights below %d differ: %d and %d", n.key, left, right)
	}
	if n.red {
		return left
	}
	return left + 1
}

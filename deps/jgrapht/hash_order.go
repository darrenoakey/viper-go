// SPDX-License-Identifier: MPL-2.0

package jgrapht

import (
	"cmp"
	"slices"
)

const (
	defaultInitialCapacity = 16

	// A plain bucket reaching treeifyLen keys becomes a tree bucket, provided
	// the table has at least minTreeTableLen buckets.
	treeifyLen      = 9
	minTreeTableLen = 64
	// Splitting a tree bucket leaves halves of up to untreeifyLen keys plain.
	untreeifyLen = 6
)

// hashMapOrder returns the distinct keys in the iteration order of a chained
// hash table to which they were added one after another. The table starts with
// the smallest power of two >= initialCapacity buckets, doubles when it is more
// than three quarters full, and turns crowded buckets into red-black trees,
// which affects the order inside those buckets. compareTo must be a total order
// that is 0 only for equal keys, and equal keys must have equal hash codes.
func hashMapOrder[K any](keys []K, hashCode func(K) int32, compareTo func(a, b K) int, initialCapacity int) []K {
	t := newHashTable(compareTo, initialCapacity)
	for _, key := range keys {
		t.add(key, hashCode(key))
	}
	return t.keys()
}

// node is a key in a bucket. The links and colour are meaningful only while
// the bucket is a tree bucket.
type node[K any] struct {
	key                 K
	hash                int32 // spread hash
	parent, left, right *node[K]
	red                 bool
}

// bucket holds its nodes in iteration order. A tree bucket additionally has a
// red-black tree over the same nodes; root is nil for a plain bucket.
type bucket[K any] struct {
	order []*node[K]
	root  *node[K]
}

type hashTable[K any] struct {
	buckets   []bucket[K] // length is a power of two
	size      int
	compareTo func(a, b K) int
}

func newHashTable[K any](compareTo func(a, b K) int, initialCapacity int) *hashTable[K] {
	length := 1
	for length < initialCapacity {
		length *= 2
	}
	return &hashTable[K]{buckets: make([]bucket[K], length), compareTo: compareTo}
}

// spread mixes the high half of a hash code into the low half.
func spread(h int32) int32 {
	return h ^ int32(uint32(h)>>16)
}

// compare orders nodes by signed spread hash, then by key.
func (t *hashTable[K]) compare(a, b *node[K]) int {
	if c := cmp.Compare(a.hash, b.hash); c != 0 {
		return c
	}
	return t.compareTo(a.key, b.key)
}

// add adds key unless it is already present.
func (t *hashTable[K]) add(key K, hashCode int32) {
	n := &node[K]{key: key, hash: spread(hashCode)}
	b := &t.buckets[int(uint32(n.hash))&(len(t.buckets)-1)]
	if slices.ContainsFunc(b.order, func(o *node[K]) bool { return t.compare(n, o) == 0 }) {
		return
	}
	t.size++

	if b.root != nil {
		parent := b.insert(n, t.compare)
		b.order = slices.Insert(b.order, slices.Index(b.order, parent)+1, n)
		b.moveRootToFront()
	} else {
		b.order = append(b.order, n)
		if len(b.order) >= treeifyLen {
			if len(t.buckets) < minTreeTableLen {
				t.double()
			} else {
				b.treeify(t.compare)
			}
		}
	}

	if t.size > len(t.buckets)*3/4 {
		t.double()
	}
}

// double doubles the number of buckets, splitting bucket i into i and i+oldLen.
func (t *hashTable[K]) double() {
	oldLen := len(t.buckets)
	buckets := make([]bucket[K], 2*oldLen)
	for i, b := range t.buckets {
		var low, high []*node[K]
		for _, n := range b.order {
			if int(uint32(n.hash))&oldLen == 0 {
				low = append(low, n)
			} else {
				high = append(high, n)
			}
		}
		buckets[i] = t.half(b, low)
		buckets[i+oldLen] = t.half(b, high)
	}
	t.buckets = buckets
}

// half returns the bucket for the part of b's nodes given by order.
func (t *hashTable[K]) half(b bucket[K], order []*node[K]) bucket[K] {
	if b.root == nil || len(order) <= untreeifyLen {
		return bucket[K]{order: order}
	}
	if len(order) == len(b.order) {
		return b
	}
	h := bucket[K]{order: order}
	h.treeify(t.compare)
	return h
}

// keys returns all keys in iteration order.
func (t *hashTable[K]) keys() []K {
	keys := make([]K, 0, t.size)
	for _, b := range t.buckets {
		for _, n := range b.order {
			keys = append(keys, n.key)
		}
	}
	return keys
}

// treeify builds the tree by inserting the nodes in bucket order.
func (b *bucket[K]) treeify(compare func(x, y *node[K]) int) {
	b.root = nil
	for _, n := range b.order {
		b.insert(n, compare)
	}
	b.moveRootToFront()
}

// moveRootToFront makes the root the first node of the bucket's order.
func (b *bucket[K]) moveRootToFront() {
	i := slices.Index(b.order, b.root)
	copy(b.order[1:i+1], b.order[:i])
	b.order[0] = b.root
}

// insert adds n to the tree and returns the node it was attached to before
// rebalancing, or nil if the tree was empty.
func (b *bucket[K]) insert(n *node[K], compare func(x, y *node[K]) int) *node[K] {
	var parent *node[K]
	link := &b.root
	for *link != nil {
		parent = *link
		if compare(n, parent) < 0 {
			link = &parent.left
		} else {
			link = &parent.right
		}
	}
	*link = n
	n.parent, n.left, n.right, n.red = parent, nil, nil, true
	b.rebalance(n)
	return parent
}

// rebalance restores the red-black properties after attaching the red node n.
func (b *bucket[K]) rebalance(n *node[K]) {
	for n.parent != nil && n.parent.red {
		parent := n.parent
		grand := parent.parent // exists, because the root is black
		uncle := grand.left
		if uncle == parent {
			uncle = grand.right
		}
		if uncle != nil && uncle.red {
			parent.red, uncle.red, grand.red = false, false, true
			n = grand
			continue
		}
		if (n == parent.left) != (parent == grand.left) { // inner child
			b.rotateUp(n)
			parent = n
		}
		parent.red, grand.red = false, true
		b.rotateUp(parent)
		break
	}
	b.root.red = false
}

// rotateUp rotates n into the place of its parent.
func (b *bucket[K]) rotateUp(n *node[K]) {
	parent := n.parent
	grand := parent.parent

	var moved *node[K] // subtree passed from n to its former parent
	if n == parent.left {
		moved = n.right
		parent.left, n.right = moved, parent
	} else {
		moved = n.left
		parent.right, n.left = moved, parent
	}
	if moved != nil {
		moved.parent = parent
	}

	parent.parent, n.parent = n, grand
	switch {
	case grand == nil:
		b.root = n
	case grand.left == parent:
		grand.left = n
	default:
		grand.right = n
	}
}

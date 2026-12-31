// SPDX-License-Identifier: EPL-2.0
// (C) Copyright 2003-2020, by Barak Naveh and Contributors.
// (C) Copyright 2004-2020, by John V Sichi and Contributors.
// (C) Copyright 2004-2020, by Marden Neubert and Contributors.
// (C) Copyright 2005-2020, by Christian Soltenborn and Contributors.
// (C) Copyright 2013-2020, by Sarah Komla-Ebri and Contributors.
// Go port of the parts Viper uses, changed from the original: org.jgrapht:jgrapht-core:1.5.0.
// See THIRD_PARTY.md and licenses/.

// Package jgrapht has the part of org.jgrapht:jgrapht-core:1.5.0 that Viper uses. API.md describes it.
package jgrapht

import "github.com/darrenoakey/viper-go/rt"

// DefaultEdge is an edge of a DefaultDirectedGraph. Edges are compared by identity.
type DefaultEdge[V comparable] struct {
	source V
	target V
}

// DefaultDirectedGraph is a directed graph that allows self-loops and rejects duplicate edges.
type DefaultDirectedGraph[V comparable] struct {
	vertices []V
	out      map[V][]*DefaultEdge[V]
	in       map[V][]*DefaultEdge[V]
	edges    []*DefaultEdge[V]
}

func NewDefaultDirectedGraph[V comparable]() *DefaultDirectedGraph[V] {
	return &DefaultDirectedGraph[V]{
		out: map[V][]*DefaultEdge[V]{},
		in:  map[V][]*DefaultEdge[V]{},
	}
}

func (g *DefaultDirectedGraph[V]) ContainsVertex(v V) bool {
	_, ok := g.out[v]
	return ok
}

func (g *DefaultDirectedGraph[V]) AddVertex(v V) bool {
	if g.ContainsVertex(v) {
		return false
	}
	g.out[v] = nil
	g.in[v] = nil
	g.vertices = append(g.vertices, v)
	return true
}

func (g *DefaultDirectedGraph[V]) AddEdge(s, t V) bool {
	g.assertVertexExist(s)
	g.assertVertexExist(t)
	for _, e := range g.out[s] {
		if e.target == t {
			return false
		}
	}
	e := &DefaultEdge[V]{source: s, target: t}
	g.out[s] = append(g.out[s], e)
	g.in[t] = append(g.in[t], e)
	g.edges = append(g.edges, e)
	return true
}

func (g *DefaultDirectedGraph[V]) assertVertexExist(v V) {
	if !g.ContainsVertex(v) {
		panic(rt.NewIllegalArgumentException("no such vertex in graph: " + rt.Str(v)))
	}
}

func (g *DefaultDirectedGraph[V]) containsEdge(s, t V) bool {
	for _, e := range g.out[s] {
		if e.target == t {
			return true
		}
	}
	return false
}

func (g *DefaultDirectedGraph[V]) VertexSet() []V {
	return append([]V(nil), g.vertices...)
}

func (g *DefaultDirectedGraph[V]) EdgeSet() []*DefaultEdge[V] {
	return append([]*DefaultEdge[V](nil), g.edges...)
}

func (g *DefaultDirectedGraph[V]) GetEdgeSource(e *DefaultEdge[V]) V {
	return e.source
}

func (g *DefaultDirectedGraph[V]) GetEdgeTarget(e *DefaultEdge[V]) V {
	return e.target
}

func (g *DefaultDirectedGraph[V]) IncomingEdgesOf(v V) []*DefaultEdge[V] {
	g.assertVertexExist(v)
	return append([]*DefaultEdge[V](nil), g.in[v]...)
}

func (g *DefaultDirectedGraph[V]) OutgoingEdgesOf(v V) []*DefaultEdge[V] {
	g.assertVertexExist(v)
	return append([]*DefaultEdge[V](nil), g.out[v]...)
}

func (g *DefaultDirectedGraph[V]) InDegreeOf(v V) int {
	g.assertVertexExist(v)
	return len(g.in[v])
}

func (g *DefaultDirectedGraph[V]) OutDegreeOf(v V) int {
	g.assertVertexExist(v)
	return len(g.out[v])
}

func (g *DefaultDirectedGraph[V]) RemoveEdge(e *DefaultEdge[V]) bool {
	found := false
	for _, x := range g.out[e.source] {
		if x == e {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	g.out[e.source] = withoutEdge(g.out[e.source], e)
	g.in[e.target] = withoutEdge(g.in[e.target], e)
	g.edges = withoutEdge(g.edges, e)
	return true
}

func withoutEdge[V comparable](xs []*DefaultEdge[V], e *DefaultEdge[V]) []*DefaultEdge[V] {
	out := make([]*DefaultEdge[V], 0, len(xs))
	for _, x := range xs {
		if x != e {
			out = append(out, x)
		}
	}
	return out
}

// StrongConnectivityAlgorithm computes strongly connected components.
type StrongConnectivityAlgorithm[V comparable] interface {
	StronglyConnectedSets() [][]V
}

// GabowStrongConnectivityInspector is Gabow's algorithm. Both the order of the components and the
// order of their members depend on the Java hash codes of the vertices.
type GabowStrongConnectivityInspector[V comparable] struct {
	graph                 *DefaultDirectedGraph[V]
	hashCode              func(V) int32
	compareTo             func(a, b V) int
	stronglyConnectedSets [][]V
	computed              bool
	stack                 []*vertexNumber[V]
	vertexToVertexNumber  map[V]*vertexNumber[V]
	b                     []int // store the numbers
	c                     int   // number of vertices
}

type vertexNumber[V comparable] struct {
	vertex V
	number int
}

// NewGabowStrongConnectivityInspector takes V.hashCode and V.compareTo in addition to the graph.
func NewGabowStrongConnectivityInspector[V comparable](g *DefaultDirectedGraph[V], hashCode func(V) int32, compareTo func(a, b V) int) *GabowStrongConnectivityInspector[V] {
	return &GabowStrongConnectivityInspector[V]{graph: g, hashCode: hashCode, compareTo: compareTo}
}

func (s *GabowStrongConnectivityInspector[V]) StronglyConnectedSets() [][]V {
	if !s.computed {
		// create vertexNumber objects for all vertices, store them
		s.c = len(s.graph.vertices)
		s.vertexToVertexNumber = make(map[V]*vertexNumber[V], s.c)
		for _, v := range s.graph.vertices {
			s.vertexToVertexNumber[v] = &vertexNumber[V]{vertex: v}
		}

		// perform DFS over vertexToVertexNumber.values()
		for _, v := range hashMapOrder(s.graph.vertices, s.hashCode, s.compareTo, capacityForSize(s.c)) {
			if data := s.vertexToVertexNumber[v]; data.number == 0 {
				s.dfsVisit(data)
			}
		}

		s.vertexToVertexNumber, s.stack, s.b = nil, nil, nil
		s.computed = true
	}
	return s.stronglyConnectedSets
}

func (s *GabowStrongConnectivityInspector[V]) dfsVisit(v *vertexNumber[V]) {
	s.stack = append(s.stack, v)
	// The first vertex on the stack gets the number 0, which also means `not visited`.
	v.number = len(s.stack) - 1
	s.b = append(s.b, v.number)

	// follow all edges
	for _, edge := range s.graph.out[v.vertex] {
		w := s.vertexToVertexNumber[edge.target]
		if w.number == 0 {
			s.dfsVisit(w)
		} else { // contract if necessary
			for w.number < s.b[len(s.b)-1] {
				s.b = s.b[:len(s.b)-1]
			}
		}
	}
	if v.number == s.b[len(s.b)-1] {
		s.b = s.b[:len(s.b)-1]
		s.c++
		var l []V
		added := map[V]bool{}
		for v.number <= len(s.stack)-1 {
			r := s.stack[len(s.stack)-1]
			s.stack = s.stack[:len(s.stack)-1]
			if !added[r.vertex] {
				added[r.vertex] = true
				l = append(l, r.vertex)
			}
			r.number = s.c
		}
		s.stronglyConnectedSets = append(s.stronglyConnectedSets, hashMapOrder(l, s.hashCode, s.compareTo, defaultInitialCapacity))
	}
}

// KosarajuStrongConnectivityInspector is Kosaraju's algorithm. In Java, the first round visits the
// vertices in the order of a HashMap and the components are HashSets. Here, the first round uses the
// order of the graph, and members are listed in the order in which they are found: the callers look up
// the component of a vertex and test membership, for which neither order matters.
type KosarajuStrongConnectivityInspector[V comparable] struct {
	graph *DefaultDirectedGraph[V]
}

func NewKosarajuStrongConnectivityInspector[V comparable](g *DefaultDirectedGraph[V]) *KosarajuStrongConnectivityInspector[V] {
	return &KosarajuStrongConnectivityInspector[V]{graph: g}
}

func (s *KosarajuStrongConnectivityInspector[V]) StronglyConnectedSets() [][]V {
	// perform the first round of DFS, result is an ordering of the vertices by decreasing finishing time
	var finished []V // by increasing finishing time
	discovered := map[V]bool{}
	for _, v := range s.graph.vertices {
		if !discovered[v] {
			s.dfsVisit(v, false, discovered, nil, &finished)
		}
	}
	// second dfs round, on the inverse graph: vertices are considered in decreasing finishing time
	// order; every tree found is a strongly connected set
	var result [][]V
	discovered = map[V]bool{}
	for i := len(finished) - 1; i >= 0; i-- {
		if v := finished[i]; !discovered[v] {
			var set []V
			s.dfsVisit(v, true, discovered, &set, nil)
			result = append(result, set)
		}
	}
	return result
}

func (s *KosarajuStrongConnectivityInspector[V]) dfsVisit(v V, inverse bool, discovered map[V]bool, vertices, finished *[]V) {
	type item struct {
		vertex   V
		finished bool
	}
	stack := []item{{vertex: v}}
	for len(stack) > 0 {
		data := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if data.finished {
			if finished != nil {
				*finished = append(*finished, data.vertex)
			}
			continue
		}
		if discovered[data.vertex] {
			continue
		}
		discovered[data.vertex] = true
		if vertices != nil {
			*vertices = append(*vertices, data.vertex)
		}
		stack = append(stack, item{data.vertex, true})
		// follow all edges
		edges := s.graph.out[data.vertex]
		if inverse {
			edges = s.graph.in[data.vertex]
		}
		for _, edge := range edges {
			target := edge.target
			if inverse {
				target = edge.source
			}
			if !discovered[target] {
				stack = append(stack, item{vertex: target}) // the "recursion"
			}
		}
	}
}

// CycleDetector finds cycles in a DefaultDirectedGraph.
type CycleDetector[V comparable] struct {
	graph *DefaultDirectedGraph[V]
}

func NewCycleDetector[V comparable](g *DefaultDirectedGraph[V]) *CycleDetector[V] {
	return &CycleDetector[V]{graph: g}
}

// DetectCycles reports whether the graph has a cycle (a self-loop counts).
func (c *CycleDetector[V]) DetectCycles() bool {
	it := &probeIterator[V]{graph: c.graph, seen: map[V]visitColor{}, inCycle: map[V]bool{}}
	for _, v := range c.graph.vertices {
		if _, seen := it.seen[v]; !seen {
			it.run(v)
		}
		if it.detected {
			return true
		}
	}
	return false
}

// FindCyclesContainingVertex returns the vertices the detector finds on cycles through v, in the
// order in which it adds them. As in Java, this is not always the whole component of v: a vertex is
// missed if all its paths back to v lead through a vertex that was visited before a cycle was found.
func (c *CycleDetector[V]) FindCyclesContainingVertex(v V) []V {
	if !c.graph.ContainsVertex(v) {
		panic(rt.NewIllegalArgumentException("graph must contain the start vertex"))
	}
	it := &probeIterator[V]{graph: c.graph, rooted: true, root: v, seen: map[V]visitColor{}, inCycle: map[V]bool{}}
	it.run(v)
	return it.cycleSet
}

type visitColor uint8

const (
	white visitColor = iota // encountered, but not visited yet
	gray                    // visited, but its successors are not finished
	black                   // finished
)

// probeIterator is CycleDetector.ProbeIterator together with the parts of its superclass
// DepthFirstIterator that it uses.
type probeIterator[V comparable] struct {
	graph    *DefaultDirectedGraph[V]
	rooted   bool
	root     V
	seen     map[V]visitColor
	stack    []probeEntry[V]
	path     []V
	cycleSet []V // in insertion order (LinkedHashSet)
	inCycle  map[V]bool
	detected bool // CycleDetectedException, only thrown without a root
}

// A probeEntry with finish set is a visited vertex below its SENTINEL.
type probeEntry[V comparable] struct {
	vertex V
	finish bool
}

// run traverses everything that is reachable from start and not seen yet.
func (it *probeIterator[V]) run(start V) {
	it.encounterVertex(start)
	for len(it.stack) > 0 && !it.detected {
		top := it.stack[len(it.stack)-1]
		it.stack = it.stack[:len(it.stack)-1]
		if top.finish {
			it.seen[top.vertex] = black
			continue
		}
		v := top.vertex
		it.stack = append(it.stack, probeEntry[V]{v, true})
		it.seen[v] = gray
		// backtrack
		for i := len(it.path) - 1; i >= 0 && !it.graph.containsEdge(it.path[i], v); i-- {
			it.path = it.path[:i]
		}
		it.path = append(it.path, v)

		for _, edge := range it.graph.out[v] {
			if _, seen := it.seen[edge.target]; seen {
				it.encounterVertexAgain(edge.target)
			} else {
				it.encounterVertex(edge.target)
			}
			if it.detected {
				return
			}
		}
	}
}

func (it *probeIterator[V]) encounterVertex(v V) {
	it.seen[v] = white
	it.stack = append(it.stack, probeEntry[V]{vertex: v})
}

func (it *probeIterator[V]) encounterVertexAgain(v V) {
	if it.seen[v] == white {
		// a white vertex is on the stack exactly once: move it to the top
		for i := len(it.stack) - 1; i >= 0; i-- {
			if it.stack[i].vertex == v && !it.stack[i].finish {
				it.stack = append(it.stack[:i], it.stack[i+1:]...)
				break
			}
		}
		it.stack = append(it.stack, probeEntry[V]{vertex: v})
	}

	if !it.rooted {
		for _, w := range it.path {
			if w == v {
				it.detected = true // we're doing yes/no cycle detection
				return
			}
		}
		return
	}
	// For rooted detection, the path must either double back to the root, or to a node of a cycle
	// which has already been detected.
	if v != it.root && !it.inCycle[v] {
		return
	}
	for _, w := range it.path {
		if !it.inCycle[w] {
			it.inCycle[w] = true
			it.cycleSet = append(it.cycleSet, w)
		}
	}
}

// TopologicalOrderIterator yields the vertices of an acyclic graph in topological order.
type TopologicalOrderIterator[V comparable] struct {
	graph             *DefaultDirectedGraph[V]
	queue             []V
	inDegree          map[V]int
	remainingVertices int
	cur               V
	hasCur            bool
}

const graphIsNotADAG = "Graph is not a DAG"

// NewTopologicalOrderIterator panics if the graph has a self-loop. Other cycles are only noticed
// when the iterator reaches them.
func NewTopologicalOrderIterator[V comparable](g *DefaultDirectedGraph[V]) *TopologicalOrderIterator[V] {
	it := &TopologicalOrderIterator[V]{graph: g, inDegree: map[V]int{}, remainingVertices: len(g.vertices)}
	// count in-degrees
	for _, v := range g.vertices {
		for _, e := range g.in[v] {
			if e.source == v {
				panic(rt.NewIllegalArgumentException(graphIsNotADAG))
			}
		}
		it.inDegree[v] = len(g.in[v])
		if it.inDegree[v] == 0 {
			it.queue = append(it.queue, v)
		}
	}
	return it
}

func (it *TopologicalOrderIterator[V]) HasNext() bool {
	if !it.hasCur {
		it.cur, it.hasCur = it.advance()
	}
	return it.hasCur
}

func (it *TopologicalOrderIterator[V]) Next() V {
	if !it.HasNext() {
		panic(rt.NewNoSuchElementException(""))
	}
	it.hasCur = false
	return it.cur
}

func (it *TopologicalOrderIterator[V]) advance() (V, bool) {
	if len(it.queue) == 0 {
		if it.remainingVertices > 0 {
			panic(rt.NewIllegalArgumentException(graphIsNotADAG))
		}
		var none V
		return none, false
	}
	result := it.queue[0]
	it.queue = it.queue[1:]
	for _, e := range it.graph.out[result] {
		if it.inDegree[e.target] > 0 {
			it.inDegree[e.target]--
			if it.inDegree[e.target] == 0 {
				it.queue = append(it.queue, e.target)
			}
		}
	}
	it.remainingVertices--
	return result, true
}

// capacityForSize is CollectionUtil.capacityForSize.
func capacityForSize(size int) int { return int(float32(size)/0.75 + 1) }

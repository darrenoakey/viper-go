# deps/jgrapht: port of the used part of org.jgrapht 1.5.0 (graph, connectivity, cycle, traverse)

Go package `jgrapht` at import path `github.com/darrenoakey/viper-go/deps/jgrapht`.

## Used by Viper (silicon/silver)

* `org.jgrapht.graph.{DefaultDirectedGraph, DefaultEdge}`
* `org.jgrapht.alg.connectivity.{GabowStrongConnectivityInspector, KosarajuStrongConnectivityInspector}`
* `org.jgrapht.alg.cycle.CycleDetector`
* `org.jgrapht.traverse.TopologicalOrderIterator`

## Mapping

| Scala / Java | Go |
|---|---|
| `new DefaultDirectedGraph[V, DefaultEdge](classOf[DefaultEdge])` | `jgrapht.NewDefaultDirectedGraph[V]()` returns `*DefaultDirectedGraph[V]` |
| type `DefaultDirectedGraph[V, DefaultEdge]` | `*jgrapht.DefaultDirectedGraph[V]` |
| `DefaultEdge` (edge type) | `*jgrapht.DefaultEdge[V]` (a pointer; each edge has identity) |
| `g.addVertex(v)` | `g.AddVertex(v) bool` (false if already present) |
| `g.addEdge(s, t)` | `g.AddEdge(s, t) bool` (false if the edge already exists; panics `IllegalArgumentException` if an endpoint is missing) |
| `g.vertexSet()` | `g.VertexSet() []V` (copy, insertion order) |
| `g.edgeSet()` | `g.EdgeSet() []*DefaultEdge[V]` (copy, insertion order) |
| `g.getEdgeSource(e)` / `getEdgeTarget(e)` | `g.GetEdgeSource(e)` / `g.GetEdgeTarget(e)` |
| `g.incomingEdgesOf(v)` / `outgoingEdgesOf(v)` | `g.IncomingEdgesOf(v)` / `g.OutgoingEdgesOf(v)` (copies) |
| `g.outDegreeOf(v)` / `inDegreeOf(v)` | `g.OutDegreeOf(v) int` / `g.InDegreeOf(v) int` |
| `g.removeEdge(e)` | `g.RemoveEdge(e) bool` |
| `g.containsVertex(v)` | `g.ContainsVertex(v) bool` |
| `new GabowStrongConnectivityInspector(g).stronglyConnectedSets()` | `jgrapht.NewGabowStrongConnectivityInspector(g, hashCode, compareTo).StronglyConnectedSets() [][]V`; the functions are `V.hashCode` and `V.compareTo` |
| `new KosarajuStrongConnectivityInspector(g).stronglyConnectedSets()` | `jgrapht.NewKosarajuStrongConnectivityInspector(g).StronglyConnectedSets() [][]V` |
| `new CycleDetector(g).detectCycles()` | `jgrapht.NewCycleDetector(g).DetectCycles() bool` |
| `new CycleDetector(g).findCyclesContainingVertex(v)` | `jgrapht.NewCycleDetector(g).FindCyclesContainingVertex(v) []V` |
| `new TopologicalOrderIterator(g)` (`hasNext`/`next`) | `jgrapht.NewTopologicalOrderIterator(g)` with `HasNext() bool` and `Next() V` |

Vertices must be comparable Go values. A Scala vertex that is a mutable set (for example a strongly connected component `MSet[FuncName]`) must be translated to an index or key before it becomes a vertex.

## Behaviour

The graph algorithms are ported from the published sources of `jgrapht-core` 1.5.0, the version pinned by Silver's
`build.sbt` (`jgrapht-core-1.5.0-sources.jar`, SHA-256 `73f5c4c867988c079704c19404a5ffbabf8ccb6f684dfcb9811b077594b40cec`).
`hash_order.go` is this project's own code. It was written from a description of the iteration order of
`java.util.HashMap` (JDK 11), without its source.

* Gabow's inspector visits the vertices in the iteration order of a `java.util.HashMap`. That decides the order of the
  components, hence the function heights that `Functions.heights` computes, hence Silicon's function verification order.
* `FindCyclesContainingVertex(v)` is the rooted probe of `CycleDetector`. It can return fewer vertices than the strongly
  connected component of `v`. Silver's termination plugin reports errors based on exactly this set.
* `TopologicalOrderIterator` is Kahn's algorithm with a FIFO queue, seeded in vertex insertion order.
* `DefaultDirectedGraph` allows self-loops and rejects duplicate edges between the same ordered pair.

## Differences

* Kosaraju's inspector starts from the insertion order of the graph, not from a hash order. It is used through
  `CallGraph.mutuallyRecursiveVertices` by `FunctionCheck` and `MethodCheck`. Both look up the component of a given vertex
  and then only test membership, so the order is not visible.
* `hash_order.go` takes distinct keys with a total order. Java breaks ties between incomparable keys with equal hashes by
  their identity hash codes. The only keys are strings, for which this cannot happen.
* `IncomingEdgesOf` and `OutgoingEdgesOf` return copies. Java returns views, and removing an edge while iterating over
  one fails there. Only `CallGraph.clearlyNonRecursiveVertices` does that, and nothing calls it.
* `Next` on an exhausted iterator panics with an empty message, where Java's exception has none.

package gods

func NewGraph(directed bool, dCost int) *Graph {

	g := new(Graph)
	g.Edges = make(map[string]*Heap)
	g.Vertices = make(map[string]*GraphVertex)
	g.Directed = directed
	g.DCost = dCost
	return g
}

func (g *Graph) AddVertex(v *GraphVertex) *GraphError {
	n := (*v).GetVertexName()
	if n == "" {
		return nil
	}

	_, ok := g.Vertices[(*v).GetVertexName()]
	if ok {
		return &GraphError{Code: DUP_REQUEST, Str: "Duplicate Vertex Name"}
	}
	g.Vertices[n] = v
	g.Edges[n] = NewHeap(MIN_HEAP)
	return nil
}

func (g *Graph) AddEdge(vf *GraphVertex, vt *GraphVertex, cost int, costfn EdgeCostFn) *GraphError {

	nf := (*vf).GetVertexName()
	nt := (*vt).GetVertexName()

	_, ok := g.Vertices[nf]
	if !ok {
		return &GraphError{Code: BAD_REQUEST, Str: "From Vertex is unknown"}
	}
	_, ok = g.Vertices[nt]
	if !ok {
		return &GraphError{Code: BAD_REQUEST, Str: "To Vertex is unknown"}
	}

	edges, ok := g.Edges[nf]
	if ok {
		st := edges.HeapTraverse(false, func(n HeapNode) int {
			ge, ok := n.(*GraphEdge)
			if ok && (*ge.vto).GetVertexName() == nt {
				return WALK_FAIL
			}
			return WALK_FORWARD
		})
		if st == WALK_FAIL {
			return &GraphError{Code: DUP_REQUEST, Str: "Duplicated Edge"}
		}
	}

	// We know both vertices, add the edge
	ge := new(GraphEdge)
	ge.Cost = cost
	ge.CostFn = costfn
	ge.vfrom = vf
	ge.vto = vt
	es := g.Edges[nf]
	es.EnQueue(ge)

	/* If this is not a directed graph, then we need to add the edge in the other direction as well */
	if !g.Directed {
		ge = new(GraphEdge)
		ge.Cost = cost
		ge.CostFn = costfn
		ge.vfrom = vt
		ge.vto = vt
		es := g.Edges[nf]
		es.EnQueue(ge)
	}

	return nil
}

/* This function will go through the graph and return an optimized graph with
 * fewer edges by merging vertices.
 * If there exists some edges that are connected as follows
 *    V1 ---c1--- V2 ---c2--- V3
 * Where only two edges serially conncect three vertices
 * Resulting graph will be
 *   V1 ---c1+c2-- V3
 */
func (g *Graph) CompressEdges() *Graph {

	return nil
}

func (g *Graph) RunDijkstra(fromV *GraphVertex) []Path {

	return nil
}

func (g *Graph) MinSpanningTree(fromV *GraphVertex) Path {

	return nil
}

func (g *Graph) FindHamiltonCycle() []*GraphVertex {

	return nil
}

func (g *Graph) GetMst() {

}

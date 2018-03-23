package graphs

func NewGraph(directed bool, dCost int) *Graph {

	g := new(Graph)
	g.Edges = make(map[string][]*GraphEdge)
	g.Vertices = make(map[string]*GraphVertex)
	g.Directed = directed
	g.DCost = dCost
	return g
}

func (g *GraphEdge) NodeWeight() int {
	if g.CostFn {
		return g.CostFn()
	} else {
		return g.Cost
	}
}

func (g *Graph) AddVertex(v *GraphVertex) *GraphError {
	ok, _ := g[v.GetVertexName()]
	if ok {
		return &GraphError{Code: DUP_REQUEST, "Duplicate Vertex Name"}
	}
	g[v.GetVertexName()] = v
	return nil
}

func (g *Graph) AddEdge(vf *GraphVertex, vt *GraphVertex, cost int, costfn EdgeCostFn) {

	ok, _ := g[vf.GetVertexName()]
	if !ok {
		return &GraphError{Code: BAD_REQUEST, Str: "From Vertex is unknown"}
	}
	ok, _ = g[vt.GetVertexName()]
	if !ok {
		return &GraphError{Code: BAD_REQUEST, Str: "To Vertex is unknown"}
	}

	// We know both vertices, add the edge
	ge := new(GraphEdge)
	ge.Cost = cost
	ge.CostFn = costfn
	ge.vfrom = vf
	ge.vto = vt

	es := g.Edges[vf.GetVertexName()]
	es = append(es, ge)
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

}

func (g *Graph) RunDijkstra(fromV *GraphVertex) []Paths {

}

func (g *Graph) FindHamiltonCycle() []*GraphVertex {

}

func (g *Graph) GetMst() []Paths {

}

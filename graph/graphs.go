package graph

import (
	"fmt"
	"github.com/rnataraja/gods/common"
	"github.com/rnataraja/gods/types"
)

/* Graph Types */
type GraphError struct {
	Code int
	Str  string
}

func (err GraphError) Error() string {
	return err.Str
}

type GraphVertex interface {
	GetVertexName() string // Implment this to become a Graph Vertex
}

type EdgeCostFn func(vfrom GraphVertex, vto GraphVertex) int

type GraphEdge struct {
	vfrom  GraphVertex // From Vertex
	vto    GraphVertex // To Vertex
	CostFn EdgeCostFn  // A Function that if set will be used to find the cost of this edge
	Cost   int         // A static value of the cost, Funciton has higher priority over the static cost
}

type Graph struct {
	Vertices map[string]GraphVertex           // A Map of all veriticed mapped by their string name
	Directed bool                             // Is this a directed graph or an undirected one
	DCost    int                              // Cost of disconnected edge
	EdgeHeap map[string]*common.Heap          // A heap of all edges froma a particvular vertex,
	EdgeMap  map[string]map[string]*GraphEdge // A Map of all Edges for each Vertex
}

type Path []GraphVertex

/* Heap Implementor */
func (ge *GraphEdge) GetHeapNodeCost() int {

	if ge.CostFn != nil {
		return ge.CostFn(ge.vfrom, ge.vto)
	} else {
		return ge.Cost
	}
}

func (ge *GraphEdge) Serialize() string {
	return ge.vfrom.GetVertexName() + "--->" + ge.vto.GetVertexName()
}

func NewGraph(directed bool, dCost int) *Graph {

	g := new(Graph)
	g.EdgeHeap = make(map[string]*common.Heap)
	g.EdgeMap = make(map[string]map[string]*GraphEdge)
	g.Vertices = make(map[string]GraphVertex)
	g.Directed = directed
	g.DCost = dCost
	return g
}

func (g *Graph) SerializeGraph() string {
	str := fmt.Sprintf("Vertex List: ")
	for _, v := range g.Vertices {
		str = str + fmt.Sprintf("\v %s \n", v.GetVertexName())
		for _, e := range g.EdgeMap[v.GetVertexName()] {
			str = str + fmt.Sprintf("\v \v --> %s @ %d\n", e.vto.GetVertexName(), e.Cost)
		}
	}
	return str
}

func (g *Graph) DupGraph() *Graph {
	gDup := NewGraph(g.Directed, g.DCost)
	for _, v := range g.Vertices {
		gDup.AddVertex(v)
	}

	for _, v := range g.EdgeMap {
		for _, ge := range v {
			gDup.AddEdge(ge.vfrom, ge.vto, ge.Cost, ge.CostFn)
		}
	}
	return gDup
}

func (g *Graph) AddVertex(v GraphVertex) *GraphError {
	n := v.GetVertexName()
	if n == "" {
		return nil
	}

	_, ok := g.Vertices[v.GetVertexName()]
	if ok {
		return &GraphError{Code: types.DUP_REQUEST, Str: "Duplicate Vertex Name"}
	}
	g.Vertices[n] = v
	g.EdgeHeap[n] = common.NewHeap(common.MIN_HEAP, nil)
	ve := make(map[string]*GraphEdge)
	g.EdgeMap[n] = ve
	return nil
}

func (g *Graph) addEdgeToGraph(ge *GraphEdge) *GraphError {

	/* Enqueue the edge to heap  */
	nm := ge.vfrom.GetVertexName()
	h, ok := g.EdgeHeap[nm]
	if !ok {
		h = common.NewHeap(common.MIN_HEAP, nil)
	}
	h.EnQueue(ge)
	g.EdgeHeap[nm] = h

	/* Add the Edge to vertex Edge Map*/
	es, ok := g.EdgeMap[nm]
	if !ok {
		panic("Something really bad, Cannot find Vertex in Map")
		return &GraphError{Code: types.DUP_REQUEST, Str: "Duplicate Vertex Name"}
	}
	es[ge.vto.GetVertexName()] = ge
	g.EdgeMap[nm] = es
	return nil
}

func (g *Graph) AddEdge(vf GraphVertex, vt GraphVertex, cost int, costfn EdgeCostFn) *GraphError {

	nf := vf.GetVertexName()
	nt := vt.GetVertexName()

	_, ok := g.Vertices[nf]
	if !ok {
		return &GraphError{Code: types.BAD_REQUEST, Str: "From Vertex is unknown"}
	}
	_, ok = g.Vertices[nt]
	if !ok {
		return &GraphError{Code: types.BAD_REQUEST, Str: "To Vertex is unknown"}
	}

	edges, ok := g.EdgeMap[nf]
	if ok {
		_, ok := edges[nt]
		if ok {
			return &GraphError{Code: types.DUP_REQUEST, Str: "Duplicated Edge"}
		}
	}

	// We know both vertices, add the edge
	ge := new(GraphEdge)
	ge.Cost = cost
	ge.CostFn = costfn
	ge.vfrom = vf
	ge.vto = vt
	err := g.addEdgeToGraph(ge)
	if err != nil {
		return err
	}

	/* If this is not a directed graph, then we need to add the edge in the other direction as well */
	if !g.Directed {
		ge = new(GraphEdge)
		ge.Cost = cost
		ge.CostFn = costfn
		ge.vfrom = vt
		ge.vto = vt
		g.addEdgeToGraph(ge)
		if err != nil {
			/* TBD REMOVE PREVIOUS EDGE FROM GRAPH */
			return err
		}
	}

	return nil
}

func (g *Graph) DeleteEdge(vf GraphVertex, vt GraphVertex) *GraphError {
	nf := vf.GetVertexName()
	nt := vt.GetVertexName()

	_, ok := g.Vertices[nf]
	if !ok {
		return &GraphError{Code: types.BAD_REQUEST, Str: "From Vertex is unknown"}
	}
	_, ok = g.Vertices[nt]
	if !ok {
		return &GraphError{Code: types.BAD_REQUEST, Str: "To Vertex is unknown"}
	}

	/* TBD */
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

func (g *Graph) FindHamiltonCycle() []*GraphVertex {

	return nil
}

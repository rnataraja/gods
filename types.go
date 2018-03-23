package ds

const (
	SUCCESS     = 0
	DUP_REQUEST = 1
	BAD_REQUEST = 2
)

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

type Path []GraphVertex

type EdgeCostFn func(vfrom, vto) int

type GraphEdge struct {
	vfrom  *GraphVertex // From Vertex
	vto    *GraphVertex // To Vertex
	CostFn EdgeCostFn   // A Function that if set will be used to find the cost of this edge
	Cost   int          // A static value of the cost, Funciton has higher priority over the static cost
}

type Graph struct {
	Vertices map[string]*GraphVertex // A Map of all veriticed mapped by their string name
	Directed bool                    // Is this a directed graph or an undirected one
	DCost    int                     // Cost of disconnected edge
	Edges    map[string][]*GraphEdge // A Map of all edges froma a particvular vertex
}

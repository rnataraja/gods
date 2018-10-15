package gods

/* Heap Types */
const (
	MIN_HEAP = 1
	MAX_HEAP = 2

	WALK_FORWARD = 1
	WALK_FINISH  = 0
	WALK_FAIL    = -1
	WALK_STOP    = 2
	WALK_PURGE   = 3
)

/* Dont think there is a better way to set cost and automatically reHeapify
 * This method avoids another copy of cost value, which helps in reducing descrepancy
 */
type HeapNode interface {
	GetHeapNodeCost() int
	Serialize() string
}

type Heap struct {
	Nodes []HeapNode
	Mode  int
}

type HeapWalkCallBack func(HeapNode) int

const (
	SUCCESS        = 0
	INTERNAL_ERROR = 1
	DUP_REQUEST    = 2
	BAD_REQUEST    = 3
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

type Path []GraphVertex

type EdgeCostFn func(vfrom GraphVertex, vto GraphVertex) int

type GraphEdge struct {
	vfrom  GraphVertex // From Vertex
	vto    GraphVertex // To Vertex
	CostFn EdgeCostFn  // A Function that if set will be used to find the cost of this edge
	Cost   int         // A static value of the cost, Funciton has higher priority over the static cost
}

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

type Graph struct {
	Vertices map[string]GraphVertex           // A Map of all veriticed mapped by their string name
	Directed bool                             // Is this a directed graph or an undirected one
	DCost    int                              // Cost of disconnected edge
	EdgeHeap map[string]*Heap                 // A heap of all edges froma a particvular vertex,
	EdgeMap  map[string]map[string]*GraphEdge // A Map of all Edges for each Vertex
}

type Queue interface {
	Enqueue(interface{}) bool
	Dequeue() interface{}
	Peek() interface{}
	Length() int
}

type Stack interface {
	Push(interface{}) bool
	Pop() interface{}
	Peek() interface{}
	Length() int
}

const (
	AvlTreeType      = 1
	BstTreetype      = 2
	RedBlackTreetype = 3
)

type TreeNodeData interface {
	GetTreeNodeCost() int
}

type Tree struct {
	root     *treeBranch
	treeType int
	count    int
}

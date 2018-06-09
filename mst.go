package gods

import (
	"math"
)

type VertexMstNode struct {
	v       GraphVertex
	parent  GraphVertex
	visited bool
	cost    int
}

func (v *VertexMstNode) GetHeapNodeCost() int {
	return v.cost
}

func (v VertexMstNode) Serialize() string {
	return v.v.GetVertexName()
}

func (v VertexMstNode) GetParent() GraphVertex {
	return v.parent
}

func (v VertexMstNode) GetVertex() GraphVertex {
	return v.v
}

type GraphMst []*VertexMstNode

/* We are updating the Heap for cost based on the edges iconnected by vert, Vertices
 * to be updated are in the Heap heap
 */
func updateVertexCost(refg *Graph, vert GraphVertex, heap *Heap, useDCost bool) bool {

	var updated bool
	var disconnected bool

	if heap.IsEmpty() {
		return true
	}

	/* Get the map that has all the edges from this vertex */
	vne, _ := refg.EdgeMap[vert.GetVertexName()]

	/* Assume we are disconnected */
	disconnected = true

	/* Traverse through the Heap of vertices for which the cost needs to be updated */
	wres := heap.HeapTraverse(false, func(n HeapNode) int {

		var cost int

		vn, ok := n.(*VertexMstNode)
		if !ok {
			return WALK_FAIL
		}

		/* This edge in the heap is reachable via some other vertex, so we have something to
		 * pick. Graph is not disconnected yet.C
		 */
		if vn.visited {
			disconnected = false
		}

		edg, ok := vne[vn.v.GetVertexName()]
		if !ok {
			/* There is no edge to this vertex from the Source vertex, if Disconnected Cost
			 * can be used update use the DCost. If not lets look at the next vertex in the heap
			 */
			cost = refg.DCost
			if !useDCost {
				return WALK_FORWARD
			}
		} else {
			/* We have a connection, Lets get the cost and see if we can use this new cost */
			if edg.CostFn != nil {
				cost = edg.CostFn(vert, vn.v)
			} else {
				cost = edg.Cost
			}
		}
		vn.visited = true
		disconnected = false
		if cost < vn.cost {
			vn.cost = cost
			vn.parent = vert
			updated = true
		}
		return WALK_FORWARD
	})

	if wres == WALK_FAIL {
		return false
	}
	if disconnected {
		return false
	}

	if updated {
		heap.BuildHeap()
	}
	return true
}

func (g *Graph) MinimumSpanningTree(fromV GraphVertex, useDCost bool) (path GraphMst) {

	heap := NewHeap(MAX_HEAP, nil)

	for _, v := range g.Vertices {
		var hn VertexMstNode

		vne, _ := g.EdgeMap[v.GetVertexName()]
		if len(vne) == 0 {
			/* If any vertex is disconnected, then a spanning tree is not
			 * possible for this graph.
			 */
			return nil
		}

		if fromV.GetVertexName() == v.GetVertexName() {
			/* We just always pick the first node as the root  */
			hn = VertexMstNode{v: v, cost: 0, parent: nil, visited: true}
		} else {
			hn = VertexMstNode{v: v, cost: math.MaxInt32, parent: nil}
		}
		heap.EnQueue(&hn)
	}

	/* We have a heap and we start dequeqing and updating cost of all the
	 * vertices left in the heap
	 */
	for n := heap.DeQueue(); n != nil; n = heap.DeQueue() {
		vert, _ := n.(*VertexMstNode)
		path = append(path, vert)
		if !updateVertexCost(g, vert.v, heap, useDCost) {
			return nil
		}
	}

	return path
}

package graph

import (
	"github.com/rnataraja/gods/common"
	"github.com/rnataraja/gods/types"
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

/* We are updating the Heap for cost based on the edges connected by refV, Vertices
 * to be updated are in the Heap heap
 * O(v) + O(HeapRebuild)
 */
func updateVertexCost(refg *Graph, refV GraphVertex, heap *common.Heap, useDCost bool) bool {

	var updated bool
	var disconnected bool

	if heap.IsEmpty() {
		return true
	}

	/* Get the map that has all the edges from this vertex */
	vne, _ := refg.EdgeMap[refV.GetVertexName()]

	/* Assume we are disconnected */
	disconnected = true

	/* Traverse through the Heap of vertices for which the cost needs to be updated */
	wres := heap.HeapTraverse(false, func(n common.HeapNode) int {

		var cost int

		vn, ok := n.(*VertexMstNode)
		if !ok {
			return types.WALK_FAIL
		}

		if vn.visited {
			/* This edge in the heap is reachable via some other vertex, so we have something to
			 * pick. Graph is not disconnected yet.C
			 */
			disconnected = false
		}

		edg, ok := vne[vn.v.GetVertexName()]
		if !ok {
			/* There is no edge to this vertex from the Source vertex, if Disconnected Cost
			 * can be used update use the DCost. If not lets look at the next vertex in the heap
			 */
			cost = refg.DCost
			if !useDCost {
				return types.WALK_FORWARD
			}
		} else {
			/* We have a connection, Lets get the cost and see if we can use this new cost */
			if edg.CostFn != nil {
				cost = edg.CostFn(refV, vn.v)
			} else {
				cost = edg.Cost
			}
		}

		/* We have a new visited vertex, so this graph is not disconnected yet */
		vn.visited = true
		disconnected = false
		if cost < vn.cost {
			/* We have a new Cost, update the cost for this vertex and ensure that the heap rebuild happens
			 * at the end.
			 */
			vn.cost = cost
			vn.parent = refV
			updated = true
		}
		return types.WALK_FORWARD
	})

	if wres == types.WALK_FAIL {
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

	heap := common.NewHeap(common.MAX_HEAP, nil)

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
		heap.Enqueue(&hn)
	}

	/* We have a heap and we start dequeqing and updating cost of all the
	 * vertices left in the heap
	 * O(v) * (O(v) + O(BuildHeap)
	 */
	for n := heap.Dequeue(); n != nil; n = heap.Dequeue() {
		vert, _ := n.(*VertexMstNode)
		path = append(path, vert)
		if !updateVertexCost(g, vert.v, heap, useDCost) {
			return nil
		}
	}

	return path
}

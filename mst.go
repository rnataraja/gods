package gods

import (
	"fmt"
	"math"
)

type VertexMstNode struct {
	v      GraphVertex
	parent GraphVertex
	cost   int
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

func updateVertexCost(refg *Graph, vert GraphVertex, heap *Heap) {

	vne, _ := refg.EdgeMap[vert.GetVertexName()]
	heap.HeapTraverse(false, func(n HeapNode) int {

		var cost int

		vn, ok := n.(*VertexMstNode)
		if !ok {
			fmt.Printf("Unable to Type Assert\n")
			return WALK_FAIL
		}
		fmt.Printf("Heap Travers Vertex %s\n", vn.v.GetVertexName())
		edg, ok := vne[vn.v.GetVertexName()]
		if !ok {
			cost = refg.DCost
		} else {
			if edg.CostFn != nil {
				cost = edg.CostFn(vert, vn.v)
			} else {
				cost = edg.Cost
			}
		}
		if cost < vn.cost {
			vn.cost = cost
			vn.parent = vert
			heap.BuildHeap()
		}
		return WALK_FORWARD
	})
}

func (g *Graph) MinimumSpanningTree(fromV GraphVertex) (path GraphMst) {

	heap := NewHeap(MAX_HEAP, nil)

	for _, v := range g.Vertices {
		var hn VertexMstNode

		vne, _ := g.EdgeMap[v.GetVertexName()]
		if len(vne) == 0 {
			fmt.Printf("This vert has no edges\n")
			/* If any vertex is disconnected, then a spanning tree is not
			 * possible for this graph.
			 */
			return nil
		}

		if fromV.GetVertexName() == v.GetVertexName() {
			/* We just always pick the first node as the root  */
			hn = VertexMstNode{v: v, cost: 0, parent: nil}
		} else {
			hn = VertexMstNode{v: v, cost: math.MaxInt32, parent: nil}
		}
		heap.EnQueue(&hn)
	}

	//heap.PrintHeap()

	/* We have a heap and we start dequeqing and updating cost of all the
	 * vertices left in the heap
	 */
	for n := heap.DeQueue(); n != nil; n = heap.DeQueue() {
		vert, _ := n.(*VertexMstNode)
		path = append(path, vert)
		updateVertexCost(g, vert.v, heap)
		heap.PrintHeap()

	}

	return path
}

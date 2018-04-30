package gods

import (
	"math"
)

type VertexMstNode struct {
	v      *GraphVertex
	parent *GraphVertex
	cost   int
}

type GraphMst []*VertexMstNode

func (v VertexMstNode) GetHeapNodeCost() int {
	return v.cost
}

func updateVertexCost(refg *Graph, vert *GraphVertex, heap *Heap) {

	vne, _ := refg.EdgeMap[(*vert).GetVertexName()]
	heap.HeapTraverse(false, func(n HeapNode) int {

		var cost int

		vn, ok := n.(VertexMstNode)
		edg, ok := vne[(*vn.v).GetVertexName()]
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
			heap.ReBuildHeap()
		}
		return WALK_FORWARD
	})
}

func (g *Graph) MinSpanningTree(fromV *GraphVertex) (path GraphMst) {

	heap := NewHeap(MAX_HEAP, nil)

	if g.Directed {
		return nil
	}

	first := true
	for _, v := range g.Vertices {
		var hn VertexMstNode
		vne, _ := g.EdgeMap[(*v).GetVertexName()]
		if len(vne) == 0 {
			return nil
		}
		if first {
			hn = VertexMstNode{v: v, cost: math.MinInt32, parent: nil}
			first = false
		} else {
			hn = VertexMstNode{v: v, cost: math.MaxInt32, parent: nil}
		}
		heap.EnQueue(hn)
	}

	for n := heap.DeQueue(); n != nil; {
		vert, _ := n.(VertexMstNode)
		path = append(path, &vert)
		updateVertexCost(g, vert.v, heap)
	}

	return path
}

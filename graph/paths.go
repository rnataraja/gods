package graph

import (
	"fmt"
	"github.com/rnataraja/gods/common"
	"math"
)

type Path []GraphVertex

type viaNode struct {
	cost int
	via  GraphVertex
}

func (dn *viaNode) GetHeapNodeCost() int {
	return dn.cost
}
func (dn *viaNode) Serialize() string {
	return fmt.Sprintf("%s : %d", dn.via.GetVertexName(), dn.cost)
}

func (g *Graph) Dijkstra(vfrom GraphVertex) []Path {

	var paths []Path
	var vianodes map[string]*viaNode
	var pathnodes map[string]*viaNode

	eh := g.EdgeHeap[vfrom.GetVertexName()]
	if eh == nil {
		return nil
	}

	hn := make([]common.HeapNode, len(g.Vertices))
	i := 0
	for k := range g.Vertices {
		currnode := viaNode{cost: math.MaxInt64, via: vfrom}

		if k == vfrom.GetVertexName() {
			currnode.cost = 0
		}
		vianodes[k] = &currnode
		hn[i] = &currnode
		i++
	}
	viaheap := common.NewHeap(common.MIN_HEAP, hn)
	viaheap.BuildHeapParallel()

	for hn := viaheap.Dequeue(); hn != nil; hn = viaheap.Dequeue() {
		n := hn.(*viaNode)
		delete(vianodes, n.via.GetVertexName())

		edges, ok := g.EdgeMap[n.via.GetVertexName()]
		if !ok {
			pathnodes[n.via.GetVertexName()] = n
			continue
		}
		heapify := false
		for _, e := range edges {
			vn, ok := vianodes[e.vto.GetVertexName()]
			if !ok {
				continue
			}
			heapify = true
			c := 0
			if e.CostFn != nil {
				c = e.CostFn(n.via, e.vto)
			} else {
				c = e.Cost
			}
			if n.cost+c < vn.cost {
				vn.cost = n.cost + c
				vn.via = g.Vertices[n.via.GetVertexName()]
			}
		}
		if heapify {
			viaheap.BuildHeapParallel()
		}
	}

	return paths
}

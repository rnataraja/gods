package graph

import (
	"fmt"
	"github.com/rnataraja/gods/common"
	"math"
)

type Path map[string][]GraphVertex

func NewPath() Path {
	return Path(make(map[string][]GraphVertex))
}

type viaNode struct {
	cost int
	via  GraphVertex
	vert GraphVertex
}

func (dn *viaNode) GetHeapNodeCost() int {
	return dn.cost
}
func (dn *viaNode) Serialize() string {
	return fmt.Sprintf("%s : %d", dn.vert.GetVertexName(), dn.cost)
}

func (g *Graph) Dijkstra(vfrom GraphVertex) Path {

	var vianodes map[string]*viaNode
	var pathnodes map[string]*viaNode

	eh, ok := g.EdgeHeap[vfrom.GetVertexName()]
	if !ok || eh == nil {
		return nil
	}
	vianodes = make(map[string]*viaNode)
	pathnodes = make(map[string]*viaNode)

	hn := make([]common.HeapNode, len(g.Vertices))
	i := 0
	for k, v := range g.Vertices {
		currnode := viaNode{cost: math.MaxInt64, via: nil, vert: v}

		if k == vfrom.GetVertexName() {
			currnode.cost = 0
			currnode.via = v
		}
		vianodes[k] = &currnode
		hn[i] = &currnode
		i++
	}
	viaheap := common.NewHeap(common.MIN_HEAP, hn)
	viaheap.BuildHeap()

	for hn := viaheap.Dequeue(); hn != nil; hn = viaheap.Dequeue() {
		n := hn.(*viaNode)
		fmt.Printf("*****New Vertex from Heap %s\n", n.vert.GetVertexName())
		viaheap.PrintHeap()
		//delete(vianodes, n.vert.GetVertexName())
		pathnodes[n.vert.GetVertexName()] = n

		edges, ok := g.EdgeMap[n.vert.GetVertexName()]
		if !ok {
			fmt.Printf("Empty Edge Map for %s\n", n.vert.GetVertexName())
			continue
		}
		if n.cost == math.MaxInt64 {
			/* This node does not have any via Vertex yet, not eligible for
			 * helping reach other nodes
			 */
			continue
		}
		heapify := false
		for _, e := range edges {
			fmt.Printf("Checking edge %s->%s Cost %d\n", e.vfrom.GetVertexName(), e.vto.GetVertexName(), e.Cost)
			vn, ok := vianodes[e.vto.GetVertexName()]
			if !ok {
				continue
			}
			heapify = true
			c := 0
			if e.CostFn != nil {
				c = e.CostFn(e.vfrom, e.vto)
			} else {
				c = e.Cost
			}

			if n.cost+c < vn.cost {
				vn.cost = n.cost + c
				vn.via = g.Vertices[n.vert.GetVertexName()]
				fmt.Printf("Via Node %s Cost %d to %s\n", n.vert.GetVertexName(), vn.cost, e.vto.GetVertexName())
			}
		}
		if heapify {
			viaheap.BuildHeap()
		}
	}
	paths := NewPath()
	for _, v := range pathnodes {
		path := make([]GraphVertex, 0)
		via := v
		for {
			if via.via == nil {
				break
			}
			fmt.Printf("Path for %s : %s\n", v.vert.GetVertexName(), via.via.GetVertexName())
			path = append(path, via.vert)
			if vfrom.GetVertexName() == via.vert.GetVertexName() {
				break
			}
			via = pathnodes[via.via.GetVertexName()]
		}
		paths[v.vert.GetVertexName()] = path
	}

	return paths
}

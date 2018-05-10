package gods

import (
	"fmt"
)

func NewHeap(mode int, nodes []HeapNode) *Heap {
	h := new(Heap)
	h.Mode = mode
	if h.Nodes == nil {
		h.Nodes = make([]HeapNode, 0)
	} else {
		h.Nodes = nodes
	}
	return h
}

func (h *Heap) HeapTraverse(inorder bool, callBack HeapWalkCallBack) int {
	if !inorder {
		for _, v := range h.Nodes {
			c := callBack(v)
			switch c {
			case WALK_FAIL:
				return WALK_FAIL
			case WALK_FORWARD:
				continue
			case WALK_STOP:
				break
			}
		}
	} else {
		/* NOT SUPPORTED YET */
		return WALK_FAIL
	}
	return WALK_FINISH
}

func (h *Heap) PeekAt() (n HeapNode) {
	if len(h.Nodes) == 0 {
		return
	}
	n = h.Nodes[0]
	return
}

/* Check violation based on mode of the heap */
func violatesHeap(pn HeapNode, cn HeapNode, mode int) bool {
	if mode == MAX_HEAP {
		return (pn.GetHeapNodeCost() > cn.GetHeapNodeCost())
	}
	return (pn.GetHeapNodeCost() < cn.GetHeapNodeCost())
}

/* How do we efficiently pull up */
func floatUp(nodes []HeapNode, mode int) {

	n := len(nodes)

	for i := n / 2; i >= 0; i-- {
		p := i
		l := 2*i + 1
		r := l + 1

		if l < n {
			ln := nodes[l]
			pn := nodes[p]
			if violatesHeap(pn, ln, mode) {
				nodes[p] = ln
				nodes[l] = pn
			}
		}

		if r < n {
			rn := nodes[r]
			pn := nodes[p]
			if violatesHeap(pn, rn, mode) {
				nodes[p] = rn
				nodes[r] = pn
			}
		}
	}
}

/* Scope of improvement of run time here, we potentially have to run
 * only along the path of changes. Instead of this current loop
 * that runs through all of them.
 */
func sinkDown(nodes []HeapNode, mode int) {
	n := len(nodes)

	for i := 0; i < n/2; i++ {

		p := i
		l := 2*i + 1
		r := l + 1

		if l < n {
			ln := nodes[l]
			pn := nodes[p]
			if violatesHeap(pn, ln, mode) {
				nodes[p] = ln
				nodes[l] = pn
			}
		}

		if r < n {
			rn := nodes[r]
			pn := nodes[p]
			if violatesHeap(pn, rn, mode) {
				nodes[p] = rn
				nodes[r] = pn
			}
		}
	}
}

func (h *Heap) BuildHeap() {
	l := len(h.Nodes)
	for i := l/2 - 1; i >= 0; i-- {
		sinkDown(h.Nodes[i:], h.Mode)
	}
}

func (h *Heap) EnQueue(n HeapNode) {
	h.Nodes = append(h.Nodes, n)
	floatUp(h.Nodes, h.Mode)
}

func (h *Heap) PrintHeap() {
	fmt.Printf("Heap is ")
	for _, v := range h.Nodes {
		fmt.Printf("%s(%d)", v.Serialize(), v.GetHeapNodeCost())
	}
	fmt.Printf("\n")
}

func (h *Heap) DeQueue() HeapNode {
	var n HeapNode

	if len(h.Nodes) == 0 {
		return nil
	}

	/* Swap the Last element with the first element */
	n = h.Nodes[0]
	fmt.Printf("Length of Nodes %d\n", len(h.Nodes))

	h.Nodes[0] = h.Nodes[len(h.Nodes)-1]
	h.Nodes = h.Nodes[:len(h.Nodes)-1]

	/* Now sink it down to the bottom */
	sinkDown(h.Nodes, h.Mode)
	fmt.Printf("New Length of Nodes %d\n", len(h.Nodes))

	return n
}

package gods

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

func (h *Heap) reHeapifyMinUp() {
	l := len(h.Nodes)
	for i := l/2 - 1; i >= 0; i-- {
		n := h.Nodes[i]
		ln := h.Nodes[2*i]
		if n.GetHeapNodeCost() > ln.GetHeapNodeCost() {
			temp := h.Nodes[2*i]
			h.Nodes[2*i] = ln
			h.Nodes[i] = temp
		}

		if (2*i + 1) < l {
			rn := h.Nodes[2*i+1]
			if n.GetHeapNodeCost() > rn.GetHeapNodeCost() {
				temp := h.Nodes[2*i+1]
				h.Nodes[2*i+1] = ln
				h.Nodes[i] = temp
			}
		}
	}
}

func (h *Heap) reHeapifyMaxUp() {
	l := len(h.Nodes)
	for i := l/2 - 1; i >= 0; i-- {
		n := h.Nodes[i]
		ln := h.Nodes[2*i]
		if n.GetHeapNodeCost() < ln.GetHeapNodeCost() {
			temp := h.Nodes[2*i]
			h.Nodes[2*i] = ln
			h.Nodes[i] = temp
		}

		if (2*i + 1) < l {
			rn := h.Nodes[2*i+1]
			if n.GetHeapNodeCost() < rn.GetHeapNodeCost() {
				temp := h.Nodes[2*i+1]
				h.Nodes[2*i+1] = ln
				h.Nodes[i] = temp
			}
		}
	}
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

func (h *Heap) reHeapifyUp() {
	if h.Mode == MIN_HEAP {
		h.reHeapifyMinUp()
	} else {
		h.reHeapifyMaxUp()
	}
}

func (h *Heap) ReBuildHeap() {

}

func (h *Heap) EnQueue(n HeapNode) {
	h.Nodes = append(h.Nodes, n)
	h.reHeapifyUp()
}

func (h *Heap) DeQueue() HeapNode {
	var n HeapNode

	if len(h.Nodes) == 0 {
		return nil
	}

	n = h.Nodes[0]
	h.Nodes = h.Nodes[1:]
	return n
}

func (h *Heap) PeekAt() (n HeapNode) {
	if len(h.Nodes) == 0 {
		return
	}
	n = h.Nodes[0]
	return
}

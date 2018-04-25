package gods

func NewHeap(mode int) *Heap {
	h := new(Heap)
	h.Mode = mode
	h.Node = make([]HeapNode, 0)
	return h
}

func (h *Heap) reHeapifyMin() {
	l := len(h.Node)
	for i := l/2 - 1; i >= 0; i-- {
		n := h.Node[i]
		ln := h.Node[2*i]
		if n.GetHeapNodeCost() > ln.GetHeapNodeCost() {
			temp := h.Node[2*i]
			h.Node[2*i] = ln
			h.Node[i] = temp
		}

		if (2*i + 1) < l {
			rn := h.Node[2*i+1]
			if n.GetHeapNodeCost() > rn.GetHeapNodeCost() {
				temp := h.Node[2*i+1]
				h.Node[2*i+1] = ln
				h.Node[i] = temp
			}
		}
	}
}

func (h *Heap) reHeapifyMax() {
	l := len(h.Node)
	for i := l/2 - 1; i >= 0; i-- {
		n := h.Node[i]
		ln := h.Node[2*i]
		if n.GetHeapNodeCost() < ln.GetHeapNodeCost() {
			temp := h.Node[2*i]
			h.Node[2*i] = ln
			h.Node[i] = temp
		}

		if (2*i + 1) < l {
			rn := h.Node[2*i+1]
			if n.GetHeapNodeCost() < rn.GetHeapNodeCost() {
				temp := h.Node[2*i+1]
				h.Node[2*i+1] = ln
				h.Node[i] = temp
			}
		}
	}
}

func (h *Heap) HeapTraverse(inorder bool, callBack HeapWalkCallBack) int {
	if !inorder {
		for _, v := range h.Node {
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

func (h *Heap) reHeapify() {
	if h.Mode == MIN_HEAP {
		h.reHeapifyMin()
	} else {
		h.reHeapifyMax()
	}
}

func (h *Heap) EnQueue(n HeapNode) {
	h.Node = append(h.Node, n)
	h.reHeapify()
}

func (h *Heap) DeQueue() HeapNode {
	var n HeapNode

	if len(h.Node) == 0 {
		return nil
	}

	n = h.Node[0]
	h.Node = h.Node[1:]
	return n
}

func (h *Heap) PeekAt() (n HeapNode) {
	if len(h.Node) == 0 {
		return
	}
	n = h.Node[0]
	return
}

package ds

const (
	MIN_HEAP = 1
	MAX_HEAP = 2
)

type HeapNode interface {
	NodeWeightFn() int
}

type Heap struct {
	Node []*HeapNode
	Mode int
}

func minHeapify(Node []*HeapNode) {
	l := len(Node)
	for i := l/2 - 1; i >= 0; i-- {
		n := Node[i]
		ln := Node[2i]
		if n.NodeWeightFn() > ln.NodeWeightFn() {
			temp := Node[2*i]
			Node[2*i] = ln
			Node[i] = temp
		}

		if (2*i + 1) < l {
			rn := Node[2*i+1]
			if n.NodeWeightFn() > rn.NodeWeightFn() {
				temp := Node[2*i+1]
				Node[2*i+1] = ln
				Node[i] = temp
			}
		}
	}
}

func maxHeapify(Node []*HeapNode) {
	l := len(Node)
	for i := l/2 - 1; i >= 0; i-- {
		n := Node[i]
		ln := Node[2i]
		if n.NodeWeightFn() < ln.NodeWeightFn() {
			temp := Node[2*i]
			Node[2*i] = ln
			Node[i] = temp
		}

		if (2*i + 1) < l {
			rn := Node[2*i+1]
			if n.NodeWeightFn() < rn.NodeWeightFn() {
				temp := Node[2*i+1]
				Node[2*i+1] = ln
				Node[i] = temp
			}
		}
	}
}

func Heapify(h *Heap) {
	if h.Mode == MIN_HEAP {
		minHeapify(h.Node)
	} else {
		maxHeapify(h.Node)
	}
}

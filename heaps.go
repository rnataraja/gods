package gods

import (
	"fmt"
)



/* Heap Types */
const (
	MIN_HEAP = 1
	MAX_HEAP = 2

	minParallelBuildHeight = 10
	minParallelTreeCount   = 10000

)

/* Dont think there is a better way to set cost and automatically reHeapify
 * This method avoids another copy of cost value, which helps in reducing descrepancy
 */
type HeapNode interface {
	GetHeapNodeCost() int
	Serialize() string
}

type Heap struct {
	Nodes []HeapNode
	Mode  int
	lock  bool // If the Heap is locked, it will not auto re-heap
}

type HeapWalkCallBack func(HeapNode) int


func NewHeap(mode int, nodes []HeapNode) *Heap {
	h := new(Heap)
	h.Mode = mode
	if nodes == nil {
		h.Nodes = make([]HeapNode, 0)
	} else {
		h.Nodes = nodes
	}
	return h
}


func (h Heap) LockHeap() {
	h.lock = true
}

func (h Heap) HeapTraverseModify(inorder bool, callBack HeapWalkCallBack) int {
	needRebuild := false
	nodes := make([]HeapNode, 0)
	if !inorder {
		for _, v := range h.Nodes {

			c := callBack(v)
			switch c {
			case WALK_FAIL:
				/* Walk failed, Leave heap unchanged */
				return WALK_FAIL
			case WALK_FORWARD:
				nodes = append(nodes, v)
				continue
			case WALK_STOP:
				return WALK_FINISH
			case WALK_PURGE:
				needRebuild = true
			}
		}
	} else {
		/* NOT SUPPORTED YET */
		return WALK_FAIL
	}
	h.Nodes = nodes
	if needRebuild {
		h.BuildHeap()
	}
	return WALK_FINISH
}

func (h Heap) HeapTraverse(inorder bool, callBack HeapWalkCallBack) int {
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
			default:
				return WALK_FAIL
			}
		}
	} else {
		/* NOT SUPPORTED YET */
		return WALK_FAIL
	}
	return WALK_FINISH
}

func (h Heap) IsEmpty() bool {
	if len(h.Nodes) == 0 {
		return true
	}
	return false
}

func (h Heap) PeekAt() (n HeapNode) {
	if len(h.Nodes) == 0 {
		return
	}
	n = h.Nodes[0]
	return
}

/* Check violation based on mode of the heap */
func violatesHeap(pn HeapNode, cn HeapNode, mode int) bool {
	if mode == MAX_HEAP {
		return (pn.GetHeapNodeCost() >= cn.GetHeapNodeCost())
	}
	return (pn.GetHeapNodeCost() <= cn.GetHeapNodeCost())
}

/* How do we efficiently pull up */
func floatUp(nodes []HeapNode, mode int) {

	i := len(nodes) - 1
	for i > 0 {
		in := nodes[i]
		p := (i - 1) / 2
		pn := nodes[p]

		if violatesHeap(pn, in, mode) {
			nodes[i] = pn
			nodes[p] = in
			i = p
		} else {
			break
		}
	}
}

func sinkDown(nodes []HeapNode, mode int) {
	n := len(nodes)

	if n == 0 {
		return
	}
	i := 0
	for {
		b := i
		bn := nodes[b]
		l := 2*i + 1
		r := l + 1

		if l < n {
			ln := nodes[l]
			if violatesHeap(bn, ln, mode) {
				b = l
			}
		}
		if r < n {
			rn := nodes[r]
			if violatesHeap(bn, rn, mode) {
				if b == l && violatesHeap(nodes[l], nodes[r], mode) {
					b = r
				}
			}
		}

		if l >= n && r >= n {
			/* We are down to last level */
			return
		}

		if i == b {
			return
		}

		t := nodes[i]
		nodes[i] = nodes[b]
		nodes[b] = t
		i = b
	}
}

func logN(n uint) uint {
	if n == 0 {
		panic("Logarithmic of zero is undefined")
	}
	l := -1
	for n != 0 {
		l++
		n = n >> 1
	}
	return uint(l)
}

func (h Heap) BuildHeapParallel() {

	var level int

	n := len(h.Nodes)
	height := logN(uint(n))
	if height < minParallelBuildHeight {
		h.BuildHeap()
		return
	}

	/* We start building up from level (n - 1) ane each level runs
	 *                       (n)
	 *                      /   \
	 *                     .......
	 *
	 *
	 */
	for i := height; i > 0; i-- {
		level++
		ntrees := 1 << (i - 1)

		/* If its not worth it at trying to run parallel, just run sequential */
		if level < minParallelBuildHeight {
			/* At level n there are 2^n nodes and start at (2^n - 1) index on the heap
			 * If number of trees at that level are grater than minimum parallal count
			 * Run them parallely
			 */
			if ntrees > minParallelTreeCount {
				finishChan := make(chan bool)
				for j := 0; j < ntrees; j = j + minParallelTreeCount {
					go func(start, end, mode int) {
						//fmt.Printf("Running Paralel from %d to %d\n", start, end)
						for k := start; k < end; k++ {
							sinkDown(h.Nodes[k:], h.Mode)
						}
						finishChan <- true
					}(j+ntrees-1, j+ntrees-1+minParallelTreeCount, h.Mode)
				}
				for j := 0; j < ntrees; j = j + minParallelTreeCount {
					<-finishChan
					//fmt.Printf("Finished running parallel\n")
				}
			} else {
				for j := 0; j < ntrees; j++ {
					s := j + ntrees - 1
					if s < n {
						sinkDown(h.Nodes[s:], h.Mode)
					}
				}
			}
			continue
		}

		//fmt.Printf("Building Parallely at height %d\n", i)
		finishChan := make(chan bool)
		for j := 0; j < ntrees; j++ {
			s := j + ntrees - 1
			go func(nodes []HeapNode, mode int) {
				sinkDown(nodes, mode)
				finishChan <- true
			}(h.Nodes[s:], h.Mode)
		}
		for j := 0; j < ntrees; j++ {
			<-finishChan
		}
	}
}

func (h Heap) BuildHeap() {
	l := len(h.Nodes)
	for i := l/2 - 1; i >= 0; i-- {
		sinkDown(h.Nodes[i:], h.Mode)
	}
}

func (h Heap) EnQueue(n HeapNode) {
	h.Nodes = append(h.Nodes, n)
	if (!h.lock) {
		floatUp(h.Nodes, h.Mode)
	}
}

func (h Heap) PrintHeap() {
	fmt.Printf("Heap is ")
	for _, v := range h.Nodes {
		fmt.Printf("%s(%d)", v.Serialize(), v.GetHeapNodeCost())
	}
	fmt.Printf("\n")
}

func (h Heap) DeQueue() HeapNode {
	var n HeapNode

	if h.lock {
		return nil
	}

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

	return n
}

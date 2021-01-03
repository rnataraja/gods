package common

import (
	"fmt"
	"github.com/rnataraja/gods/types"
)

/* Heap Types */
const (
	MIN_HEAP = 1
	MAX_HEAP = 2
)

var maxParallelHeapifyThreads int = 200 // Run atmost 200 threads for parallel Heapificatio n
var minParallelBuildHeight uint = 20    // Minimum Build height for Parallel heap threading

/* Dont think there is a better way to set cost and automatically reHeapify
 * This method avoids another copy of cost value, which helps in reducing descrepancy
 */
type HeapNode interface {
	GetHeapNodeCost() int
	Serialize() string
}

type Heap struct {
	mpht  int
	mpbh  uint
	Nodes []HeapNode
	Mode  int
	lock  bool // If the Heap is locked, it will not auto re-heap
}

type HeapWalkCallBack func(HeapNode) int

func logN(n uint) uint {
	if n == 0 {
		return 0
	}
	l := -1
	for n != 0 {
		l++
		n = n >> 1
	}
	return uint(l)
}

/* Check violation based on mode of the heap */
func violatesHeap(pn HeapNode, cn HeapNode, mode int) bool {
	if mode == MAX_HEAP {
		return (pn.GetHeapNodeCost() < cn.GetHeapNodeCost())
	}
	return (pn.GetHeapNodeCost() > cn.GetHeapNodeCost())
}

/* How do we efficiently pull up */
func (h *Heap) floatUp() {

	nodes := h.Nodes
	mode := h.Mode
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

func (h *Heap) sinkDown(from int) {

	mode := h.Mode
	nodes := h.Nodes
	n := len(nodes)

	if n == 0 {
		return
	}
	i := from
	for {
		b := i
		bn := nodes[i]
		l := 2*i + 1
		r := l + 1

		if l < n {
			ln := nodes[l]
			if violatesHeap(bn, ln, mode) {
				b = l
			}
		} else {
			return
		}
		if r < n {
			rn := nodes[r]

			if violatesHeap(bn, rn, mode) {
				if b == i {
					b = r
				} else if violatesHeap(nodes[l], nodes[r], mode) {
					b = r
				}
			}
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

func (h *Heap) BuildHeapParallel() {

	var level int

	n := len(h.Nodes)
	height := logN(uint(n))
	if height < h.mpbh {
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
		start := ntrees - 1
		minParallelTreeCount := ntrees/h.mpht + 1
		if minParallelTreeCount == 1 {
			for i := 0; i < ntrees; i++ {
				h.sinkDown(start)
				start++
			}
		} else {
			finishChan := make(chan bool)
			for i := 0; i < ntrees; i = i + minParallelTreeCount {
				go func(from int) {
					s := from
					for k := 0; k < minParallelTreeCount; k++ {
						if s > len(h.Nodes)/2 {
							break
						}
						h.sinkDown(s)
						s++
					}
					finishChan <- true
				}(start)
				start = start + minParallelTreeCount
			}
			for i := 0; i < ntrees; i = i + minParallelTreeCount {
				<-finishChan
			}
		}
	}
}

func (h *Heap) BuildHeap() {
	l := len(h.Nodes)
	for i := l / 2; i >= 0; i-- {
		h.sinkDown(i)
	}
}

func (h *Heap) LockHeap() {
	h.lock = true
}

func (h *Heap) Validate() bool {
	for k := 0; k < len(h.Nodes)/2; k++ {
		l := 2*k + 1
		r := l + 1
		if l >= len(h.Nodes) {
			break
		}
		if violatesHeap(h.Nodes[k], h.Nodes[l], h.Mode) {
			fmt.Printf("Validation Failed at %d: %d %d\n", k, h.Nodes[k].GetHeapNodeCost(), h.Nodes[l].GetHeapNodeCost())
			return false
		}
		if r >= len(h.Nodes) {
			break
		}
		if violatesHeap(h.Nodes[k], h.Nodes[r], h.Mode) {
			fmt.Printf("Validation Failed at %d: %d %d\n", k, h.Nodes[k].GetHeapNodeCost(), h.Nodes[r].GetHeapNodeCost())
			return false
		}
	}
	return true
}

func (h *Heap) HeapTraverse(inorder bool, callBack HeapWalkCallBack) int {
	if !inorder {
		for _, v := range h.Nodes {
			c := callBack(v)
			switch c {
			case types.WALK_FAIL:
				return types.WALK_FAIL
			case types.WALK_FORWARD:
				continue
			case types.WALK_STOP:
				break
			default:
				return types.WALK_FAIL
			}
		}
	} else {
		/* NOT SUPPORTED YET */
		return types.WALK_FAIL
	}
	return types.WALK_FINISH
}

func (h *Heap) IsEmpty() bool {
	if len(h.Nodes) == 0 {
		return true
	}
	return false
}

func (h *Heap) PeekAt() (n HeapNode) {
	if len(h.Nodes) == 0 {
		return
	}
	n = h.Nodes[0]
	return
}

func (h *Heap) PrintHeap() {
	fmt.Printf("Heap is ")
	for _, v := range h.Nodes {
		fmt.Printf("%s  ", v.Serialize())
	}
	fmt.Printf("\n")
}

func (h *Heap) Enqueue(n HeapNode) {
	h.Nodes = append(h.Nodes, n)
	if !h.lock {
		h.floatUp()
	}
}

func (h *Heap) Dequeue() HeapNode {
	var n HeapNode

	if h.lock {
		return nil
	}

	if len(h.Nodes) == 0 {
		return nil
	}

	/* Swap the Last element with the first element */
	n = h.Nodes[0]
	fmt.Printf("Dequeue New Length of Nodes %d %s \n", len(h.Nodes), h.Nodes[0].Serialize())

	h.Nodes[0] = h.Nodes[len(h.Nodes)-1]
	h.Nodes = h.Nodes[:len(h.Nodes)-1]
	if len(h.Nodes) > 0 {
		/* Now sink it down to the bottom */
		h.sinkDown(0)
		fmt.Printf("Dequeue New Length of Nodes %d %s \n", len(h.Nodes), h.Nodes[0].Serialize())
	}
	return n
}

/* Create a New Heap, If the user already has a list of Nodes then they can be
 * re-used. These nodes need not be heapified, but assume they are not heapified.
 */
func NewHeap(mode int, nodes []HeapNode) *Heap {
	h := new(Heap)
	h.Mode = mode
	h.mpbh = minParallelBuildHeight
	h.mpht = maxParallelHeapifyThreads
	if nodes == nil {
		h.Nodes = make([]HeapNode, 0)
	} else {
		h.Nodes = nodes
	}
	return h
}

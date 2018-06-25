package gods

import (
	"fmt"
	"time"
	"math/rand"
	"testing"
)


type IntNode struct {
	cost int
} 

func (in IntNode) GetHeapNodeCost() int {
	return in.cost
}

func (in IntNode) Serialize() string {
	return fmt.Sprintf("%d", int(in.cost))
}

func startRand() *rand.Rand {
	s := rand.NewSource(time.Now().UnixNano())
	r := rand.New(s)
	return r
}

func TestHeap10K(t *testing.T) {
	
	sr := startRand()
	n := make([]HeapNode, 200000000, 200000000)

	for i := 0; i < 200000000; i++ {
		n[i] = IntNode{cost:sr.Int()}
	}


    {
	    n2 := make([]HeapNode, len(n), len(n))
		copy(n2, n)
		h := NewHeap(MIN_HEAP, n2)
		st := time.Now().UnixNano()
		h.BuildHeapParallel()
		en := time.Now().UnixNano()
		fmt.Printf("Time Taken Parallel %d\n", (en - st)/1000000)
	}

	{
		n2 := make([]HeapNode, len(n), len(n))
		copy(n2, n)
		h := NewHeap(MIN_HEAP, n2)
		st := time.Now().UnixNano()
		h.BuildHeap()
		en := time.Now().UnixNano()
		fmt.Printf("Time Taken Sequential %d\n", (en - st)/1000000)

	}


}

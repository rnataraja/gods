package common

import (
	"fmt"
	"github.com/rnataraja/gods/types"
	"math/rand"
	"testing"
	"time"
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

func drawSkyline(lines []skyline) {
	/*
		Start : true, Point 1 Height 11
		Start : true, Point 2 Height 6
		Start : true, Point 3 Height 13
		Start : false, Point 5 Height 11
		Start : false, Point 7 Height 6
		Start : false, Point 9 Height 13
		Start : true, Point 12 Height 7
		Start : true, Point 14 Height 3
		Start : false, Point 16 Height 7
		Start : true, Point 19 Height 18
		Start : false, Point 22 Height 18
		Start : true, Point 23 Height 13
		Start : true, Point 24 Height 4
		Start : false, Point 25 Height 3
		Start : false, Point 28 Height 4
		Start : false, Point 29 Height 13
	*/
	pq := NewHeap(MIN_HEAP, nil)
	for i := 0; i < len(lines); i++ {
		prev := 0
		if lines[i].start {
			iq := pq.PeekAt()
			if iq != nil {
				qn := iq.(IntNode)
				prev = qn.cost
			}

			pq.EnQueue(IntNode{cost: lines[i].height})
			iq = pq.PeekAt()
			qn := iq.(IntNode)
			now := qn.cost
			if now != prev {
				fmt.Printf("point %d height %d\n", lines[i].point, lines[i].height)
			}
		} else {
			iq := pq.PeekAt()
			if iq != nil {
				qn := iq.(IntNode)
				prev = qn.cost
			}
			purged := false
			pq.HeapTraverse(false, func(hn HeapNode) int {
				l := hn.(IntNode)
				if purged {
					return types.WALK_FORWARD
				}
				if l.cost == lines[i].height {
					purged = true
					return types.WALK_PURGE
				}
				return types.WALK_FORWARD
			})

			now := 0
			iq = pq.PeekAt()
			if iq != nil {
				qn := iq.(IntNode)
				now = qn.cost
			}
			if prev != now {
				fmt.Printf("point %d height %d\n", lines[i].point, now)
			}
		}
	}
}

type skyline struct {
	pointheap     bool
	point, height int
	start         bool
}

func (l *skyline) GetHeapNodeCost() int {
	if l.pointheap {
		return l.point
	}
	return l.height
}
func (l *skyline) Serialize() string {
	return fmt.Sprintf("{ %d %d %v}", l.point, l.height, l.start)
}

func TestHeapSkyline(t *testing.T) {
	type building struct {
		left, height, right int
	}

	line := make([]skyline, 0)

	bldgs := []building{{1, 11, 5}, {2, 6, 7}, {3, 13, 9}, {12, 7, 16}, {14, 3, 25}, {19, 18, 22}, {23, 13, 29}, {24, 4, 28}}

	pq := NewHeap(MAX_HEAP, nil)
	for i := 0; i < len(bldgs); i++ {
		fmt.Printf("Building %d\n", i)
		v := bldgs[i]
		iend := pq.PeekAt()
		for iend != nil {
			end := (iend).(*skyline)
			fmt.Printf("End %d\n", end.point)
			if end.point <= v.left {
				pq.DeQueue()
				skl := skyline{pointheap: true, point: end.point, height: end.height, start: false}
				line = append(line, skl)
			} else {
				break
			}
			iend = pq.PeekAt()
		}
		skl := skyline{pointheap: true, point: v.left, height: v.height, start: true}
		line = append(line, skl)
		skl = skyline{pointheap: true, point: v.right, height: v.height, start: false}
		pq.EnQueue(&skl)
	}
	iend := pq.PeekAt()
	for iend != nil {
		pq.DeQueue()
		end := iend.(*skyline)
		skl := skyline{pointheap: true, point: end.point, height: end.height, start: false}
		line = append(line, skl)
		iend = pq.PeekAt()
	}

	for _, v := range line {
		fmt.Printf(" Start : %v, Point %v Height %v\n", v.start, v.point, v.height)
	}

	drawSkyline(line)
}

func TestHeap32(t *testing.T) {

	testdata := []int{
		8528, 4971, 7285, 1577, 5417, 2303, 8240, 8674, 9000, 9685, 4855, 1207, 280, 365, 7984, 9201, 8519, 7031,
		8588, 9530, 4286, 7358, 103, 2559, 6932, 6424, 9835, 8998, 2060, 7720, 2268, 1342, 3695, 2213, 4121, 9565,
		1805, 3882, 8749, 8159, 7254, 4332, 3512, 8328, 2913, 8768, 162, 6908, 7404, 7885, 7856, 8076, 3316, 324,
		2510, 5538, 3871, 6094, 7238, 1582, 1713, 4851, 4770, 1166, 3027, 1529, 1337, 5428, 1251, 9686, 5965, 1509,
		4552, 83, 2058, 2620,
	}

	n := make([]HeapNode, 16, 16)

	for i := 0; i < len(n); i++ {
		fmt.Printf("%d : %d ", i, testdata[i])
		x := IntNode{cost: testdata[i]}
		n[i] = x
	}
	fmt.Printf("\n")
	h := NewHeap(MIN_HEAP, n)
	h.BuildHeap()
	if h.Validate() {
		fmt.Printf("Heapify sequential successfull\n")
	} else {
		fmt.Printf("Heapify sequential Failed\n")
	}
	h.PrintHeap()
}

func TestHeap10K(t *testing.T) {
	const nNodes = 1024 * 1024 * 1
	sr := startRand()
	n := make([]HeapNode, nNodes, nNodes)

	for i := 0; i < nNodes; i++ {
		x := IntNode{cost: sr.Int()}
		n[i] = x
	}

	{
		n2 := make([]HeapNode, len(n), len(n))
		copy(n2, n)
		h := NewHeap(MIN_HEAP, n2)
		st := time.Now().UnixNano()
		h.BuildHeapParallel()
		en := time.Now().UnixNano()
		if h.Validate() {
			fmt.Printf("Heapify parallel successfull\n")
		} else {
			fmt.Printf("Heapify parallel Failed\n")
		}

		fmt.Printf("Time Taken Parallel %d\n", (en-st)/1000000)
	}

	{
		n2 := make([]HeapNode, len(n), len(n))
		copy(n2, n)
		h := NewHeap(MIN_HEAP, n2)
		st := time.Now().UnixNano()
		h.BuildHeap()
		en := time.Now().UnixNano()
		if h.Validate() {
			fmt.Printf("Heapify sequential successfull\n")
		} else {
			fmt.Printf("Heapify sequential Failed\n")
		}
		fmt.Printf("Time Taken Sequential %d\n", (en-st)/1000000)

	}

}

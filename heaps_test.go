package gods

import (
	"fmt"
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
			pq.HeapTraverseModify(false, func(hn HeapNode) int {
				l := hn.(IntNode)
				if purged {
					return WALK_FORWARD
				}
				if l.cost == lines[i].height {
					purged = true
					return WALK_PURGE
				}
				return WALK_FORWARD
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

func TestHeap10K(t *testing.T) {
	sr := startRand()
	n := make([]HeapNode, 200000000, 200000000)

	for i := 0; i < 200000000; i++ {
		n[i] = IntNode{cost: sr.Int()}
	}

	{
		n2 := make([]HeapNode, len(n), len(n))
		copy(n2, n)
		h := NewHeap(MIN_HEAP, n2)
		st := time.Now().UnixNano()
		h.BuildHeapParallel()
		en := time.Now().UnixNano()
		fmt.Printf("Time Taken Parallel %d\n", (en-st)/1000000)
	}

	{
		n2 := make([]HeapNode, len(n), len(n))
		copy(n2, n)
		h := NewHeap(MIN_HEAP, n2)
		st := time.Now().UnixNano()
		h.BuildHeap()
		en := time.Now().UnixNano()
		fmt.Printf("Time Taken Sequential %d\n", (en-st)/1000000)

	}

}

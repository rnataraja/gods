package gods

import (
    "fmt"
	"testing"
	"time"
	"math/rand"
)

type mytreenode struct {
	cost int64
}

func (n mytreenode) GetTreeNodeCost() int64 {
	return n.cost
}

func testWalker(n TreeNodeData) int {
	mtn := n.(mytreenode)
	fmt.Printf("%d\n", mtn.cost)
	return WALK_FORWARD
}

func TestBstInsert(t *testing.T) {
	fmt.Printf("Now testing BST\n")
    r := rand.New(rand.NewSource(time.Now().Unix()))
	tr := NewTree(BstTreetype)
	for i := 0; i < 1000; i++ {
		n := mytreenode{cost:r.Int63()}
		tr.Insert(n)
	}

	tr.PreorderTraverse(testWalker)

}
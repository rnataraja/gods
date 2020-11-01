package gods

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
	"time"
)

type mytreenode struct {
	cost int64
}

var tr *Tree
var walkcount int
var mtns []*mytreenode

func (n *mytreenode) GetTreeNodeCost() int64 {
	return n.cost
}

func testWalker(n TreeNodeData) int {
	walkcount++
	mtn := n.(*mytreenode)
	mtns = append(mtns, mtn)
	fmt.Printf("Node %d\n", mtn.cost)
	return WALK_FORWARD
}

func TestBstInsertInorder(t *testing.T) {
	var c int64

	c = math.MinInt64

	r := rand.New(rand.NewSource(time.Now().Unix()))
	tr = NewTree(BstTreetype)
	for i := 0; i < 1024*1024; i++ {
		n := new(mytreenode)
		n.cost = r.Int63()
		tr.Insert(n)
	}

	walkcount = 0
	tr.InorderTraverse(testWalker)
	for _, v := range mtns {
		if c > v.cost {
			panic("Bad Order in the traversal")
		}
		c = v.cost
		tr.Delete(v)
	}
	mtns = nil
	walkcount = 0
	tr.InorderTraverse(testWalker)
	if walkcount != 0 {
		fmt.Printf("Node Deletion failed in In Order %d\n", walkcount)
		panic("Not valid count in the tree")
	}
}

func TestBstInsertPreorder(t *testing.T) {

	r := rand.New(rand.NewSource(time.Now().Unix()))
	tr = nil
	mtns = nil
	tr = NewTree(BstTreetype)
	for i := 0; i < 1024*1024; i++ {
		n := new(mytreenode)
		n.cost = r.Int63()
		tr.Insert(n)
	}

	walkcount = 0
	tr.PreorderTraverse(testWalker)
	if walkcount != 1024*1024 {
		fmt.Printf("Count in the tree %d\n", walkcount)
		panic("Not valid count in the tree")
	}

	// Test Deletion in the Pre order
	for _, v := range mtns {
		tr.Delete(v)
	}

	walkcount = 0
	tr.PreorderTraverse(testWalker)
	if walkcount != 0 {
		fmt.Printf("Node Deletion failed in Pre Order %d\n", walkcount)
		panic("Not valid count in the tree")
	}
}

func TestBstInsertPostorder(t *testing.T) {

	r := rand.New(rand.NewSource(time.Now().Unix()))
	tr = nil
	mtns = nil
	tr = NewTree(BstTreetype)
	for i := 0; i < 1024*1024; i++ {
		n := new(mytreenode)
		n.cost = r.Int63()
		tr.Insert(n)
	}

	walkcount = 0
	tr.PostorderTraverse(testWalker)
	if walkcount != 1024*1024 {
		fmt.Printf("Count in the tree %d\n", walkcount)
		panic("Not valid count in the tree")
	}

	// Test Deletion in the Post order
	for _, v := range mtns {
		tr.Delete(v)
	}

	walkcount = 0
	tr.PostorderTraverse(testWalker)
	if walkcount != 0 {
		fmt.Printf("Node Deletion failed in Post Order %d\n", walkcount)
		panic("Not valid count in the tree")
	}
}

func TestAvlInsert(t *testing.T) {

	r := rand.New(rand.NewSource(time.Now().Unix()))
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	for i := 0; i < 8; i++ {
		n := new(mytreenode)
		n.cost = r.Int63()
		tr.Insert(n)
	}

	walkcount = 0
	tr.InorderTraverse(testWalker)
}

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
	//fmt.Printf("Node %d\n", mtn.cost)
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

func testAvlWithData(td []int64) {

	var c int64

	c = math.MinInt64

	for i := 0; i < len(td); i++ {
		n := new(mytreenode)
		n.cost = td[i]
		tr.Insert(n)
	}

	walkcount = 0
	tr.InorderTraverse(testWalker)
	for _, v := range mtns {
		if c > v.cost {
			panic("Bad Order in the traversal")
		}
		c = v.cost
	}
}

func TestAvlInsertLx(t *testing.T) {

	fmt.Printf("Test TestAvlInsertLx\n")
	var testdata []int64
	testdata = []int64{4, 6, 8}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)
}

func TestAvlInsertRx(t *testing.T) {
	fmt.Printf("Test TestAvlInsertRx\n")

	var testdata []int64
	testdata = []int64{8, 6, 4}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)
}

func TestAvlInsertLRx(t *testing.T) {

	fmt.Printf("Test TestAvlInsertLRx\n")

	var testdata []int64
	testdata = []int64{8, 4, 6}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)

}

func TestAvlInsertRLx(t *testing.T) {

	fmt.Printf("Test TestAvlInsertRLx\n")

	var testdata []int64
	testdata = []int64{616, 644, 374, 269, 450, 765, 583, 161, 172, 564, 553, 239, 455, 348}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)
}

func TestAvlDeleteS1(t *testing.T) {

	var testdata []int64
	testdata = []int64{8, 4, 6}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)

	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
	tr.Delete(&mytreenode{cost: 8})
	mtns = nil
	tr.InorderTraverse(testWalker)
	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
}

func TestAvlDeleteS2(t *testing.T) {

	var testdata []int64
	testdata = []int64{8, 4, 6}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)

	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
	tr.Delete(&mytreenode{cost: 4})
	mtns = nil
	tr.InorderTraverse(testWalker)
	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
}

func TestAvlDeleteS3(t *testing.T) {

	var testdata []int64
	testdata = []int64{8, 4, 6, 2}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)

	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
	tr.Delete(&mytreenode{cost: 2})
	mtns = nil
	tr.InorderTraverse(testWalker)
	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
}

func TestAvlDeleteS4(t *testing.T) {

	var testdata []int64
	testdata = []int64{8, 4, 6, 10}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)

	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
	tr.Delete(&mytreenode{cost: 10})
	mtns = nil
	tr.InorderTraverse(testWalker)
	for _, v := range mtns {
		fmt.Printf("%d\n", v.cost)
	}
}

func TestAvlInsertRandom(t *testing.T) {

	fmt.Printf("Test TestAvlInsertRandom\n")

	var testdata []int64
	r := rand.New(rand.NewSource(time.Now().Unix()))
	tr = NewTree(BstTreetype)
	for i := 0; i < 4096*1024; i++ {
		testdata = append(testdata, r.Int63())
	}

	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	testAvlWithData(testdata)
}

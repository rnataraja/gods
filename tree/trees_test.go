package tree

import (
	"fmt"
	"github.com/rnataraja/gods/types"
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
	return types.WALK_FORWARD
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

func insertTreeData(td []int64) {

	var c int64

	for i := 0; i < len(td); i++ {
		n := new(mytreenode)
		n.cost = td[i]
		tr.Insert(n)
	}

	mtns = nil
	walkcount = 0
	tr.InorderTraverse(testWalker)
	c = math.MinInt64
	for _, v := range mtns {
		if c > v.cost {
			panic("Bad Order in the traversal")
		}
		c = v.cost
	}
	fmt.Printf("Inserted %d elements into tree\n", len(td))
}

func TestAvlInsertLx(t *testing.T) {

	fmt.Printf("Test TestAvlInsertLx\n")
	var testdata []int64
	testdata = []int64{4, 6, 8}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)
}

func TestAvlInsertRx(t *testing.T) {
	fmt.Printf("Test TestAvlInsertRx\n")

	var testdata []int64
	testdata = []int64{8, 6, 4}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)
}

func TestAvlInsertLRx(t *testing.T) {

	fmt.Printf("Test TestAvlInsertLRx\n")

	var testdata []int64
	testdata = []int64{8, 4, 6}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)
}

func TestAvlInsertRLx(t *testing.T) {

	fmt.Printf("Test TestAvlInsertRLx\n")

	var testdata []int64
	testdata = []int64{616, 644, 374, 269, 450, 765, 583, 161, 172, 564, 553, 239, 455, 348}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)
	minh, maxh := tr.MinMaxHeight()
	fmt.Printf("Max Height of the Tree %d, Min Height of the tree %d\n", maxh, minh)
}

func TestAvlDeleteS1(t *testing.T) {

	var testdata []int64
	testdata = []int64{8, 4, 6}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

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
	insertTreeData(testdata)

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
	insertTreeData(testdata)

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
	insertTreeData(testdata)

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

func TestAvlDeleteS5(t *testing.T) {

	var testdata []int64
	testdata = []int64{8, 4, 6, 10}
	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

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

func TestAvlS6(t *testing.T) {

	var testdata []int64
	testdata = []int64{
		8528, 4971, 7285, 1577, 5417, 2303, 8240, 8674, 9000, 9685, 4855, 1207, 280, 365, 7984, 9201, 8519, 7031,
		8588, 9530, 4286, 7358, 103, 2559, 6932, 6424, 9835, 8998, 2060, 7720, 2268, 1342, 3695, 2213, 4121, 9565,
		1805, 3882, 8749, 8159, 7254, 4332, 3512, 8328, 2913, 8768, 162, 6908, 7404, 7885, 7856, 8076, 3316, 324,
		2510, 5538, 3871, 6094, 7238, 1582, 1713, 4851, 4770, 1166, 3027, 1529, 1337, 5428, 1251, 9686, 5965, 1509,
		4552, 83, 2058, 2620,
	}

	tr = nil
	mtns = nil

	//fmt.Printf("Inserting into tree %d nodes\n", len(testdata))
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

	tr.DebugTree()

	//	minh := tr.MinHeight()
	//	maxh := tr.MaxHeight()
	//	fmt.Printf("Max Height of the Tree %d, Min Height of the tree %d\n", maxh, minh)

	minh, maxh := tr.MinMaxHeight()
	fmt.Printf("Max Height of the Tree %d, Min Height of the tree %d\n", maxh, minh)

	deldata := []int64{
		7856, 1582,
		3871, 7720,
		4851, 1713,
		2268, 6932,
		1337, 7885,
		4552, 4971,
		5417, 1805,
		1251, 9685,
		6424, 7254,
		2913, 2060,
		1577, 7984,
		6094, 9530,
		4286, 3512,
		8674, 5428,
		8328, 2620,
		1207, 2303,
		1509, 1166,
		2510, 7285,
		83, 9835,
		3882, 7358,
		8519, 4332,
		4770, 7238,
		9565, 8240,
		162, 103,
		1529, 1342,
		3695,
		8749, 6908,
		5965, 324,
		280, 8076,
		3027, 8588,
		3316, 7031,
		7404, 8768,
		2559, 9686,
		4855, 9201, 8528,
		8159, 5538,
		9000, 365, 8998,
	}

	for i := 0; i < len(deldata); i++ {
		fmt.Printf("Deleting %d\n", deldata[i])
		tr.Delete(&mytreenode{cost: deldata[i]})

	}

	fmt.Printf("Now Dumping tree\n")
	tr.DebugTree()

	return
}

func TestAvlInsertS7(t *testing.T) {

	var testdata []int64
	testdata = []int64{616, 644, 374, 269, 450, 765, 583, 161, 172, 564, 553, 239, 455, 348, 431, 186, 391, 462, 631, 522,
		1040, 971, 865, 113, 91, 12, 75, 56, 32, 1050, 1100, 1000, 42, 470, 360, 240, 180, 519, 429, 569}
	tr = nil
	mtns = nil

	fmt.Printf("Inserting into tree %d nodes\n", len(testdata))
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

	minh, maxh := tr.MinMaxHeight()
	fmt.Printf("Max Height of the Tree %d, Min Height of the tree %d\n", maxh, minh)
	return

	tr.Delete(&mytreenode{cost: 240})
	tr.Delete(&mytreenode{cost: 644})
	tr.Delete(&mytreenode{cost: 583})
	tr.Delete(&mytreenode{cost: 12})

	fmt.Printf("%d\n", len(mtns))
	for _, v := range mtns {
		tr.Delete(&mytreenode{cost: v.cost})
		tr.Insert(&mytreenode{cost: v.cost})
	}

	mtns = nil
	tr.InorderTraverse(testWalker)
	fmt.Printf("%d\n", len(mtns))
}

func TestAvlS8(t *testing.T) {

	var testdata []int64
	testdata = []int64{
		8528, 4971, 7285, 1577, 5417, 2303, 8240, 8674, 9000, 9685, 4855, 1207, 280, 365, 7984, 9201, 8519, 7031,
		8588, 9530, 4286, 7358, 103, 2559, 6932, 6424, 9835, 8998, 2060, 7720, 2268, 1342, 3695, 2213, 4121, 9565,
		1805, 3882, 8749, 8159, 7254, 4332, 3512, 8328, 2913, 8768, 162, 6908, 7404, 7885, 7856, 8076, 3316, 324,
		2510, 5538, 3871, 6094, 7238, 1582, 1713, 4851, 4770, 1166, 3027, 1529, 1337, 5428, 1251, 9686, 5965, 1509,
		4552, 83, 2058, 2620,
	}

	tr = nil
	mtns = nil

	//fmt.Printf("Inserting into tree %d nodes\n", len(testdata))
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

	fmt.Printf("Now Dumping tree\n")
	tr.DebugTree()
	tr.Validate()

	mtns = nil
	tr.InorderTraverse(testWalker)
	fmt.Printf("%d\n", len(mtns))

	i := 0
	for tr.Count() != 0 {
		fmt.Printf("Now Deleting %d %d \n", i, mtns[i].cost)
		tr.DebugTree()
		tr.Delete(&mytreenode{cost: mtns[i].cost})
		tr.DebugTree()
		i++
	}
	return
}

func avlDeleteRandom(tr *Tree) {

	r := rand.New(rand.NewSource(time.Now().Unix()))
	n := uint32(tr.Count())
	for tr.Count() != 0 {
		i := r.Uint32() % n
		if mtns[i].cost != int64(0) {
			fmt.Printf("Now Deleting %d %d \n", i, mtns[i].cost)
			//tr.DebugTree()
			tr.Delete(&mytreenode{cost: mtns[i].cost})
			mtns[i].cost = int64(0)
			fmt.Printf("Tree Count Now is %d\n", tr.Count())
		}
	}
}

func TestAvlS8Random(t *testing.T) {

	var testdata []int64
	testdata = []int64{
		8528, 4971, 7285, 1577, 5417, 2303, 8240, 8674, 9000, 9685, 4855, 1207, 280, 365, 7984, 9201, 8519, 7031,
		8588, 9530, 4286, 7358, 103, 2559, 6932, 6424, 9835, 8998, 2060, 7720, 2268, 1342, 3695, 2213, 4121, 9565,
		1805, 3882, 8749, 8159, 7254, 4332, 3512, 8328, 2913, 8768, 162, 6908, 7404, 7885, 7856, 8076, 3316, 324,
		2510, 5538, 3871, 6094, 7238, 1582, 1713, 4851, 4770, 1166, 3027, 1529, 1337, 5428, 1251, 9686, 5965, 1509,
		4552, 83, 2058, 2620,
	}

	tr = nil
	mtns = nil

	//fmt.Printf("Inserting into tree %d nodes\n", len(testdata))
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

	fmt.Printf("Now Dumping tree\n")
	tr.DebugTree()
	tr.Validate()

	mtns = nil
	tr.InorderTraverse(testWalker)
	fmt.Printf("%d\n", len(mtns))

	avlDeleteRandom(tr)
	return
}

func TestAvlDeleteS9(t *testing.T) {

	var testdata []int64
	testdata = []int64{
		200, 100, 300, 50, 250, 350, 225, 275, 325, 375,
	}

	tr = nil
	mtns = nil

	//fmt.Printf("Inserting into tree %d nodes\n", len(testdata))
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

	fmt.Printf("Now Dumping tree\n")
	tr.DebugTree()
	tr.Validate()

	mtns = nil
	tr.InorderTraverse(testWalker)
	fmt.Printf("%d\n", len(mtns))

	tr.Delete(&mytreenode{cost: 200})
	return
}

func TestAvlRandom(t *testing.T) {
	/*
		defer func() {
			if r := recover(); r != nil {
				fmt.Println("There was a panic\n", r)
				tr.DebugTree()
			}
		}()
	*/

	n := uint32(1024 * 1024)
	fmt.Printf("Test TestAvlInsertDeleteRandom with %d elements\n", n)
	var testdata []int64

	r := rand.New(rand.NewSource(time.Now().Unix()))

	tr = NewTree(BstTreetype)
	for i := 0; i < int(n); i++ {
		testdata = append(testdata, r.Int63())
	}

	tr = nil
	mtns = nil
	tr = NewTree(AvlTreeType)
	insertTreeData(testdata)

	tr.Validate()

	minh, maxh := tr.MinMaxHeight()
	fmt.Printf("Max Height of the Tree %d, Min Height of the tree %d\n", maxh, minh)

	fmt.Printf("Done inserting 4Million entries into tree, Now doing delete test\n")

	avlDeleteRandom(tr)
}

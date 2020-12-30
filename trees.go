package gods

import (
	"fmt"
)

const (
	BstTreetype      = 1
	AvlTreeType      = 2
	RedBlackTreetype = 3

	MAX_TREE_HEIGHT uint32 = 0xffffffff
)

type TreeNodeData interface {
	GetTreeNodeCost() int64
}
type TreeWalkerCallBack func(TreeNodeData) int

type Tree struct {
	root     treeNode
	treeType int
	count    int
}

type treeNode interface {
	treeNodeType() string
	debugInfo() string
}

func NewTree(treeType int) *Tree {
	switch treeType {
	case AvlTreeType, BstTreetype, RedBlackTreetype:
	default:
		return nil
	}

	t := new(Tree)
	t.treeType = treeType
	t.root = nil
	return t
}

func (t *Tree) Insert(tn TreeNodeData) {
	switch t.treeType {
	case BstTreetype:
		t.bstInsert(tn)
	case AvlTreeType:
		t.avlInsert(tn)
	case RedBlackTreetype:
	}
}

func (t *Tree) Delete(tn TreeNodeData) {
	switch t.treeType {
	case BstTreetype:
		t.bstDelete(tn)
	case AvlTreeType:
		t.avlDelete(tn)
	case RedBlackTreetype:
	}
}

func (t *Tree) Count() int {
	return t.count
}

func (t *Tree) Validate() {
	//	preorderTraverseHelper(t.root, true, func(d TreeNodeData) int { return WALK_FORWARD })
	preorderTraverseHelper(t.root, true, nil)

}

func treeWalkerCallBackHelper(validate bool, n treeNode, walker TreeWalkerCallBack) {

	switch n.(type) {
	case *bstNode:
		if !validate {
			walker(n.(*bstNode).data)
		}
	case *avlNode:
		if validate {
			switch n.(*avlNode).lh - n.(*avlNode).rh {
			case onebal, minusonebal, zerobal:
			default:
				fmt.Printf("Bad Tree Node in the AVL Tree, LH %d RH %d Cost: %d\n",
					n.(*avlNode).lh, n.(*avlNode).rh, n.(*avlNode).data.GetTreeNodeCost())
				panic("Bad Tree Node")
			}
		} else {
			walker(n.(*avlNode).data)
		}
	}
}

func (t *Tree) InorderTraverse(walker TreeWalkerCallBack) {
	inorderTraverseHelper(t.root, false, walker)
}

func inorderTraverseHelper(n treeNode, validate bool, walker TreeWalkerCallBack) {

	switch n.(type) {
	case *bstNode:
		if n.(*bstNode) == nil {
			return
		}
	case *avlNode:
		if n.(*avlNode) == nil {
			return
		}
	}

	switch n.(type) {
	case *bstNode:
		inorderTraverseHelper(n.(*bstNode).left, validate, walker)
	case *avlNode:
		inorderTraverseHelper(n.(*avlNode).left, validate, walker)
	}

	treeWalkerCallBackHelper(validate, n, walker)

	switch n.(type) {
	case *bstNode:
		inorderTraverseHelper(n.(*bstNode).right, validate, walker)
	case *avlNode:
		inorderTraverseHelper(n.(*avlNode).right, validate, walker)
	}
}

func (t *Tree) PreorderTraverse(walker TreeWalkerCallBack) {
	preorderTraverseHelper(t.root, false, walker)
}

func preorderTraverseHelper(n treeNode, validate bool, walker TreeWalkerCallBack) {

	switch n.(type) {
	case *bstNode:
		if n.(*bstNode) == nil {
			return
		}
	case *avlNode:
		if n.(*avlNode) == nil {
			return
		}
	}

	treeWalkerCallBackHelper(validate, n, walker)

	switch n.(type) {
	case *bstNode:
		preorderTraverseHelper(n.(*bstNode).left, validate, walker)
	case *avlNode:
		preorderTraverseHelper(n.(*avlNode).left, validate, walker)
	}

	switch n.(type) {
	case *bstNode:
		preorderTraverseHelper(n.(*bstNode).right, validate, walker)
	case *avlNode:
		preorderTraverseHelper(n.(*avlNode).right, validate, walker)
	}
}

func (t *Tree) PostorderTraverse(walker TreeWalkerCallBack) {
	postorderTraverseHelper(t.root, false, walker)
}

func postorderTraverseHelper(n treeNode, validate bool, walker TreeWalkerCallBack) {

	switch n.(type) {
	case *bstNode:
		if n.(*bstNode) == nil {
			return
		}
	case *avlNode:
		if n.(*avlNode) == nil {
			return
		}
	}

	switch n.(type) {
	case *bstNode:
		postorderTraverseHelper(n.(*bstNode).left, validate, walker)
	case *avlNode:
		postorderTraverseHelper(n.(*avlNode).left, validate, walker)
	}

	switch n.(type) {
	case *bstNode:
		postorderTraverseHelper(n.(*bstNode).right, validate, walker)
	case *avlNode:
		postorderTraverseHelper(n.(*avlNode).right, validate, walker)
	}

	treeWalkerCallBackHelper(validate, n, walker)
}

func debugTreeHelper(n treeNode, level int) {

	switch n.(type) {
	case *bstNode:
		return
	case *avlNode:
		if n.(*avlNode) == nil {
			return
		}

	}

	fmt.Println(level, ":", n.debugInfo())

	switch n.(type) {
	case *avlNode:
		debugTreeHelper(n.(*avlNode).left, level+1)
	}

	switch n.(type) {
	case *avlNode:
		debugTreeHelper(n.(*avlNode).right, level+1)
	}
}

func (t *Tree) DebugTree() {
	type debugtreeQelem struct {
		n     treeNode
		level int
	}

	if isNilNode(t.root) {
		return
	}

	q := NewDynamicQueue()
	qn := debugtreeQelem{n: t.root, level: 1}
	q.Enqueue(qn)

	for qe := q.Dequeue(); qe != nil; qe = q.Dequeue() {
		qn = qe.(debugtreeQelem)
		l := qn.level
		n := qn.n

		fmt.Println(l, ":", n.debugInfo())

		switch n.(type) {
		case *bstNode:
			if n.(*bstNode).left != nil {
				q.Enqueue(debugtreeQelem{n: n.(*bstNode).left, level: l + 1})
			}
			if n.(*bstNode).right != nil {
				q.Enqueue(debugtreeQelem{n: n.(*bstNode).right, level: l + 1})
			}
		case *avlNode:
			if n.(*avlNode).left != nil {
				q.Enqueue(debugtreeQelem{n: n.(*avlNode).left, level: l + 1})
			}
			if n.(*avlNode).right != nil {
				q.Enqueue(debugtreeQelem{n: n.(*avlNode).right, level: l + 1})
			}
		}
	}

}

func isNilNode(n treeNode) bool {
	if n == nil {
		return true
	}
	switch n.(type) {
	case *bstNode:
		return n.(*bstNode) == nil
	case *avlNode:
		return n.(*avlNode) == nil
	}
	return false
}

func getBinaryLeft(n treeNode) treeNode {
	if n == nil {
		return nil
	}
	switch n.(type) {
	case *bstNode:
		if n.(*bstNode).left == nil {
			return nil
		}
		return n.(*bstNode).left
	case *avlNode:
		if n.(*avlNode).left == nil {
			return nil
		}
		return n.(*avlNode).left
	}
	return nil
}

func getBinaryRight(n treeNode) treeNode {
	if n == nil {
		return nil
	}
	switch n.(type) {
	case *bstNode:
		if n.(*bstNode).right == nil {
			return nil
		}
		return n.(*bstNode).right
	case *avlNode:
		if n.(*avlNode).right == nil {
			return nil
		}
		return n.(*avlNode).right
	}
	return nil
}

func (t *Tree) MinMaxHeight() (uint32, uint32) {
	type heightStackNode struct {
		height uint32
		n      treeNode
	}
	var minHeight uint32
	var maxHeight uint32
	var currHeight uint32

	minHeight = MAX_TREE_HEIGHT
	stk := NewStack(0)
	node := t.root
	for !isNilNode(node) {
		currHeight++
		//fmt.Println(currHeight)
		l := getBinaryLeft(node)
		r := getBinaryRight(node)
		n := l
		if n == nil {
			n = r
		}

		if n != nil {
			if n == l {
				x := heightStackNode{height: currHeight, n: node}
				stk.Push(x)
			}
			node = n
			continue
		}
		/* We hit a leaf node here Update both Min Height and Max Height */
		if currHeight < minHeight {
			minHeight = currHeight
		}

		if currHeight > maxHeight {
			maxHeight = currHeight
		}
		/* Pop from the tree and reduce height */
		for p := stk.Pop(); p != nil; p = stk.Pop() {
			x := p.(heightStackNode)
			n = x.n
			n = getBinaryRight(n)
			if n != nil {
				currHeight = x.height
				break
			}
			//fmt.Printf("In Pop %d\n", currHeight)
		}
		node = n
	}
	if minHeight == MAX_TREE_HEIGHT {
		minHeight = 0
	}
	return minHeight, maxHeight
}

package gods

import (
	"fmt"
)

const (
	BstTreetype      = 1
	AvlTreeType      = 2
	RedBlackTreetype = 3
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
		//t.avlTreeDelete(tn)
	case RedBlackTreetype:
	}
}

func (t *Tree) Count() int {
	return t.count
}

func (t *Tree) InorderTraverse(walker TreeWalkerCallBack) {
	inorderTraverseHelper(t.root, walker)
}

func inorderTraverseHelper(n treeNode, walker TreeWalkerCallBack) {

	switch n.(type) {
	case *bstNode:
		if n.(*bstNode) == nil {
			return
		}
	case *avlNode:
		if n.(*avlNode) == nil {
			return
		} else {
			fmt.Printf("Balance is %d\n", n.(*avlNode).balance)
		}
	}

	switch n.(type) {
	case *bstNode:
		inorderTraverseHelper(n.(*bstNode).left, walker)
	case *avlNode:
		inorderTraverseHelper(n.(*avlNode).left, walker)
	}

	switch n.(type) {
	case *bstNode:
		walker(n.(*bstNode).data)
	case *avlNode:
		walker(n.(*avlNode).data)
	}

	switch n.(type) {
	case *bstNode:
		inorderTraverseHelper(n.(*bstNode).right, walker)
	case *avlNode:
		inorderTraverseHelper(n.(*avlNode).right, walker)
	}

}

func (t *Tree) PreorderTraverse(walker TreeWalkerCallBack) {
	preorderTraverseHelper(t.root, walker)
}

func preorderTraverseHelper(n treeNode, walker TreeWalkerCallBack) {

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
		walker(n.(*bstNode).data)
	case *avlNode:
		walker(n.(*avlNode).data)
	}

	switch n.(type) {
	case *bstNode:
		preorderTraverseHelper(n.(*bstNode).left, walker)
	case *avlNode:
		preorderTraverseHelper(n.(*avlNode).left, walker)
	}

	switch n.(type) {
	case *bstNode:
		preorderTraverseHelper(n.(*bstNode).right, walker)
	case *avlNode:
		preorderTraverseHelper(n.(*avlNode).right, walker)
	}
}

func (t *Tree) PostorderTraverse(walker TreeWalkerCallBack) {
	postorderTraverseHelper(t.root, walker)
}

func postorderTraverseHelper(n treeNode, walker TreeWalkerCallBack) {

	switch n.(type) {
	case *bstNode:
		if n.(*bstNode) == nil {
			return
		}
	case *avlNode:
		if n.(*avlNode) == nil {
			return
		} else {
			fmt.Printf("Balance is %d\n", n.(*avlNode).balance)
		}

	}

	switch n.(type) {
	case *bstNode:
		postorderTraverseHelper(n.(*bstNode).left, walker)
	case *avlNode:
		postorderTraverseHelper(n.(*avlNode).left, walker)
	}

	switch n.(type) {
	case *bstNode:
		postorderTraverseHelper(n.(*bstNode).right, walker)
	case *avlNode:
		postorderTraverseHelper(n.(*avlNode).right, walker)
	}

	switch n.(type) {
	case *bstNode:
		walker(n.(*bstNode).data)
	case *avlNode:
		walker(n.(*avlNode).data)
	}

}

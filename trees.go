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


func (t *Tree) InorderTraverse(walker TreeWalkerCallBack) {
	 inorderTraverseHelper(t.root, walker)
}

func inorderTraverseHelper(n treeNode, walker TreeWalkerCallBack) {
	if n == nil {
		return
	}
	var nn treeNode	
	switch n.(type) {
	case *bstNode:
		nn = n.(*bstNode).left
	}
    inorderTraverseHelper(nn, walker)
    switch n.(type) {
	case *bstNode:
		walker(n.(*bstNode).data)
	}
	switch n.(type) {
	case *bstNode:
		nn = n.(*bstNode).left
	}
    inorderTraverseHelper(nn, walker)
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
	}
	fmt.Printf("This is not nil %v\n", n)


    switch n.(type) {
	case *bstNode:
		walker(n.(*bstNode).data)
	}
	var nn treeNode	
	switch n.(type) {
	case *bstNode:
		nn = n.(*bstNode).left
	}
    preorderTraverseHelper(nn, walker)

	switch n.(type) {
	case *bstNode:
		nn = n.(*bstNode).left
	}
    preorderTraverseHelper(nn, walker)
}

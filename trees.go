package gods

const (
	BstTreetype      = 1
	AvlTreeType      = 2
	RedBlackTreetype = 3
)

type func (TreeWalkerCallBack)(TreeNodeData) int

type TreeNodeData interface {
	GetTreeNodeCost() int64
}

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
     switch t.root.(type) {
     case *BstNode:
     }
}

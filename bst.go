package gods

import (
	"errors"
)

type bstNode struct {
	data  TreeNodeData
	left  *bstNode
	right *bstNode
}

func (n bstNode) treeNodeType() string {
	return "Binary Search Tree Node"
}

func (n *bstNode) debugInfo() string {
	return ""
}

func (t *Tree) bstDelete(in TreeNodeData) {

	var ptn *bstNode

	tn := t.root.(*bstNode)
	for tn != nil {
		if tn.data.GetTreeNodeCost() > in.GetTreeNodeCost() {
			ptn = tn
			tn = tn.left
			continue
		} else if tn.data.GetTreeNodeCost() < in.GetTreeNodeCost() {
			ptn = tn
			tn = tn.right
			continue
		} else if tn.data.GetTreeNodeCost() == in.GetTreeNodeCost() {
			break
		}
	}

	if tn == nil {
		return
	}

	/* If the left subtree is valid, then find the right most node in the
	 * left subtree and replace the node
	 */
	if tn.left != nil {
		rtn := tn.left
		for rtn.right != nil {
			ptn = rtn
			rtn = rtn.right
		}

		tn.data = rtn.data
		if rtn == tn.left {
			tn.left = rtn.left
		} else {
			ptn.right = rtn.left
		}
	} else if tn.right != nil {
		/* If the right subtree is valid, then find the left most node in the
		 * right subtree and replace the node
		 */
		rtn := tn.right
		for rtn.left != nil {
			ptn = rtn
			rtn = rtn.left
		}

		tn.data = rtn.data
		if rtn == tn.right {
			tn.right = rtn.right
		} else {
			ptn.left = rtn.right
		}
	} else {
		if ptn == nil {
			t.root = ptn
		} else if ptn.right == tn {
			/* we are removing a leaf node, just mark the parent child pointer to nil */
			ptn.right = nil
		} else if ptn.left == tn {
			ptn.left = nil
		}
	}
	t.count--
}

func (t *Tree) bstInsert(in TreeNodeData) {
	var tn *bstNode
	newn := new(bstNode)
	newn.left = nil
	newn.right = nil
	newn.data = in

	if t.root != nil {
		tn = t.root.(*bstNode)
	}
	for tn != nil {
		if tn.data.GetTreeNodeCost() == in.GetTreeNodeCost() {
			panic(errors.New("Duplicate Key"))
			return
		}

		if tn.data.GetTreeNodeCost() < in.GetTreeNodeCost() {
			if tn.right != nil {

				tn = tn.right
				continue
			} else {
				tn.right = newn
				t.count++
				return
			}
		} else {
			if tn.left != nil {
				tn = tn.left
				continue
			} else {
				tn.left = newn
				t.count++
				return
			}
		}
	}
	t.root = newn
	t.count++
}

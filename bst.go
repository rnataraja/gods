package gods

type bstNode struct {
	data  TreeNodeData
	left  *bstNode
	right *bstNode
}

func (n bstNode) treeNodeType() string {
	return "Binary Search Tree Node"
}


func (t *Tree) bstDelete(in TreeNodeData) {
	newn := new(bstNode)
	newn.data = in

	var ptn *bstNode

	tn := t.root.(* bstNode)
	for tn != nil {
		ptn = tn
		if tn.data.GetTreeNodeCost() < in.GetTreeNodeCost() {
			tn = tn.left
			continue
		} else if tn.data.GetTreeNodeCost() > in.GetTreeNodeCost() {
			tn = tn.right
			continue
		} else if tn.data.GetTreeNodeCost() == in.GetTreeNodeCost() {
			break
		}
	}

	if (tn == nil) {
		return
	}

    /* If the left subtree is valid, then find the right most node in the
     * left subtree and replace the node
     */
	if tn.left != nil {
		ptn = nil
		rtn := tn.left
		for rtn.right != nil {
			ptn = rtn
			rtn = rtn.right
		}
		if ptn != nil {
			ptn.right = nil
		}
		tn.data = rtn.data
	} else if tn.right != nil {
	/* If the right subtree is valid, then find the left most node in the
	 * right subtree and replace the node
	 */
		rtn := tn.right
		ptn = nil
		for rtn.left != nil {
			ptn = rtn
			rtn = rtn.left
		}
		if ptn != nil {
			ptn.left = nil
		}
		tn.data = rtn.data
	} else {
		/* we are removing a leaf node, just mark the parent child pointer to nil */
		if ptn.right == tn {
			ptn.right = nil 
		} else if ptn.left == tn {
			ptn.left = nil
		}
	}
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
		if tn.data.GetTreeNodeCost() < in.GetTreeNodeCost() {
			if tn.left != nil {
				tn = tn.left
				continue
			} else {
				tn.left = newn
				t.count++
				return
			}
		} else {
			if tn.right != nil {
				tn = tn.right
				continue
			} else {
				tn.right = newn
				t.count++
				return
			}
		}
	}
	t.root = newn
	t.count++
}
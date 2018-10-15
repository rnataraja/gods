package gods

type bstBranch struct {
	data  *TreeNodeData
	left  *simpleBranch
	right *simpleBranch
}

func (n *bstBranch) treeBranchType() string {
	return "Simple Branch"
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

func (t *Tree) Insert(tn *TreeNode) {
	switch t.treeType {
	case UnBalancedTreetype:
		t.bstInsert(tn)
	case AvlTreeType:
		t.avlInsert(tn)
	case RedBlackTreetype:
		t.redBlackInsert(tn)
	}
}

func (t *Tree) bstInsert(in TreeNode) {
	newn := new(bstBranch)
	newn.data = in

	tn := t.root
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

type avlBranch struct {
	balance uint8
	data    *TreeNodeData
	left    *avlBranch
	right   *avlBranch
}

func (n *avlBranch) treeBranchType() string {
	return "AVL branch"
}

/* Right Right Rotation
       (10)                   (5)0

    (5)     (*)    ==>   (1)1       (10)0

  (1)  (r)            (p)0       (r)0    (*)0

(p)
*/
func (t *Tree) rightRotate(pivot *avlBranch) *avlBranch {
	newchild := pivot.left
	temp := newchild.right
	newchild.right = pivot
	pivot.left = temp
	newchild.right.balance = 0
	newchild.left.balance = 0
	newchild.balance = 0
	return newchild
}

/* left left Rotation
      (1)                             (5)0

   (*)     (5)          ==>      (1)1        (10)0

         (l)    (10)          (*)    (l)0  (p)0

               (p)
*/
func (t *Tree) leftRotate(pivot *avlBranch) *avlBranch {
	newchild := pivot.right
	temp = newchild.left
	newchild.left = pivot
	pivot.right = temp
	newchild.left.balance = 0
	newchild.right.balance = 0
	newchild.balance = 0
	return newchild
}

func (t *Tree) avlTreeBalance(parent, pivot *avlBranch) {
	switch pivot.balance {
	case 2:
		switch pivot.left.balance {
		case 1:
			newchild := t.rightRotate(pivot)
		case -1:

			/* Left Right Rotation
						     (10)                   (5)0

						  (1)     (*)    ==>   (1)1       (10)0

					   (p)    (5)            (p)0       (r)0    (*)0

			                (l)
			*/
			newchild := t.leftRotate(pivot.left)
			pivot.left = newchild
			newchild = t.rightRotate(pivot)
		}
	case -2:
		switch pivot.right.balance {
		case -1:
			newchild := t.leftRotate(pivot)
		case 1:
			newchild := t.rightRotate(pivot.right)
			pivot.right = newchild
			newchild = t.leftRotate(pivot)
		}
	}
	if parent.right == pivot {
		parent.right = newchild
	} else {
		parent.left.balance = 0
	}
	pivot.left = nil
	pivot.right = nil
}

func (t *Tree) avlInsertHelper(root, newn *avlBranch) {

	if newn.GetTreeNodeCost() < n.GetTreeNodeCost() {
		if root.left != nil {
			if t.avlInsertHelper(root.left, newn) {
				if root.left.balance != 0 {
					t.avlTreeBalance(root, root.left)
				}
				return true
			}
		} else {
			root.left = newn
			root.balance++
			switch root.balance {
			case 0:
				return true
			case 1:
				return false
			case 2:
				avlTreeBalance(root)
				return true
			}
		}
	} else {
		if root.right != nil {
			if t.avlInsertHelper(root.right, newn) {
				if root.right.balance != 0 {
					t.avlTreeBalance(root, root.right)
				}
				return true
			}
		} else {
			root.right = newn
			root.balance--
			switch root.balance {
			case 0:
				return true
			case -1:
				return false
			case -2:
				return true
			}
		}
	}
}

func (t *Tree) avlInsert(in TreeNodeData) {

	newn := new(avlBranch)
	newn.data = in

	if t.root == nil {
		t.root = newn
		return
	}
	t.avlInsertHelper(t.root, newn)

}

func avlTreeDelete(in TreeNodeData) {

}

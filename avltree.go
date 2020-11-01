/********************************* AVL TREE FUNCTIONS *********************************/
package gods


type avlNode struct {
	balance int8
	data    TreeNodeData
	left    *avlNode
	right   *avlNode
}

func (n avlNode) treeNodeType() string {
	return "AVL branch"
}

/* Right Right Rotation
       (10)                   (5)0

    (5)     (*)    ==>   (1)1       (10)0

  (1)  (r)            (p)0       (r)0    (*)0

(p)
*/
func (t *Tree) rightRotate(pivot *avlNode) *avlNode {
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
func (t Tree) leftRotate(pivot *avlNode) *avlNode {
	newchild := pivot.right
	temp := newchild.left
	newchild.left = pivot
	pivot.right = temp
	newchild.left.balance = 0
	newchild.right.balance = 0
	newchild.balance = 0
	return newchild
}

func (t Tree) avlTreeBalance(parent, pivot *avlNode) {
	var newchild *avlNode
	switch pivot.balance {
	case 2:
		switch pivot.left.balance {
		case 1:
			newchild = t.rightRotate(pivot)
		case -1:

			/* Left Right Rotation
						     (10)                   (5)0

						  (1)     (*)    ==>   (1)1       (10)0

					   (p)    (5)            (p)0       (r)0    (*)0

			                (l)
			*/
			newchild = t.leftRotate(pivot.left)
			pivot.left = newchild
			newchild = t.rightRotate(pivot)
		}
	case -2:
		switch pivot.right.balance {
		case -1:
			newchild = t.leftRotate(pivot)
		case 1:
			newchild = t.rightRotate(pivot.right)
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

func (t Tree) avlInsertHelper(root, newn *avlNode) bool {

	if newn.data.GetTreeNodeCost() == root.data.GetTreeNodeCost() {
		return false
	}

	if newn.data.GetTreeNodeCost() < root.data.GetTreeNodeCost() {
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
				return true
			}
		}
	}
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

	return false
}

func (t Tree) avlInsert(in TreeNodeData) {

	newn := avlNode{}
	newn.data = in

	if t.root == nil {
		t.root = newn
		return
	}
	t.avlInsertHelper(&newn, &newn)
}

func avlTreeDelete(in TreeNodeData) {

}
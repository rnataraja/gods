/********************************* AVL TREE FUNCTIONS *********************************/
package gods

import (
	"fmt"
)

const (
	zerobal     int8 = 0
	onebal      int8 = 1
	minusonebal int8 = -1
	twobal      int8 = 2
	minustwobal int8 = -2
)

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

		        a(2)                        b
		       / \                        /   \
		   (1)b   g                      c     a
		     / \           ===>         / \   / \
 (0, 1, -1) c    f                     d   e f   g
   		   / \
		  d   e

*/
func rightRotate(pivot *avlNode) *avlNode {

	fmt.Printf("RR Tree\n")

	var a, b, c, f, g *avlNode

	a = pivot
	b = a.left
	c = b.left

	f = b.right
	g = a.right

	b.left = c
	b.right = a

	a.left = f
	a.right = g

	if c == nil {
		b.balance = minusonebal
		a.balance = 0
		return b
	}

	/* Re assign balance of a */
	if f == nil && g == nil {
		a.balance = 0
	} else if f != nil {
		a.balance = onebal
	} else if g != nil {
		a.balance = minusonebal
	} else {
		a.balance = zerobal
	}

	if c.balance == zerobal && a.balance == zerobal {
		b.balance = zerobal
	}

	if c.balance != zerobal && a.balance != zerobal {
		b.balance = zerobal
	}

	if c.balance == zerobal && a.balance != zerobal {
		b.balance = minusonebal
	}

	if c.balance != zerobal && a.balance == zerobal {
		b.balance = onebal
	}

	return b
}

/* left left Rotation
		        a(2)                        b
		       / \                        /   \
		      g   b(1)                   a     c
		         /  \       ===>        / \   / \
                f   c(0, 1, -1)        g  f  d   e
   		           / \
		          d   e


*/
func leftRotate(pivot *avlNode) *avlNode {
	fmt.Printf("LL Balance\n")

	var a, b, c, f, g *avlNode

	a = pivot
	b = a.right
	c = b.right

	f = b.left

	g = a.left

	b.left = a
	b.right = c

	a.left = g
	a.right = f

	if c == nil {
		b.balance = onebal
		a.balance = 0
		return b
	}

	/* Re assign balance of a */
	if f == nil && g == nil {
		a.balance = 0
	} else if f != nil {
		a.balance = onebal
	} else if g != nil {
		a.balance = minusonebal
	} else {
		a.balance = zerobal
	}

	if c.balance == zerobal && a.balance == zerobal {
		b.balance = zerobal
	}

	if c.balance != zerobal && a.balance != zerobal {
		b.balance = zerobal
	}

	if c.balance == zerobal && a.balance != zerobal {
		b.balance = minusonebal
	}

	if c.balance != zerobal && a.balance == zerobal {
		b.balance = onebal
	}

	return b
}

/*

          a                                         c
        /   \                                    /     \
      b       g                                 b       a
    /   \                   =>                /   \    / \
   f      c                                  f     d  e   g
        /   \
       d     e
*/

func leftRightRotate(pivot *avlNode) *avlNode {

	fmt.Printf("LR Balance\n")

	var a, b, c, d, e *avlNode

	a = pivot
	b = pivot.left
	c = b.right
	d = c.left
	e = c.right

	c.right = a
	c.left = b

	a.left = e
	b.right = d

	/* Re assign balance of b */
	if b.left == nil && b.right == nil {
		b.balance = 0
	} else if b.left != nil {
		b.balance = onebal
	} else if b.right != nil {
		b.balance = minusonebal
	} else {
		b.balance = zerobal
	}

	/* Re assign balance of a */
	if a.right == nil && a.left == nil {
		b.balance = 0
	} else if a.left != nil {
		b.balance = onebal
	} else if a.right != nil {
		b.balance = minusonebal
	} else {
		b.balance = zerobal
	}

	if b.balance == zerobal && a.balance == zerobal {
		b.balance = zerobal
	}

	if b.balance != zerobal && a.balance != zerobal {
		b.balance = zerobal
	}

	if b.balance == zerobal && a.balance != zerobal {
		b.balance = minusonebal
	}

	if b.balance != zerobal && a.balance == zerobal {
		b.balance = onebal
	}

	return c
}

/*

       a                                         c
     /   \                                    /     \
   g       b                                  a       b
         /   \                  =>          /   \    / \
       c       f                           g     d  e    f
     /   \
    d     e
*/

func rightLeftRotate(pivot *avlNode) *avlNode {

	fmt.Printf("RL Balance\n")

	var a, b, c, d, e *avlNode

	a = pivot
	b = pivot.right
	c = b.left
	d = c.left
	e = c.right

	c.right = b
	c.left = a

	a.right = d

	b.left = e

	/* Re assign balance of b */
	if b.left == nil && b.right == nil {
		b.balance = 0
	} else if b.left != nil {
		b.balance = onebal
	} else if b.right != nil {
		b.balance = minusonebal
	} else {
		b.balance = zerobal
	}

	/* Re assign balance of a */
	if a.right == nil && a.left == nil {
		b.balance = 0
	} else if a.left != nil {
		b.balance = onebal
	} else if a.right != nil {
		b.balance = minusonebal
	} else {
		b.balance = zerobal
	}

	if b.balance == zerobal && a.balance == zerobal {
		b.balance = zerobal
	}

	if b.balance != zerobal && a.balance != zerobal {
		b.balance = zerobal
	}

	if b.balance == zerobal && a.balance != zerobal {
		b.balance = minusonebal
	}

	if b.balance != zerobal && a.balance == zerobal {
		b.balance = onebal
	}

	return c
}

func avlTreeBalance(pivot *avlNode) *avlNode {
	switch pivot.balance {
	case 2:
		switch pivot.left.balance {
		case 1:
			return rightRotate(pivot)
		case -1:
			return leftRightRotate(pivot)
		}
	case -2:
		switch pivot.right.balance {
		case -1:
			return leftRotate(pivot)
		case 1:
			return rightLeftRotate(pivot)
		}
	}
	panic("Internal Balancing error")
	return nil
}

func avlInsertHelper(root, newn *avlNode) (bool, *avlNode) {

	if newn.data.GetTreeNodeCost() == root.data.GetTreeNodeCost() {
		panic("Duplicate Key")
		return false, nil
	}

	if newn.data.GetTreeNodeCost() < root.data.GetTreeNodeCost() {
		if root.left != nil {
			b, r := avlInsertHelper(root.left, newn)
			if b {
				root.balance++
				fmt.Printf("Bal %d\n", root.balance)
			} else {
				if r != nil {
					root.left = r
				} else {
					return false, nil
				}
			}
		} else {
			root.left = newn
			root.balance++
			fmt.Printf("Bal %d\n", root.balance)
		}

	} else {
		if root.right != nil {
			b, r := avlInsertHelper(root.right, newn)
			if b {
				root.balance--
				fmt.Printf("Bal %d\n", root.balance)
			} else {
				if r != nil {
					root.right = r
				} else {
					return false, nil
				}
			}
		} else {
			root.right = newn
			root.balance--
			fmt.Printf("Bal %d\n", root.balance)
		}
	}

	switch root.balance {
	case zerobal:
		return false, nil
	case twobal, minustwobal:
		newroot := avlTreeBalance(root)
		return false, newroot
	case onebal, minusonebal:
		return true, nil
	}

	/* we cant get here */
	return false, nil
}

func (t *Tree) avlInsert(in TreeNodeData) {

	newn := new(avlNode)
	newn.data = in

	if t.root == nil {
		t.root = newn
		return
	}
	_, r := avlInsertHelper(t.root.(*avlNode), newn)
	if r != nil {
		t.root = r
	}
}

func avlTreeDelete(in TreeNodeData) {

}

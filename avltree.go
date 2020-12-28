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
	lh    int8
	rh    int8
	data  TreeNodeData
	left  *avlNode
	right *avlNode
}

func (n *avlNode) debugInfo() string {
	return fmt.Sprintf("LH %d RH %d, Cost %d", n.lh, n.rh, n.data.GetTreeNodeCost())
}

func (n avlNode) treeNodeType() string {
	return "AVL branch"
}

func (n *avlNode) balance() int8 {
	return n.lh - n.rh
}

func nodeHeight(n *avlNode) int8 {
	if n.lh > n.rh {
		return n.lh
	}

	return n.rh
}

func inheritBalance(p *avlNode) {
	var lh, rh int8
	p.lh = int8(0)
	p.rh = int8(0)

	if p.left != nil {
		lh = nodeHeight(p.left)
		p.lh = lh + 1
	}
	if p.right != nil {
		rh = nodeHeight(p.right)
		p.rh = rh + 1
	}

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

	var a, b, c, f, g *avlNode

	fmt.Println(" RR ")

	a = pivot
	b = a.left
	c = b.left

	f = b.right
	g = a.right

	b.left = c
	b.right = a

	a.left = f
	a.right = g
	inheritBalance(a)
	inheritBalance(b)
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

	var a, b, c, f, g *avlNode

	fmt.Println(" LL ")

	a = pivot
	b = a.right
	c = b.right

	f = b.left

	g = a.left

	b.left = a
	b.right = c

	a.left = g
	a.right = f

	inheritBalance(a)
	inheritBalance(b)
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

	var a, b, c, d, e *avlNode

	fmt.Println(" LR ")

	a = pivot
	b = pivot.left
	c = b.right
	d = c.left
	e = c.right

	c.right = a
	c.left = b

	a.left = e
	b.right = d

	inheritBalance(a)
	inheritBalance(b)
	inheritBalance(c)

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

	var a, b, c, d, e *avlNode
	fmt.Println(" RL ")

	a = pivot
	b = pivot.right
	c = b.left
	d = c.left
	e = c.right

	c.right = b
	c.left = a

	a.right = d
	b.left = e

	inheritBalance(a)
	inheritBalance(b)
	inheritBalance(c)

	return c
}

func avlTreeBalance(pivot *avlNode) *avlNode {
	fmt.Printf("Balancing at %d ", pivot.data.GetTreeNodeCost())
	switch pivot.balance() {
	case twobal:
		switch pivot.left.balance() {
		case onebal:
			return rightRotate(pivot)
		case minusonebal:
			return leftRightRotate(pivot)
		}
	case minustwobal:
		switch pivot.right.balance() {
		case minusonebal:
			return leftRotate(pivot)
		case onebal:
			return rightLeftRotate(pivot)
		}
	default:
		panic("Unknown balance value to balance AVL tree")
	}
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
				root.lh++
			} else {
				if r != nil {
					root.left = r
				}
				return false, nil
			}
		} else {
			root.left = newn
			root.lh++
		}
	} else {
		if root.right != nil {
			b, r := avlInsertHelper(root.right, newn)
			if b {
				root.rh++
			} else {
				if r != nil {
					root.right = r
				}
				return false, nil
			}
		} else {
			root.right = newn
			root.rh++
		}
	}

	switch root.balance() {
	case zerobal:
		//	fmt.Printf("Balance of node %d became zero\n ", root.data.GetTreeNodeCost())
		return false, nil
	case twobal, minustwobal:
		newroot := avlTreeBalance(root)
		return false, newroot
	case onebal, minusonebal:
		return true, nil
	}

	panic("Internal AVL Tree Error")
	/* we cant get here */
	return false, nil
}

func (t *Tree) avlInsert(in TreeNodeData) {

	newn := new(avlNode)
	newn.data = in
	t.count++

	if t.root == nil {
		t.root = newn
		return
	}
	_, r := avlInsertHelper(t.root.(*avlNode), newn)
	if r != nil {
		t.root = r
	} else {
		switch t.root.(*avlNode).balance() {
		case twobal, minustwobal:
			newroot := avlTreeBalance(t.root.(*avlNode))
			t.root = newroot
		}
	}
	//fmt.Printf("Root LH: %d RH: %d\n", t.root.(*avlNode).lh, t.root.(*avlNode).rh)
}

/* Following two functions find the successor or a predecessor of a given binary tree node
 * It will also store the nodes along the path into the given stack
 */
func stackToPredecessor(tn *avlNode, stk Stack) *avlNode {
	if tn.left == nil {
		return nil
	}
	st := tn.left
	stk.Push(st)

	for st.right != nil {
		st = st.right
		stk.Push(st)
	}
	return st
}

func stackToSuccessor(tn *avlNode, stk Stack) *avlNode {
	if tn.right == nil {
		return nil
	}

	st := tn.right
	stk.Push(st)

	for st.left != nil {
		st = st.left
		stk.Push(st)
	}
	return st
}

func (t *Tree) avlDelete(in TreeNodeData) {

	var victim *avlNode
	var newroot *avlNode

	stk := NewStack(0)

	tn := t.root.(*avlNode)
	for tn != nil {
		stk.Push(tn)
		if tn.data.GetTreeNodeCost() > in.GetTreeNodeCost() {
			tn = tn.left
			continue
		} else if tn.data.GetTreeNodeCost() < in.GetTreeNodeCost() {
			tn = tn.right
			continue
		} else if tn.data.GetTreeNodeCost() == in.GetTreeNodeCost() {
			break
		}
	}

	if tn == nil {
		/* Cannot find the node, so return */
		return
	}

	t.count--

	switch tn.balance() {
	case zerobal, onebal:
		/* Left heavy, so replace with predecessor */
		victim = stackToPredecessor(tn, stk)
	case minusonebal:
		/* Right heavy, so replace with successor */
		victim = stackToSuccessor(tn, stk)
	}
	if victim != nil {
		tn.data = victim.data
	} else {
		/* There is no victim meaning, this is a leaf node */
		victim = tn
	}

	/* Pop away the last node, this is actually the victim itself  */
	prevst := stk.Pop()
	if stk.Peek() == nil {
		/* This must be a single node tree */
		t.root = nil
		return
	}

	for e := stk.Pop(); e != nil && nil != e.(*avlNode); e = stk.Pop() {
		st := e.(*avlNode)
		if st.right == prevst {
			fmt.Printf("Right Subtree . ")
			if prevst == victim {
				fmt.Printf("Victim %v ", victim.right)
				st.right = victim.right
			}
			if newroot != nil {
				st.right = newroot
				inheritBalance(st)
				fmt.Printf("New subtree right\n")
			}
			st.rh--
		}
		if st.left == prevst {
			fmt.Printf("Left Subtree . ")
			if prevst == victim {
				fmt.Printf("Victim .. ")
				st.left = victim.left
			}
			if newroot != nil {
				st.left = newroot
				inheritBalance(st)
				fmt.Printf("New subtree left\n")
			}
			st.lh--
		}
		prevst = st
		newroot = nil

		switch st.balance() {
		case minusonebal, onebal:
			fmt.Printf("No further climb\n")
			/* This is a deletion and not an addition, so we do not need to worry about the transitions
			 * of balance from 0 -> -1 or 0 -> +1
			 * The parents height has balance has not chaged
			 */
			return
		case minustwobal, twobal:
			fmt.Printf("Needs balancing at %d\n", st.data.GetTreeNodeCost())
			newroot = avlTreeBalance(st)

		case zerobal:
			/* The tree became balanced, that means the parent height factor has changed
			 * Now traverse up and alter the factor of the parent
			 */
		}
	}
	if newroot != nil {
		t.root = newroot
		fmt.Printf("New Root is %d\n", newroot.data.GetTreeNodeCost())
	}
}

/********************************* AVL TREE FUNCTIONS *********************************/
package tree

import (
	"fmt"
	"github.com/rnataraja/gods/common"
)

/*
If there are n nodes in AVL tree, smallest possible height of AVL tree is floor(log2n).
If there are n nodes in AVL tree, tallest possible height of AVL tree could be 1.44*log2n.

Follownig Source : https://www.quora.com/What-is-the-maximum-height-of-an-AVL-tree-with-P-nodes
Max Nodes in an AVL tree is log (sqrt(5).N)
                               phi

  phi = (1 + sqrt(5))/2

The question is most easily answered by going in the other direction first:
What is the fewest number of nodes you need to make an AVL tree of height k? That’s surprisingly easy.
Let the answer be A(k).
Then one child sub-tree must have height k-1, and the other one can have height no less than k-2,
so to minimize the nodes in the subtrees, we should have one child be A(k-1) and the other be A(k-2).
Adding in the one node of the root, we get A(k) = A(k-1) + A(k-2) + 1, with base cases A(0) = 1; A(1) = 2.
Letting B(k) = A(k) + 1 and substituting, we get B(k) = B(k-1) + B(k-2), i.e. the Fibonacci series (shifted by
three positions). Consequently, A(k) = F(k-3) - 1. Using Binet’s formula for F(k), then solving
for P (and ignoring a couple of small constants), we get essentially the formula above. (Keep track of the “-1” and
the shift for a more accurate formula.)
*/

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

	x := p.lh - p.rh
	if x > twobal || x < minustwobal {
		panic("Bad Balance Inherit")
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

	a = pivot
	b = a.left
	c = b.left

	f = b.right
	g = a.right

	b.left = c
	b.right = a

	a.left = f
	a.right = g
	inheritBalance(c)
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

	a = pivot
	b = a.right
	c = b.right

	f = b.left

	g = a.left

	b.left = a
	b.right = c

	a.left = g
	a.right = f

	inheritBalance(c)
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
	switch pivot.balance() {
	case twobal:
		switch pivot.left.balance() {
		case onebal:
			return rightRotate(pivot)
		case minusonebal:
			return leftRightRotate(pivot)
		default:
			panic("Unknown balance value to balance AVL tree")
		}
	case minustwobal:
		switch pivot.right.balance() {
		case minusonebal:
			return leftRotate(pivot)
		case onebal:
			return rightLeftRotate(pivot)
		default:
			panic("Unknown balance value to balance AVL tree")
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
}

/* Following two functions find the successor or a predecessor of a given binary tree node
 * It will also store the nodes along the path into the given stack
 */
func stackToPredecessor(tn *avlNode, stk common.Stack) *avlNode {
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

func stackToSuccessor(tn *avlNode, stk common.Stack) *avlNode {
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

func avlTreeDeleteReBalance(pivot *avlNode) *avlNode {
	switch {
	case pivot.balance() >= twobal:
		switch pivot.left.balance() {
		case zerobal, onebal:
			return rightRotate(pivot)
		case minusonebal:
			return leftRightRotate(pivot)
		default:
			panic("Unknown balance value to balance AVL tree")
		}
	case pivot.balance() <= -twobal:
		switch pivot.right.balance() {
		case zerobal, minusonebal:
			return leftRotate(pivot)
		case onebal:
			return rightLeftRotate(pivot)
		default:
			panic("Unknown balance value to balance AVL tree")
		}
	default:
		panic("Unknown balance value to balance AVL tree")
	}
	return nil
}

func (t *Tree) avlDelete(in TreeNodeData) {

	var victim *avlNode
	var newroot *avlNode

	stk := common.NewStack(0)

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
		if victim.left != nil && victim.right != nil {
			panic("Victim is invalid, has both left and right children\n")
		}
		/* We found a victim, copy the data from the victim into the node that is getting deleted */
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
			if newroot != nil {
				st.right = newroot
			}
			if prevst == victim {
				if victim.left != nil {
					st.right = victim.left
				} else {
					st.right = victim.right
				}
			}
		}

		if st.left == prevst {
			if newroot != nil {
				st.left = newroot
			}
			if prevst == victim {
				if victim.left != nil {
					st.left = victim.left
				} else {
					st.left = victim.right
				}
			}
		}

		inheritBalance(st)
		prevst = st
		newroot = nil

		switch st.balance() {
		case minusonebal, onebal:
			/* This is a deletion and not an addition, so we do not need to worry about the transitions
			 * of balance from 0 -> -1 or 0 -> +1
			 * The parents height has balance has not chaged
			 */
			return
		case minustwobal, twobal:
			newroot = avlTreeDeleteReBalance(st)
		case zerobal:
			/* The tree became balanced, that means the parent height factor has changed
			 * Now traverse up and alter the factor of the parent
			 */
		}

	}
	if newroot != nil {
		t.root = newroot
	}
}

// Package trees holds part 8: binary trees, their traversals, and the
// binary search tree.
package trees

import "math"

// Node is one node of a binary tree.
type Node struct {
	Val         int
	Left, Right *Node
}

// Insert adds v to the binary search tree and returns the root. Smaller
// values go left, bigger ones right; a value already there is ignored.
func Insert(root *Node, v int) *Node {
	n := &Node{Val: v}
	if root == nil {
		return n
	}
	cur := root
	for {
		switch {
		case v < cur.Val:
			if cur.Left == nil {
				cur.Left = n
				return root
			}
			cur = cur.Left
		case v > cur.Val:
			if cur.Right == nil {
				cur.Right = n
				return root
			}
			cur = cur.Right
		default:
			return root
		}
	}
}

// Contains says whether v is in the binary search tree.
func Contains(root *Node, v int) bool {
	for cur := root; cur != nil; {
		switch {
		case v < cur.Val:
			cur = cur.Left
		case v > cur.Val:
			cur = cur.Right
		default:
			return true
		}
	}
	return false
}

// InOrder lists the values left subtree first, then the node, then the
// right subtree. For a binary search tree that's sorted order.
func InOrder(root *Node) []int {
	out := []int{}
	var walk func(n *Node)
	walk = func(n *Node) {
		if n == nil {
			return
		}
		walk(n.Left)
		out = append(out, n.Val)
		walk(n.Right)
	}
	walk(root)
	return out
}

// LevelOrder lists the values level by level, using a queue.
func LevelOrder(root *Node) [][]int {
	out := [][]int{}
	if root == nil {
		return out
	}
	queue := []*Node{root}
	for len(queue) > 0 {
		level := []int{}
		next := []*Node{}
		for _, n := range queue {
			level = append(level, n.Val)
			if n.Left != nil {
				next = append(next, n.Left)
			}
			if n.Right != nil {
				next = append(next, n.Right)
			}
		}
		out = append(out, level)
		queue = next
	}
	return out
}

// Depth is the number of nodes on the longest path from the root down.
func Depth(root *Node) int {
	if root == nil {
		return 0
	}
	return 1 + max(Depth(root.Left), Depth(root.Right))
}

// IsBST says whether every node is bigger than everything in its left
// subtree and smaller than everything in its right subtree.
func IsBST(root *Node) bool {
	var check func(n *Node, lo, hi int) bool
	check = func(n *Node, lo, hi int) bool {
		if n == nil {
			return true
		}
		if n.Val <= lo || n.Val >= hi {
			return false
		}
		return check(n.Left, lo, n.Val) && check(n.Right, n.Val, hi)
	}
	return check(root, math.MinInt, math.MaxInt)
}

// IsBSTChildren only compares each node with its own children. It looks
// right and isn't: a grandchild can be on the wrong side.
func IsBSTChildren(root *Node) bool {
	if root == nil {
		return true
	}
	if root.Left != nil && root.Left.Val >= root.Val {
		return false
	}
	if root.Right != nil && root.Right.Val <= root.Val {
		return false
	}
	return IsBSTChildren(root.Left) && IsBSTChildren(root.Right)
}

// Command trace runs the examples of part 8 and prints every step. It
// panics if a result differs from the real code.
package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"trees"
)

func insert(root *trees.Node, v int) *trees.Node {
	n := &trees.Node{Val: v}
	if root == nil {
		fmt.Printf("| %d | – | the tree is empty: %d is the root |\n", v, v)
		return n
	}
	path := []string{}
	cur := root
	for {
		path = append(path, fmt.Sprint(cur.Val))
		if v < cur.Val {
			if cur.Left == nil {
				cur.Left = n
				fmt.Printf("| %d | %s | left of %d |\n", v, strings.Join(path, " → "), cur.Val)
				return root
			}
			cur = cur.Left
		} else {
			if cur.Right == nil {
				cur.Right = n
				fmt.Printf("| %d | %s | right of %d |\n", v, strings.Join(path, " → "), cur.Val)
				return root
			}
			cur = cur.Right
		}
	}
}

func bound(v int) string {
	switch v {
	case math.MinInt:
		return "−∞"
	case math.MaxInt:
		return "+∞"
	}
	return fmt.Sprint(v)
}

func check(n *trees.Node, lo, hi int) bool {
	if n == nil {
		return true
	}
	ok := n.Val > lo && n.Val < hi
	verdict := "inside: ok"
	if !ok {
		verdict = "outside: not a search tree"
	}
	fmt.Printf("| %d | %s | %s | %s |\n", n.Val, bound(lo), bound(hi), verdict)
	if !ok {
		return false
	}
	return check(n.Left, lo, n.Val) && check(n.Right, n.Val, hi)
}

func main() {
	vals := []int{50, 30, 70, 20, 40, 60, 80, 35}
	fmt.Printf("\nInsert %v\n\n", vals)
	fmt.Println("| Value | Path | Placed |")
	fmt.Println("|---|---|---|")
	var root, real *trees.Node
	for _, v := range vals {
		root = insert(root, v)
		real = trees.Insert(real, v)
	}
	in := trees.InOrder(root)
	lv := trees.LevelOrder(root)
	fmt.Printf("\nin-order: %v\nlevels: %v\ndepth: %d\n", in, lv, trees.Depth(root))

	bad := &trees.Node{Val: 50, Left: &trees.Node{Val: 30, Right: &trees.Node{Val: 60}}}
	fmt.Println("\nChecking 50 → left 30 → right 60 with bounds:")
	fmt.Println()
	fmt.Println("| Node | Must be above | Must be below | Verdict |")
	fmt.Println("|---|---|---|---|")
	ok := check(bad, math.MinInt, math.MaxInt)
	fmt.Printf("\nchildren-only check says %v, bounds check says %v\n", trees.IsBSTChildren(bad), ok)

	if !slices.Equal(in, trees.InOrder(real)) ||
		!slices.EqualFunc(lv, trees.LevelOrder(real), slices.Equal) ||
		ok != trees.IsBST(bad) {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}

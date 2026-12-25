// Command trace runs the examples of part 4 and prints every step as a
// markdown table. It panics if a table ends somewhere the real code
// doesn't.
package main

import (
	"fmt"
	"lists"
	"slices"
	"strings"
)

func show(n *lists.Node) string {
	if n == nil {
		return "nil"
	}
	parts := []string{}
	for ; n != nil; n = n.Next {
		parts = append(parts, fmt.Sprint(n.Val))
	}
	return strings.Join(parts, " → ")
}

// showUpTo prints from n up to and including last.
func showUpTo(n, last *lists.Node) string {
	parts := []string{}
	for ; n != nil; n = n.Next {
		parts = append(parts, fmt.Sprint(n.Val))
		if n == last {
			break
		}
	}
	return strings.Join(parts, " → ")
}

func val(n *lists.Node) string {
	if n == nil {
		return "nil"
	}
	return fmt.Sprint(n.Val)
}

func reverse(head *lists.Node) *lists.Node {
	fmt.Printf("\nReverse %s\n\n", show(head))
	fmt.Println("| Step | cur | next | Reversed so far (prev) | Still to do |")
	fmt.Println("|---|---|---|---|---|")
	var prev *lists.Node
	cur := head
	step := 1
	for cur != nil {
		next := cur.Next
		cur.Next = prev
		prev, cur = cur, next
		fmt.Printf("| %d | %s | %s | %s | %s |\n", step, val(prev), val(next), show(prev), show(cur))
		step++
	}
	return prev
}

func middle(head *lists.Node) *lists.Node {
	fmt.Printf("\nMiddle of %s\n\n", show(head))
	fmt.Println("| Step | slow | fast |")
	fmt.Println("|---|---|---|")
	slow, fast := head, head
	fmt.Printf("| start | %s | %s |\n", val(slow), val(fast))
	step := 1
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		fmt.Printf("| %d | %s | %s |\n", step, val(slow), val(fast))
		step++
	}
	return slow
}

func cycle(head *lists.Node) bool {
	fmt.Println("\nCycle: 1 → 2 → 3 → 4 → 5 → back to 3")
	fmt.Println()
	fmt.Println("| Step | slow | fast | Same node? |")
	fmt.Println("|---|---|---|---|")
	slow, fast := head, head
	step := 1
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		same := "no"
		if slow == fast {
			same = "yes: there is a cycle"
		}
		fmt.Printf("| %d | %s | %s | %s |\n", step, val(slow), val(fast), same)
		if slow == fast {
			return true
		}
		step++
	}
	return false
}

func merge(a, b *lists.Node) *lists.Node {
	fmt.Printf("\nMerge %s and %s\n\n", show(a), show(b))
	fmt.Println("| Compare | Take | Merged so far |")
	fmt.Println("|---|---|---|")
	dummy := &lists.Node{}
	tail := dummy
	for a != nil && b != nil {
		cmp := fmt.Sprintf("%d vs %d", a.Val, b.Val)
		if a.Val <= b.Val {
			tail.Next, a = a, a.Next
		} else {
			tail.Next, b = b, b.Next
		}
		tail = tail.Next
		fmt.Printf("| %s | %d | %s |\n", cmp, tail.Val, showUpTo(dummy.Next, tail))
	}
	if a != nil {
		tail.Next = a
	} else {
		tail.Next = b
	}
	fmt.Printf("| one list is empty | the rest | %s |\n", show(dummy.Next))
	return dummy.Next
}

func main() {
	r := reverse(lists.FromSlice([]int{1, 2, 3, 4}))
	m5 := middle(lists.FromSlice([]int{1, 2, 3, 4, 5}))
	m6 := middle(lists.FromSlice([]int{1, 2, 3, 4, 5, 6}))
	c := lists.FromSlice([]int{1, 2, 3, 4, 5})
	third := c.Next.Next
	last := third.Next.Next
	last.Next = third
	cy := cycle(c)
	mg := merge(lists.FromSlice([]int{1, 4, 6}), lists.FromSlice([]int{2, 3, 7}))

	ok := slices.Equal(lists.ToSlice(r), []int{4, 3, 2, 1}) &&
		slices.Equal(lists.ToSlice(lists.Reverse(lists.FromSlice([]int{1, 2, 3, 4}))), []int{4, 3, 2, 1}) &&
		m5.Val == lists.Middle(lists.FromSlice([]int{1, 2, 3, 4, 5})).Val &&
		m6.Val == lists.Middle(lists.FromSlice([]int{1, 2, 3, 4, 5, 6})).Val &&
		cy == lists.HasCycle(c) && cy &&
		slices.Equal(lists.ToSlice(mg), lists.ToSlice(lists.Merge(lists.FromSlice([]int{1, 4, 6}), lists.FromSlice([]int{2, 3, 7}))))
	if !ok {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}

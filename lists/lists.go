// Package lists holds part 4: a singly linked list, where each node only
// knows the next one, and the pointer tricks that work on it.
package lists

// Node is one item of the list.
type Node struct {
	Val  int
	Next *Node
}

// FromSlice builds a list with the values in order.
func FromSlice(vals []int) *Node {
	var head *Node
	for i := len(vals) - 1; i >= 0; i-- {
		head = &Node{Val: vals[i], Next: head}
	}
	return head
}

// ToSlice reads a list without a cycle into a slice.
func ToSlice(head *Node) []int {
	out := []int{}
	for n := head; n != nil; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

// Reverse turns the list around in place and returns the new head.
func Reverse(head *Node) *Node {
	var prev *Node
	cur := head
	for cur != nil {
		next := cur.Next // remember the rest before we cut it off
		cur.Next = prev  // point backwards
		prev, cur = cur, next
	}
	return prev
}

// Middle returns the middle node; of two middles, the second.
func Middle(head *Node) *Node {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	return slow
}

// HasCycle says whether following Next ever comes back to a node
// (Floyd: a fast runner laps a slow one on a circular track).
func HasCycle(head *Node) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

// HasCycleSet remembers every node it has visited.
func HasCycleSet(head *Node) bool {
	seen := map[*Node]bool{}
	for n := head; n != nil; n = n.Next {
		if seen[n] {
			return true
		}
		seen[n] = true
	}
	return false
}

// Merge joins two sorted lists into one sorted list, reusing the nodes.
func Merge(a, b *Node) *Node {
	dummy := &Node{} // a fake first node saves special cases
	tail := dummy
	for a != nil && b != nil {
		if a.Val <= b.Val {
			tail.Next, a = a, a.Next
		} else {
			tail.Next, b = b, b.Next
		}
		tail = tail.Next
	}
	if a != nil {
		tail.Next = a
	} else {
		tail.Next = b
	}
	return dummy.Next
}

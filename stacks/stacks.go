// Package stacks holds part 3: problems where the last thing in is the
// first one you need (a stack), or the first thing in is (a queue).
package stacks

// Balanced says whether every bracket in s is closed by the right kind,
// in the right order. Other characters are ignored.
func Balanced(s string) bool {
	pairs := map[byte]byte{')': '(', ']': '[', '}': '{'}
	stack := []byte{}
	for i := range len(s) {
		c := s[i]
		switch c {
		case '(', '[', '{':
			stack = append(stack, c)
		case ')', ']', '}':
			if len(stack) == 0 || stack[len(stack)-1] != pairs[c] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

// BalancedBrute removes innermost pairs "()", "[]", "{}" until nothing
// changes.
func BalancedBrute(s string) bool {
	b := []byte{}
	for i := range len(s) {
		switch s[i] {
		case '(', ')', '[', ']', '{', '}':
			b = append(b, s[i])
		}
	}
	for {
		changed := false
		for i := 0; i+1 < len(b); i++ {
			p := string(b[i : i+2])
			if p == "()" || p == "[]" || p == "{}" {
				b = append(b[:i], b[i+2:]...)
				changed = true
				break
			}
		}
		if !changed {
			return len(b) == 0
		}
	}
}

// WarmerIn says, for each day, how many days until a warmer one (0 if
// none). The stack holds the days still waiting, coldest on top.
func WarmerIn(temps []int) []int {
	wait := make([]int, len(temps))
	stack := []int{} // positions of days without a warmer day yet
	for i, t := range temps {
		for len(stack) > 0 && temps[stack[len(stack)-1]] < t {
			day := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			wait[day] = i - day
		}
		stack = append(stack, i)
	}
	return wait
}

// WarmerInBrute looks ahead from every day.
func WarmerInBrute(temps []int) []int {
	wait := make([]int, len(temps))
	for i := range temps {
		for j := i + 1; j < len(temps); j++ {
			if temps[j] > temps[i] {
				wait[i] = j - i
				break
			}
		}
	}
	return wait
}

// Queue is first in, first out, built from two stacks: new items go on
// in, and out is refilled from in, reversed, only when it's empty.
type Queue struct {
	in, out []int
}

func (q *Queue) Push(v int) { q.in = append(q.in, v) }

func (q *Queue) Len() int { return len(q.in) + len(q.out) }

// Pop removes the oldest item. It panics on an empty queue.
func (q *Queue) Pop() int {
	if len(q.out) == 0 {
		for len(q.in) > 0 {
			n := len(q.in) - 1
			q.out = append(q.out, q.in[n])
			q.in = q.in[:n]
		}
	}
	n := len(q.out) - 1
	v := q.out[n]
	q.out = q.out[:n]
	return v
}

// SlowQueue removes from the front by moving everything else forward.
type SlowQueue struct{ items []int }

func (q *SlowQueue) Push(v int) { q.items = append(q.items, v) }

func (q *SlowQueue) Pop() int {
	v := q.items[0]
	copy(q.items, q.items[1:])
	q.items = q.items[:len(q.items)-1]
	return v
}

// Recent counts the calls in the last window milliseconds, including
// the one at time t. Times never go down.
type Recent struct {
	window int
	times  Queue
}

func NewRecent(window int) *Recent { return &Recent{window: window} }

// Hit records a call at time t and returns how many fall in the window.
func (r *Recent) Hit(t int) int {
	r.times.Push(t)
	for r.peek() < t-r.window {
		r.times.Pop()
	}
	return r.times.Len()
}

func (r *Recent) peek() int {
	if len(r.times.out) == 0 {
		v := r.times.Pop() // refills out; put the value back on top
		r.times.out = append(r.times.out, v)
	}
	return r.times.out[len(r.times.out)-1]
}

// RecentBrute keeps every call and counts the window each time.
type RecentBrute struct {
	window int
	times  []int
}

func (r *RecentBrute) Hit(t int) int {
	r.times = append(r.times, t)
	n := 0
	for _, x := range r.times {
		if x >= t-r.window {
			n++
		}
	}
	return n
}

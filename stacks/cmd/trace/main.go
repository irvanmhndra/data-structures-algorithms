// Command trace runs the examples of part 3 and prints every step as a
// markdown table. It panics if a table ends somewhere the real code
// doesn't.
package main

import (
	"fmt"
	"slices"
	"stacks"
	"strings"
)

func showBytes(b []byte) string {
	if len(b) == 0 {
		return "(empty)"
	}
	return strings.Join(strings.Split(string(b), ""), " ")
}

func balanced(s string) bool {
	fmt.Printf("\nBalanced %q\n\n", s)
	fmt.Println("| Char | So | Stack after |")
	fmt.Println("|---|---|---|")
	pairs := map[byte]byte{')': '(', ']': '[', '}': '{'}
	stack := []byte{}
	for i := range len(s) {
		c := s[i]
		switch c {
		case '(', '[', '{':
			stack = append(stack, c)
			fmt.Printf("| %c | opens: push | %s |\n", c, showBytes(stack))
		default:
			if len(stack) == 0 || stack[len(stack)-1] != pairs[c] {
				top := "nothing"
				if len(stack) > 0 {
					top = string(stack[len(stack)-1])
				}
				fmt.Printf("| %c | top is %s: not balanced | %s |\n", c, top, showBytes(stack))
				return false
			}
			stack = stack[:len(stack)-1]
			fmt.Printf("| %c | matches the top: pop | %s |\n", c, showBytes(stack))
		}
	}
	fmt.Printf("| end | stack empty: balanced | |\n")
	return len(stack) == 0
}

func warmer(temps []int) []int {
	fmt.Printf("\nWarmer in %v\n\n", temps)
	fmt.Println("| Day | Temp | Days that found their answer | Waiting after (day: temp) |")
	fmt.Println("|---|---|---|---|")
	wait := make([]int, len(temps))
	stack := []int{}
	for i, t := range temps {
		found := []string{}
		for len(stack) > 0 && temps[stack[len(stack)-1]] < t {
			day := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			wait[day] = i - day
			found = append(found, fmt.Sprintf("day %d waits %d", day, i-day))
		}
		stack = append(stack, i)
		w := []string{}
		for _, d := range stack {
			w = append(w, fmt.Sprintf("%d: %d", d, temps[d]))
		}
		f := strings.Join(found, ", ")
		if f == "" {
			f = "–"
		}
		fmt.Printf("| %d | %d | %s | %s |\n", i, t, f, strings.Join(w, ", "))
	}
	return wait
}

func main() {
	a := balanced("{[()]}")
	b := balanced("([)]")
	temps := []int{30, 28, 27, 29, 32, 31}
	w := warmer(temps)
	fmt.Println("\nanswer:", w)

	var q stacks.Queue
	fmt.Println("\nQueue with two stacks")
	fmt.Println()
	fmt.Println("| Step | in | out | Got |")
	fmt.Println("|---|---|---|---|")
	ops := []string{"push 1", "push 2", "push 3", "pop", "push 4", "pop", "pop", "pop"}
	got := []int{}
	for _, op := range ops {
		g := ""
		if op == "pop" {
			v := q.Pop()
			got = append(got, v)
			g = fmt.Sprint(v)
		} else {
			var v int
			fmt.Sscanf(op, "push %d", &v)
			q.Push(v)
		}
		fmt.Printf("| %s | %s | %s | %s |\n", op, fmt.Sprint(stacks.In(&q)), fmt.Sprint(stacks.Out(&q)), g)
	}

	r := stacks.NewRecent(3000)
	fmt.Println("\nRecent calls, window 3000 ms")
	fmt.Println()
	fmt.Println("| Call at | Dropped | Count |")
	fmt.Println("|---|---|---|")
	prev := 0
	for _, t := range []int{100, 1500, 3000, 3100, 4600, 7000} {
		c := r.Hit(t)
		fmt.Printf("| %d | %d older than %d | %d |\n", t, prev+1-c, t-3000, c)
		prev = c
	}

	ok := a && !b && slices.Equal(w, stacks.WarmerIn(temps)) &&
		slices.Equal(w, stacks.WarmerInBrute(temps)) &&
		a == stacks.Balanced("{[()]}") && b == stacks.Balanced("([)]") &&
		slices.Equal(got, []int{1, 2, 3, 4})
	if !ok {
		panic("a table doesn't match the real code")
	}
	fmt.Println("\nall tables match the real code")
}

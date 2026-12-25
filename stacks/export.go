package stacks

// In and Out show the two stacks of a queue, for the trace program.
func In(q *Queue) []int  { return q.in }
func Out(q *Queue) []int { return q.out }

package unionfind

// Parents returns a copy of the parent array, for the trace program.
func (d *DSU) Parents() []int { return append([]int(nil), d.parent...) }

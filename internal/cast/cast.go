package cast

// Ints converts values to ints. Elements that are not ints are skipped,
// leaving the zero value in place, so mixed-type input never panics.
func Ints(vals []any) []int {
	out := make([]int, len(vals))
	for i, v := range vals {
		if n, ok := v.(int); ok {
			out[i] = n
		}
	}
	return out
}

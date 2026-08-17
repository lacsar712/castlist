package cast

// Ints converts values to ints; non-ints become 0.
func Ints(vals []any) []int {
	out := make([]int, len(vals))
	for i, v := range vals {
		if n, ok := v.(int); ok {
			out[i] = n
		}
	}
	return out
}

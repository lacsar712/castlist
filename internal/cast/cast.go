package cast

// Ints converts values to ints.
func Ints(vals []any) []int {
	out := make([]int, len(vals))
	for i, v := range vals {
		out[i] = v.(int)
	}
	return out
}

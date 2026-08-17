package cast_test

import (
	"testing"

	"example.com/castlist/internal/cast"
)

// TestIntsRegression covers the mixed-type safe-skip contract beyond the
// single existing case in cast_test.go: non-int elements must yield the int
// zero value instead of panicking, and the slice length is preserved.
func TestIntsRegression(t *testing.T) {
	cases := []struct {
		name string
		in   []any
		want []int
	}{
		{"empty", []any{}, []int{}},
		{"all ints", []any{1, 2, 3}, []int{1, 2, 3}},
		{"string in middle", []any{1, "x", 3}, []int{1, 0, 3}},
		{"leading non-int", []any{"x", 2, 3}, []int{0, 2, 3}},
		{"trailing non-int", []any{1, 2, "x"}, []int{1, 2, 0}},
		{"all non-int", []any{"a", 1.5, nil, true}, []int{0, 0, 0, 0}},
		{"negative and zero", []any{0, -7, "skip", 42}, []int{0, -7, 0, 42}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := cast.Ints(c.in)
			if len(got) != len(c.want) {
				t.Fatalf("len mismatch: got %d (%#v), want %d (%#v)", len(got), got, len(c.want), c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Fatalf("idx %d: got %#v, want %#v (full got=%#v)", i, got[i], c.want[i], got)
				}
			}
		})
	}
}

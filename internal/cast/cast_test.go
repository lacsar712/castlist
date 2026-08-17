package cast_test

import (
	"testing"
	"example.com/castlist/internal/cast"
)

func TestMixed(t *testing.T) {
	got := cast.Ints([]any{1, "x", 3})
	if len(got) != 3 || got[0] != 1 || got[1] != 0 || got[2] != 3 {
		t.Fatalf("got %#v", got)
	}
}

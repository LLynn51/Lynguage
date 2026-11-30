package golden_test

import "testing"

func TestUnionFindTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"wrong size", `make_union_find(2.0)`, "expected int"},
		{"wrong index", `make_union_find(1).find(false)`, "expected int"},
		{"union arity", `make_union_find(1).union(0)`, "expects 2 arguments"},
		{"const mutation", "const values = make_union_find(2)\nvalues.union(0,1)", "mutable method"},
	})
}

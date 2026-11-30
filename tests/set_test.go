package golden_test

import "testing"

func TestSetTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"slice element", `let values = make_set<Slice<int>>()`, "constraint"},
		{"wrong element", `make_set<int>().add("bad")`, "expected int"},
		{"wrong union", `make_set<int>().union(make_set<str>())`, "expected Set<int>"},
		{"const mutation", "const values = make_set<int>()\nvalues.clear()", "mutable method"},
	})
}

package golden_test

import "testing"

func TestOrderedMapTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"bool key", `let values = make_ordered_map<bool,int>()`, "constraint"},
		{"wrong bound", `make_ordered_map<int,str>().lower_bound("bad")`, "expected int"},
		{"wrong range", `make_ordered_map<int,str>().range(0,false)`, "expected int"},
		{"const mutation", "const values = make_ordered_map<int,int>()\nvalues.remove(1)", "mutable method"},
	})
}

package golden_test

import "testing"

func TestOrderedSetTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"bool element", `let values = make_ordered_set<bool>()`, "constraint"},
		{"wrong operand", `make_ordered_set<int>().intersection(make_set<int>())`, "expected OrderedSet<int>"},
		{"wrong bound", `make_ordered_set<str>().upper_bound(1)`, "expected str"},
		{"const mutation", "const values = make_ordered_set<int>()\nvalues.add(1)", "mutable method"},
	})
}

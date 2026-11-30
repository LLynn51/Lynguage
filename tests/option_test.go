package golden_test

import "testing"

func TestOptionTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"void element", `let value = None<void>()`, "void"},
		{"missing inference", `let value = None()`, "cannot infer type argument"},
		{"default type", `Some(1).unwrap_or("bad")`, "expected int"},
		{"invalid state query", `Some(1).is_ok()`, "has no method"},
		{"not sized", `len(None<int>())`, "requires a string"},
	})
}

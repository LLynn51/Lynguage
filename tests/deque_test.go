package golden_test

import "testing"

func TestDequeTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"missing inference", `let values = make_deque()`, "cannot infer type argument"},
		{"wrong element", `make_deque<int>().push_back(false)`, "expected int"},
		{"pop arity", `make_deque<int>().pop_front(0)`, "expects 0 arguments"},
		{"const mutation", "const values = make_deque<int>()\nvalues.push_front(1)", "mutable method"},
	})
}

package golden_test

import "testing"

func TestPriorityQueueTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"wrong priority", `make_min_priority_queue<int>().push(1,2.0)`, "expected int"},
		{"wrong payload", `make_max_priority_queue<str>().push(1,0)`, "expected str"},
		{"missing priority", `make_min_priority_queue<int>().push(1)`, "expects 2 arguments"},
		{"const mutation", "const values = make_min_priority_queue<int>()\nvalues.pop()", "mutable method"},
	})
}

package golden_test

import "testing"

func TestResultTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"default type", `Ok<int,str>(1).unwrap_or(false)`, "expected int"},
		{"void error", `let value = Ok<int,void>(1)`, "void"},
		{"wrong state query", `is_some(Ok<int,str>(1))`, "is not available"},
		{"wrong extraction arity", `Err<int,str>("x").unwrap_err(1)`, "expects 0 arguments"},
	})
}

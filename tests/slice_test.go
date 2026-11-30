package golden_test

import "testing"

func TestSliceFunctionTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"unordered sort", `sort(make_slice<bool>(0,0))`, "constraint"},
		{"aggregate equality", `contains(make_slice<Slice<int>>(0,0),make_slice<int>(0,0))`, "constraint"},
		{"wrong index", `insert(make_slice<int>(0,0),true,1)`, "expected int"},
		{"wrong callback result", "def predicate(v: int) -> int { return v }\nfilter(make_slice<int>(0,0),predicate)", "callback"},
		{"builtin callback", `map(make_slice<int>(0,0),println)`, "callback"},
		{"variable callback", "let predicate = 1\nmap(make_slice<int>(0,0),predicate)", "callback"},
	})
}

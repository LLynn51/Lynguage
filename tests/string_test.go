package golden_test

import "testing"

func TestStringFunctionTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"wrong input", `byte_len(1)`, "expected str"},
		{"wrong join element", `join(make_slice<int>(0,0),",")`, "expected Slice<str>"},
		{"wrong substring bound", `substring("cat",true,1)`, "expected int"},
		{"wrong parse argument", `parse_float(1)`, "expected str"},
	})
}

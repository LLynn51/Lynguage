package golden_test

import "testing"

func TestEntryTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"readonly key", "let entry = make_slice<Entry<int,str>>(1,1)[0]\nentry.key = 2", "read-only"},
		{"readonly value", "let entry = make_slice<Entry<int,str>>(1,1)[0]\nentry.value = \"bad\"", "read-only"},
		{"type arity", `let value = make_slice<Entry<int>>(1,1)`, "expects 2 type arguments"},
		{"unknown field", `make_slice<Entry<int,str>>(1,1)[0].missing`, "has no member"},
	})
}

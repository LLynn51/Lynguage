package golden_test

import "testing"

func TestBitSetTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"wrong size", `make_bitset(true)`, "expected int"},
		{"wrong index", `make_bitset(1).test("bad")`, "expected int"},
		{"wrong operand", `make_bitset(1).union(make_set<int>())`, "expected BitSet"},
		{"const mutation", "const values = make_bitset(1)\nvalues.set(0)", "mutable method"},
	})
}

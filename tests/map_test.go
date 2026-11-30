package golden_test

import "testing"

func TestMapTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"float key", `let values = make_map<float,int>()`, "constraint"},
		{"wrong value", `make_map<str,int>().set("a",false)`, "expected int"},
		{"wrong key", `make_map<str,int>().get(1)`, "expected str"},
		{"const mutation", "const values = make_map<int,int>()\nvalues.set(1,2)", "mutable method"},
		{"generic constraint", "def create<K>() -> Map<K,int> { return make_map<K,int>() }\nlet values = create<float>()", "constraint"},
	})
}

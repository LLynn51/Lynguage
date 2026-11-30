package golden_test

import "testing"

func TestTrieTypeErrors(t *testing.T) {
	assertRejectedPrograms(t, []rejectedProgram{
		{"wrong key", `make_trie<int>().get(1)`, "expected str"},
		{"wrong value", `make_trie<int>().set("key",false)`, "expected int"},
		{"wrong prefix", `make_trie<int>().keys_with_prefix(1)`, "expected str"},
		{"const mutation", "const values = make_trie<int>()\nvalues.set(\"key\",1)", "mutable method"},
	})
}

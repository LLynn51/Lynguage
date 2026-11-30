package checker_test

import "testing"

func TestCollectionTypeErrors(t *testing.T) {
	checkErrors(t, []invalidProgram{
		{name: "callback type", source: "def wrong(v: bool) -> int { return 1 }\nmap(make_slice<int>(0,0), wrong)", message: "callback", line: 2},
		{name: "callback return", source: "def wrong(v: int) -> int { return v }\nfilter(make_slice<int>(0,0), wrong)", message: "callback", line: 2},
		{name: "callback shadow", source: "def f(v: int) -> int { return v }\nlet value = 2\nmap(make_slice<int>(0,0), value)", message: "callback", line: 3},
		{name: "map key", source: `let m = make_map<float,int>()`, message: "constraint", line: 1},
		{name: "set key", source: `let s = make_set<Slice<int>>()`, message: "constraint", line: 1},
		{name: "ordered key", source: `let m = make_ordered_map<bool,int>()`, message: "constraint", line: 1},
		{name: "wrong value", source: "let m = make_map<str,int>()\nm.set(\"a\", true)", message: "expected int", line: 2},
		{name: "wrong lookup", source: "let m = make_map<str,int>()\nm.get(1)", message: "expected str", line: 2},
		{name: "option void", source: `let n = None<void>()`, message: "void", line: 1},
		{name: "const mutation", source: "const m = make_map<int,int>()\nm.set(1,2)", message: "mutable method", line: 2},
		{name: "entry immutable", source: "let m = make_map<int,int>()\nm.set(1,2)\nlet e = m.entries()[0]\ne.value = 3", message: "read-only", line: 4},
		{name: "wrong priority", source: "let q = make_min_priority_queue<int>()\nq.push(1, 2.0)", message: "expected int", line: 2},
		{name: "sort bool", source: `sort(make_slice<bool>(0,0))`, message: "constraint", line: 1},
		{name: "length result", source: `println(len(Ok<int,str>(1)))`, message: "requires", line: 1},
		{name: "generic key", source: "def bad<K>() -> Map<K,int> { return make_map<K,int>() }\nlet m = bad<float>()", message: "constraint", line: 2},
		{name: "generic sort", source: "def sorted<T>(s: Slice<T>) -> void { sort(s) }\nsorted(make_slice<bool>(0,0))", message: "constraint", line: 2},
	})
}

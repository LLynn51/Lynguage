// Package stdlib defines the public built-in API shared by the checker and backends.
package stdlib

import (
	_ "embed"
	"sort"
	"strings"
)

// Spec uses language type names; Class constrains the named generic parameters.
type Spec struct {
	Types, Params []string
	Result        string
	Class         map[string]string
	Mutable       bool
}

var Types = map[string]int{
	"Option": 1, "Entry": 2, "Map": 2, "Set": 1, "Deque": 1,
	"PriorityQueue": 1, "OrderedMap": 2, "OrderedSet": 1,
	"BitSet": 0, "UnionFind": 0, "Trie": 1,
}

func spec(types string, params string, result string) Spec {
	s := Spec{Result: result}
	if types != "" {
		s.Types = strings.Split(types, ",")
	}
	if params != "" {
		s.Params = strings.Split(params, ";")
	}
	return s
}
func constrained(s Spec, param, class string) Spec {
	s.Class = map[string]string{param: class}
	return s
}

var Functions = func() map[string]Spec {
	m := map[string]Spec{
		"map":     spec("T,U", "Slice<T>;Callback<T,U>", "Slice<U>"),
		"filter":  spec("T", "Slice<T>;Callback<T,bool>", "Slice<T>"),
		"reduce":  spec("T,A", "Slice<T>;A;Callback<A,T,A>", "A"),
		"sort_by": spec("T", "Slice<T>;Callback<T,T,bool>", "void"),
		"Some":    spec("T", "T", "Option<T>"), "None": spec("T", "", "Option<T>"),
		"make_map": spec("K,V", "", "Map<K,V>"), "make_set": spec("T", "", "Set<T>"),
		"make_ordered_map": spec("K,V", "", "OrderedMap<K,V>"), "make_ordered_set": spec("T", "", "OrderedSet<T>"),
		"make_deque":              spec("T", "", "Deque<T>"),
		"make_min_priority_queue": spec("T", "", "PriorityQueue<T>"),
		"make_max_priority_queue": spec("T", "", "PriorityQueue<T>"),
		"make_bitset":             spec("", "int", "BitSet"), "make_union_find": spec("", "int", "UnionFind"),
		"make_trie": spec("V", "", "Trie<V>"),
		"slice":     spec("T", "Slice<T>;int;int", "Slice<T>"),
		"clone":     spec("T", "Slice<T>", "Slice<T>"), "extend": spec("T", "Slice<T>;Slice<T>", "Slice<T>"),
		"insert": spec("T", "Slice<T>;int;T", "Slice<T>"), "remove_at": spec("T", "Slice<T>;int", "Slice<T>"),
		"pop": spec("T", "Slice<T>", "Slice<T>"), "reverse": spec("T", "Slice<T>", "void"),
		"sort":          constrained(spec("T", "Slice<T>", "void"), "T", "ordered"),
		"contains":      constrained(spec("T", "Slice<T>;T", "bool"), "T", "equality"),
		"index_of":      constrained(spec("T", "Slice<T>;T", "Option<int>"), "T", "equality"),
		"binary_search": constrained(spec("T", "Slice<T>;T", "Option<int>"), "T", "ordered"),
		"min":           constrained(spec("T", "Slice<T>", "Option<T>"), "T", "ordered"),
		"max":           constrained(spec("T", "Slice<T>", "Option<T>"), "T", "ordered"),
		"byte_len":      spec("", "str", "int"), "char_len": spec("", "str", "int"),
		"substring": spec("", "str;int;int", "str"), "split": spec("", "str;str", "Slice<str>"),
		"join": spec("", "Slice<str>;str", "str"), "trim": spec("", "str", "str"),
		"replace": spec("", "str;str;str", "str"), "starts_with": spec("", "str;str", "bool"),
		"ends_with": spec("", "str;str", "bool"), "to_str": spec("T", "T", "str"),
		"parse_int": spec("", "str", "Result<int,str>"), "parse_float": spec("", "str", "Result<float,str>"),
	}
	return m
}()

// Methods returns signatures in terms of receiver type arguments, in positional order.
func Methods(kind string) map[string]Spec {
	m := map[string]Spec{}
	add := func(name, params, result string, mutable bool) {
		s := spec("", params, result)
		s.Mutable = mutable
		m[name] = s
	}
	if kind == "Option" {
		add("is_some", "", "bool", false)
		add("is_none", "", "bool", false)
		add("unwrap", "", "T", false)
		add("unwrap_or", "T", "T", false)
		return m
	}
	if kind == "Result" {
		add("is_ok", "", "bool", false)
		add("is_err", "", "bool", false)
		add("unwrap", "", "T", false)
		add("unwrap_err", "", "E", false)
		add("unwrap_or", "T", "T", false)
		return m
	}
	if kind == "Map" || kind == "OrderedMap" || kind == "Trie" {
		key := "K"
		if kind == "Trie" {
			key = "str"
		}
		add("set", key+";V", "void", true)
		add("get", key, "Option<V>", false)
		add("contains", key, "bool", false)
		add("remove", key, "Option<V>", true)
		add("keys", "", "Slice<"+key+">", false)
		add("values", "", "Slice<V>", false)
		add("entries", "", "Slice<Entry<"+key+",V>>", false)
	}
	if kind == "Set" || kind == "OrderedSet" || kind == "BitSet" {
		t := "T"
		if kind == "BitSet" {
			t = "int"
		}
		add("contains", t, "bool", false)
		add("to_slice", "", "Slice<"+t+">", false)
		add("union", kind+typeSuffix(kind), kind+typeSuffix(kind), false)
		add("intersection", kind+typeSuffix(kind), kind+typeSuffix(kind), false)
		add("difference", kind+typeSuffix(kind), kind+typeSuffix(kind), false)
		if kind != "BitSet" {
			add("add", t, "bool", true)
			add("remove", t, "bool", true)
		}
	}
	if kind == "OrderedMap" || kind == "OrderedSet" {
		t, r := "K", "Entry<K,V>"
		if kind == "OrderedSet" {
			t, r = "T", "T"
		}
		add("first", "", "Option<"+r+">", false)
		add("last", "", "Option<"+r+">", false)
		add("lower_bound", t, "Option<"+r+">", false)
		add("upper_bound", t, "Option<"+r+">", false)
		add("range", t+";"+t, "Slice<"+r+">", false)
	}
	if kind == "Deque" {
		add("push_front", "T", "void", true)
		add("push_back", "T", "void", true)
		for _, n := range []string{"pop_front", "pop_back", "front", "back"} {
			add(n, "", "Option<T>", strings.HasPrefix(n, "pop"))
		}
		add("to_slice", "", "Slice<T>", false)
	}
	if kind == "PriorityQueue" {
		add("push", "T;int", "void", true)
		add("peek", "", "Option<T>", false)
		add("pop", "", "Option<T>", true)
	}
	if kind == "BitSet" {
		add("set", "int", "void", true)
		add("reset", "int", "void", true)
		add("test", "int", "bool", false)
		add("count", "", "int", false)
	}
	if kind == "UnionFind" {
		add("find", "int", "int", false)
		add("union", "int;int", "bool", true)
		add("connected", "int;int", "bool", false)
		add("component_size", "int", "int", false)
	}
	if kind == "Trie" {
		add("starts_with", "str", "bool", false)
		add("keys_with_prefix", "str", "Slice<str>", false)
	}
	if _, ok := Types[kind]; ok && kind != "Entry" && kind != "UnionFind" {
		add("clear", "", "void", true)
	}
	return m
}
func typeSuffix(kind string) string {
	if kind == "BitSet" {
		return ""
	}
	return "<T>"
}

// Dynamic functions select their signature from the first argument's type.
var Dynamic = map[string]bool{"len": true, "is_empty": true, "is_some": true, "is_none": true, "is_ok": true, "is_err": true, "unwrap": true, "unwrap_err": true, "unwrap_or": true}

var callNames, callIDs = func() ([]string, map[string]int) {
	names := []string{"Entry.key", "Entry.value"}
	for n := range Functions {
		names = append(names, n)
	}
	for n := range Dynamic {
		names = append(names, n)
	}
	for k := range Types {
		for n := range Methods(k) {
			names = append(names, k+"."+n)
		}
	}
	for n := range Methods("Result") {
		names = append(names, "Result."+n)
	}
	sort.Strings(names)
	ids := map[string]int{}
	for i, n := range names {
		ids[n] = 1000 + i
	}
	return names, ids
}()

func ID(name string) int { return callIDs[name] }
func Name(id int) string {
	if id < 1000 || id-1000 >= len(callNames) {
		return ""
	}
	return callNames[id-1000]
}
func IsFunction(name string) bool { _, ok := Functions[name]; return ok || Dynamic[name] }

//go:embed runtime.go
var runtimeSource string

// Source is embedded into standalone generated Go; algorithms have one implementation.
func Source() string { _, code, _ := strings.Cut(runtimeSource, "// Runtime begins.\n"); return code }

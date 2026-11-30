package stdlib

import (
	"fmt"
	"math"
	"math/bits"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Runtime begins.

// StdSequence preserves each backend's slice headers and shared storage.
type StdSequence interface {
	StdLen() int
	StdCap() int
	StdAt(int) any
	StdSet(int, any)
	StdSlice(int, int) any
	StdAppend(any) (any, error)
	StdNew([]any) any
}
type StdResult interface{ StdResult() (bool, any, any) }
type StdCallable func([]any) (any, error)
type StdOption struct {
	Present bool
	Value   any
}
type StdEntry struct{ Key, Value any }
type StdList []any
type StdOutcome struct {
	OK    bool
	Value any
}

type stdMapEntry struct {
	StdEntry
	live bool
}
type stdHeapItem struct {
	value    any
	priority int64
	serial   uint64
}
type stdTree struct {
	key, value  any
	left, right *stdTree
	height      int
}
type stdTrie struct {
	children map[rune]*stdTrie
	present  bool
	value    any
}

// StdCollection is a shared reference. Only fields belonging to Kind are used.
type StdCollection struct {
	Kind           string
	index          map[any]int
	order          []stdMapEntry
	root           *stdTree
	count          int
	queue          []any
	head           int
	heap           []stdHeapItem
	serial         uint64
	maxHeap        bool
	words          []uint64
	size           int
	parents, sizes []int
	trie           *stdTrie
}

func stdSome(v any) StdOption           { return StdOption{Present: true, Value: v} }
func stdNew(kind string) *StdCollection { return &StdCollection{Kind: kind} }
func stdSize(n int64) (int, error) {
	if n < 0 || uint64(n) > uint64(int(^uint(0)>>1))/16 {
		return 0, fmt.Errorf("invalid collection size %d", n)
	}
	return int(n), nil
}
func stdRange(lo, hi int64, n int) error {
	if lo < 0 || hi < lo || hi > int64(n) {
		return fmt.Errorf("invalid range [%d, %d) for length %d", lo, hi, n)
	}
	return nil
}
func stdIndex(i int64, n int) error {
	if i < 0 || i >= int64(n) {
		return fmt.Errorf("index %d out of range for length %d", i, n)
	}
	return nil
}
func stdCompare(a, b any) int {
	switch x := a.(type) {
	case int64:
		y := b.(int64)
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	case int32:
		y := b.(int32)
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	case float64:
		y := b.(float64)
		if math.IsNaN(x) {
			if math.IsNaN(y) {
				return 0
			}
			return -1
		}
		if math.IsNaN(y) {
			return 1
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	case float32:
		y := b.(float32)
		if math.IsNaN(float64(x)) {
			if math.IsNaN(float64(y)) {
				return 0
			}
			return -1
		}
		if math.IsNaN(float64(y)) {
			return 1
		}
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	case string:
		return strings.Compare(x, b.(string))
	default:
		panic("invalid ordered type")
	}
	return 0
}
func stdEqual(a, b any) bool { return a == b }

func stdHeight(n *stdTree) int {
	if n == nil {
		return 0
	}
	return n.height
}
func stdFix(n *stdTree) { n.height = 1 + max(stdHeight(n.left), stdHeight(n.right)) }
func stdRotateLeft(n *stdTree) *stdTree {
	r := n.right
	n.right = r.left
	r.left = n
	stdFix(n)
	stdFix(r)
	return r
}
func stdRotateRight(n *stdTree) *stdTree {
	l := n.left
	n.left = l.right
	l.right = n
	stdFix(n)
	stdFix(l)
	return l
}
func stdBalance(n *stdTree) *stdTree {
	if n == nil {
		return nil
	}
	stdFix(n)
	if stdHeight(n.left)-stdHeight(n.right) > 1 {
		if stdHeight(n.left.left) < stdHeight(n.left.right) {
			n.left = stdRotateLeft(n.left)
		}
		return stdRotateRight(n)
	}
	if stdHeight(n.right)-stdHeight(n.left) > 1 {
		if stdHeight(n.right.right) < stdHeight(n.right.left) {
			n.right = stdRotateRight(n.right)
		}
		return stdRotateLeft(n)
	}
	return n
}
func stdTreeSet(n *stdTree, k, v any) *stdTree {
	if n == nil {
		return &stdTree{key: k, value: v, height: 1}
	}
	c := stdCompare(k, n.key)
	if c < 0 {
		n.left = stdTreeSet(n.left, k, v)
	} else if c > 0 {
		n.right = stdTreeSet(n.right, k, v)
	} else {
		n.value = v
	}
	return stdBalance(n)
}
func stdTreeGet(n *stdTree, k any) *stdTree {
	for n != nil {
		c := stdCompare(k, n.key)
		if c == 0 {
			return n
		}
		if c < 0 {
			n = n.left
		} else {
			n = n.right
		}
	}
	return nil
}
func stdTreeRemove(n *stdTree, k any) *stdTree {
	if n == nil {
		return nil
	}
	c := stdCompare(k, n.key)
	if c < 0 {
		n.left = stdTreeRemove(n.left, k)
	} else if c > 0 {
		n.right = stdTreeRemove(n.right, k)
	} else {
		if n.left == nil {
			return n.right
		}
		if n.right == nil {
			return n.left
		}
		s := n.right
		for s.left != nil {
			s = s.left
		}
		n.key, n.value = s.key, s.value
		n.right = stdTreeRemove(n.right, s.key)
	}
	return stdBalance(n)
}
func stdTreeWalk(n *stdTree, visit func(any, any)) {
	if n == nil {
		return
	}
	stdTreeWalk(n.left, visit)
	visit(n.key, n.value)
	stdTreeWalk(n.right, visit)
}
func stdTreeRange(n *stdTree, lo, hi any, visit func(any, any)) {
	if n == nil {
		return
	}
	a, b := stdCompare(n.key, lo), stdCompare(n.key, hi)
	if a > 0 {
		stdTreeRange(n.left, lo, hi, visit)
	}
	if a >= 0 && b < 0 {
		visit(n.key, n.value)
	}
	if b < 0 {
		stdTreeRange(n.right, lo, hi, visit)
	}
}
func (c *StdCollection) ordered() bool { return c.Kind == "OrderedMap" || c.Kind == "OrderedSet" }
func (c *StdCollection) lookup(k any) StdOption {
	if c.ordered() {
		if n := stdTreeGet(c.root, k); n != nil {
			return stdSome(n.value)
		}
		return StdOption{}
	}
	if i, ok := c.index[k]; ok {
		return stdSome(c.order[i].Value)
	}
	return StdOption{}
}
func (c *StdCollection) put(k, v any) bool {
	exists := c.lookup(k).Present
	if c.ordered() {
		c.root = stdTreeSet(c.root, k, v)
	} else {
		if c.index == nil {
			c.index = map[any]int{}
		}
		if i, ok := c.index[k]; ok {
			c.order[i].Value = v
		} else {
			c.index[k] = len(c.order)
			c.order = append(c.order, stdMapEntry{StdEntry: StdEntry{k, v}, live: true})
		}
	}
	if !exists {
		c.count++
	}
	return !exists
}
func (c *StdCollection) erase(k any) StdOption {
	v := c.lookup(k)
	if !v.Present {
		return v
	}
	c.count--
	if c.ordered() {
		c.root = stdTreeRemove(c.root, k)
	} else {
		i := c.index[k]
		delete(c.index, k)
		c.order[i] = stdMapEntry{}
		// Compact tombstones so repeated insert/remove does not retain unbounded storage.
		if len(c.order) > 64 && len(c.order) > 2*c.count {
			old := c.order
			c.order = nil
			c.index = map[any]int{}
			for _, e := range old {
				if e.live {
					c.index[e.Key] = len(c.order)
					c.order = append(c.order, e)
				}
			}
		}
	}
	return v
}
func (c *StdCollection) each(visit func(any, any)) {
	if c.ordered() {
		stdTreeWalk(c.root, visit)
		return
	}
	for _, e := range c.order {
		if e.live {
			visit(e.Key, e.Value)
		}
	}
}
func (c *StdCollection) snapshot(mode string) StdList {
	out := StdList{}
	c.each(func(k, v any) {
		switch mode {
		case "keys", "to_slice":
			out = append(out, k)
		case "values":
			out = append(out, v)
		default:
			out = append(out, StdEntry{k, v})
		}
	})
	return out
}
func (c *StdCollection) queueAt(i int) int { return (c.head + i) % len(c.queue) }
func (c *StdCollection) queuePush(v any, front bool) {
	if c.count == len(c.queue) {
		data := make([]any, max(4, len(c.queue)*2))
		for i := 0; i < c.count; i++ {
			data[i] = c.queue[c.queueAt(i)]
		}
		c.queue = data
		c.head = 0
	}
	if front {
		c.head = (c.head + len(c.queue) - 1) % len(c.queue)
		c.queue[c.head] = v
	} else {
		c.queue[c.queueAt(c.count)] = v
	}
	c.count++
}
func (c *StdCollection) heapLess(i, j int) bool {
	a, b := c.heap[i], c.heap[j]
	if a.priority == b.priority {
		return a.serial < b.serial
	}
	if c.maxHeap {
		return a.priority > b.priority
	}
	return a.priority < b.priority
}
func (c *StdCollection) heapPush(v any, p int64) {
	c.heap = append(c.heap, stdHeapItem{v, p, c.serial})
	c.serial++
	i := len(c.heap) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !c.heapLess(i, parent) {
			break
		}
		c.heap[i], c.heap[parent] = c.heap[parent], c.heap[i]
		i = parent
	}
}
func (c *StdCollection) heapPop() StdOption {
	if len(c.heap) == 0 {
		return StdOption{}
	}
	v := c.heap[0].value
	last := len(c.heap) - 1
	c.heap[0] = c.heap[last]
	c.heap[last] = stdHeapItem{}
	c.heap = c.heap[:last]
	for i := 0; 2*i+1 < len(c.heap); {
		child := 2*i + 1
		if child+1 < len(c.heap) && c.heapLess(child+1, child) {
			child++
		}
		if !c.heapLess(child, i) {
			break
		}
		c.heap[i], c.heap[child] = c.heap[child], c.heap[i]
		i = child
	}
	return stdSome(v)
}
func (c *StdCollection) find(i int) int {
	r := i
	for c.parents[r] != r {
		r = c.parents[r]
	}
	for c.parents[i] != i {
		next := c.parents[i]
		c.parents[i] = r
		i = next
	}
	return r
}
func (c *StdCollection) trieNode(key string, create bool) *stdTrie {
	if c.trie == nil {
		if !create {
			return nil
		}
		c.trie = &stdTrie{}
	}
	n := c.trie
	for _, r := range key {
		if n.children[r] == nil {
			if !create {
				return nil
			}
			if n.children == nil {
				n.children = map[rune]*stdTrie{}
			}
			n.children[r] = &stdTrie{}
		}
		n = n.children[r]
	}
	return n
}
func stdTrieWalk(n *stdTrie, prefix []rune, visit func(string, any)) {
	if n == nil {
		return
	}
	if n.present {
		visit(string(prefix), n.value)
	}
	keys := make([]rune, 0, len(n.children))
	for k := range n.children {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, k := range keys {
		stdTrieWalk(n.children[k], append(prefix, k), visit)
	}
}
func stdTrieErase(n *stdTrie, key []rune, depth int) bool {
	if depth == len(key) {
		n.present = false
		n.value = nil
	} else {
		r := key[depth]
		if stdTrieErase(n.children[r], key, depth+1) {
			delete(n.children, r)
		}
	}
	return !n.present && len(n.children) == 0
}

// StdCall executes checked built-ins. All expected failures are returned to the backend.
func StdCall(name string, args []any) (any, error) {
	if dot := strings.IndexByte(name, '.'); dot >= 0 {
		kind, method := name[:dot], name[dot+1:]
		if kind == "Entry" {
			e := args[0].(StdEntry)
			if method == "key" {
				return e.Key, nil
			}
			return e.Value, nil
		}
		if kind == "Option" || kind == "Result" {
			return stdUnwrap(method, args)
		}
		return stdCollectionCall(method, args)
	}
	switch name {
	case "Some":
		return stdSome(args[0]), nil
	case "None":
		return StdOption{}, nil
	case "make_map":
		return stdNew("Map"), nil
	case "make_set":
		return stdNew("Set"), nil
	case "make_ordered_map":
		return stdNew("OrderedMap"), nil
	case "make_ordered_set":
		return stdNew("OrderedSet"), nil
	case "make_deque":
		return stdNew("Deque"), nil
	case "make_trie":
		return stdNew("Trie"), nil
	case "make_min_priority_queue", "make_max_priority_queue":
		c := stdNew("PriorityQueue")
		c.maxHeap = name == "make_max_priority_queue"
		return c, nil
	case "make_bitset", "make_union_find":
		n, err := stdSize(args[0].(int64))
		if err != nil {
			return nil, err
		}
		if name == "make_bitset" {
			c := stdNew("BitSet")
			c.size = n
			c.words = make([]uint64, (n+63)/64)
			return c, nil
		}
		c := stdNew("UnionFind")
		c.parents = make([]int, n)
		c.sizes = make([]int, n)
		for i := range c.parents {
			c.parents[i] = i
			c.sizes[i] = 1
		}
		return c, nil
	case "len", "is_empty":
		n, err := stdLength(args[0])
		if err != nil {
			return nil, err
		}
		if name == "len" {
			return int64(n), nil
		}
		if c, ok := args[0].(*StdCollection); ok && c.Kind == "BitSet" {
			n = 0
			for _, w := range c.words {
				n += bits.OnesCount64(w)
			}
		}
		return n == 0, nil
	case "is_some", "is_none", "is_ok", "is_err", "unwrap", "unwrap_err", "unwrap_or":
		return stdUnwrap(name, args)
	case "byte_len":
		return int64(len(args[0].(string))), nil
	case "char_len":
		return int64(utf8.RuneCountInString(args[0].(string))), nil
	case "substring":
		r := []rune(args[0].(string))
		lo, hi := args[1].(int64), args[2].(int64)
		if err := stdRange(lo, hi, len(r)); err != nil {
			return nil, err
		}
		return string(r[lo:hi]), nil
	case "split":
		parts := strings.Split(args[0].(string), args[1].(string))
		out := make(StdList, len(parts))
		for i, p := range parts {
			out[i] = p
		}
		return out, nil
	case "join":
		s := args[0].(StdSequence)
		parts := make([]string, s.StdLen())
		for i := range parts {
			parts[i] = s.StdAt(i).(string)
		}
		return strings.Join(parts, args[1].(string)), nil
	case "trim":
		return strings.TrimSpace(args[0].(string)), nil
	case "replace":
		return strings.ReplaceAll(args[0].(string), args[1].(string), args[2].(string)), nil
	case "starts_with":
		return strings.HasPrefix(args[0].(string), args[1].(string)), nil
	case "ends_with":
		return strings.HasSuffix(args[0].(string), args[1].(string)), nil
	case "parse_int":
		v, err := strconv.ParseInt(args[0].(string), 10, 64)
		if err != nil {
			return StdOutcome{Value: "invalid int: " + args[0].(string)}, nil
		}
		return StdOutcome{OK: true, Value: v}, nil
	case "parse_float":
		v, err := strconv.ParseFloat(args[0].(string), 64)
		if err != nil {
			return StdOutcome{Value: "invalid float: " + args[0].(string)}, nil
		}
		return StdOutcome{OK: true, Value: v}, nil
	}
	return stdSequenceCall(name, args)
}
func stdLength(v any) (int, error) {
	switch x := v.(type) {
	case StdSequence:
		return x.StdLen(), nil
	case string:
		return utf8.RuneCountInString(x), nil
	case *StdCollection:
		if x == nil {
			return 0, fmt.Errorf("operation on nil collection reference")
		}
		switch x.Kind {
		case "BitSet":
			return x.size, nil
		case "UnionFind":
			return len(x.parents), nil
		case "PriorityQueue":
			return len(x.heap), nil
		default:
			return x.count, nil
		}
	}
	return 0, fmt.Errorf("value has no length")
}
func stdUnwrap(name string, args []any) (any, error) {
	ok := false
	var good, bad any
	if v, yes := args[0].(StdOption); yes {
		ok, good = v.Present, v.Value
	} else {
		ok, good, bad = args[0].(StdResult).StdResult()
	}
	switch name {
	case "is_some", "is_ok":
		return ok, nil
	case "is_none", "is_err":
		return !ok, nil
	case "unwrap_or":
		if !ok {
			return args[1], nil
		}
		return good, nil
	case "unwrap_err":
		if ok {
			return nil, fmt.Errorf("unwrap_err called on Ok")
		}
		return bad, nil
	default:
		if !ok {
			return nil, fmt.Errorf("unwrap called on empty Option or Err")
		}
		return good, nil
	}
}
func stdSequenceCall(name string, args []any) (any, error) {
	s := args[0].(StdSequence)
	n := s.StdLen()
	if name == "map" || name == "filter" || name == "reduce" || name == "sort_by" {
		values := make([]any, n)
		for i := range values {
			values[i] = s.StdAt(i)
		}
		callback := args[len(args)-1].(StdCallable)
		if name == "reduce" {
			acc := args[1]
			for _, v := range values {
				next, err := callback([]any{acc, v})
				if err != nil {
					return nil, err
				}
				acc = next
			}
			return acc, nil
		}
		if name == "sort_by" {
			var failure error
			sort.SliceStable(values, func(i, j int) bool {
				if failure != nil {
					return false
				}
				v, err := callback([]any{values[i], values[j]})
				if err != nil {
					failure = err
					return false
				}
				return v.(bool)
			})
			if failure != nil {
				return nil, failure
			}
			for i, v := range values {
				s.StdSet(i, v)
			}
			return nil, nil
		}
		out := StdList{}
		for _, v := range values {
			next, err := callback([]any{v})
			if err != nil {
				return nil, err
			}
			if name == "map" {
				out = append(out, next)
			} else if next.(bool) {
				out = append(out, v)
			}
		}
		return out, nil
	}
	switch name {
	case "slice":
		lo, hi := args[1].(int64), args[2].(int64)
		if err := stdRange(lo, hi, n); err != nil {
			return nil, err
		}
		return s.StdSlice(int(lo), int(hi)), nil
	case "clone":
		values := make([]any, n)
		for i := range values {
			values[i] = s.StdAt(i)
		}
		return s.StdNew(values), nil
	case "extend":
		other := args[1].(StdSequence)
		values := make([]any, other.StdLen())
		for i := range values {
			values[i] = other.StdAt(i)
		}
		var value any = s
		for _, v := range values {
			next, err := value.(StdSequence).StdAppend(v)
			if err != nil {
				return nil, err
			}
			value = next
		}
		return value, nil
	case "insert":
		i := args[1].(int64)
		if err := stdRange(i, i, n); err != nil {
			return nil, err
		}
		value, err := s.StdAppend(args[2])
		if err != nil {
			return nil, err
		}
		grown := value.(StdSequence)
		for j := n; j > int(i); j-- {
			grown.StdSet(j, grown.StdAt(j-1))
		}
		grown.StdSet(int(i), args[2])
		return value, nil
	case "remove_at":
		i := args[1].(int64)
		if err := stdIndex(i, n); err != nil {
			return nil, err
		}
		for j := int(i); j+1 < n; j++ {
			s.StdSet(j, s.StdAt(j+1))
		}
		return s.StdSlice(0, n-1), nil
	case "pop":
		if n == 0 {
			return nil, fmt.Errorf("pop called on empty slice")
		}
		return s.StdSlice(0, n-1), nil
	case "reverse":
		for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
			a, b := s.StdAt(i), s.StdAt(j)
			s.StdSet(i, b)
			s.StdSet(j, a)
		}
		return nil, nil
	case "sort":
		values := make([]any, n)
		for i := range values {
			values[i] = s.StdAt(i)
		}
		sort.SliceStable(values, func(i, j int) bool { return stdCompare(values[i], values[j]) < 0 })
		for i, v := range values {
			s.StdSet(i, v)
		}
		return nil, nil
	case "contains", "index_of":
		for i := 0; i < n; i++ {
			if stdEqual(s.StdAt(i), args[1]) {
				if name == "contains" {
					return true, nil
				}
				return stdSome(int64(i)), nil
			}
		}
		if name == "contains" {
			return false, nil
		}
		return StdOption{}, nil
	case "binary_search":
		i := sort.Search(n, func(i int) bool { return stdCompare(s.StdAt(i), args[1]) >= 0 })
		if i < n && stdCompare(s.StdAt(i), args[1]) == 0 {
			return stdSome(int64(i)), nil
		}
		return StdOption{}, nil
	case "min", "max":
		if n == 0 {
			return StdOption{}, nil
		}
		v := s.StdAt(0)
		for i := 1; i < n; i++ {
			c := stdCompare(s.StdAt(i), v)
			if name == "min" && c < 0 || name == "max" && c > 0 {
				v = s.StdAt(i)
			}
		}
		return stdSome(v), nil
	}
	return nil, fmt.Errorf("unknown builtin %s", name)
}

func stdCollectionCall(name string, args []any) (any, error) {
	c := args[0].(*StdCollection)
	if c == nil {
		return nil, fmt.Errorf("operation on nil collection reference")
	}
	if name == "clear" {
		kind, size, maxHeap := c.Kind, c.size, c.maxHeap
		*c = StdCollection{Kind: kind, size: size, maxHeap: maxHeap}
		if kind == "BitSet" {
			c.words = make([]uint64, (size+63)/64)
		}
		return nil, nil
	}
	switch c.Kind {
	case "Map", "Set", "OrderedMap", "OrderedSet":
		return stdMapCall(c, name, args[1:])
	case "Deque":
		switch name {
		case "push_front", "push_back":
			c.queuePush(args[1], name == "push_front")
			return nil, nil
		case "front", "back", "pop_front", "pop_back":
			if c.count == 0 {
				return StdOption{}, nil
			}
			i := c.head
			if name == "back" || name == "pop_back" {
				i = c.queueAt(c.count - 1)
			}
			v := c.queue[i]
			if strings.HasPrefix(name, "pop") {
				c.queue[i] = nil
				c.count--
				if name == "pop_front" {
					c.head = (c.head + 1) % len(c.queue)
				}
			}
			return stdSome(v), nil
		case "to_slice":
			out := make(StdList, c.count)
			for i := range out {
				out[i] = c.queue[c.queueAt(i)]
			}
			return out, nil
		}
	case "PriorityQueue":
		switch name {
		case "push":
			c.heapPush(args[1], args[2].(int64))
			return nil, nil
		case "peek":
			if len(c.heap) == 0 {
				return StdOption{}, nil
			}
			return stdSome(c.heap[0].value), nil
		case "pop":
			return c.heapPop(), nil
		}
	case "BitSet":
		return stdBitCall(c, name, args[1:])
	case "UnionFind":
		i := args[1].(int64)
		if err := stdIndex(i, len(c.parents)); err != nil {
			return nil, err
		}
		root := c.find(int(i))
		if name == "find" {
			return int64(root), nil
		}
		if name == "component_size" {
			return int64(c.sizes[root]), nil
		}
		j := args[2].(int64)
		if err := stdIndex(j, len(c.parents)); err != nil {
			return nil, err
		}
		other := c.find(int(j))
		if name == "connected" {
			return root == other, nil
		}
		if root == other {
			return false, nil
		}
		if c.sizes[root] < c.sizes[other] {
			root, other = other, root
		}
		c.parents[other] = root
		c.sizes[root] += c.sizes[other]
		return true, nil
	case "Trie":
		return stdTrieCall(c, name, args[1:])
	}
	return nil, fmt.Errorf("unknown method %s.%s", c.Kind, name)
}
func stdMapCall(c *StdCollection, name string, args []any) (any, error) {
	isSet := c.Kind == "Set" || c.Kind == "OrderedSet"
	switch name {
	case "set":
		c.put(args[0], args[1])
		return nil, nil
	case "add":
		return c.put(args[0], true), nil
	case "get":
		return c.lookup(args[0]), nil
	case "contains":
		return c.lookup(args[0]).Present, nil
	case "remove":
		v := c.erase(args[0])
		if isSet {
			return v.Present, nil
		}
		return v, nil
	case "keys", "values", "entries", "to_slice":
		return c.snapshot(name), nil
	case "union", "intersection", "difference":
		other := args[0].(*StdCollection)
		if other == nil {
			return nil, fmt.Errorf("operation on nil collection reference")
		}
		out := stdNew(c.Kind)
		c.each(func(k, v any) {
			present := other.lookup(k).Present
			if name == "union" || name == "intersection" && present || name == "difference" && !present {
				out.put(k, v)
			}
		})
		if name == "union" {
			other.each(func(k, v any) { out.put(k, v) })
		}
		return out, nil
	case "first", "last", "lower_bound", "upper_bound":
		n := c.root
		var found *stdTree
		for n != nil {
			switch name {
			case "first":
				found = n
				n = n.left
			case "last":
				found = n
				n = n.right
			default:
				cmp := stdCompare(n.key, args[0])
				if cmp > 0 || name == "lower_bound" && cmp == 0 {
					found = n
					n = n.left
				} else {
					n = n.right
				}
			}
		}
		if found == nil {
			return StdOption{}, nil
		}
		if isSet {
			return stdSome(found.key), nil
		}
		return stdSome(StdEntry{found.key, found.value}), nil
	case "range":
		out := StdList{}
		stdTreeRange(c.root, args[0], args[1], func(k, v any) {
			if isSet {
				out = append(out, k)
			} else {
				out = append(out, StdEntry{k, v})
			}
		})
		return out, nil
	}
	return nil, fmt.Errorf("unknown method %s.%s", c.Kind, name)
}
func stdBitCall(c *StdCollection, name string, args []any) (any, error) {
	switch name {
	case "count":
		n := 0
		for _, w := range c.words {
			n += bits.OnesCount64(w)
		}
		return int64(n), nil
	case "to_slice":
		out := StdList{}
		for wi, w := range c.words {
			for w != 0 {
				b := bits.TrailingZeros64(w)
				out = append(out, int64(wi*64+b))
				w &= w - 1
			}
		}
		return out, nil
	case "union", "intersection", "difference":
		other := args[0].(*StdCollection)
		if other == nil {
			return nil, fmt.Errorf("operation on nil collection reference")
		}
		if c.size != other.size {
			return nil, fmt.Errorf("bitset sizes must match")
		}
		out := stdNew("BitSet")
		out.size = c.size
		out.words = make([]uint64, len(c.words))
		for i, w := range c.words {
			switch name {
			case "union":
				out.words[i] = w | other.words[i]
			case "intersection":
				out.words[i] = w & other.words[i]
			case "difference":
				out.words[i] = w &^ other.words[i]
			}
		}
		return out, nil
	default:
		i := args[0].(int64)
		if err := stdIndex(i, c.size); err != nil {
			return nil, err
		}
		word, mask := int(i)/64, uint64(1)<<(uint(i)%64)
		switch name {
		case "set":
			c.words[word] |= mask
			return nil, nil
		case "reset":
			c.words[word] &^= mask
			return nil, nil
		case "test", "contains":
			return c.words[word]&mask != 0, nil
		}
	}
	return nil, fmt.Errorf("unknown bitset method %s", name)
}
func stdTrieCall(c *StdCollection, name string, args []any) (any, error) {
	switch name {
	case "set":
		n := c.trieNode(args[0].(string), true)
		if !n.present {
			c.count++
		}
		n.present = true
		n.value = args[1]
		return nil, nil
	case "get", "contains", "remove":
		n := c.trieNode(args[0].(string), false)
		if name == "contains" {
			return n != nil && n.present, nil
		}
		if n == nil || !n.present {
			return StdOption{}, nil
		}
		v := stdSome(n.value)
		if name == "remove" {
			stdTrieErase(c.trie, []rune(args[0].(string)), 0)
			c.count--
		}
		return v, nil
	case "starts_with":
		n := c.trieNode(args[0].(string), false)
		return n != nil && (n.present || len(n.children) > 0), nil
	case "keys", "keys_with_prefix", "values", "entries":
		prefix := ""
		if name == "keys_with_prefix" {
			prefix = args[0].(string)
		}
		out := StdList{}
		stdTrieWalk(c.trieNode(prefix, false), []rune(prefix), func(k string, v any) {
			switch name {
			case "values":
				out = append(out, v)
			case "entries":
				out = append(out, StdEntry{k, v})
			default:
				out = append(out, k)
			}
		})
		return out, nil
	}
	return nil, fmt.Errorf("unknown trie method %s", name)
}

// StdFormat formats shared values with the backend's recursive value formatter.
func StdFormat(out *strings.Builder, v any, seen map[any]bool, format func(*strings.Builder, any, map[any]bool)) bool {
	switch x := v.(type) {
	case StdOption:
		if !x.Present {
			out.WriteString("None")
		} else {
			out.WriteString("Some(")
			format(out, x.Value, seen)
			out.WriteByte(')')
		}
		return true
	case StdEntry:
		out.WriteString("Entry{key: ")
		format(out, x.Key, seen)
		out.WriteString(", value: ")
		format(out, x.Value, seen)
		out.WriteByte('}')
		return true
	case StdList:
		out.WriteByte('[')
		for i, v := range x {
			if i > 0 {
				out.WriteByte(' ')
			}
			format(out, v, seen)
		}
		out.WriteByte(']')
		return true
	case *StdCollection:
		if x == nil {
			out.WriteString("nil")
			return true
		}
		out.WriteString(x.Kind)
		if seen[x] {
			out.WriteString("{...}")
			return true
		}
		seen[x] = true
		defer delete(seen, x)
		out.WriteByte('{')
		var values StdList
		switch x.Kind {
		case "Map", "OrderedMap":
			values = x.snapshot("entries")
		case "Set", "OrderedSet":
			values = x.snapshot("keys")
		case "Trie":
			r, _ := stdTrieCall(x, "entries", nil)
			values = r.(StdList)
		case "Deque":
			r, _ := stdCollectionCall("to_slice", []any{x})
			values = r.(StdList)
		case "BitSet":
			r, _ := stdBitCall(x, "to_slice", nil)
			values = r.(StdList)
		case "UnionFind":
			for i := range x.parents {
				values = append(values, int64(x.find(i)))
			}
		case "PriorityQueue":
			copyHeap := *x
			copyHeap.heap = append([]stdHeapItem(nil), x.heap...)
			for len(copyHeap.heap) > 0 {
				values = append(values, copyHeap.heapPop().Value)
			}
		}
		for i, v := range values {
			if i > 0 {
				out.WriteByte(' ')
			}
			format(out, v, seen)
		}
		out.WriteByte('}')
		return true
	}
	return false
}

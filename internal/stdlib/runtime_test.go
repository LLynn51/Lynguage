package stdlib

import (
	"math/rand"
	"sort"
	"testing"
)

func validateTree(t *testing.T, n *stdTree, lo, hi *int64) int {
	t.Helper()
	if n == nil {
		return 0
	}
	key := n.key.(int64)
	if lo != nil && key <= *lo || hi != nil && key >= *hi {
		t.Fatalf("tree ordering violated at %d", key)
	}
	l, r := validateTree(t, n.left, lo, &key), validateTree(t, n.right, &key, hi)
	if l-r > 1 || r-l > 1 || n.height != 1+max(l, r) {
		t.Fatalf("unbalanced tree at %d: %d/%d height %d", key, l, r, n.height)
	}
	return n.height
}
func TestOrderedMapAgainstModel(t *testing.T) {
	rng := rand.New(rand.NewSource(17))
	c := stdNew("OrderedMap")
	model := map[int64]int64{}
	for step := 0; step < 3000; step++ {
		key, value := rng.Int63n(200), rng.Int63()
		if rng.Intn(3) == 0 {
			v := c.erase(key)
			_, exists := model[key]
			if v.Present != exists {
				t.Fatal("remove presence differs")
			}
			delete(model, key)
		} else {
			c.put(key, value)
			model[key] = value
		}
		validateTree(t, c.root, nil, nil)
		keys := make([]int64, 0, len(model))
		for k := range model {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		got := c.snapshot("keys")
		if len(got) != len(keys) || c.count != len(keys) {
			t.Fatal("tree count differs")
		}
		for i, k := range keys {
			if got[i] != k || c.lookup(k).Value != model[k] {
				t.Fatal("tree contents differ")
			}
		}
	}
}
func TestMapOrderAndCompaction(t *testing.T) {
	c := stdNew("Map")
	for i := int64(0); i < 1000; i++ {
		c.put(i, i)
		if i >= 10 {
			c.erase(i - 10)
		}
	}
	got := c.snapshot("keys")
	if len(got) != 10 || len(c.order) > 64 {
		t.Fatalf("unexpected storage %d/%d", len(got), len(c.order))
	}
	for i, k := range got {
		if k != int64(990+i) {
			t.Fatal("insertion order differs")
		}
	}
	c.put(int64(990), int64(4))
	if c.snapshot("keys")[0] != int64(990) {
		t.Fatal("update changed order")
	}
	c.erase(int64(990))
	c.put(int64(990), int64(5))
	if c.snapshot("keys")[9] != int64(990) {
		t.Fatal("reinsertion did not move to end")
	}
}
func TestDequeAgainstModel(t *testing.T) {
	rng := rand.New(rand.NewSource(23))
	c := stdNew("Deque")
	model := []any{}
	for step := 0; step < 6000; step++ {
		operation := rng.Intn(4)
		if len(model) == 0 || operation < 2 {
			front := operation == 0
			value := int64(step)
			c.queuePush(value, front)
			if front {
				model = append([]any{value}, model...)
			} else {
				model = append(model, value)
			}
		} else {
			front := operation == 2
			method := "pop_back"
			index := len(model) - 1
			if front {
				method = "pop_front"
				index = 0
			}
			got, err := stdCollectionCall(method, []any{c})
			if err != nil || got.(StdOption).Value != model[index] {
				t.Fatal("deque pop differs")
			}
			if front {
				model = model[1:]
			} else {
				model = model[:index]
			}
		}
		if c.count != len(model) {
			t.Fatal("deque length differs")
		}
		for i, v := range model {
			if c.queue[c.queueAt(i)] != v {
				t.Fatal("deque order differs")
			}
		}
	}
}
func TestPriorityQueueOrderingAndStability(t *testing.T) {
	for _, maximum := range []bool{false, true} {
		c := stdNew("PriorityQueue")
		c.maxHeap = maximum
		rng := rand.New(rand.NewSource(9))
		items := []stdHeapItem{}
		for i := 0; i < 2000; i++ {
			p := rng.Int63n(19) - 9
			items = append(items, stdHeapItem{int64(i), p, uint64(i)})
			c.heapPush(int64(i), p)
		}
		sort.SliceStable(items, func(i, j int) bool {
			if maximum {
				return items[i].priority > items[j].priority
			}
			return items[i].priority < items[j].priority
		})
		for _, want := range items {
			if got := c.heapPop(); !got.Present || got.Value != want.value {
				t.Fatal("priority order or stability differs")
			}
		}
		if c.heapPop().Present {
			t.Fatal("empty heap was present")
		}
	}
}
func TestTrieRemovalAndUnicode(t *testing.T) {
	c := stdNew("Trie")
	keys := []string{"", "猫", "猫咪", "猫头鹰", "a", "ab", "😀"}
	for i, k := range keys {
		_, err := stdTrieCall(c, "set", []any{k, int64(i)})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, k := range keys {
		v, err := stdTrieCall(c, "remove", []any{k})
		if err != nil || !v.(StdOption).Present {
			t.Fatal("missing trie key")
		}
		v, _ = stdTrieCall(c, "get", []any{k})
		if v.(StdOption).Present {
			t.Fatal("key survived removal")
		}
	}
	if c.count != 0 || c.trie.present || len(c.trie.children) != 0 {
		t.Fatal("trie retained removed paths")
	}
}

func TestUnionFindAgainstModel(t *testing.T) {
	const n = 70
	value, err := StdCall("make_union_find", []any{int64(n)})
	if err != nil {
		t.Fatal(err)
	}
	c := value.(*StdCollection)
	model := make([]int, n)
	for i := range model {
		model[i] = i
	}
	rng := rand.New(rand.NewSource(18))
	for step := 0; step < 1000; step++ {
		a, b := rng.Intn(n), rng.Intn(n)
		same := model[a] == model[b]
		v, err := stdCollectionCall("union", []any{c, int64(a), int64(b)})
		if err != nil || v != !same {
			t.Fatal("merge differs")
		}
		old, replacement := model[b], model[a]
		for i, m := range model {
			if m == old {
				model[i] = replacement
			}
		}
		for i := range model {
			count := 0
			for j := range model {
				expected := model[i] == model[j]
				if (c.find(i) == c.find(j)) != expected {
					t.Fatal("connectivity differs")
				}
				if expected {
					count++
				}
			}
			if c.sizes[c.find(i)] != count {
				t.Fatal("component size differs")
			}
		}
	}
}
func TestBitSetAgainstModel(t *testing.T) {
	value, _ := StdCall("make_bitset", []any{int64(131)})
	c := value.(*StdCollection)
	model := make([]bool, 131)
	rng := rand.New(rand.NewSource(41))
	for step := 0; step < 1500; step++ {
		i := rng.Intn(len(model))
		set := rng.Intn(2) == 0
		name := "reset"
		if set {
			name = "set"
		}
		if _, err := stdBitCall(c, name, []any{int64(i)}); err != nil {
			t.Fatal(err)
		}
		model[i] = set
		indices, _ := stdBitCall(c, "to_slice", nil)
		got := indices.(StdList)
		expected := []int64{}
		for j, present := range model {
			if present {
				expected = append(expected, int64(j))
			}
		}
		count, _ := stdBitCall(c, "count", nil)
		if count != int64(len(expected)) || len(got) != len(expected) {
			t.Fatal("bit count differs")
		}
		for j, index := range expected {
			if got[j] != index {
				t.Fatal("bit indices differ")
			}
		}
	}
}

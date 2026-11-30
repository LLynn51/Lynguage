# Lynguage Golden Tests

`runner_test.go` builds the real CLI and runs every `pass/*.lyn` and `fail/*.lyn` program through both the bytecode VM and `--transpile` backends.

Each passing program has an exact `.out` stdout snapshot. Each failing program has an `.err` substring that must appear in stderr together with a non-zero exit code. Every backend invocation receives its own temporary working directory so file I/O tests cannot modify the repository or affect another backend.

The advanced API tests are organized by data structure. Each `pass/<structure>.lyn` exercises only the public language API, labels any failed expectation, and emits a final success marker. Its manually specified `.out` file makes both missing and incorrect behavior fail, even if both backends make the same mistake. There are no imports of checker, VM, transpiler, or collection implementation packages in these black-box tests.

Type errors live in matching `<structure>_test.go` files. Each case writes a standalone `.lyn` program and invokes the same CLI in both modes, checking exit status, empty stdout, a source-located diagnostic and its expected meaning. The shared harness is `type_errors_test.go`.

## Data structure coverage

| Public type / functions | Passing program | CLI rejection cases | Coverage |
| --- | --- | --- | --- |
| Option | `option.lyn` | `option_test.go` | Some/None, inference, zero/nested values, all method/global queries, eager defaults, failed unwrap |
| Result | `result.lyn` | `result_test.go` | Ok/Err, void success, all method/global queries, eager defaults, Err versus catch, invalid unwrap |
| Entry | `entry.lyn` | `entry_test.go` | Scalar/nested zero values, Map/OrderedMap/Trie snapshots, copied values, shared objects, read-only fields |
| Map | `map.lyn` | `map_test.go` | All methods, insertion/update/reinsertion order, missing/empty/Unicode keys, bool/int32 keys, churn, snapshots, aliases, clear/reuse, nil references |
| Set | `set.lyn` | `set_test.go` | All methods, duplicates, empty/self/pure set operations, order, supported key types, snapshots, clear/reuse, nil operands |
| OrderedMap | `ordered_map.lyn` | `ordered_map_test.go` | All methods, first/last/bounds, half-open/empty/reversed ranges, large ordered deletion, NaN/signed zero, snapshots, clear/reuse |
| OrderedSet | `ordered_set.lyn` | `ordered_set_test.go` | All methods, bounds/ranges, sorted pure set operations, snapshots, float32, clear/reuse, nil operands |
| Deque | `deque.lyn` | `deque_test.go` | All methods, empty ends, both-end ordering, wrap/growth/draining, aliases, snapshots, payload sharing, clear/reuse |
| PriorityQueue | `priority_queue.lyn` | `priority_queue_test.go` | Both directions, stable ties, extreme/negative priorities, growth/draining, arbitrary payloads, clear/reuse |
| BitSet | `bitset.lyn` | `bitset_test.go` | All methods, zero size, word boundaries, counts/snapshots, pure set operations, fixed length after clear, bounds and size errors |
| UnionFind | `union_find.lyn` | `union_find_test.go` | All methods, empty/singleton/transitive components, redundant union, aliases, element count, invalid sizes/indices |
| Trie | `trie.lyn` | `trie_test.go` | All methods, empty/Unicode keys, prefix versus exact match, ordered snapshots, overwrite/removal, clear/reuse |
| Slice functions | `slice_functions.lyn`, `slice_callbacks.lyn` | `slice_test.go` | Every slice algorithm, alias/header rules, empty/boundary cases, scalar ordering/equality, named/generic callbacks and errors |
| String functions | `string_functions.lyn` | `string_test.go` | Every text/conversion function, UTF-8 versus code points, empty values, parsing limits/failures and invalid ranges |
| System functions | `system_functions.lyn` | `system_test.go` | Clock, random bounds, numeric casts, file read/write/overwrite/failures and invalid UTF-8 |

The [language manual](../docs/manual.md) defines the signatures, type constraints, complexity and errors; the [developer guide](../docs/developer-guide.md) contains usage examples. Expected results are based on that public contract, rather than inspecting implementation state.

## Passing coverage

| File | Focus |
| --- | --- |
| `basic_types.lyn` | Integers, floating-point values, strings, booleans, inference, and explicit narrow types |
| `slice_basics.lyn` | Array-like indexed storage, zero values, element updates, length, and capacity |
| `structs.lyn` | Structure construction, nested fields, reads, and mutation |
| `io.lyn` | Console output and UTF-8 file write/read round trip |
| `control_flow.lyn` | `if`/`elif`/`else` branches and `while` loops |
| `functions.lyn` | Function definition, calls, parameters, return values, recursion, and `void` |
| `error_propagation.lyn` | `Result<T, E>`, `Ok`, `Err`, and `?` early propagation |
| `try_catch.lyn` | Runtime exception recovery, cross-call catches, nested handlers, and returns from `catch` |
| `slice_growth.lyn` | Go-style slice header copies, shared backing storage, append, and 2x growth |
| `generics.lyn` | Generic functions, generic structures, methods, inferred and explicit type arguments |
| `const_semantics.lyn` | Read-only bindings and observing mutation through a mutable alias |
| `collections_generics.lyn` | Generic constraints, nested payloads, zero values, snapshots and shared references |
| `collections_erased.lyn` | Containers, Entry decoding and callbacks under growing generic recursion |
| `collections_algorithms.lyn` | BFS and Dijkstra using Deque, PriorityQueue, Map and BitSet, including unreachable nodes |

Lynguage currently exposes `Slice<T>` rather than a separate fixed-length array type, so `slice_basics.lyn` is the array-like collection test. It has file I/O builtins but no stdin-reading builtin, so `io.lyn` covers the currently supported input/output surface.

## Failing coverage

The failure suite covers const field mutation, function argument mismatch, `?` error-type mismatch, runtime bounds errors, invalid slice index types, and assignment type mismatch.

The per-structure CLI rejection tables add key/element constraints, generic constraint propagation, argument/return mismatches, immutable Entry fields, const container mutation, unsupported callbacks and type arity. Passing programs also catch and assert invalid bounds, nil references and empty extraction errors, verifying that execution can continue after recovery. Cross-structure generic recursion, shared payloads and BFS/Dijkstra remain separate integration cases.

## Commands

```powershell
go test ./tests -count=1 -v
go test ./tests -run 'TestPassGoldens/(map|set|ordered_map|ordered_set)$' -count=1
go test ./tests -run 'TypeErrors|FileEncodingErrors' -count=1
go test ./tests -count=1 -update
```

Use `-update` only after reviewing an intentional output change. It rewrites passing `.out` snapshots; `.err` expectations remain manually reviewed.

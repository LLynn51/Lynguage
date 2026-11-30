# Lynguage Golden Tests

`runner_test.go` builds the real CLI and runs every `pass/*.lyn` and `fail/*.lyn` program through both the bytecode VM and `--transpile` backends.

Each passing program has an exact `.out` stdout snapshot. Each failing program has an `.err` substring that must appear in stderr together with a non-zero exit code. Every backend invocation receives its own temporary working directory so file I/O tests cannot modify the repository or affect another backend.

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

Lynguage currently exposes `Slice<T>` rather than a separate fixed-length array type, so `slice_basics.lyn` is the array-like collection test. It has file I/O builtins but no stdin-reading builtin, so `io.lyn` covers the currently supported input/output surface.

## Failing coverage

The failure suite covers const field mutation, function argument mismatch, `?` error-type mismatch, runtime bounds errors, invalid slice index types, and assignment type mismatch.

## Commands

```powershell
go test ./tests -count=1 -v
go test ./tests -count=1 -update
```

Use `-update` only after reviewing an intentional output change. It rewrites passing `.out` snapshots; `.err` expectations remain manually reviewed.

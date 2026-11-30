package vm

import (
	"lynguage/internal/stdlib"
	"strings"
)

type entryZero struct{ key, value zeroValue }
type callbackValue struct {
	target int
	types  []zeroValue
}

func (s SliceHeader) StdLen() int         { return s.Len }
func (s SliceHeader) StdCap() int         { return s.Cap }
func (s SliceHeader) StdAt(i int) any     { return s.Data[i] }
func (s SliceHeader) StdSet(i int, v any) { s.Data[i] = v }
func (s SliceHeader) StdSlice(lo, hi int) any {
	return SliceHeader{Data: s.Data[lo:], Len: hi - lo, Cap: s.Cap - lo}
}
func (s SliceHeader) StdAppend(v any) (any, error) { return s.append(v) }
func (s SliceHeader) StdNew(values []any) any {
	return SliceHeader{Data: values, Len: len(values), Cap: len(values)}
}
func (r Result) StdResult() (bool, any, any) {
	if r.Ok {
		return true, r.Value, nil
	}
	return false, nil, r.Value
}

func decodeStd(v any) any {
	switch x := v.(type) {
	case stdlib.StdList:
		data := make([]any, len(x))
		for i, item := range x {
			data[i] = decodeStd(item)
		}
		return SliceHeader{Data: data, Len: len(data), Cap: len(data)}
	case stdlib.StdOutcome:
		return Result{Ok: x.OK, Value: decodeStd(x.Value)}
	}
	return v
}
func (m *machine) stdBuiltin(name string, args []any) (any, error) {
	args = append([]any(nil), args...)
	for i, arg := range args {
		if ref, ok := arg.(callbackValue); ok {
			zeros := make([]any, len(ref.types))
			for j, t := range ref.types {
				zeros[j] = t.resolve(m.frames[len(m.frames)-1].typeZeros)
			}
			args[i] = stdlib.StdCallable(func(values []any) (any, error) { return m.invokeCallback(ref.target, values, zeros) })
		}
	}
	if name == "to_str" {
		var out strings.Builder
		formatValue(&out, args[0], map[any]bool{})
		return out.String(), nil
	}
	v, err := stdlib.StdCall(name, args)
	return decodeStd(v), err
}

func (m *machine) invokeCallback(target int, args, zeros []any) (any, error) {
	depth, base := len(m.frames), len(m.stack)
	for _, arg := range args {
		m.push(arg)
	}
	m.enter(target, args, zeros)
	for len(m.frames) > depth {
		f := &m.frames[len(m.frames)-1]
		ins := f.function.code[f.ip]
		f.ip++
		if err := m.step(f, ins); err != nil {
			failure, ok := err.(*RuntimeError)
			if !ok {
				failure = &RuntimeError{Span: ins.Span, Message: err.Error()}
			}
			if len(m.handlers) > 0 && m.handlers[len(m.handlers)-1].frame >= depth {
				m.handle(failure)
				continue
			}
			for len(m.frames) > depth {
				m.frames[len(m.frames)-1] = frame{}
				m.frames = m.frames[:len(m.frames)-1]
			}
			m.truncate(base)
			return nil, failure
		}
	}
	return m.pop(), nil
}

package transpiler

import (
	"fmt"
	"lynguage/internal/ast"
	"strconv"
	"strings"
)

func (g *generator) callback(expr ast.Expr, types []*ast.TypeRef) string {
	id := ungroup(expr).(*ast.Identifier)
	decl := g.functions[id.Text]
	g.recordInstantiation(decl, types)
	shape := g.info.ExprTypes[expr]
	args := []string{}
	for i, typ := range shape.Args[:len(shape.Args)-1] {
		args = append(args, fmt.Sprintf("lynStdDecode[%s](args[%d])", g.goType(typ), i))
	}
	name := "lynFunc_" + id.Text
	if g.erased {
		args = append(g.zeroArguments(types), args...)
	} else {
		name += g.goTypeArgs(types)
	}
	return g.temporary("StdCallable(func(args []any)(any,error){ return %s(%s),nil })", name, strings.Join(args, ", "))
}

func (g *generator) stdCall(node *ast.CallExpr, name string, args []string) string {
	result := g.goType(g.info.ExprTypes[node])
	return g.temporary("lynStdCall[%s](%s, %s, []any{%s})", result, location(node.Span()), strconv.Quote(name), strings.Join(args, ", "))
}

const goCollections = `
func lynZero[T any]() T { var zero T; return zero }

// Decode only at the typed boundary; payloads retain their native concrete values.
func lynStdDecode[T any](value any) T {
    if value == nil { return lynZero[T]() }
    if typed, ok := value.(T); ok { return typed }
    var zero T
    if decoder, ok := any(zero).(interface { lynStdFrom(any) any }); ok {
        return decoder.lynStdFrom(value).(T)
    }
    panic(fmt.Sprintf("invalid built-in result %T", value))
}
func lynStdCall[T any](at lynLocation, name string, args []any) T {
    if name == "to_str" { var out strings.Builder; lynFormatValue(&out, map[any]bool{}, args[0]); return lynStdDecode[T](out.String()) }
    value, err := StdCall(name,args)
    if err != nil { lynFail(at,"%s",err) }
    return lynStdDecode[T](value)
}
func (s lynSlice[T]) StdLen() int { return len(s) }
func (s lynSlice[T]) StdCap() int { return cap(s) }
func (s lynSlice[T]) StdAt(i int) any { return s[i] }
func (s lynSlice[T]) StdSet(i int,v any) { s[i] = lynStdDecode[T](v) }
func (s lynSlice[T]) StdSlice(lo,hi int) any { return s[lo:hi] }
func (s lynSlice[T]) StdAppend(v any) (value any,err error) {
    defer func(){if r:=recover();r!=nil{if failure,ok:=r.(lynRuntimeError);ok{value=nil;err=fmt.Errorf("%s",failure.message);return};panic(r)}}()
    if int64(cap(s)) > lynMaxSliceCapacity/2 && len(s)==cap(s) { return nil,fmt.Errorf("slice capacity %d cannot double",cap(s)) }
    return lynAppend(lynLocation{},s,lynStdDecode[T](v)),nil
}
func (s lynSlice[T]) StdNew(values []any) any {
    result := make(lynSlice[T],len(values)); for i,v := range values { result[i]=lynStdDecode[T](v) }; return result
}
func (s lynSlice[T]) lynStdFrom(value any) any { return s.StdNew([]any(value.(StdList))) }
func (r lynResult[T,E]) StdResult() (bool,any,any) { return r.ok,r.value,r.failure }
func (r lynResult[T,E]) lynStdFrom(value any) any {
    result := value.(StdOutcome)
    if result.OK { return lynOk[T,E](lynStdDecode[T](result.Value)) }
    return lynErr[T,E](lynStdDecode[E](result.Value))
}
type lynEntry[K,V any] struct { Key K; Value V }
func (e lynEntry[K,V]) lynStdFrom(value any) any { v:=value.(StdEntry);return lynEntry[K,V]{Key:lynStdDecode[K](v.Key),Value:lynStdDecode[V](v.Value)} }
func (e lynEntry[K,V]) lynFormat(out *strings.Builder,seen map[any]bool) { out.WriteString("Entry{key: ");lynFormatValue(out,seen,e.Key);out.WriteString(", value: ");lynFormatValue(out,seen,e.Value);out.WriteByte('}') }
`

// stdField preserves the static type of Entry fields, including erased generics.
func (g *generator) stdField(node *ast.MemberExpr) string {
	field := "Key"
	if node.Name.Text == "value" {
		field = "Value"
	}
	return g.temporary("%s.%s", g.value(node.Target), field)
}

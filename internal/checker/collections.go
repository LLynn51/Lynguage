package checker

import (
	"lynguage/internal/ast"
	"lynguage/internal/lexer"
	"lynguage/internal/stdlib"
	"strings"
)

// Classes are internal constraints; user generics acquire them from their uses.
const (
	classEquality uint8 = 1 << iota
	classOrdered
	classHash
)

func classMask(name string) uint8 {
	switch name {
	case "ordered":
		return classOrdered
	case "hash":
		return classHash
	default:
		return classEquality
	}
}
func constrain(t *valueType, mask uint8, span lexer.Span) error {
	t = t.resolved()
	if t.kind == typeParameter || t.kind == inferenceVariable {
		t.classes |= mask
		return nil
	}
	valid := true
	if mask&classHash != 0 {
		valid = valid && (t == intType || t == int32Type || t == boolType || t == strType)
	}
	if mask&classOrdered != 0 {
		valid = valid && (t.numberKind() != "" || t == strType)
	}
	if mask&classEquality != 0 {
		valid = valid && (t.numberKind() != "" || t == strType || t == boolType)
	}
	if !valid {
		return errorAt(span, "type %s does not satisfy collection key or element constraint", t)
	}
	return nil
}
func collectionTypeConstraints(t *valueType, span lexer.Span) error {
	t = t.resolved()
	if len(t.args) == 0 {
		return nil
	}
	switch t.name {
	case "Map", "Set":
		return constrain(t.args[0], classHash, span)
	case "OrderedMap", "OrderedSet":
		return constrain(t.args[0], classOrdered, span)
	}
	return nil
}
func catalogType(s string, params map[string]*valueType) *valueType {
	if t := params[s]; t != nil {
		return t
	}
	if t := primitiveTypes[s]; t != nil {
		return t
	}
	i := strings.IndexByte(s, '<')
	if i < 0 {
		return named(s)
	}
	name, inner := s[:i], s[i+1:len(s)-1]
	depth, start := 0, 0
	var args []*valueType
	for j, c := range inner {
		if c == '<' {
			depth++
		}
		if c == '>' {
			depth--
		}
		if c == ',' && depth == 0 {
			args = append(args, catalogType(inner[start:j], params))
			start = j + 1
		}
	}
	args = append(args, catalogType(inner[start:], params))
	return named(name, args...)
}
func catalogSignature(s stdlib.Spec, params map[string]*valueType) *signature {
	if params == nil {
		params = map[string]*valueType{}
	}
	sig := &signature{constReceiver: !s.Mutable}
	for _, name := range s.Types {
		t := &valueType{kind: typeParameter, name: name, nonVoid: true}
		params[name] = t
		sig.typeParams = append(sig.typeParams, t)
	}
	for name, class := range s.Class {
		params[name].classes |= classMask(class)
	}
	for _, p := range s.Params {
		sig.params = append(sig.params, catalogType(p, params))
	}
	sig.result = catalogType(s.Result, params)
	return sig
}
func collectionStructure(t *valueType) *structure {
	_, builtin := stdlib.Types[t.name]
	if !builtin && t.name != "Result" {
		return nil
	}
	p := map[string]*valueType{}
	switch t.name {
	case "Map", "OrderedMap", "Entry":
		p["K"], p["V"] = t.args[0], t.args[1]
	case "Result":
		p["T"], p["E"] = t.args[0], t.args[1]
	case "Trie":
		p["V"] = t.args[0]
	default:
		if len(t.args) > 0 {
			p["T"] = t.args[0]
		}
	}
	st := &structure{fields: map[string]*valueType{}, methods: map[string]*signature{}}
	if t.name == "Entry" {
		st.fields["key"], st.fields["value"] = p["K"], p["V"]
	}
	for n, s := range stdlib.Methods(t.name) {
		st.methods[n] = catalogSignature(s, p)
	}
	return st
}
func (x *expressionCheck) dynamicBuiltin(node *ast.CallExpr, name string) (*valueType, error) {
	if len(node.Args) == 0 {
		return nil, errorAt(node.Span(), "%s requires an argument", name)
	}
	receiver, err := x.value(node.Args[0].Value)
	if err != nil {
		return nil, err
	}
	receiver = receiver.resolved()
	if name == "len" || name == "is_empty" {
		valid := receiver.name == "Slice" || receiver == strType
		_, collection := stdlib.Types[receiver.name]
		valid = valid || collection && receiver.name != "Option" && receiver.name != "Entry"
		if !valid {
			return nil, errorAt(node.Span(), "%s requires a string, slice or collection, got %s", name, receiver)
		}
		// Keep explicit len<T>(Slice<T>) source compatibility.
		if receiver.name == "Slice" {
			result := intType
			if name == "is_empty" {
				result = boolType
			}
			t := &valueType{kind: typeParameter, name: "T", nonVoid: true}
			return x.invoke(node, name, &signature{typeParams: []*valueType{t}, params: []*valueType{named("Slice", t)}, result: result}, nil)
		}
		result := intType
		if name == "is_empty" {
			result = boolType
		}
		return x.invoke(node, name, &signature{params: []*valueType{receiver}, result: result}, nil)
	}
	st := collectionStructure(receiver)
	if st == nil || st.methods[name] == nil {
		return nil, errorAt(node.Span(), "%s is not available on %s", name, receiver)
	}
	sig := *st.methods[name]
	sig.params = append([]*valueType{receiver}, sig.params...)
	return x.invoke(node, name, &sig, nil)
}

// Callbacks are named user functions. They need no closure or general function type syntax.
func (x *expressionCheck) callbackArgument(arg ast.Argument, expected *valueType) error {
	id, ok := ungroup(arg.Value).(*ast.Identifier)
	if !ok {
		return errorAt(arg.Span(), "callback must be a named function")
	}
	if _, bound := x.scope.lookup(id.Text); bound {
		return errorAt(id.Span(), "callback must name a function declaration")
	}
	sig := x.functions[id.Text]
	if sig == nil || sig.typeNames == nil {
		return errorAt(id.Span(), "callback must name a user function")
	}
	call := &ast.CallExpr{NodeSpan: ast.NodeSpan{Source: id.Span()}, Callee: id}
	args, err := x.typeArguments(call, id.Text, sig.typeParams)
	if err != nil {
		return err
	}
	types := substitutions(sig.typeParams, args)
	fnArgs := make([]*valueType, 0, len(sig.params)+1)
	for _, p := range sig.params {
		fnArgs = append(fnArgs, p.substitute(types))
	}
	fnArgs = append(fnArgs, sig.result.substitute(types))
	actual := named("Callback", fnArgs...)
	if err := expectType(arg.Span(), actual, expected, "callback"); err != nil {
		return err
	}
	if x.callbacks == nil {
		x.callbacks = map[ast.Expr][]*valueType{}
	}
	x.callbacks[arg.Value] = args
	x.recordType(arg.Value, actual)
	return nil
}

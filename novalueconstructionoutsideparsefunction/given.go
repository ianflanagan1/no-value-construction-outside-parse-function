package novalueconstructionoutsideparsefunction

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ast/inspector"
)

// Go assigns a value of an unnamed type to a named type with the same
// underlying type, with no conversion written: a struct{Lo, Hi int} to a
// Range, a [3]int to a Digits. The checks here report each place a value is
// given to something of a value type: a declared variable, an assignment, a
// result, an argument, a channel send, an element or key of a literal, a map
// index and a range clause that assigns.

// given is a value given to something: where it is written, and its type.
type given struct {
	Pos  token.Pos
	Type types.Type
}

// givens returns the values exprs give: one each, or each result of the one
// call or comma-ok expression that gives several.
func (c checker) givens(exprs []ast.Expr) []given {
	if len(exprs) == 1 {
		if tuple, ok := c.Pass.TypesInfo.TypeOf(exprs[0]).(*types.Tuple); ok {
			gs := make([]given, 0, tuple.Len())
			for v := range tuple.Variables() {
				gs = append(gs, given{Pos: exprs[0].Pos(), Type: v.Type()})
			}
			return gs
		}
	}
	gs := make([]given, 0, len(exprs))
	for _, e := range exprs {
		gs = append(gs, given{Pos: e.Pos(), Type: c.Pass.TypesInfo.TypeOf(e)})
	}
	return gs
}

// checkGiven reports g when it is given to something of type to, a value
// type, outside its parse function, and its own type is another. Go allows
// that only for an unnamed type with the same underlying type; an untyped
// constant already has the type it is given to, and is checkConstant's.
func (c checker) checkGiven(cur inspector.Cursor, g given, to types.Type) {
	if g.Type == nil || to == nil || types.Identical(g.Type, to) {
		return
	}
	tn, ok := c.valueType(to)
	if !ok || c.inParseOf(cur, tn) {
		return
	}
	c.Pass.Reportf(g.Pos, "value of type %s converted to value type %s outside its parse function: %s",
		typeName(g.Type), typeName(to), c.fix(tn))
}

// checkDeclared reports the values of a declaration that names its type,
// var d Digits = [3]int{…}.
func (c checker) checkDeclared(cur inspector.Cursor, spec *ast.ValueSpec) {
	if spec.Type == nil {
		return
	}
	to := c.Pass.TypesInfo.TypeOf(spec.Type)
	for _, g := range c.givens(spec.Values) {
		c.checkGiven(cur, g, to)
	}
}

// checkAssigned reports the values an assignment gives its operands,
// d = digits and d, err = f(). A := that defines its operand gives it the
// value's own type, and passes.
func (c checker) checkAssigned(cur inspector.Cursor, assign *ast.AssignStmt) {
	if assign.Tok != token.ASSIGN && assign.Tok != token.DEFINE {
		return
	}
	for i, g := range c.givens(assign.Rhs) {
		if i < len(assign.Lhs) {
			c.checkGiven(cur, g, c.Pass.TypesInfo.TypeOf(assign.Lhs[i]))
		}
	}
}

// checkReturned reports the values a return gives the results of the
// function declaration or literal around it.
func (c checker) checkReturned(cur inspector.Cursor, ret *ast.ReturnStmt) {
	sig := enclosingSignature(c.Pass, cur)
	if sig == nil {
		return
	}
	for i, g := range c.givens(ret.Results) {
		if i < sig.Results().Len() {
			c.checkGiven(cur, g, sig.Results().At(i).Type())
		}
	}
}

// checkArguments reports the values a call gives its callee's parameters,
// those of a generic callee as the call instantiates them. A call that
// spreads a slice, f(s...), gives no value a new type.
func (c checker) checkArguments(cur inspector.Cursor, call *ast.CallExpr) {
	tv := c.Pass.TypesInfo.Types[call.Fun]
	if tv.Type == nil || tv.IsType() || call.Ellipsis.IsValid() {
		return
	}
	sig, ok := tv.Type.Underlying().(*types.Signature)
	if !ok {
		return
	}
	for i, g := range c.givens(call.Args) {
		if to, ok := parameterType(sig, i); ok {
			c.checkGiven(cur, g, to)
		}
	}
}

// parameterType returns the type of the parameter that takes a call's
// argument i: for a variadic parameter, the type of one of its elements.
func parameterType(sig *types.Signature, i int) (types.Type, bool) {
	params := sig.Params()
	last := params.Len() - 1
	if !sig.Variadic() || i < last {
		if i > last {
			return nil, false
		}
		return params.At(i).Type(), true
	}
	slice, ok := params.At(last).Type().(*types.Slice)
	if !ok {
		return nil, false
	}
	return slice.Elem(), true
}

// checkSent reports the value a send gives a channel's element.
func (c checker) checkSent(cur inspector.Cursor, send *ast.SendStmt) {
	if ch, ok := c.underlying(send.Chan).(*types.Chan); ok {
		c.checkGiven(cur, c.givenBy(send.Value), ch.Elem())
	}
}

// checkIndexed reports the value an index expression gives a map's key.
func (c checker) checkIndexed(cur inspector.Cursor, index *ast.IndexExpr) {
	if m, ok := c.underlying(index.X).(*types.Map); ok {
		c.checkGiven(cur, c.givenBy(index.Index), m.Key())
	}
}

// checkElements reports the values a composite literal gives its fields,
// elements and keys.
func (c checker) checkElements(cur inspector.Cursor, lit *ast.CompositeLit) {
	t := literalType(c.Pass, lit)
	if t == nil {
		return
	}
	for i, elt := range lit.Elts {
		if kv, keyed := elt.(*ast.KeyValueExpr); keyed {
			c.checkKeyedElement(cur, t.Underlying(), kv)
		} else {
			c.checkPositionalElement(cur, t.Underlying(), i, elt)
		}
	}
}

// checkPositionalElement reports elt, written with no key at index i of a
// literal of underlying type u: field i of a struct, or an element of an
// array or slice.
func (c checker) checkPositionalElement(cur inspector.Cursor, u types.Type, i int, elt ast.Expr) {
	switch u := u.(type) {
	case *types.Struct:
		if i < u.NumFields() {
			c.checkGiven(cur, c.givenBy(elt), u.Field(i).Type())
		}
	case *types.Array:
		c.checkGiven(cur, c.givenBy(elt), u.Elem())
	case *types.Slice:
		c.checkGiven(cur, c.givenBy(elt), u.Elem())
	}
}

// checkKeyedElement reports kv, written with a key in a literal of
// underlying type u: the value of the struct field it names, the element of
// an array or slice at its index, or a map's key and value.
func (c checker) checkKeyedElement(cur inspector.Cursor, u types.Type, kv *ast.KeyValueExpr) {
	switch u := u.(type) {
	case *types.Struct:
		if field, ok := fieldNamed(u, kv.Key); ok {
			c.checkGiven(cur, c.givenBy(kv.Value), field.Type())
		}
	case *types.Array:
		c.checkGiven(cur, c.givenBy(kv.Value), u.Elem())
	case *types.Slice:
		c.checkGiven(cur, c.givenBy(kv.Value), u.Elem())
	case *types.Map:
		c.checkGiven(cur, c.givenBy(kv.Key), u.Key())
		c.checkGiven(cur, c.givenBy(kv.Value), u.Elem())
	}
}

// fieldNamed returns the field of s that key, a struct literal's key, names.
func fieldNamed(s *types.Struct, key ast.Expr) (*types.Var, bool) {
	name, ok := key.(*ast.Ident)
	if !ok {
		return nil, false
	}
	for field := range s.Fields() {
		if field.Name() == name.Name {
			return field, true
		}
	}
	return nil, false
}

// checkRanged reports the key and value a range clause assigns, with =, to
// operands declared before it. One that defines them, with :=, gives them
// the types it ranges over, and passes.
func (c checker) checkRanged(cur inspector.Cursor, stmt *ast.RangeStmt) {
	if stmt.Tok != token.ASSIGN {
		return
	}
	operands := []ast.Expr{stmt.Key, stmt.Value}
	for i, from := range rangeTypes(c.underlying(stmt.X)) {
		if operands[i] != nil {
			c.checkGiven(cur, given{Pos: operands[i].Pos(), Type: from}, c.Pass.TypesInfo.TypeOf(operands[i]))
		}
	}
}

// rangeTypes returns the types of the key and the value, in that order,
// that a range over a value of underlying type u gives: both, the key
// alone, or neither where the range clause's operands can't be of a value
// type's unnamed form.
func rangeTypes(u types.Type) []types.Type {
	switch u := u.(type) {
	case *types.Slice:
		return []types.Type{types.Typ[types.Int], u.Elem()}
	case *types.Array:
		return []types.Type{types.Typ[types.Int], u.Elem()}
	case *types.Pointer:
		if array, ok := u.Elem().Underlying().(*types.Array); ok {
			return []types.Type{types.Typ[types.Int], array.Elem()}
		}
	case *types.Map:
		return []types.Type{u.Key(), u.Elem()}
	case *types.Chan:
		return []types.Type{u.Elem()}
	case *types.Signature:
		return yieldTypes(u)
	}
	return nil
}

// yieldTypes returns the types of the parameters of the yield function that
// an iterator function, func(yield func(K, V) bool), takes: at most two.
func yieldTypes(iterator *types.Signature) []types.Type {
	if iterator.Params().Len() != 1 {
		return nil
	}
	yield, ok := iterator.Params().At(0).Type().Underlying().(*types.Signature)
	if !ok || yield.Params().Len() > 2 {
		return nil
	}
	ts := make([]types.Type, 0, yield.Params().Len())
	for v := range yield.Params().Variables() {
		ts = append(ts, v.Type())
	}
	return ts
}

// givenBy returns the value the one expression e gives.
func (c checker) givenBy(e ast.Expr) given {
	return given{Pos: e.Pos(), Type: c.Pass.TypesInfo.TypeOf(e)}
}

// underlying returns the underlying type of e's type, or nil when e has no
// type.
func (c checker) underlying(e ast.Expr) types.Type {
	t := c.Pass.TypesInfo.TypeOf(e)
	if t == nil {
		return nil
	}
	return t.Underlying()
}

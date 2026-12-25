package novalueconstructionoutsideparsefunction

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
)

// checkHelper reports a function declaration whose body only returns a
// literal of a value type, or its address, as its one result, which can't
// be a failure, and records the literal so that it isn't reported again.
func (c checker) checkHelper(decl *ast.FuncDecl) {
	if decl.Body == nil || len(decl.Body.List) != 1 {
		return
	}
	ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return
	}
	e := ast.Unparen(ret.Results[0])
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = ast.Unparen(u.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return
	}
	if fn, ok := c.Pass.TypesInfo.Defs[decl.Name].(*types.Func); !ok ||
		types.Identical(fn.Signature().Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
		return
	}
	tn, ok := c.valueType(literalType(c.Pass, lit))
	if !ok {
		return
	}
	c.Helpers[lit] = struct{}{}
	name := typeName(tn.Type())
	c.Pass.Reportf(decl.Name.Pos(),
		"%s can't fail and only fills a literal of value type %s: delete it, and write the literal in a parse function of %s from the values it parsed",
		decl.Name.Name, name, name)
}

// checkLiteral reports a composite literal of a value type outside its
// parse function, unless it is empty and returned beside a failure.
func (c checker) checkLiteral(cur inspector.Cursor, lit *ast.CompositeLit) {
	t := literalType(c.Pass, lit)
	tn, ok := c.valueType(t)
	if !ok || c.isHelperLiteral(lit) || c.inParseOf(cur, tn) {
		return
	}
	hint := ""
	if len(lit.Elts) == 0 {
		if c.Failures.ReturnedBesideFailure(cur) {
			return
		}
		hint = c.zeroHint(cur)
	}
	c.Pass.Reportf(lit.Pos(), "literal of value type %s outside its parse function: %s%s",
		typeName(t), c.fix(tn), hint)
}

// checkConversion reports a conversion to a value type outside its parse
// function, unless it makes a constant in a const declaration in the
// type's package, or a zero constant returned beside a failure.
func (c checker) checkConversion(cur inspector.Cursor, call *ast.CallExpr) {
	tv := c.Pass.TypesInfo.Types[call.Fun]
	if !tv.IsType() {
		return
	}
	tn, ok := c.valueType(tv.Type)
	if !ok || c.inParseOf(cur, tn) {
		return
	}
	v := c.Pass.TypesInfo.Types[call].Value
	if v != nil && c.inOwnConstDecl(cur, tn) {
		return
	}
	hint := ""
	if v != nil && isZero(v) {
		if c.Failures.ReturnedBesideFailure(cur) {
			return
		}
		hint = c.zeroHint(cur)
	}
	c.Pass.Reportf(call.Pos(), "conversion to value type %s outside its parse function: %s%s",
		typeName(tv.Type), c.fix(tn), hint)
}

// checkConstant reports the untyped constant expression e at cur when it
// is given a value type outside its parse function, unless it is in a
// const declaration in the type's package, compared, or a zero returned
// beside a failure. Only the outermost such expression is reported, and
// none that is the operand of a conversion or arithmetic reported in its
// place.
func (c checker) checkConstant(cur inspector.Cursor, e ast.Expr) {
	if _, ok := e.(*ast.ParenExpr); ok {
		return
	}
	tv, ok := c.Pass.TypesInfo.Types[e]
	if !ok || tv.Value == nil || !c.untypedConstant(e) {
		return
	}
	tn, ok := c.valueType(tv.Type)
	if !ok || c.coveredByParent(cur) || c.inParseOf(cur, tn) || c.inOwnConstDecl(cur, tn) || isCompared(cur) {
		return
	}
	hint := ""
	if isZero(tv.Value) {
		if c.Failures.ReturnedBesideFailure(cur) {
			return
		}
		hint = c.zeroHint(cur)
	}
	name := typeName(tv.Type)
	c.Pass.Reportf(e.Pos(),
		"constant converted to value type %s outside its parse function: use a constant of %s declared in its package, or %s%s",
		name, name, c.fix(tn), hint)
}

// coveredByParent reports whether what is around the expression at cur
// makes the value it is part of, and is reported, or allowed, in its
// place: an untyped constant expression of a value type, arithmetic of a
// value type, a conversion to one, or an operator assignment to one.
func (c checker) coveredByParent(cur inspector.Cursor) bool {
	u := unparen(cur)
	switch p := u.Parent().Node().(type) {
	case *ast.CallExpr:
		_, ok := c.valueType(c.Pass.TypesInfo.Types[p.Fun].Type)
		return ok && c.Pass.TypesInfo.Types[p.Fun].IsType() && u.ParentEdgeKind() == edge.CallExpr_Args
	case *ast.AssignStmt:
		_, ok := c.valueType(c.Pass.TypesInfo.TypeOf(p.Lhs[0]))
		return ok && isOperatorAssign(p.Tok)
	case ast.Expr:
		if _, ok := c.valueType(c.Pass.TypesInfo.TypeOf(p)); !ok {
			return false
		}
		return isArithmetic(p) || (c.Pass.TypesInfo.Types[p].Value != nil && c.untypedConstant(p))
	}
	return false
}

// checkArithmetic reports an arithmetic or bitwise expression e whose
// result is a value type, outside its parse function, unless it is a
// constant in a const declaration in the type's package. An untyped
// constant expression is checkConstant's, and only the outermost of
// nested arithmetic is reported.
func (c checker) checkArithmetic(cur inspector.Cursor, e ast.Expr) {
	if !isArithmetic(e) {
		return
	}
	tv := c.Pass.TypesInfo.Types[e]
	tn, ok := c.valueType(tv.Type)
	if !ok || (tv.Value != nil && c.untypedConstant(e)) {
		return
	}
	if c.inValueArithmetic(cur) || c.inParseOf(cur, tn) || (tv.Value != nil && c.inOwnConstDecl(cur, tn)) {
		return
	}
	c.reportArithmetic(e.Pos(), tn)
}

// inValueArithmetic reports whether the expression at cur is an operand of
// arithmetic whose result is a value type, which is reported in its place.
func (c checker) inValueArithmetic(cur inspector.Cursor) bool {
	p, ok := parentExpr(cur)
	if !ok || !isArithmetic(p) {
		return false
	}
	_, ok = c.valueType(c.Pass.TypesInfo.TypeOf(p))
	return ok
}

// checkAssign reports an operator assignment, such as p += 1, to an
// operand of a value type outside its parse function.
func (c checker) checkAssign(cur inspector.Cursor, assign *ast.AssignStmt) {
	if !isOperatorAssign(assign.Tok) {
		return
	}
	tn, ok := c.valueType(c.Pass.TypesInfo.TypeOf(assign.Lhs[0]))
	if !ok || c.inParseOf(cur, tn) {
		return
	}
	c.reportArithmetic(assign.Pos(), tn)
}

// checkIncDec reports ++ or -- on an operand of a value type outside its
// parse function.
func (c checker) checkIncDec(cur inspector.Cursor, stmt *ast.IncDecStmt) {
	tn, ok := c.valueType(c.Pass.TypesInfo.TypeOf(stmt.X))
	if !ok || c.inParseOf(cur, tn) {
		return
	}
	c.reportArithmetic(stmt.Pos(), tn)
}

func (c checker) reportArithmetic(pos token.Pos, tn *types.TypeName) {
	c.Pass.Reportf(pos,
		"arithmetic on value type %s makes a value no parse function checked: compute with its underlying type, then %s",
		typeName(tn.Type()), c.fix(tn))
}

// checkInstance reports each type argument of the instantiation named by
// id that is a value type, where the type parameter's constraint has a type
// term, or that holds a value, where the generic function or type is
// reflect's.
func (c checker) checkInstance(cur inspector.Cursor, id *ast.Ident) {
	inst, ok := c.Pass.TypesInfo.Instances[id]
	if !ok {
		return
	}
	obj := c.Pass.TypesInfo.Uses[id]
	if obj == nil {
		return
	}
	tparams := typeParams(obj)
	for i := range inst.TypeArgs.Len() {
		targ := inst.TypeArgs.At(i)
		if !c.Roles.HoldsValue(targ) || c.inParseOfHeld(cur, targ) {
			continue
		}
		c.checkReflected(id, obj, targ)
		if tparams != nil && i < tparams.Len() {
			c.checkConvertible(id, obj, tparams.At(i), targ)
		}
	}
}

// checkReflected reports targ, which holds a value and which the
// instantiation of obj named by id is given, when obj is reflect's.
func (c checker) checkReflected(id *ast.Ident, obj types.Object, targ types.Type) {
	if obj.Pkg() == nil || obj.Pkg().Path() != "reflect" {
		return
	}
	c.Pass.Reportf(id.Pos(),
		"%s is given type argument %s, which holds a value reflect can make without its parse function: read the value's fields instead of reflecting on it",
		c.objectName(obj), typeName(targ))
}

// checkConvertible reports targ, which the instantiation of obj named by id
// gives the type parameter tparam, when it is a value type and tparam's
// constraint has a type term. Only a type parameter that is the value type
// itself lets generic code make one: Go converts nothing to []Port but
// another []Port.
func (c checker) checkConvertible(id *ast.Ident, obj types.Object, tparam *types.TypeParam, targ types.Type) {
	if !c.Roles.IsValueType(targ) || !hasTypeTerm(tparam.Constraint()) {
		return
	}
	c.Pass.Reportf(id.Pos(),
		"type argument %s is a value type, and the constraint of %s's type parameter %s has a type term, so generic code can convert to it or compute with it: use a function whose constraint has only methods, or write the code for the type",
		typeName(targ), c.objectName(obj), tparam.Obj().Name())
}

// typeParams returns the type parameters of obj, a generic function or
// type, or nil.
func typeParams(obj types.Object) *types.TypeParamList {
	switch o := obj.(type) {
	case *types.Func:
		return o.Origin().Signature().TypeParams()
	case *types.TypeName:
		switch t := o.Type().(type) {
		case *types.Named:
			return t.TypeParams()
		case *types.Alias:
			return t.TypeParams()
		}
	}
	return nil
}

// checkReflectArgs reports each argument that holds a value in a call to a
// function or method of package reflect.
func (c checker) checkReflectArgs(cur inspector.Cursor, call *ast.CallExpr) {
	fn, ok := typeutil.Callee(c.Pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "reflect" {
		return
	}
	for _, arg := range call.Args {
		t := c.Pass.TypesInfo.TypeOf(arg)
		if t == nil || !c.Roles.HoldsValue(t) || c.inParseOfHeld(cur, t) {
			continue
		}
		c.Pass.Reportf(arg.Pos(),
			"%s is given %s, which holds a value reflect can make without its parse function: read the value's fields instead of reflecting on it",
			fn.FullName(), typeName(t))
	}
}

// zeroHint returns, for the zero value at cur when it is a result operand
// beside an error not proved non-nil, the way to make it pass, and ""
// otherwise.
func (c checker) zeroHint(cur inspector.Cursor) string {
	operand, ok := c.Failures.UnprovedError(cur)
	if !ok {
		return ""
	}
	return "; a zero value may be returned only beside an error known to be non-nil: " + provenfailures.ProveHint(operand)
}

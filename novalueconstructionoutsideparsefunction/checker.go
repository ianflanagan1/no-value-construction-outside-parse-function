package novalueconstructionoutsideparsefunction

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// checker holds what reporting a package needs.
type checker struct {
	Pass  *analysis.Pass
	Roles structroles.Result
	// Helpers holds each literal that a function which can't fail only
	// fills and returns. The function is reported in its place.
	Helpers map[*ast.CompositeLit]struct{}
	// Failures tells whether a return's last operand says the call failed.
	Failures provenfailures.Result
}

// isHelperLiteral reports whether lit is a literal that a function which
// can't fail only fills and returns.
func (c checker) isHelperLiteral(lit *ast.CompositeLit) bool {
	_, ok := c.Helpers[lit]
	return ok
}

// valueType returns the declared name of t, the origin of a generic type,
// when t is a value type.
func (c checker) valueType(t types.Type) (*types.TypeName, bool) {
	if t == nil || !c.Roles.IsValueType(t) {
		return nil, false
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil, false
	}
	return named.Origin().Obj(), true
}

// parseTarget returns the type cur is inside a parse function of: the
// innermost package-level function declaration around it, when that is a
// parse function.
func (c checker) parseTarget(cur inspector.Cursor) (*types.TypeName, bool) {
	for f := range cur.Enclosing((*ast.FuncDecl)(nil)) {
		decl, ok := f.Node().(*ast.FuncDecl)
		if !ok {
			return nil, false
		}
		fn, ok := c.Pass.TypesInfo.Defs[decl.Name].(*types.Func)
		if !ok {
			return nil, false
		}
		target, ok := c.Roles.ParseTarget(fn)
		if !ok {
			return nil, false
		}
		return target, true
	}
	return nil, false
}

// inParseOf reports whether cur is inside a parse function of tn.
func (c checker) inParseOf(cur inspector.Cursor, tn *types.TypeName) bool {
	target, ok := c.parseTarget(cur)
	return ok && target == tn
}

// inOwnConstDecl reports whether cur is inside a const declaration in
// tn's own package.
func (c checker) inOwnConstDecl(cur inspector.Cursor, tn *types.TypeName) bool {
	return tn.Pkg() == c.Pass.Pkg && inConstDecl(cur)
}

// inParseOfHeld reports whether cur is inside a parse function of a value
// type that t holds.
func (c checker) inParseOfHeld(cur inspector.Cursor, t types.Type) bool {
	target, ok := c.parseTarget(cur)
	return ok && holdsType(t, target)
}

// holdsType reports whether t is tn, or an instantiation of it, or an
// unnamed array, slice, map or chan whose key or element holds it, or an
// unnamed struct with a field that holds it.
func holdsType(t types.Type, tn *types.TypeName) bool {
	switch u := types.Unalias(t).(type) {
	case *types.Named:
		return u.Origin().Obj() == tn
	case *types.Array:
		return holdsType(u.Elem(), tn)
	case *types.Slice:
		return holdsType(u.Elem(), tn)
	case *types.Chan:
		return holdsType(u.Elem(), tn)
	case *types.Map:
		return holdsType(u.Key(), tn) || holdsType(u.Elem(), tn)
	case *types.Struct:
		for f := range u.Fields() {
			if holdsType(f.Type(), tn) {
				return true
			}
		}
	}
	return false
}

// untypedConstant reports whether e, a constant expression, is untyped in
// the source, so that its type comes from where it is used: a literal, an
// untyped named constant (true, false and iota among them), or an
// expression of these alone.
func (c checker) untypedConstant(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		return isUntypedConst(c.Pass.TypesInfo.Uses[x])
	case *ast.SelectorExpr:
		return isUntypedConst(c.Pass.TypesInfo.Uses[x.Sel])
	case *ast.ParenExpr:
		return c.untypedConstant(x.X)
	case *ast.UnaryExpr:
		return c.untypedConstant(x.X)
	case *ast.BinaryExpr:
		if !isArithmetic(x) {
			return true
		}
		return c.untypedConstant(x.X) && c.untypedConstant(x.Y)
	}
	return false
}

func isUntypedConst(obj types.Object) bool {
	k, ok := obj.(*types.Const)
	if !ok {
		return false
	}
	b, ok := k.Type().(*types.Basic)
	return ok && b.Info()&types.IsUntyped != 0
}

// typeName names t qualified by its package's name, as config.Port.
func typeName(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}

// objectName names obj, qualified by its package's name when it is
// another package's.
func (c checker) objectName(obj types.Object) string {
	if obj.Pkg() == nil || obj.Pkg() == c.Pass.Pkg {
		return obj.Name()
	}
	return obj.Pkg().Name() + "." + obj.Name()
}

// fix says where a value of tn comes from: the parse functions of tn that
// the package can call, or, when it can call none, the package that
// declares tn, or, when that is this package, a parse function to write.
func (c checker) fix(tn *types.TypeName) string {
	var names []string
	scope := tn.Pkg().Scope()
	for _, name := range scope.Names() {
		fn, ok := scope.Lookup(name).(*types.Func)
		if !ok || (tn.Pkg() != c.Pass.Pkg && !fn.Exported()) {
			continue
		}
		if target, ok := c.Roles.ParseTarget(fn); ok && target == tn {
			names = append(names, c.objectName(fn))
		}
	}
	switch {
	case len(names) > 0:
		return "get it from " + strings.Join(names, " or ")
	case tn.Pkg() != c.Pass.Pkg:
		return "get it from a function of package " + tn.Pkg().Name() + " that calls its parse function"
	}
	return "give it a parse function, Parse… or parse…, returning (" + typeName(tn.Type()) + ", error), and get it from that"
}

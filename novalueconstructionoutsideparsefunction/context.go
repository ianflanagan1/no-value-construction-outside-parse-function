package novalueconstructionoutsideparsefunction

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
)

// The functions here, down to isZero, are copied from no-zero-values'
// context.go and forms.go, and failure.go from its failure.go, so that a
// zero result beside a failure passes exactly as it does there. isCompared
// also takes the ordering operators.

// unparen returns the cursor of the outermost parenthesised expression
// around the expression at cur, or cur when there is none.
func unparen(cur inspector.Cursor) inspector.Cursor {
	for {
		if _, ok := cur.Parent().Node().(*ast.ParenExpr); !ok {
			return cur
		}
		cur = cur.Parent()
	}
}

// enclosingSignature returns the signature of the innermost function
// declaration or literal around cur, or nil when there is none.
func enclosingSignature(pass *analysis.Pass, cur inspector.Cursor) *types.Signature {
	for f := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		switch n := f.Node().(type) {
		case *ast.FuncDecl:
			if fn, ok := pass.TypesInfo.Defs[n.Name].(*types.Func); ok {
				return fn.Signature()
			}
			return nil
		case *ast.FuncLit:
			sig, _ := pass.TypesInfo.TypeOf(n).(*types.Signature)
			return sig
		}
	}
	return nil
}

// isCompared reports whether the expression at cur is an operand of a
// comparison, ==, !=, <, <=, > or >=, or a value a switch case compares
// with.
func isCompared(cur inspector.Cursor) bool {
	cur = unparen(cur)
	switch p := cur.Parent().Node().(type) {
	case *ast.BinaryExpr:
		switch p.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return true
		default:
			return false
		}
	case *ast.CaseClause:
		return cur.ParentEdgeKind() == edge.CaseClause_List
	}
	return false
}

// inConstDecl reports whether cur is inside a const declaration.
func inConstDecl(cur inspector.Cursor) bool {
	for d := range cur.Enclosing((*ast.GenDecl)(nil)) {
		if g, ok := d.Node().(*ast.GenDecl); ok {
			return g.Tok == token.CONST
		}
	}
	return false
}

func isZero(v constant.Value) bool {
	switch v.Kind() {
	case constant.Bool:
		return !constant.BoolVal(v)
	case constant.String:
		return constant.StringVal(v) == ""
	case constant.Int, constant.Float, constant.Complex:
		return constant.Sign(v) == 0
	case constant.Unknown:
		return false
	}
	return false
}

// literalType returns the type of lit, through the pointer an elided &T{}
// has.
func literalType(pass *analysis.Pass, lit *ast.CompositeLit) types.Type {
	t := pass.TypesInfo.TypeOf(lit)
	if t == nil {
		return nil
	}
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	return t
}

// parentExpr returns the expression around the expression at cur, past
// any parentheses, and reports false when what is around it isn't an
// expression.
func parentExpr(cur inspector.Cursor) (ast.Expr, bool) {
	e, ok := unparen(cur).Parent().Node().(ast.Expr)
	if !ok {
		return nil, false
	}
	return e, true
}

// isArithmetic reports whether e is an arithmetic or bitwise expression:
// binary + - * / % & | ^ << >> &^, or unary - + ^.
func isArithmetic(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.QUO, token.REM,
			token.AND, token.OR, token.XOR, token.SHL, token.SHR, token.AND_NOT:
			return true
		default:
			return false
		}
	case *ast.UnaryExpr:
		switch x.Op {
		case token.SUB, token.ADD, token.XOR:
			return true
		default:
			return false
		}
	}
	return false
}

// isOperatorAssign reports whether tok is an operator assignment, such as
// += or <<=.
func isOperatorAssign(tok token.Token) bool {
	switch tok {
	case token.ADD_ASSIGN, token.SUB_ASSIGN, token.MUL_ASSIGN, token.QUO_ASSIGN, token.REM_ASSIGN,
		token.AND_ASSIGN, token.OR_ASSIGN, token.XOR_ASSIGN, token.SHL_ASSIGN, token.SHR_ASSIGN,
		token.AND_NOT_ASSIGN:
		return true
	default:
		return false
	}
}

// hasTypeTerm reports whether the constraint c restricts its type set with
// a type term, ~T or T, alone, in a union or in an interface it embeds, so
// that generic code may convert a value to the type parameter.
func hasTypeTerm(c types.Type) bool {
	iface, ok := c.Underlying().(*types.Interface)
	if !ok {
		return true
	}
	for e := range iface.EmbeddedTypes() {
		if _, isUnion := e.(*types.Union); isUnion {
			return true
		}
		if _, isIface := e.Underlying().(*types.Interface); !isIface || hasTypeTerm(e) {
			return true
		}
	}
	return false
}

// Package novalueconstructionoutsideparsefunction reports code that makes a value
// of a value type outside that type's parse function, so that every value
// that exists came from one.
//
// Value types, parse functions and project types are the struct-roles
// library's (github.com/ianflanagan1/go-facts-struct-roles): a value type
// is a project value struct, or a project named type whose underlying type
// is basic or an array of value-safe elements; a parse function of T is a
// package-level function in T's package, not in a _test.go file, named
// Parse or parse, alone or followed by an upper-case letter and more, that
// returns (T, error). Code is inside the parse function of T when the
// innermost package-level function declaration around it is one, function
// literals within it included.
//
// Outside the parse function of the value type concerned, it reports:
//   - a composite literal of a value type, T{…}, &T{…}, or an element of a
//     larger literal with its type left out;
//   - a conversion to a value type, from any type;
//   - an untyped constant given a value type (var p Port = 99999, f(1) for
//     a Port parameter, return 5, nil), except in a const declaration in
//     the type's package, as an operand of a comparison, or as a switch
//     case value; a typed constant is never reported;
//   - arithmetic or bitwise operations whose result is a value type,
//     ++, -- and operator assignments on one;
//   - a type argument that holds a value, where the type parameter's
//     constraint has a type term, since generic code may then convert to
//     it;
//   - a call to package reflect with an argument or type argument that
//     holds a value;
//   - a value of an unnamed struct or array type given to a value type, which
//     Go assigns with no conversion written (var d Digits = [3]int{…}): as a
//     declared variable, an assignment, a result, an argument, a channel
//     send, an element or key of a literal, a map index or a range clause
//     that assigns.
//
// It also reports, even in the type's own package, a function that can't
// fail and only fills a literal of a value type, as newServer(h, p) does.
//
// An empty literal, or a zero constant, returned as a result other than the
// last beside an error proved non-nil or a literal false passes, exactly as
// no-zero-values allows it: both take what is proved from the
// proven-failures library (github.com/ianflanagan1/go-facts-proven-failures).
package novalueconstructionoutsideparsefunction

import (
	"errors"
	"flag"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// NewAnalyzer returns the analyzer. structrolesAnalyzer is the analyzer structroles.NewAnalyzer returns.
// A program that runs this analyzer beside others built on struct-roles
// passes each of them the same one, since only one analyzer in a program
// may register struct-roles' fact type. provenfailuresAnalyzer is the
// analyzer provenfailures.NewAnalyzer returns, which such a program shares
// too, so that it works out its proofs once.
func NewAnalyzer(structrolesAnalyzer *analysis.Analyzer, provenfailuresAnalyzer *analysis.Analyzer) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "novalueconstructionoutsideparsefunction",
		Doc:              `reports code that makes a value of a value type outside its parse function`,
		Requires:         []*analysis.Analyzer{inspect.Analyzer, structrolesAnalyzer, provenfailuresAnalyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("novalueconstructionoutsideparsefunction", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
			if !ok {
				return nil, errors.New("novalueconstructionoutsideparsefunction: no inspector result")
			}
			res, ok := pass.ResultOf[structrolesAnalyzer].(structroles.Result)
			if !ok {
				return nil, errors.New("novalueconstructionoutsideparsefunction: no structroles result")
			}
			failures, ok := pass.ResultOf[provenfailuresAnalyzer].(provenfailures.Result)
			if !ok {
				return nil, errors.New("novalueconstructionoutsideparsefunction: no provenfailures result")
			}
			c := checker{Pass: pass, Roles: res, Helpers: map[*ast.CompositeLit]struct{}{}, Failures: failures}
			for cur := range in.Root().Preorder() {
				c.visit(cur)
			}
			return nil, nil
		},
	}
}

// visit reports what the node at cur makes.
func (c checker) visit(cur inspector.Cursor) {
	switch n := cur.Node().(type) {
	case *ast.FuncDecl:
		c.checkHelper(n)
	case *ast.CompositeLit:
		c.checkLiteral(cur, n)
		c.checkElements(cur, n)
	case *ast.CallExpr:
		c.checkConversion(cur, n)
		c.checkReflectArgs(cur, n)
		c.checkArguments(cur, n)
	case *ast.BinaryExpr:
		c.checkArithmetic(cur, n)
	case *ast.UnaryExpr:
		c.checkArithmetic(cur, n)
	case *ast.AssignStmt:
		c.checkAssign(cur, n)
		c.checkAssigned(cur, n)
	case *ast.IncDecStmt:
		c.checkIncDec(cur, n)
	case *ast.Ident:
		c.checkInstance(cur, n)
	case *ast.ValueSpec:
		c.checkDeclared(cur, n)
	case *ast.ReturnStmt:
		c.checkReturned(cur, n)
	case *ast.SendStmt:
		c.checkSent(cur, n)
	case *ast.IndexExpr:
		c.checkIndexed(cur, n)
	case *ast.RangeStmt:
		c.checkRanged(cur, n)
	}
	if e, ok := cur.Node().(ast.Expr); ok {
		c.checkConstant(cur, e)
	}
}

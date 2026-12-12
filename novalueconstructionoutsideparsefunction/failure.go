package novalueconstructionoutsideparsefunction

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// The code in this file is copied from go-analyzer-no-zero-values'
// nozerovalues/failure.go, all but its report of package-level error
// variables that may be nil, so that a zero value beside a failure passes
// here exactly when it passes there. A change to one copy is made to the
// other. proveHint in rules.go is copied from its checker.go too.

// failures tells whether the last operand of a return says that the call
// failed, so that the zero values beside it are never read.
type failures struct {
	Pass *analysis.Pass
	// Writes holds, for each variable, the positions where the package
	// assigns to it, outside its declaration.
	Writes map[*types.Var][]token.Pos
	// Unstable holds true for each variable whose address is taken, or
	// that a function literal assigns to without declaring it: code that
	// a check of it can't see may change it.
	Unstable map[*types.Var]bool
	// Sentinels holds true for each package-level error variable of the
	// package whose initial value is non-nil and that no code assigns to.
	Sentinels map[*types.Var]bool
	// Helpers holds true for each function of the package whose one result
	// is an error that each of its returns proves non-nil.
	Helpers map[*types.Func]bool
	// Defs holds, for each local variable, the values its declaration and
	// assignments give it, when each gives it one value alone.
	Defs map[*types.Var][]ast.Expr
	// Undefined holds true for each variable that something gives a value
	// Defs can't hold: a declaration with no value, an assignment of one of
	// several results, an operator assignment, a range clause or an address
	// taken.
	Undefined map[*types.Var]bool
	// Defined holds true for each local error variable whose every value,
	// in its declaration and each assignment, is proved non-nil wherever
	// it is, and that nothing out of sight changes.
	Defined map[*types.Var]bool
}

func newFailures(pass *analysis.Pass, in *inspector.Inspector) failures {
	f := failures{
		Pass:      pass,
		Writes:    map[*types.Var][]token.Pos{},
		Unstable:  map[*types.Var]bool{},
		Sentinels: map[*types.Var]bool{},
		Helpers:   map[*types.Func]bool{},
		Defs:      map[*types.Var][]ast.Expr{},
		Undefined: map[*types.Var]bool{},
		Defined:   map[*types.Var]bool{},
	}
	f.recordWrites(in)
	f.recordProofs(in)
	return f
}

// recordWrites fills Writes, Unstable, Defs and Undefined.
func (f failures) recordWrites(in *inspector.Inspector) {
	kinds := []ast.Node{
		(*ast.AssignStmt)(nil), (*ast.IncDecStmt)(nil), (*ast.RangeStmt)(nil), (*ast.UnaryExpr)(nil), (*ast.ValueSpec)(nil),
	}
	for cur := range in.Root().Preorder(kinds...) {
		switch n := cur.Node().(type) {
		case *ast.AssignStmt:
			single := (n.Tok == token.ASSIGN || n.Tok == token.DEFINE) && len(n.Lhs) == len(n.Rhs)
			for i, lhs := range n.Lhs {
				f.write(cur, lhs)
				if single {
					f.define(lhs, n.Rhs[i])
				} else {
					f.undefine(lhs)
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if len(n.Values) == len(n.Names) {
					f.define(name, n.Values[i])
				} else {
					f.undefine(name)
				}
			}
		case *ast.IncDecStmt:
			f.write(cur, n.X)
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				f.write(cur, n.Key)
				f.write(cur, n.Value)
			}
			f.undefine(n.Key)
			f.undefine(n.Value)
		case *ast.UnaryExpr:
			if v := f.variable(n.X); v != nil && n.Op == token.AND {
				f.Unstable[v] = true
				f.Undefined[v] = true
				f.Writes[v] = append(f.Writes[v], n.Pos())
			}
		}
	}
}

// define records value as one that the declaration or assignment of the
// variable lhs names gives it.
func (f failures) define(lhs, value ast.Expr) {
	if v := f.assigned(lhs); v != nil {
		f.Defs[v] = append(f.Defs[v], value)
	}
}

// undefine records that the variable lhs names, if any, is given a value
// that Defs can't hold.
func (f failures) undefine(lhs ast.Expr) {
	if v := f.assigned(lhs); v != nil {
		f.Undefined[v] = true
	}
}

// assigned returns the variable that lhs, the left of a declaration or
// assignment, names, whether it declares it or uses it, or nil.
func (f failures) assigned(lhs ast.Expr) *types.Var {
	if lhs == nil {
		return nil
	}
	id, ok := ast.Unparen(lhs).(*ast.Ident)
	if !ok {
		return nil
	}
	obj := f.Pass.TypesInfo.Defs[id]
	if obj == nil {
		obj = f.Pass.TypesInfo.Uses[id]
	}
	v, _ := obj.(*types.Var)
	return v
}

// write records an assignment, at cur, to the expression e when it names
// a variable.
func (f failures) write(cur inspector.Cursor, e ast.Expr) {
	v := f.variable(e)
	if v == nil {
		return
	}
	f.Writes[v] = append(f.Writes[v], e.Pos())
	if lit := innermostFuncLit(cur); lit != nil && (v.Pos() < lit.Pos() || v.Pos() >= lit.End()) {
		f.Unstable[v] = true
	}
}

// innermostFuncLit returns the innermost function literal around cur, or
// nil when there is none.
func innermostFuncLit(cur inspector.Cursor) ast.Node {
	for lit := range cur.Enclosing((*ast.FuncLit)(nil)) {
		return lit.Node()
	}
	return nil
}

// variable returns the variable that e names, or nil. A name that a short
// variable declaration declares isn't a use, so it gives nil; one it
// redeclares is.
func (f failures) variable(e ast.Expr) *types.Var {
	if e == nil {
		return nil
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := f.Pass.TypesInfo.Uses[id].(*types.Var)
	return v
}

// recordProofs fills Sentinels and Helpers. Each starts with every
// candidate and loses those whose values aren't proved non-nil, until none
// is lost, so that a sentinel may be built by a helper, a helper may
// return a sentinel, and a helper may call itself.
func (f failures) recordProofs(in *inspector.Inspector) {
	inits := map[*types.Var]ast.Expr{}
	for _, init := range f.Pass.TypesInfo.InitOrder {
		if len(init.Lhs) == 1 && isErrorInterface(init.Lhs[0].Type()) && len(f.Writes[init.Lhs[0]]) == 0 {
			inits[init.Lhs[0]] = init.Rhs
			f.Sentinels[init.Lhs[0]] = true
		}
	}
	returns := f.helperReturns(in)
	for fn := range returns {
		f.Helpers[fn] = true
	}
	for v, defs := range f.Defs {
		if len(defs) > 0 && !f.Undefined[v] && !f.Unstable[v] && isErrorInterface(v.Type()) && v.Parent() != f.Pass.Pkg.Scope() {
			f.Defined[v] = true
		}
	}
	for lost := true; lost; {
		lost = false
		for v, rhs := range inits {
			if f.Sentinels[v] && !f.nonNil(rhs) {
				delete(f.Sentinels, v)
				lost = true
			}
		}
		for fn, rets := range returns {
			if f.Helpers[fn] && !f.allNonNil(rets) {
				delete(f.Helpers, fn)
				lost = true
			}
		}
		for v := range f.Defined {
			if !f.allDefsNonNil(f.Defs[v]) {
				delete(f.Defined, v)
				lost = true
			}
		}
	}
}

// allDefsNonNil reports whether each of defs is proved non-nil wherever it
// is.
func (f failures) allDefsNonNil(defs []ast.Expr) bool {
	for _, e := range defs {
		if !f.nonNil(e) {
			return false
		}
	}
	return true
}

// helperReturns maps each function the package declares whose one result
// is an error to the cursors of its returns, leaving out a function with a
// bare return.
func (f failures) helperReturns(in *inspector.Inspector) map[*types.Func][]inspector.Cursor {
	returns := map[*types.Func][]inspector.Cursor{}
	for decl := range in.Root().Preorder((*ast.FuncDecl)(nil)) {
		fd, ok := decl.Node().(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		fn, ok := f.Pass.TypesInfo.Defs[fd.Name].(*types.Func)
		if !ok || fn.Signature().Results().Len() != 1 || !types.Identical(fn.Signature().Results().At(0).Type(), errorType()) {
			continue
		}
		if rets, ok := ownReturns(decl); ok {
			returns[fn] = rets
		}
	}
	return returns
}

// ownReturns returns the cursors of the returns in the function declared at
// decl, leaving out those of function literals within it, beside true, or
// nil beside false when one of them is bare.
func ownReturns(decl inspector.Cursor) ([]inspector.Cursor, bool) {
	var rets []inspector.Cursor
	bare := false
	decl.Inspect([]ast.Node{(*ast.FuncLit)(nil), (*ast.ReturnStmt)(nil)}, func(cur inspector.Cursor) bool {
		ret, ok := cur.Node().(*ast.ReturnStmt)
		if !ok {
			return false
		}
		rets = append(rets, cur)
		bare = bare || len(ret.Results) == 0
		return true
	})
	if bare {
		return nil, false
	}
	return rets, true
}

// allNonNil reports whether the error each return at rets returns is
// proved non-nil there.
func (f failures) allNonNil(rets []inspector.Cursor) bool {
	for _, cur := range rets {
		ret, ok := cur.Node().(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 || !f.nonNilAt(cur, ret.Results[0]) {
			return false
		}
	}
	return true
}

// isAllowedReturn reports whether the expression at cur is a result operand
// of a return, other than the last, beside a last operand that says the
// call failed: an error proved non-nil, or the literal false for a bool.
func (f failures) isAllowedReturn(cur inspector.Cursor) bool {
	cur = unparen(cur)
	operand, t, ok := f.status(cur)
	if !ok {
		return false
	}
	if types.Identical(t, errorType()) {
		return f.nonNilAt(cur, operand)
	}
	if types.Identical(t, types.Typ[types.Bool]) {
		id, ok := ast.Unparen(operand).(*ast.Ident)
		return ok && f.Pass.TypesInfo.Uses[id] == types.Universe.Lookup("false")
	}
	return false
}

// unprovedError returns the last operand of the return whose result
// operand, other than the last, is the expression at cur, when that
// operand is an error that isn't the literal nil and isn't proved non-nil
// there. It returns nil otherwise.
func (f failures) unprovedError(cur inspector.Cursor) ast.Expr {
	cur = unparen(cur)
	operand, t, ok := f.status(cur)
	if !ok || !types.Identical(t, errorType()) || f.isNil(operand) || f.nonNilAt(cur, operand) {
		return nil
	}
	return operand
}

// status returns, for the expression at cur when it is a result operand
// of a return other than the last, the return's last operand and the type
// of the last result, beside true.
func (f failures) status(cur inspector.Cursor) (ast.Expr, types.Type, bool) {
	ek, i := cur.ParentEdge()
	if ek != edge.ReturnStmt_Results {
		return nil, nil, false
	}
	ret, ok := cur.Parent().Node().(*ast.ReturnStmt)
	if !ok {
		return nil, nil, false
	}
	last := len(ret.Results) - 1
	if i == last {
		return nil, nil, false
	}
	sig := enclosingSignature(f.Pass, cur)
	if sig == nil || sig.Results().Len() != len(ret.Results) {
		return nil, nil, false
	}
	return ret.Results[last], sig.Results().At(last).Type(), true
}

// nonNilAt reports whether the error e is non-nil where cur is: it is
// non-nil wherever it is; or it is a local variable that a check around
// cur proved non-nil; or it is errors.Join of arguments of which one is
// non-nil wherever it is, or of local variables that a check around cur
// proved one of non-nil.
func (f failures) nonNilAt(cur inspector.Cursor, e ast.Expr) bool {
	if f.nonNil(e) {
		return true
	}
	if v := f.local(e); v != nil {
		return f.guarded(cur, []*types.Var{v})
	}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || calleeName(f.Pass, call) != "errors.Join" || call.Ellipsis.IsValid() {
		return false
	}
	var vs []*types.Var
	for _, arg := range call.Args {
		if f.nonNil(arg) {
			return true
		}
		if v := f.local(arg); v != nil {
			vs = append(vs, v)
		}
	}
	return len(vs) > 0 && f.guarded(cur, vs)
}

// local returns the local variable that e names, or nil.
func (f failures) local(e ast.Expr) *types.Var {
	v := f.variable(e)
	if v == nil || v.IsField() || v.Parent() == f.Pass.Pkg.Scope() {
		return nil
	}
	return v
}

// nonNil reports whether the error e is non-nil wherever it is evaluated:
// a value of a type that isn't an interface, which an interface holding it
// never equals nil for; a call to errors.New, fmt.Errorf or a helper; or a
// sentinel.
func (f failures) nonNil(e ast.Expr) bool {
	e = ast.Unparen(e)
	tv, ok := f.Pass.TypesInfo.Types[e]
	if !ok || tv.IsNil() {
		return false
	}
	if !types.IsInterface(tv.Type) {
		return true
	}
	switch x := e.(type) {
	case *ast.CallExpr:
		fn, ok := typeutil.Callee(f.Pass.TypesInfo, x).(*types.Func)
		return ok && (fn.FullName() == "errors.New" || fn.FullName() == "fmt.Errorf" || f.Helpers[fn])
	case *ast.Ident:
		obj := f.Pass.TypesInfo.Uses[x]
		v, isVar := obj.(*types.Var)
		return f.isSentinel(obj) || (isVar && f.Defined[v])
	case *ast.SelectorExpr:
		return f.isSentinel(f.Pass.TypesInfo.Uses[x.Sel])
	}
	return false
}

// isSentinel reports whether obj is a package-level error variable that is
// never nil: one of this package's that Sentinels holds, or one of another
// package's. In another package of the module this analyzer reports one
// that may be nil where it is declared; another module's is trusted.
func (f failures) isSentinel(obj types.Object) bool {
	v, ok := obj.(*types.Var)
	if !ok || v.IsField() || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
		return false
	}
	if v.Pkg() == f.Pass.Pkg {
		return f.Sentinels[v]
	}
	return true
}

// guarded reports whether a check around cur, in the same function, proves
// one of the local variables vs non-nil: an if whose condition, when true,
// proves it and whose body holds cur; an if whose condition, when false,
// proves it and whose else holds cur; a case of a switch that proves it;
// or an earlier if in a block that holds cur whose condition, when false,
// proves it and whose body always leaves the block. The branch or the rest
// of the block that holds cur must not assign to any of vs, and nothing
// out of sight may: no function literal assigns to one and no address of
// one is taken.
func (f failures) guarded(cur inspector.Cursor, vs []*types.Var) bool {
	for _, v := range vs {
		if f.Unstable[v] {
			return false
		}
	}
	for child := cur; ; {
		parent := child.Parent()
		switch p := parent.Node().(type) {
		case nil, *ast.FuncDecl, *ast.FuncLit:
			return false
		case *ast.IfStmt:
			switch child.ParentEdgeKind() {
			case edge.IfStmt_Body:
				if f.trueProves(p.Cond, vs) && !f.writtenIn(vs, p.Body) {
					return true
				}
			case edge.IfStmt_Else:
				if f.falseProves(p.Cond, vs) && !f.writtenIn(vs, p.Else) {
					return true
				}
			}
		case *ast.CaseClause:
			if child.ParentEdgeKind() == edge.CaseClause_Body &&
				((f.caseProves(parent, p, vs) && !f.writtenIn(vs, p)) || f.leftEarly(child, p.Body, p, vs)) {
				return true
			}
		case *ast.CommClause:
			if child.ParentEdgeKind() == edge.CommClause_Body && f.leftEarly(child, p.Body, p, vs) {
				return true
			}
		case *ast.BlockStmt:
			if child.ParentEdgeKind() == edge.BlockStmt_List && f.leftEarly(child, p.List, p, vs) {
				return true
			}
		}
		child = parent
	}
}

// caseProves reports whether the case clause cc, at cur, is entered only
// when one of vs is non-nil: in a switch with no tag, its one expression
// proves it; in a switch on one of vs, it lists only errors proved
// non-nil, or it is the default and another case lists nil. The clause
// before it must not fall through into it.
func (f failures) caseProves(cur inspector.Cursor, cc *ast.CaseClause, vs []*types.Var) bool {
	s, ok := cur.Parent().Parent().Node().(*ast.SwitchStmt)
	if !ok || fallenInto(s, cc) {
		return false
	}
	if s.Tag == nil {
		return len(cc.List) == 1 && f.trueProves(cc.List[0], vs)
	}
	if !slices.Contains(vs, f.variable(s.Tag)) {
		return false
	}
	if cc.List == nil {
		return f.listsNil(s)
	}
	for _, e := range cc.List {
		if !f.nonNil(e) {
			return false
		}
	}
	return true
}

// fallenInto reports whether the clause before cc in the switch s ends
// with fallthrough.
func fallenInto(s *ast.SwitchStmt, cc *ast.CaseClause) bool {
	i := slices.Index(s.Body.List, ast.Stmt(cc))
	if i <= 0 {
		return false
	}
	prev, ok := s.Body.List[i-1].(*ast.CaseClause)
	if !ok || len(prev.Body) == 0 {
		return false
	}
	b, ok := prev.Body[len(prev.Body)-1].(*ast.BranchStmt)
	return ok && b.Tok == token.FALLTHROUGH
}

// listsNil reports whether a case of the switch s lists nil.
func (f failures) listsNil(s *ast.SwitchStmt) bool {
	for _, stmt := range s.Body.List {
		if cc, ok := stmt.(*ast.CaseClause); ok && slices.ContainsFunc(cc.List, f.isNil) {
			return true
		}
	}
	return false
}

// leftEarly reports whether an if before child, among the statements in
// list of block, leaves block whenever its condition is true and is false only
// when one of vs is non-nil, with nothing assigning to vs after it in
// block. A function with a goto could jump past the if, so none counts.
func (f failures) leftEarly(child inspector.Cursor, list []ast.Stmt, block ast.Node, vs []*types.Var) bool {
	_, i := child.ParentEdge()
	if i < 0 || hasGoto(child) {
		return false
	}
	for _, stmt := range list[:i] {
		ifs, ok := stmt.(*ast.IfStmt)
		if !ok || ifs.Else != nil || !f.leaves(ifs.Body) || !f.falseProves(ifs.Cond, vs) {
			continue
		}
		if !f.writtenBetween(vs, ifs.End(), block.End()) {
			return true
		}
	}
	return false
}

// leaves reports whether the block body always leaves the statements
// around it: its last statement is a return, a break, a continue or a call
// to panic.
func (f failures) leaves(body *ast.BlockStmt) bool {
	if len(body.List) == 0 {
		return false
	}
	switch last := body.List[len(body.List)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		return last.Tok == token.BREAK || last.Tok == token.CONTINUE
	case *ast.ExprStmt:
		call, ok := last.X.(*ast.CallExpr)
		if !ok {
			return false
		}
		id, ok := ast.Unparen(call.Fun).(*ast.Ident)
		return ok && f.Pass.TypesInfo.Uses[id] == types.Universe.Lookup("panic")
	}
	return false
}

// hasGoto reports whether the function around cur holds a goto.
func hasGoto(cur inspector.Cursor) bool {
	for fn := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		found := false
		ast.Inspect(fn.Node(), func(n ast.Node) bool {
			if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
				found = true
			}
			return !found
		})
		return found
	}
	return false
}

// writtenIn reports whether the package assigns to one of vs inside node.
func (f failures) writtenIn(vs []*types.Var, node ast.Node) bool {
	return f.writtenBetween(vs, node.Pos(), node.End())
}

// writtenBetween reports whether the package assigns to one of vs at a
// position from start up to end.
func (f failures) writtenBetween(vs []*types.Var, start, end token.Pos) bool {
	for _, v := range vs {
		for _, pos := range f.Writes[v] {
			if pos >= start && pos < end {
				return true
			}
		}
	}
	return false
}

// trueProves reports whether cond being true proves one of vs non-nil:
// v != nil, errors.As(v, …) or errors.Is(v, a non-nil error) for one of
// them; either side of &&; both sides of ||; or the negation of a
// condition whose being false proves it.
func (f failures) trueProves(cond ast.Expr, vs []*types.Var) bool {
	switch x := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LAND:
			return f.trueProves(x.X, vs) || f.trueProves(x.Y, vs)
		case token.LOR:
			return f.trueProves(x.X, vs) && f.trueProves(x.Y, vs)
		case token.NEQ:
			return f.comparesWithNil(x, vs)
		}
	case *ast.UnaryExpr:
		return x.Op == token.NOT && f.falseProves(x.X, vs)
	case *ast.CallExpr:
		if len(x.Args) != 2 || !slices.Contains(vs, f.variable(x.Args[0])) {
			return false
		}
		switch calleeName(f.Pass, x) {
		case "errors.As":
			return true
		case "errors.Is":
			return f.nonNil(x.Args[1])
		}
	}
	return false
}

// falseProves reports whether cond being false proves one of vs non-nil:
// v == nil for one of them; either side of ||; both sides of &&; or the
// negation of a condition whose being true proves it.
func (f failures) falseProves(cond ast.Expr, vs []*types.Var) bool {
	switch x := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		switch x.Op {
		case token.LOR:
			return f.falseProves(x.X, vs) || f.falseProves(x.Y, vs)
		case token.LAND:
			return f.falseProves(x.X, vs) && f.falseProves(x.Y, vs)
		case token.EQL:
			return f.comparesWithNil(x, vs)
		}
	case *ast.UnaryExpr:
		return x.Op == token.NOT && f.trueProves(x.X, vs)
	}
	return false
}

// comparesWithNil reports whether b compares one of vs with nil, on
// either side.
func (f failures) comparesWithNil(b *ast.BinaryExpr, vs []*types.Var) bool {
	return (slices.Contains(vs, f.variable(b.X)) && f.isNil(b.Y)) || (f.isNil(b.X) && slices.Contains(vs, f.variable(b.Y)))
}

func (f failures) isNil(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	_, isNil := f.Pass.TypesInfo.Uses[id].(*types.Nil)
	return isNil
}

// calleeName returns the full name of the function call calls, as
// errors.New, or "" when it calls no declared function.
func calleeName(pass *analysis.Pass, call *ast.CallExpr) string {
	if fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func); ok {
		return fn.FullName()
	}
	return ""
}

func errorType() types.Type { return types.Universe.Lookup("error").Type() }

// isErrorInterface reports whether t is an interface type that implements
// error, such as error itself.
func isErrorInterface(t types.Type) bool {
	iface, ok := errorType().Underlying().(*types.Interface)
	return ok && types.IsInterface(t) && types.Implements(t, iface)
}

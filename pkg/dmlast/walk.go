// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

// Visitor defines the Visit method invoked by Walk for each AST node.
// If Visit returns a non-nil visitor w, Walk recurses into the node's children
// using w and calls w.Visit(nil) after finishing all children.
type Visitor interface {
	Visit(node Node) (w Visitor)
}

// Walk traverses an AST in depth-first pre-order starting at node.
func Walk(node Node, v Visitor) {
	if node == nil || isNilNode(node) {
		return
	}
	if v = v.Visit(node); v == nil {
		return
	}
	walkChildren(node, v)
	v.Visit(nil)
}

// Inspect traverses an AST in depth-first order, calling fn(n) for each node.
// If fn returns true, Inspect recurses into n's children.
func Inspect(node Node, fn func(Node) bool) {
	Walk(node, inspectorFn(fn))
}

type inspectorFn func(Node) bool

func (fn inspectorFn) Visit(node Node) Visitor {
	if node != nil && fn(node) {
		return fn
	}
	return nil
}

// WalkFunc traverses an AST in depth-first order, calling enter before visiting
// children and exit after visiting children whenever enter returns true.
func WalkFunc(node Node, enter func(Node) bool, exit func(Node)) {
	if node == nil || isNilNode(node) {
		return
	}
	if enter != nil && !enter(node) {
		return
	}
	walkChildren(node, &walkFuncVisitor{enter: enter, exit: exit})
	if exit != nil {
		exit(node)
	}
}

type walkFuncVisitor struct {
	enter func(Node) bool
	exit  func(Node)
}

func (w *walkFuncVisitor) Visit(node Node) Visitor {
	if node == nil {
		return nil
	}
	WalkFunc(node, w.enter, w.exit)
	return nil
}

func walkNode(n Node, v Visitor) {
	if n == nil || isNilNode(n) {
		return
	}
	Walk(n, v)
}

func walkCommentGroup(g *CommentGroup, v Visitor) {
	if g == nil {
		return
	}
	walkNode(g, v)
}

func walkIdentList(ids []*Ident, v Visitor) {
	for _, id := range ids {
		walkNode(id, v)
	}
}

func walkDeclList(decls []Decl, v Visitor) {
	for _, d := range decls {
		walkNode(d, v)
	}
}

func walkStmtList(stmts []Stmt, v Visitor) {
	for _, s := range stmts {
		walkNode(s, v)
	}
}

func walkExprList(exprs []Expr, v Visitor) {
	for _, e := range exprs {
		walkNode(e, v)
	}
}

func walkFieldVarList(vars []*FieldVar, v Visitor) {
	for _, fv := range vars {
		walkNode(fv, v)
	}
}

func walkChildren(node Node, v Visitor) {
	switch n := node.(type) {
	case *File:
		walkNode(n.Version, v)
		for _, p := range n.Provisionals {
			walkNode(p, v)
		}
		walkNode(n.Device, v)
		walkNode(n.Bitorder, v)
		walkDeclList(n.Decls, v)
	case *CommentGroup:
		for _, c := range n.List {
			walkNode(c, v)
		}
	case *Comment, *Ident, *VersionDecl, *BitorderDecl,
		*CCodeDecl, *ImportDecl, *BreakStmt, *ContinueStmt,
		*ThrowStmt, *EmptyStmt, *BadDecl, *BadStmt,
		*BasicLit, *KeywordExpr, *BadExpr, *BadType:
		// Leaf nodes (or doc-only declarations checked separately below)
		switch leaf := node.(type) {
		case *CCodeDecl:
			walkCommentGroup(leaf.Doc, v)
		case *ImportDecl:
			walkCommentGroup(leaf.Doc, v)
		}
	case *ProvisionalDecl:
		walkIdentList(n.Features, v)
	case *DeviceDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Name, v)
	case *ArrayDim:
		walkNode(n.Index, v)
		walkNode(n.Bound, v)
	case *Bitrange:
		walkNode(n.MSB, v)
		walkNode(n.LSB, v)
	case *ObjectDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Name, v)
		for _, dim := range n.Dims {
			walkNode(dim, v)
		}
		walkNode(n.Size, v)
		walkNode(n.Offset, v)
		walkNode(n.Bitrange, v)
		walkIdentList(n.Templates, v)
		walkNode(n.Desc, v)
		walkDeclList(n.Body, v)
	case *TemplateDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Name, v)
		walkIdentList(n.Templates, v)
		walkDeclList(n.Body, v)
	case *InEachDecl:
		walkCommentGroup(n.Doc, v)
		walkIdentList(n.Templates, v)
		walkDeclList(n.Body, v)
	case *IsTemplateDecl:
		walkCommentGroup(n.Doc, v)
		walkIdentList(n.Templates, v)
	case *IfDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Cond, v)
		walkDeclList(n.Body, v)
		walkNode(n.ElseIf, v)
		walkDeclList(n.Else, v)
	case *ParamVar:
		walkNode(n.Type, v)
		walkNode(n.Name, v)
	case *MethodDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Name, v)
		for _, p := range n.Params {
			walkNode(p, v)
		}
		for _, r := range n.Results {
			walkNode(r, v)
		}
		walkNode(n.Body, v)
	case *ParamDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Name, v)
		walkNode(n.Type, v)
		walkNode(n.Value, v)
	case *FieldVar:
		walkNode(n.Type, v)
		walkNode(n.Name, v)
		walkNode(n.BitWidth, v)
		walkNode(n.Bitrange, v)
	case *VarDecl:
		walkCommentGroup(n.Doc, v)
		walkFieldVarList(n.Vars, v)
		walkNode(n.Init, v)
	case *HookDecl:
		walkCommentGroup(n.Doc, v)
		walkFieldVarList(n.Params, v)
		walkNode(n.Name, v)
		walkExprList(n.Dims, v)
	case *TypedefDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Var, v)
	case *ExternDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Var, v)
	case *ConstantDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Name, v)
		walkNode(n.Value, v)
	case *LogGroupDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Name, v)
	case *ExportDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Expr, v)
		walkNode(n.As, v)
	case *ErrorDecl:
		walkCommentGroup(n.Doc, v)
		walkNode(n.Message, v)
	case *BlockStmt:
		walkStmtList(n.List, v)
	case *DeclStmt:
		walkNode(n.Decl, v)
	case *IfStmt:
		walkNode(n.Cond, v)
		walkNode(n.Body, v)
		walkNode(n.Else, v)
	case *CaseClause:
		walkNode(n.Value, v)
		walkStmtList(cBodyOrNil(n), v)
	case *SwitchStmt:
		walkNode(n.Cond, v)
		walkStmtList(n.Body, v)
	case *ForStmt:
		walkStmtList(n.Init, v)
		walkNode(n.Cond, v)
		walkStmtList(n.Post, v)
		walkNode(n.Body, v)
	case *ForeachStmt:
		walkNode(n.Var, v)
		walkNode(n.Iter, v)
		walkNode(n.Body, v)
	case *SelectStmt:
		walkNode(n.Var, v)
		walkNode(n.Iter, v)
		walkNode(n.Where, v)
		walkNode(n.Body, v)
		walkNode(n.Else, v)
	case *WhileStmt:
		walkNode(n.Cond, v)
		walkNode(n.Body, v)
	case *DoWhileStmt:
		walkNode(n.Body, v)
		walkNode(n.Cond, v)
	case *TryStmt:
		walkNode(n.Body, v)
		walkNode(n.Catch, v)
	case *AfterStmt:
		walkNode(n.Delay, v)
		walkIdentList(n.HookArgs, v)
		walkNode(n.Call, v)
	case *AssignStmt:
		walkExprList(n.LHS, v)
		walkNode(n.RHS, v)
	case *AssignOpStmt:
		walkNode(n.LHS, v)
		walkNode(n.RHS, v)
	case *ExprStmt:
		walkNode(n.X, v)
	case *ReturnStmt:
		walkNode(n.Result, v)
	case *GotoStmt:
		walkNode(n.Label, v)
	case *LogStmt:
		walkNode(n.Level, v)
		walkNode(n.ThenLevel, v)
		walkNode(n.Group, v)
		walkNode(n.Format, v)
		walkExprList(n.Args, v)
	case *AssertStmt:
		walkNode(n.Cond, v)
	case *DeleteStmt:
		walkNode(n.X, v)
	case *ErrorStmt:
		walkNode(n.Message, v)
	case *WarningStmt:
		walkNode(n.Message, v)
	case *ParenExpr:
		walkNode(n.X, v)
	case *BinaryExpr:
		walkNode(n.Left, v)
		walkNode(n.Right, v)
	case *UnaryExpr:
		walkNode(n.X, v)
	case *TernaryExpr:
		walkNode(n.Cond, v)
		walkNode(n.True, v)
		walkNode(n.False, v)
	case *MemberExpr:
		walkNode(n.X, v)
		walkNode(n.Member, v)
	case *IndexExpr:
		walkNode(n.X, v)
		walkNode(n.Index, v)
	case *BitSliceExpr:
		walkNode(n.X, v)
		walkNode(n.MSB, v)
		walkNode(n.LSB, v)
		walkNode(n.Endian, v)
	case *CallExpr:
		walkNode(n.Fun, v)
		walkExprList(n.Args, v)
	case *NewExpr:
		walkNode(n.Type, v)
	case *CastExpr:
		walkNode(n.X, v)
		walkNode(n.Type, v)
	case *StringifyExpr:
		walkNode(n.X, v)
	case *SizeofTypeExpr:
		walkNode(n.Type, v)
	case *EachExpr:
		walkNode(n.Template, v)
		walkNode(n.In, v)
	case *ArrayLit:
		walkExprList(n.Elems, v)
	case *TupleLit:
		walkExprList(n.Elems, v)
	case *CompoundLit:
		walkExprList(n.Elems, v)
	case *DesignatedInit:
		walkNode(n.Field, v)
		walkNode(n.Value, v)
	case *NamedType:
		walkNode(n.Name, v)
	case *QualifiedType:
		walkNode(n.Elem, v)
	case *PointerType:
		walkNode(n.Elem, v)
	case *VectType:
		walkNode(n.Elem, v)
	case *ArrayType:
		walkNode(n.Elem, v)
		walkNode(n.Len, v)
	case *FuncType:
		walkNode(n.Elem, v)
		walkFieldVarList(n.Params, v)
	case *StructType:
		walkNode(n.Tag, v)
		walkFieldVarList(n.Fields, v)
	case *UnionType:
		walkNode(n.Tag, v)
		walkFieldVarList(n.Fields, v)
	case *LayoutType:
		walkNode(n.Endian, v)
		walkFieldVarList(n.Fields, v)
	case *BitfieldsType:
		walkNode(n.Width, v)
		walkFieldVarList(n.Fields, v)
	case *SequenceType:
		walkNode(n.Template, v)
	case *HookType:
		walkFieldVarList(n.Params, v)
	case *TypeofType:
		walkNode(n.Expr, v)
	}
}

func cBodyOrNil(c *CaseClause) []Stmt {
	if c == nil {
		return nil
	}
	return c.Body
}

func isNilNode(n Node) bool {
	if n == nil {
		return true
	}
	switch v := n.(type) {
	case *File:
		return v == nil
	case *CommentGroup:
		return v == nil
	case *Comment:
		return v == nil
	case *Ident:
		return v == nil
	case *VersionDecl:
		return v == nil
	case *ProvisionalDecl:
		return v == nil
	case *DeviceDecl:
		return v == nil
	case *BitorderDecl:
		return v == nil
	case *ArrayDim:
		return v == nil
	case *Bitrange:
		return v == nil
	case *ObjectDecl:
		return v == nil
	case *TemplateDecl:
		return v == nil
	case *InEachDecl:
		return v == nil
	case *IsTemplateDecl:
		return v == nil
	case *IfDecl:
		return v == nil
	case *ParamVar:
		return v == nil
	case *MethodDecl:
		return v == nil
	case *ParamDecl:
		return v == nil
	case *FieldVar:
		return v == nil
	case *VarDecl:
		return v == nil
	case *HookDecl:
		return v == nil
	case *TypedefDecl:
		return v == nil
	case *ExternDecl:
		return v == nil
	case *ConstantDecl:
		return v == nil
	case *LogGroupDecl:
		return v == nil
	case *ImportDecl:
		return v == nil
	case *ExportDecl:
		return v == nil
	case *CCodeDecl:
		return v == nil
	case *ErrorDecl:
		return v == nil
	case *BadDecl:
		return v == nil
	case *BlockStmt:
		return v == nil
	case *DeclStmt:
		return v == nil
	case *IfStmt:
		return v == nil
	case *CaseClause:
		return v == nil
	case *SwitchStmt:
		return v == nil
	case *ForStmt:
		return v == nil
	case *ForeachStmt:
		return v == nil
	case *SelectStmt:
		return v == nil
	case *WhileStmt:
		return v == nil
	case *DoWhileStmt:
		return v == nil
	case *TryStmt:
		return v == nil
	case *AfterStmt:
		return v == nil
	case *AssignStmt:
		return v == nil
	case *AssignOpStmt:
		return v == nil
	case *ExprStmt:
		return v == nil
	case *ReturnStmt:
		return v == nil
	case *GotoStmt:
		return v == nil
	case *LogStmt:
		return v == nil
	case *AssertStmt:
		return v == nil
	case *DeleteStmt:
		return v == nil
	case *ErrorStmt:
		return v == nil
	case *WarningStmt:
		return v == nil
	case *BreakStmt:
		return v == nil
	case *ContinueStmt:
		return v == nil
	case *ThrowStmt:
		return v == nil
	case *EmptyStmt:
		return v == nil
	case *BadStmt:
		return v == nil
	case *BasicLit:
		return v == nil
	case *KeywordExpr:
		return v == nil
	case *ParenExpr:
		return v == nil
	case *BinaryExpr:
		return v == nil
	case *UnaryExpr:
		return v == nil
	case *TernaryExpr:
		return v == nil
	case *MemberExpr:
		return v == nil
	case *IndexExpr:
		return v == nil
	case *BitSliceExpr:
		return v == nil
	case *CallExpr:
		return v == nil
	case *NewExpr:
		return v == nil
	case *CastExpr:
		return v == nil
	case *StringifyExpr:
		return v == nil
	case *SizeofTypeExpr:
		return v == nil
	case *EachExpr:
		return v == nil
	case *ArrayLit:
		return v == nil
	case *TupleLit:
		return v == nil
	case *CompoundLit:
		return v == nil
	case *DesignatedInit:
		return v == nil
	case *BadExpr:
		return v == nil
	case *NamedType:
		return v == nil
	case *QualifiedType:
		return v == nil
	case *PointerType:
		return v == nil
	case *VectType:
		return v == nil
	case *ArrayType:
		return v == nil
	case *FuncType:
		return v == nil
	case *StructType:
		return v == nil
	case *UnionType:
		return v == nil
	case *LayoutType:
		return v == nil
	case *BitfieldsType:
		return v == nil
	case *SequenceType:
		return v == nil
	case *HookType:
		return v == nil
	case *TypeofType:
		return v == nil
	case *BadType:
		return v == nil
	default:
		return false
	}
}

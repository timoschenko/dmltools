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
	if node == nil {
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
	if node == nil {
		return
	}
	w := &walkFuncVisitor{enter: enter, exit: exit}
	w.walk(node)
}

type walkFuncVisitor struct {
	enter func(Node) bool
	exit  func(Node)
}

func (w *walkFuncVisitor) walk(node Node) {
	if node == nil {
		return
	}
	if w.enter != nil && !w.enter(node) {
		return
	}
	walkChildren(node, w)
	if w.exit != nil {
		w.exit(node)
	}
}

func (w *walkFuncVisitor) Visit(node Node) Visitor {
	if node != nil {
		w.walk(node)
	}
	return nil
}

func walkNode(n Node, v Visitor) {
	if n == nil {
		return
	}
	Walk(n, v)
}

func walkIdentList(ids []Ident, v Visitor) {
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

func walkFieldVarList(vars []FieldVar, v Visitor) {
	for _, fv := range vars {
		walkNode(fv, v)
	}
}

func walkChildren(node Node, v Visitor) {
	switch n := node.(type) {
	case *fileNode:
		walkNode(n.version, v)
		for _, p := range n.provisionals {
			walkNode(p, v)
		}
		walkNode(n.device, v)
		walkNode(n.bitorder, v)
		walkDeclList(n.decls, v)
	case *commentGroup:
		for _, c := range n.list {
			walkNode(c, v)
		}
	case *cCodeDecl:
		walkNode(n.doc, v)
	case *importDecl:
		walkNode(n.doc, v)
	case *provisionalDecl:
		walkIdentList(n.features, v)
	case *deviceDecl:
		walkNode(n.doc, v)
		walkNode(n.name, v)
	case *arrayDim:
		walkNode(n.index, v)
		walkNode(n.bound, v)
	case *bitrangeNode:
		walkNode(n.msb, v)
		walkNode(n.lsb, v)
	case *objectDecl:
		walkNode(n.doc, v)
		walkNode(n.name, v)
		for _, dim := range n.dims {
			walkNode(dim, v)
		}
		walkNode(n.size, v)
		walkNode(n.offset, v)
		walkNode(n.bitrange, v)
		walkIdentList(n.templates, v)
		walkNode(n.desc, v)
		walkDeclList(n.decls, v)
	case *templateDecl:
		walkNode(n.doc, v)
		walkNode(n.name, v)
		walkIdentList(n.templates, v)
		walkDeclList(n.decls, v)
	case *inEachDecl:
		walkNode(n.doc, v)
		walkIdentList(n.templates, v)
		walkDeclList(n.decls, v)
	case *isTemplateDecl:
		walkNode(n.doc, v)
		walkIdentList(n.templates, v)
	case *ifDecl:
		walkNode(n.doc, v)
		walkNode(n.cond, v)
		walkDeclList(n.thenDecl, v)
		walkNode(n.elseIf, v)
		walkDeclList(n.elseDecl, v)
	case *paramVar:
		walkNode(n.typ, v)
		walkNode(n.name, v)
	case *methodDecl:
		walkNode(n.doc, v)
		walkNode(n.name, v)
		for _, p := range n.params {
			walkNode(p, v)
		}
		for _, r := range n.results {
			walkNode(r, v)
		}
		walkNode(n.body, v)
	case *paramDecl:
		walkNode(n.doc, v)
		walkNode(n.name, v)
		walkNode(n.typ, v)
		walkNode(n.value, v)
	case *fieldVar:
		walkNode(n.typ, v)
		walkNode(n.name, v)
		walkNode(n.bitWidth, v)
		walkNode(n.bitrange, v)
	case *varDecl:
		walkNode(n.doc, v)
		walkFieldVarList(n.vars, v)
		walkNode(n.init, v)
	case *hookDecl:
		walkNode(n.doc, v)
		walkFieldVarList(n.params, v)
		walkNode(n.name, v)
		walkExprList(n.dims, v)
	case *typedefDecl:
		walkNode(n.doc, v)
		walkNode(n.varDecl, v)
	case *externDecl:
		walkNode(n.doc, v)
		walkNode(n.varDecl, v)
	case *constantDecl:
		walkNode(n.doc, v)
		walkNode(n.name, v)
		walkNode(n.value, v)
	case *logGroupDecl:
		walkNode(n.doc, v)
		walkNode(n.name, v)
	case *exportDecl:
		walkNode(n.doc, v)
		walkNode(n.expr, v)
		walkNode(n.as, v)
	case *errorDecl:
		walkNode(n.doc, v)
		walkNode(n.message, v)
	case *blockStmt:
		walkStmtList(n.stmts, v)
	case *declStmt:
		walkNode(n.decl, v)
	case *ifStmt:
		walkNode(n.cond, v)
		walkNode(n.body, v)
		walkNode(n.elseStmt, v)
	case *caseClause:
		walkNode(n.value, v)
		walkStmtList(n.stmts, v)
	case *switchStmt:
		walkNode(n.cond, v)
		walkStmtList(n.stmts, v)
	case *forStmt:
		walkStmtList(n.init, v)
		walkNode(n.cond, v)
		walkStmtList(n.post, v)
		walkNode(n.body, v)
	case *foreachStmt:
		walkNode(n.varIdent, v)
		walkNode(n.iter, v)
		walkNode(n.body, v)
	case *selectStmt:
		walkNode(n.varIdent, v)
		walkNode(n.iter, v)
		walkNode(n.where, v)
		walkNode(n.body, v)
		walkNode(n.elseStmt, v)
	case *whileStmt:
		walkNode(n.cond, v)
		walkNode(n.body, v)
	case *doWhileStmt:
		walkNode(n.body, v)
		walkNode(n.cond, v)
	case *tryStmt:
		walkNode(n.body, v)
		walkNode(n.catch, v)
	case *afterStmt:
		walkNode(n.delay, v)
		walkIdentList(n.hookArgs, v)
		walkNode(n.call, v)
	case *assignStmt:
		walkExprList(n.lhs, v)
		walkNode(n.rhs, v)
	case *assignOpStmt:
		walkNode(n.lhs, v)
		walkNode(n.rhs, v)
	case *exprStmt:
		walkNode(n.x, v)
	case *returnStmt:
		walkNode(n.result, v)
	case *gotoStmt:
		walkNode(n.label, v)
	case *logStmt:
		walkNode(n.level, v)
		walkNode(n.thenLevel, v)
		walkNode(n.group, v)
		walkNode(n.format, v)
		walkExprList(n.args, v)
	case *assertStmt:
		walkNode(n.cond, v)
	case *deleteStmt:
		walkNode(n.x, v)
	case *errorStmt:
		walkNode(n.message, v)
	case *warningStmt:
		walkNode(n.message, v)
	case *parenExpr:
		walkNode(n.x, v)
	case *binaryExpr:
		walkNode(n.left, v)
		walkNode(n.right, v)
	case *unaryExpr:
		walkNode(n.x, v)
	case *ternaryExpr:
		walkNode(n.cond, v)
		walkNode(n.trueExpr, v)
		walkNode(n.falseExpr, v)
	case *memberExpr:
		walkNode(n.x, v)
		walkNode(n.member, v)
	case *indexExpr:
		walkNode(n.x, v)
		walkNode(n.index, v)
	case *bitSliceExpr:
		walkNode(n.x, v)
		walkNode(n.msb, v)
		walkNode(n.lsb, v)
		walkNode(n.endian, v)
	case *callExpr:
		walkNode(n.fun, v)
		walkExprList(n.args, v)
	case *newExpr:
		walkNode(n.typ, v)
	case *castExpr:
		walkNode(n.x, v)
		walkNode(n.typ, v)
	case *stringifyExpr:
		walkNode(n.x, v)
	case *sizeofTypeExpr:
		walkNode(n.typ, v)
	case *eachExpr:
		walkNode(n.template, v)
		walkNode(n.in, v)
	case *arrayLit:
		walkExprList(n.elems, v)
	case *tupleLit:
		walkExprList(n.elems, v)
	case *compoundLit:
		walkExprList(n.elems, v)
	case *designatedInit:
		walkNode(n.field, v)
		walkNode(n.value, v)
	case *namedType:
		walkNode(n.name, v)
	case *qualifiedType:
		walkNode(n.elem, v)
	case *pointerType:
		walkNode(n.elem, v)
	case *vectType:
		walkNode(n.elem, v)
	case *arrayType:
		walkNode(n.elem, v)
		walkNode(n.length, v)
	case *funcType:
		walkNode(n.elem, v)
		walkFieldVarList(n.params, v)
	case *structType:
		walkNode(n.tag, v)
		walkFieldVarList(n.fields, v)
	case *unionType:
		walkNode(n.tag, v)
		walkFieldVarList(n.fields, v)
	case *layoutType:
		walkNode(n.endian, v)
		walkFieldVarList(n.fields, v)
	case *bitfieldsType:
		walkNode(n.width, v)
		walkFieldVarList(n.fields, v)
	case *sequenceType:
		walkNode(n.template, v)
	case *hookType:
		walkFieldVarList(n.params, v)
	case *typeofType:
		walkNode(n.expr, v)
	}
}

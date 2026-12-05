// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

type nodeMask [2]uint64

func (m nodeMask) with(typ uint8) nodeMask {
	m[typ/64] |= 1 << (typ % 64)
	return m
}

func (m nodeMask) or(other nodeMask) nodeMask {
	m[0] |= other[0]
	m[1] |= other[1]
	return m
}

func (m nodeMask) has(typ uint8) bool {
	return (m[typ/64] & (1 << (typ % 64))) != 0
}

func (m nodeMask) intersects(other nodeMask) bool {
	return (m[0]&other[0]) != 0 || (m[1]&other[1]) != 0
}

var allNodeMask = nodeMask{^uint64(0), ^uint64(0)}

type event struct {
	node   Node
	typ    uint8
	index  int32    // push: matching pop index; pop: matching push index
	parent int32    // push: parent push index (-1 for root)
	mask   nodeMask // push: union of subtree node type bits
}

// Inspector provides fast, pre-indexed traversal and Cursor navigation over an
// immutable DML AST without requiring parent pointers on AST nodes.
type Inspector struct {
	events []event
}

// NewInspector builds an Inspector index over root (typically a *File).
func NewInspector(root Node) *Inspector {
	in := &Inspector{}
	if root == nil || isNilNode(root) {
		return in
	}

	type frame struct {
		pushIdx int32
		mask    nodeMask
	}
	var stack []frame

	WalkFunc(
		root,
		func(n Node) bool {
			typ := typeOfNode(n)
			parent := int32(-1)
			if len(stack) > 0 {
				parent = stack[len(stack)-1].pushIdx
			}
			pushIdx := int32(len(in.events)) //nolint:gosec
			in.events = append(in.events, event{
				node:   n,
				typ:    typ,
				parent: parent,
			})
			stack = append(stack, frame{
				pushIdx: pushIdx,
				mask:    (nodeMask{}).with(typ),
			})
			return true
		},
		func(n Node) {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			popIdx := int32(len(in.events)) //nolint:gosec
			in.events[top.pushIdx].index = popIdx
			in.events[top.pushIdx].mask = top.mask
			in.events = append(in.events, event{
				node:   n,
				typ:    in.events[top.pushIdx].typ,
				index:  top.pushIdx,
				parent: in.events[top.pushIdx].parent,
			})
			if len(stack) > 0 {
				stack[len(stack)-1].mask = stack[len(stack)-1].mask.or(top.mask)
			}
		},
	)

	return in
}

// Root returns a Cursor pointing to the root node of the Inspector.
func (in *Inspector) Root() Cursor {
	if in == nil || len(in.events) == 0 {
		return Cursor{}
	}
	return Cursor{in: in, index: 0}
}

// Preorder visits all nodes whose concrete type matches one of types in
// depth-first pre-order. If types is empty, all nodes are visited.
func (in *Inspector) Preorder(types []Node, fn func(Node)) {
	if in == nil || len(in.events) == 0 || fn == nil {
		return
	}
	mask := maskOf(types)
	for i := int32(0); int(i) < len(in.events); {
		ev := &in.events[i]
		if ev.index > i { // push
			if !ev.mask.intersects(mask) {
				i = ev.index + 1
				continue
			}
			if mask.has(ev.typ) {
				fn(ev.node)
			}
		}
		i++
	}
}

// Nodes visits matching nodes on both push and pop, skipping subtrees when fn
// returns false on push.
func (in *Inspector) Nodes(
	types []Node,
	fn func(n Node, push bool) (proceed bool),
) {
	if in == nil || len(in.events) == 0 || fn == nil {
		return
	}
	mask := maskOf(types)
	for i := int32(0); int(i) < len(in.events); {
		ev := &in.events[i]
		if ev.index > i { // push
			if !ev.mask.intersects(mask) {
				i = ev.index + 1
				continue
			}
			if mask.has(ev.typ) && !fn(ev.node, true) {
				i = ev.index + 1
				continue
			}
		} else if mask.has(ev.typ) { // pop
			fn(ev.node, false)
		}
		i++
	}
}

// WithStack visits matching nodes while maintaining the active ancestor stack.
func (in *Inspector) WithStack(
	types []Node,
	fn func(n Node, push bool, stack []Node) (proceed bool),
) {
	if in == nil || len(in.events) == 0 || fn == nil {
		return
	}
	mask := maskOf(types)
	var stack []Node
	for i := int32(0); int(i) < len(in.events); {
		ev := &in.events[i]
		if ev.index > i { // push
			if !ev.mask.intersects(mask) {
				i = ev.index + 1
				continue
			}
			stack = append(stack, ev.node)
			if mask.has(ev.typ) && !fn(ev.node, true, stack) {
				stack = stack[:len(stack)-1]
				i = ev.index + 1
				continue
			}
		} else { // pop
			if mask.has(ev.typ) {
				fn(ev.node, false, stack)
			}
			stack = stack[:len(stack)-1]
		}
		i++
	}
}

func maskOf(types []Node) nodeMask {
	if len(types) == 0 {
		return allNodeMask
	}
	var m nodeMask
	for _, t := range types {
		m = m.with(typeOfNode(t))
	}
	return m
}

func typeOfNode(n Node) uint8 {
	switch n.(type) {
	case *File:
		return 1
	case *CommentGroup:
		return 2
	case *Comment:
		return 3
	case *Ident:
		return 4
	case *VersionDecl:
		return 5
	case *ProvisionalDecl:
		return 6
	case *DeviceDecl:
		return 7
	case *BitorderDecl:
		return 8
	case *ArrayDim:
		return 9
	case *Bitrange:
		return 10
	case *ObjectDecl:
		return 11
	case *TemplateDecl:
		return 12
	case *InEachDecl:
		return 13
	case *IsTemplateDecl:
		return 14
	case *IfDecl:
		return 15
	case *ParamVar:
		return 16
	case *MethodDecl:
		return 17
	case *ParamDecl:
		return 18
	case *FieldVar:
		return 19
	case *VarDecl:
		return 20
	case *HookDecl:
		return 21
	case *TypedefDecl:
		return 22
	case *ExternDecl:
		return 23
	case *ConstantDecl:
		return 24
	case *LogGroupDecl:
		return 25
	case *ImportDecl:
		return 26
	case *ExportDecl:
		return 27
	case *CCodeDecl:
		return 28
	case *ErrorDecl:
		return 29
	case *BadDecl:
		return 30
	case *BlockStmt:
		return 31
	case *DeclStmt:
		return 32
	case *IfStmt:
		return 33
	case *CaseClause:
		return 34
	case *SwitchStmt:
		return 35
	case *ForStmt:
		return 36
	case *ForeachStmt:
		return 37
	case *SelectStmt:
		return 38
	case *WhileStmt:
		return 39
	case *DoWhileStmt:
		return 40
	case *TryStmt:
		return 41
	case *AfterStmt:
		return 42
	case *AssignStmt:
		return 43
	case *AssignOpStmt:
		return 44
	case *ExprStmt:
		return 45
	case *ReturnStmt:
		return 46
	case *GotoStmt:
		return 47
	case *LogStmt:
		return 48
	case *AssertStmt:
		return 49
	case *DeleteStmt:
		return 50
	case *ErrorStmt:
		return 51
	case *WarningStmt:
		return 52
	case *BreakStmt:
		return 53
	case *ContinueStmt:
		return 54
	case *ThrowStmt:
		return 55
	case *EmptyStmt:
		return 56
	case *BadStmt:
		return 57
	case *BasicLit:
		return 58
	case *KeywordExpr:
		return 59
	case *ParenExpr:
		return 60
	case *BinaryExpr:
		return 61
	case *UnaryExpr:
		return 62
	case *TernaryExpr:
		return 63
	case *MemberExpr:
		return 64
	case *IndexExpr:
		return 65
	case *BitSliceExpr:
		return 66
	case *CallExpr:
		return 67
	case *NewExpr:
		return 68
	case *CastExpr:
		return 69
	case *StringifyExpr:
		return 70
	case *SizeofTypeExpr:
		return 71
	case *EachExpr:
		return 72
	case *ArrayLit:
		return 73
	case *TupleLit:
		return 74
	case *CompoundLit:
		return 75
	case *DesignatedInit:
		return 76
	case *BadExpr:
		return 77
	case *NamedType:
		return 78
	case *QualifiedType:
		return 79
	case *PointerType:
		return 80
	case *VectType:
		return 81
	case *ArrayType:
		return 82
	case *FuncType:
		return 83
	case *StructType:
		return 84
	case *UnionType:
		return 85
	case *LayoutType:
		return 86
	case *BitfieldsType:
		return 87
	case *SequenceType:
		return 88
	case *HookType:
		return 89
	case *TypeofType:
		return 90
	case *BadType:
		return 91
	default:
		return 0
	}
}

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

// NewInspector builds an Inspector index over root (typically a File).
func NewInspector(root Node) *Inspector {
	in := &Inspector{}
	if root == nil {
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
			typ := uint8(n.Kind())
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

// Nodes visits nodes matching kinds on both push and pop, skipping subtrees
// when fn returns false on push. If kinds is empty, all nodes are visited.
func (in *Inspector) Nodes(
	kinds []NodeKind,
	fn func(n Node, push bool) (proceed bool),
) {
	if in == nil || len(in.events) == 0 || fn == nil {
		return
	}
	mask := maskOf(kinds)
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

// WithStack visits nodes matching kinds while maintaining the active ancestor
// stack. If kinds is empty, all nodes are visited.
// The stack slice passed to fn aliases internal traversal state and must not be
// mutated or retained after fn returns.
func (in *Inspector) WithStack(
	kinds []NodeKind,
	fn func(n Node, push bool, stack []Node) (proceed bool),
) {
	if in == nil || len(in.events) == 0 || fn == nil {
		return
	}
	mask := maskOf(kinds)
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

func maskOf(kinds []NodeKind) nodeMask {
	if len(kinds) == 0 {
		return allNodeMask
	}
	var m nodeMask
	for _, k := range kinds {
		if k > KindInvalid && k < numNodeKinds {
			m = m.with(uint8(k))
		}
	}
	return m
}

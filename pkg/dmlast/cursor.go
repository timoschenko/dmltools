// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "iter"

// Cursor points to a node within an Inspector and supports upward and downward
// navigation.
type Cursor struct {
	in    *Inspector
	index int32
}

// Valid reports whether c points to a valid AST node.
func (c Cursor) Valid() bool {
	return c.in != nil && c.index >= 0 && int(c.index) < len(c.in.events) &&
		c.in.events[c.index].index > c.index
}

// Node returns the AST node at c, or nil if invalid.
func (c Cursor) Node() Node {
	if !c.Valid() {
		return nil
	}
	return c.in.events[c.index].node
}

// Parent returns the Cursor for the parent of c, if any.
func (c Cursor) Parent() (Cursor, bool) {
	if !c.Valid() {
		return Cursor{}, false
	}
	parentIdx := c.in.events[c.index].parent
	if parentIdx < 0 {
		return Cursor{}, false
	}
	return Cursor{in: c.in, index: parentIdx}, true
}

// Enclosing returns the nearest ancestor (starting at c) matching any of kinds.
func (c Cursor) Enclosing(kinds ...NodeKind) (Cursor, bool) {
	if !c.Valid() {
		return Cursor{}, false
	}
	return c.enclosingMask(maskOf(kinds))
}

func (c Cursor) enclosingMask(mask nodeMask) (Cursor, bool) {
	for cur := c; cur.Valid(); {
		ev := &cur.in.events[cur.index]
		if mask.has(ev.typ) {
			return cur, true
		}
		p, ok := cur.Parent()
		if !ok {
			break
		}
		cur = p
	}
	return Cursor{}, false
}

// Children yields the direct child cursors of c in source order.
func (c Cursor) Children() iter.Seq[Cursor] {
	return func(yield func(Cursor) bool) {
		if !c.Valid() {
			return
		}
		popIdx := c.in.events[c.index].index
		for i := c.index + 1; i < popIdx; {
			ev := &c.in.events[i]
			if !yield(Cursor{in: c.in, index: i}) {
				return
			}
			i = ev.index + 1
		}
	}
}

// Preorder yields c and all descendants matching kinds in depth-first order.
// If kinds is empty, all nodes in the subtree are yielded.
func (c Cursor) Preorder(kinds ...NodeKind) iter.Seq[Cursor] {
	return func(yield func(Cursor) bool) {
		if !c.Valid() {
			return
		}
		c.preorderMask(maskOf(kinds), yield)
	}
}

func (c Cursor) preorderMask(mask nodeMask, yield func(Cursor) bool) {
	popIdx := c.in.events[c.index].index
	for i := c.index; i < popIdx; {
		ev := &c.in.events[i]
		if ev.index > i { // push
			if !ev.mask.intersects(mask) {
				i = ev.index + 1
				continue
			}
			if mask.has(ev.typ) {
				if !yield(Cursor{in: c.in, index: i}) {
					return
				}
			}
		}
		i++
	}
}

func docContains(n Node, offset int) bool {
	docNode, ok := n.(Documented)
	return ok && docNode.Doc() != nil && docNode.Doc().Span().Contains(offset)
}

// FindByPos locates the innermost descendant (or c itself) whose Span contains
// the UTF-8 byte offset.
func (c Cursor) FindByPos(offset int) (Cursor, bool) {
	if !c.Valid() {
		return Cursor{}, false
	}
	rootSpan := c.Node().Span()
	_, rootIsType := c.Node().(TypeExpr)
	if rootSpan.IsValid() && !rootSpan.Contains(offset) && !rootIsType {
		return Cursor{}, false
	}

	var best Cursor
	bestLen := -1
	bestStrict := false
	matched := false
	if !rootSpan.IsValid() || rootSpan.Contains(offset) {
		best = c
		matched = true
		if rootSpan.IsValid() {
			bestLen = rootSpan.End() - rootSpan.Start()
			bestStrict = offset < rootSpan.End()
		}
	}

	consider := func(cur Cursor) {
		sp := cur.Node().Span()
		if !sp.IsValid() || !sp.Contains(offset) {
			return
		}
		strict := offset < sp.End()
		spanLen := sp.End() - sp.Start()
		if !matched || (strict && !bestStrict) ||
			(strict == bestStrict && (bestLen < 0 || spanLen <= bestLen)) {
			best = cur
			bestLen = spanLen
			bestStrict = strict
			matched = true
		}
	}

	var walk func(cur Cursor)
	walk = func(cur Cursor) {
		for child := range cur.Children() {
			sp := child.Node().Span()
			_, isType := child.Node().(TypeExpr)
			if sp.IsValid() && sp.Contains(offset) {
				consider(child)
				walk(child)
			} else if isType || !sp.IsValid() ||
				docContains(child.Node(), offset) {
				walk(child)
			}
		}
	}
	walk(c)
	if !matched {
		return Cursor{}, false
	}
	return best, true
}

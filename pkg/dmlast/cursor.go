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

// Enclosing returns the nearest ancestor (starting at c) matching any of types.
func (c Cursor) Enclosing(types ...Node) (Cursor, bool) {
	if !c.Valid() {
		return Cursor{}, false
	}
	mask := maskOf(types)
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

// Preorder yields c and all descendants matching types in depth-first order.
func (c Cursor) Preorder(types ...Node) iter.Seq[Cursor] {
	return func(yield func(Cursor) bool) {
		if !c.Valid() {
			return
		}
		mask := maskOf(types)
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
}

// FindByPos locates the innermost descendant (or c itself) whose Span contains
// the UTF-8 byte offset.
func (c Cursor) FindByPos(offset int) (Cursor, bool) {
	if !c.Valid() {
		return Cursor{}, false
	}
	if sp := c.Node().Span(); sp.IsValid() && !sp.Contains(offset) {
		return Cursor{}, false
	}
	cur := c
	for {
		var next Cursor
		bestLen := -1
		for child := range cur.Children() {
			sp := child.Node().Span()
			if !sp.IsValid() || !sp.Contains(offset) {
				continue
			}
			spanLen := sp.End - sp.Start
			if bestLen < 0 || spanLen < bestLen {
				bestLen = spanLen
				next = child
			}
		}
		if !next.Valid() {
			return cur, true
		}
		cur = next
	}
}

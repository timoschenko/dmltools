// SPDX-License-Identifier: GPL-2.0-only
// Copyright (C) 2026 Sergei Timoshchenko

package dmlast

import "iter"

// Preorder yields every node in in implementing T in depth-first pre-order.
// T may be a concrete node interface (such as MethodDecl) or a capability
// interface (such as Templated, Named, or CompositeType).
func Preorder[T Node](in *Inspector) iter.Seq[T] {
	return func(yield func(T) bool) {
		if in == nil || len(in.events) == 0 {
			return
		}
		mask := maskForType[T]()
		for i := int32(0); int(i) < len(in.events); {
			ev := &in.events[i]
			if ev.index > i { // push
				if !ev.mask.intersects(mask) {
					i = ev.index + 1
					continue
				}
				if mask.has(ev.typ) {
					if v, ok := ev.node.(T); ok {
						if !yield(v) {
							return
						}
					}
				}
			}
			i++
		}
	}
}

// PreorderCursors yields (cursor, node) pairs for c and all descendants
// implementing T in depth-first pre-order.
func PreorderCursors[T Node](c Cursor) iter.Seq2[Cursor, T] {
	return func(yield func(Cursor, T) bool) {
		if !c.Valid() {
			return
		}
		mask := maskForType[T]()
		c.preorderMask(mask, func(cur Cursor) bool {
			if v, ok := cur.Node().(T); ok {
				return yield(cur, v)
			}
			return true
		})
	}
}

// Enclosing returns the nearest ancestor (starting at c) whose node implements
// T, avoiding type casting in callers.
func Enclosing[T Node](c Cursor) (Cursor, T, bool) {
	var zero T
	if !c.Valid() {
		return Cursor{}, zero, false
	}
	mask := maskForType[T]()
	cur, ok := c.enclosingMask(mask)
	if !ok {
		return Cursor{}, zero, false
	}
	v, ok := cur.Node().(T)
	if !ok {
		return Cursor{}, zero, false
	}
	return cur, v, true
}

// As returns the node at c as T if c is valid and its node implements T.
func As[T Node](c Cursor) (T, bool) {
	var zero T
	if !c.Valid() {
		return zero, false
	}
	v, ok := c.Node().(T)
	return v, ok
}

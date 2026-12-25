package core

import (
	"hash/maphash"
	"iter"
)

// node is the root of an immutable search tree. nil is the empty tree.
//
// The tree is a treap: ordered by key from left to right, and by priority from top to
// bottom. The priority is a hash of the key, so the shape depends on the set of keys and
// not on the order in which they came. It has a depth of about 2 ln n, so a write
// replaces some 26 nodes in a tree with a million keys.
type node struct {
	key         string
	item        Item
	priority    uint64
	size        int
	left, right *node
}

// seed is different in every process, so that nobody can choose keys that make the tree
// deep.
var seed = maphash.MakeSeed()

func join(n node, left, right *node) *node {
	n.left, n.right = left, right
	n.size = 1 + left.len() + right.len()
	return &n
}

func (n *node) len() int {
	if n == nil {
		return 0
	}
	return n.size
}

func (n *node) get(key string) (Item, bool) {
	for n != nil {
		switch {
		case key < n.key:
			n = n.left
		case key > n.key:
			n = n.right
		default:
			return n.item, true
		}
	}
	return Item{}, false
}

func (n *node) set(key string, it Item) *node {
	return n.insert(node{key: key, item: it, priority: maphash.String(seed, key)})
}

func (n *node) insert(x node) *node {
	switch {
	case n == nil || x.priority > n.priority:
		// The key is not below n, because it would have a smaller priority there.
		left, right := n.split(x.key)
		return join(x, left, right)
	case x.key < n.key:
		return join(*n, n.left.insert(x), n.right)
	case x.key > n.key:
		return join(*n, n.left, n.right.insert(x))
	default:
		return join(x, n.left, n.right)
	}
}

// split returns the parts of n before and after key, which is not in it.
func (n *node) split(key string) (before, after *node) {
	if n == nil {
		return nil, nil
	}
	if key < n.key {
		before, middle := n.left.split(key)
		return before, join(*n, middle, n.right)
	}
	middle, after := n.right.split(key)
	return join(*n, n.left, middle), after
}

// delete returns n without key, which must be in it.
func (n *node) delete(key string) *node {
	switch {
	case key < n.key:
		return join(*n, n.left.delete(key), n.right)
	case key > n.key:
		return join(*n, n.left, n.right.delete(key))
	default:
		return merge(n.left, n.right)
	}
}

// merge joins two trees. All keys of a are before those of b.
func merge(a, b *node) *node {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	case a.priority > b.priority:
		return join(*a, a.left, merge(a.right, b))
	default:
		return join(*b, merge(a, b.left), b.right)
	}
}

// walk calls yield for from <= key < to, in order, until it returns false. An empty to
// means no upper end.
func (n *node) walk(from, to string, yield func(string, Item) bool) bool {
	if n == nil {
		return true
	}
	if from < n.key && !n.left.walk(from, to, yield) {
		return false
	}
	if to != "" && n.key >= to {
		return true
	}
	if from <= n.key && !yield(n.key, n.item) {
		return false
	}
	return n.right.walk(from, to, yield)
}

func (n *node) all() iter.Seq2[string, Item] {
	return func(yield func(string, Item) bool) { n.walk("", "", yield) }
}

package envoyx

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrepareOrderPutsReferencedTypesFirst(t *testing.T) {
	dn := func(rt string) *depNode {
		return &depNode{Node: &Node{ResourceType: rt}, parents: map[*depNode]bool{}, children: map[*depNode]bool{}}
	}
	link := func(child, parent *depNode) {
		child.parents[parent] = true
		parent.children[child] = true
	}

	ns, mod, other, field, page := dn("ns"), dn("module"), dn("module"), dn("a-field"), dn("b-page")
	link(mod, ns)
	link(other, ns)
	link(field, mod)
	link(field, other)
	link(page, mod)
	// modules referencing each other do not hold the type back
	link(mod, other)

	order := prepareOrder(map[string][]*depNode{
		"a-field": {field}, "b-page": {page}, "module": {mod, other}, "ns": {ns},
	})
	require.Equal(t, []string{"ns", "module", "a-field", "b-page"}, order)

	// a cycle between types falls back to name order
	x, y := dn("x"), dn("y")
	link(x, y)
	link(y, x)
	require.Equal(t, []string{"x", "y"}, prepareOrder(map[string][]*depNode{"y": {y}, "x": {x}}))
}

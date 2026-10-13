package rdbms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The matrices a chain root held for the whole chain land on every version
// once; a version that holds its own keeps them, and a second run changes
// nothing.
func Test_rolesOnEveryVersion(t *testing.T) {
	custom := map[string]any{"builder": map[string]any{"build": []any{"read"}}}
	root := &roleVersion{id: 1, config: map[string]any{"roles": custom}}
	draft := &roleVersion{id: 2, root: 1, config: map[string]any{"roles": map[string]any{"stale": true}}}
	own := &roleVersion{id: 3, root: 1, config: map[string]any{"rolesPerVersion": true}}

	changed := rolesOnEveryVersion([]*roleVersion{root, draft, own})
	require.ElementsMatch(t, []*roleVersion{root, draft}, changed)
	require.Equal(t, custom, draft.config["roles"], "the draft holds the chain's matrices")
	require.Equal(t, true, draft.config["rolesPerVersion"])
	require.Nil(t, own.config["roles"], "a version holding its own is left alone")

	draft.config["roles"] = nil
	require.Empty(t, rolesOnEveryVersion([]*roleVersion{root, draft, own}), "nothing is copied twice")
	require.Nil(t, draft.config["roles"])
}

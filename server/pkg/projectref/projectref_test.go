package projectref

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheck(t *testing.T) {
	require.NoError(t, Check(1, 1, "agent", "f", "module", 9), "own project")
	require.NoError(t, Check(1, 0, "agent", "f", "module", 9), "a global resource is shared")
	require.NoError(t, Check(0, 2, "agent", "f", "module", 9), "a global holder is not checked")

	err := Check(1, 2, "module", "fields[0] \"room\"", "module", 9)
	require.EqualError(t, err, `fields[0] "room": module 9 belongs to project 2, not to this module's project 1. A project module uses its own project's resources or global ones, never another project's`)
}

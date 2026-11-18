package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProjectPackageInstallReadsTheRequest(t *testing.T) {
	pkg := json.RawMessage(`{"format":"human-project-package","version":1,"name":"Shop"}`)

	in, err := projectPackageInstall(pkg, 7, "Shop here", map[string]string{"11": "22"})
	require.NoError(t, err)
	require.Equal(t, "Shop", in.Package.Name)
	require.Equal(t, uint64(7), in.ProjectID)
	require.Equal(t, "Shop here", in.Name)
	require.Equal(t, map[uint64]uint64{11: 22}, in.LLMProviders)

	_, err = projectPackageInstall(nil, 0, "", nil)
	require.ErrorContains(t, err, "no project package given")

	_, err = projectPackageInstall(json.RawMessage(`[1]`), 0, "", nil)
	require.ErrorContains(t, err, "not a project package")

	_, err = projectPackageInstall(pkg, 0, "", map[string]string{"11": "claude"})
	require.ErrorContains(t, err, "package ref to provider ID")
}

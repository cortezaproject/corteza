package toolkit

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDoneIsAnObjectACallerCanCheck(t *testing.T) {
	res := Done("role %d deleted", 7)

	var got struct {
		OK      bool   `json:"ok"`
		Message string `json:"message"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Content[0].(mcp.TextContent).Text), &got))
	assert.True(t, got.OK)
	assert.Equal(t, "role 7 deleted", got.Message)
}

// A tool handler answers through this package, so every result is JSON.
func TestNoHandlerBuildsABareTextResult(t *testing.T) {
	for _, root := range []string{"../../../system", "../../../compose", "../../../automation", "../../../federation"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.NotContains(t, string(src), "NewToolResultText(", path)
			return nil
		})
		require.NoError(t, err)
	}
}

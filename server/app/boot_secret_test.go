package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

func TestSetupRefusesPublishedJwtSecret(t *testing.T) {
	for _, secret := range options.PublishedJwtSecrets {
		t.Run(secret, func(t *testing.T) {
			t.Setenv("AUTH_JWT_SECRET", secret)

			app := &HumanApp{Log: zap.NewNop(), Opt: options.Init()}
			err := app.Setup()

			require.Error(t, err)
			require.Contains(t, err.Error(), "AUTH_JWT_SECRET")
			require.Contains(t, err.Error(), "openssl rand -hex 64")
		})
	}
}

// docsRoot is the repo's docs/ directory, from server/app.
func docsRoot(t *testing.T) string {
	wd, err := os.Getwd()
	require.NoError(t, err)
	return filepath.Clean(filepath.Join(wd, "..", "..", "docs"))
}

func TestPublishedComposeRequiresJwtSecret(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(docsRoot(t), "public", "docker-compose.yml"))
	require.NoError(t, err)

	var compose struct {
		Services map[string]struct {
			Environment map[string]string `yaml:"environment"`
		} `yaml:"services"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &compose))

	secret, has := compose.Services["human"].Environment["AUTH_JWT_SECRET"]
	require.True(t, has, "the human service sets AUTH_JWT_SECRET")
	require.Regexp(t,
		regexp.MustCompile(`^\$\{AUTH_JWT_SECRET:\?[^}]+\}$`),
		secret,
		"AUTH_JWT_SECRET in the published compose file is a required variable, never a literal",
	)
}

func TestDocsCarryNoPublishedJwtSecret(t *testing.T) {
	root := docsRoot(t)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", ".vitepress":
				return filepath.SkipDir
			}
			return nil
		}

		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, secret := range options.PublishedJwtSecrets {
			require.False(t,
				strings.Contains(string(raw), secret),
				"%s carries the published JWT secret %q", path, secret,
			)
		}
		return nil
	})
	require.NoError(t, err)
}

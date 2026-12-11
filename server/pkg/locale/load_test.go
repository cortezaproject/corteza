package locale

import (
	"io"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

// Translation exports can contain files without any content;
// such files must not prevent the language (and with it the server) from loading
func TestLoadTranslationsSkipsEmptyFiles(t *testing.T) {
	var (
		req  = require.New(t)
		lang = &Language{fs: fstest.MapFS{
			"human-server/system/user.yaml": {Data: []byte("errors:\n  notFound: user not found\n")},
			"human-server/system/role.yaml": {Data: nil},
			"human-webapp/general.yaml":     {Data: []byte("label: Hello\n")},
			"human-webapp/drafts.yaml":      {Data: nil},
			"human-webapp/blank.yaml":       {Data: []byte("\n\n")},
			"human-webapp/comment.yaml":     {Data: []byte("# not translated yet\n")},
		}}
	)

	req.NoError(loadTranslations(lang))
	req.Equal("user not found", lang.internal["system"]["user.errors.notFound"])

	compose, err := io.ReadAll(lang.external["human-webapp"])
	req.NoError(err)
	req.Contains(string(compose), `"label":"Hello"`)
}

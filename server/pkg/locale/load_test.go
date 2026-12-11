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
			"corteza-server/system/user.yaml":     {Data: []byte("errors:\n  notFound: user not found\n")},
			"corteza-server/system/role.yaml":     {Data: nil},
			"corteza-webapp-compose/general.yaml": {Data: []byte("label: Hello\n")},
			"corteza-webapp-compose/drafts.yaml":  {Data: nil},
			"corteza-webapp-compose/blank.yaml":   {Data: []byte("\n\n")},
			"corteza-webapp-compose/comment.yaml": {Data: []byte("# not translated yet\n")},
		}}
	)

	req.NoError(loadTranslations(lang))
	req.Equal("user not found", lang.internal["system"]["user.errors.notFound"])

	compose, err := io.ReadAll(lang.external["corteza-webapp-compose"])
	req.NoError(err)
	req.Contains(string(compose), `"label":"Hello"`)
}

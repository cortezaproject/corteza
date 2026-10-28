package locale

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/text/language"
)

// tested with
// go test -count 10 -race -run TestServiceReloadAndTranslate ./pkg/locale/...
func TestServiceReloadAndTranslate(t *testing.T) {
	var (
		req = require.New(t)
		// The repository's own translations: the embedded ones exist only in a
		// release build, which copies them into src/ first.
		svc, err = Service(zap.NewNop(), options.LocaleOpt{
			Languages: "en",
			Path:      "../../../locale",
		})

		tag = language.English
	)

	req.NoError(err)
	req.NotNil(svc)
	go svc.ResourceTranslations(tag, "resource")
	go svc.ReloadStatic()
}

func TestServiceReloadChanged(t *testing.T) {
	var (
		req = require.New(t)
		dir = t.TempDir()
		tag = language.English
	)

	req.NoError(os.CopyFS(dir, os.DirFS("../../../locale")))

	svc, err := Service(zap.NewNop(), options.LocaleOpt{Languages: "en", Path: dir})
	req.NoError(err)

	loaded := svc.set[tag]
	req.NoError(svc.ReloadChanged())
	req.Same(loaded, svc.set[tag], "nothing changed, nothing reloaded")

	later := time.Now().Add(time.Minute)
	req.NoError(os.Chtimes(filepath.Join(dir, "en", "config.yaml"), later, later))
	req.NoError(svc.ReloadChanged())
	req.NotSame(loaded, svc.set[tag], "a modified file reloads")
}

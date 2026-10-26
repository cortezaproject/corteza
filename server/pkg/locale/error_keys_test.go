package locale

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/options"
	"go.uber.org/zap"
	"golang.org/x/text/language"
	"gopkg.in/yaml.v3"
)

// Every error a service can return names a translation key, and a key with no
// English text reaches the person as the key itself.
func TestErrorKeysHaveEnglishText(t *testing.T) {
	keyRE := regexp.MustCompile(`ErrorMetaKey\{\}, "([a-zA-Z-]+)\.errors\.([a-zA-Z]+)"`)

	gens, err := filepath.Glob("../../*/service/*_actions.gen.go")
	if err != nil || len(gens) == 0 {
		t.Fatalf("no generated actions found: %v", err)
	}

	texts := map[string]map[string]any{}
	read := func(component, resource string) map[string]any {
		path := filepath.Join("../../../locale/en/human-server", component, resource+".yaml")
		if m, ok := texts[path]; ok {
			return m
		}
		doc := struct {
			Errors map[string]any `yaml:"errors"`
		}{}
		if raw, err := os.ReadFile(path); err == nil {
			if err := yaml.Unmarshal(raw, &doc); err != nil {
				t.Fatalf("%s: %v", path, err)
			}
		}
		texts[path] = doc.Errors
		return doc.Errors
	}

	var missing []string
	for _, gen := range gens {
		component := filepath.Base(filepath.Dir(filepath.Dir(gen)))
		src, err := os.ReadFile(gen)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range keyRE.FindAllStringSubmatch(string(src), -1) {
			if _, ok := read(component, m[1])[m[2]]; !ok {
				missing = append(missing, component+"/"+m[1]+".errors."+m[2])
			}
		}
	}

	if len(missing) > 0 {
		t.Errorf("no English text in locale/en/human-server for:\n  %s", strings.Join(missing, "\n  "))
	}
}

// An error's text fills its placeholders from the error's own values; the
// translator replaces `{{name}}` only, so a `{name}` reaches the person as-is.
func TestErrorTextsUseDoubleBracePlaceholders(t *testing.T) {
	singleRE := regexp.MustCompile(`(^|[^{])\{[A-Za-z][A-Za-z0-9_.]*\}`)

	var bad []string
	err := filepath.WalkDir("../../../locale/en/human-server", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".yaml" {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if singleRE.MatchString(line) {
				bad = append(bad, fmt.Sprintf("%s:%d: %s", path, i+1, strings.TrimSpace(line)))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(bad) > 0 {
		t.Errorf("single-brace placeholders are never filled; use {{name}}:\n  %s", strings.Join(bad, "\n  "))
	}
}

func TestErrorTextFillsItsPlaceholder(t *testing.T) {
	svc, err := Service(zap.NewNop(), options.LocaleOpt{Languages: "en", Path: "../../../locale"})
	if err != nil {
		t.Fatal(err)
	}

	got := svc.TFor(language.English, "compose", "record.errors.fieldNotFound", "field", "Price")
	if got != "no such field Price" {
		t.Errorf("got %q", got)
	}
}

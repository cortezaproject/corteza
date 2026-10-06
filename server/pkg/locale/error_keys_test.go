package locale

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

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

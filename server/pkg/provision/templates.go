package provision

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

type shippedTemplate struct {
	Type     string `yaml:"type"`
	Partial  bool   `yaml:"partial"`
	Template string `yaml:"template"`
	Meta     struct {
		Short       string `yaml:"short"`
		Description string `yaml:"description"`
	} `yaml:"meta"`
}

// refreshSystemTemplates brings the stored system templates nobody has edited
// to what the 002_templates config ships. A template edited through the API
// carries an updatedAt and is left alone, as is a deleted one.
func refreshSystemTemplates(ctx context.Context, log *zap.Logger, s store.Storer, paths string) error {
	shipped, err := shippedTemplates(paths)
	if err != nil || len(shipped) == 0 {
		return err
	}

	stored, _, err := store.SearchTemplates(ctx, s, types.TemplateFilter{Deleted: filter.StateExcluded})
	if err != nil {
		return err
	}

	stale := staleSystemTemplates(shipped, stored)
	if len(stale) == 0 {
		return nil
	}

	for _, t := range stale {
		log.Info("refreshing unedited system template", zap.String("handle", t.Handle))
	}

	return store.UpdateTemplate(ctx, s, stale...)
}

// staleSystemTemplates returns the unedited system templates whose content
// differs from the shipped one, already rewritten to it.
func staleSystemTemplates(shipped map[string]shippedTemplate, stored types.TemplateSet) (out types.TemplateSet) {
	for _, t := range stored {
		src, ok := shipped[t.Handle]
		if !ok || t.UpdatedAt != nil || t.DeletedAt != nil || t.TenantID != 0 || t.ProjectID != 0 {
			continue
		}

		if t.Template == src.Template && string(t.Type) == src.Type && t.Partial == src.Partial &&
			t.Meta.Short == src.Meta.Short && t.Meta.Description == src.Meta.Description {
			continue
		}

		t.Template = src.Template
		t.Type = types.DocumentType(src.Type)
		t.Partial = src.Partial
		t.Meta.Short = src.Meta.Short
		t.Meta.Description = src.Meta.Description
		out = append(out, t)
	}

	return
}

// shippedTemplates reads every template the 002_templates config declares, by handle.
func shippedTemplates(paths string) (map[string]shippedTemplate, error) {
	var sources []string

	for _, path := range strings.Split(paths, ":") {
		aux, err := filepath.Glob(path)
		if err != nil {
			return nil, err
		}

		sources = append(sources, aux...)
	}

	dir, has := hasSourceDir(sources, "002_templates")
	if !has {
		return nil, nil
	}

	files, _ := filepath.Glob(filepath.Join(dir, "*.yml"))
	yamls, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
	files = append(files, yamls...)

	out := make(map[string]shippedTemplate)

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}

		var doc struct {
			Templates map[string]shippedTemplate `yaml:"templates"`
		}

		if err = yaml.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("failed to read template config %s: %w", f, err)
		}

		for h, t := range doc.Templates {
			out[h] = t
		}
	}

	return out, nil
}

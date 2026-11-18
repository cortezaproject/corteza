package agentic

import (
	"context"
	"fmt"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	sysService "github.com/crusttech/human/server/system/service"
)

// knowledgeTextKinds are the field kinds whose values a knowledge search
// matches as text.
var knowledgeTextKinds = map[string]bool{
	"String": true,
	"Email":  true,
	"Url":    true,
	"Select": true,
}

type knowledgeRecords struct {
	ac interface {
		CanReadRecordValueOnModuleField(context.Context, *cmpTypes.ModuleField) bool
	}
}

// KnowledgeRecords searches records for knowledge bases through the record
// service, as the person asking.
func KnowledgeRecords() sysService.KnowledgeRecordSearcher {
	return knowledgeRecords{ac: cmpService.DefaultAccessControl}
}

// SearchKnowledgeRecords finds records whose named text fields contain one of
// the words. Fields the caller cannot read are left out of both the match and
// the text, and the record service returns only records the caller can read.
func (k knowledgeRecords) SearchKnowledgeRecords(ctx context.Context, namespaceID, moduleID uint64, fields, words []string, limit uint) ([]sysService.KnowledgeRecord, error) {
	mod, err := cmpService.DefaultModule.FindByID(ctx, namespaceID, moduleID)
	if err != nil {
		return nil, err
	}

	searched := knowledgeFields(mod, fields, func(f *cmpTypes.ModuleField) bool {
		return k.ac.CanReadRecordValueOnModuleField(ctx, f)
	})
	query := knowledgeQuery(searched, words)
	if query == "" {
		return nil, nil
	}

	set, _, err := cmpService.DefaultRecord.Search(ctx, cmpTypes.RecordFilter{
		NamespaceID: namespaceID,
		ModuleID:    moduleID,
		Query:       query,
		Paging:      filter.Paging{Limit: limit},
	})
	if err != nil {
		return nil, err
	}

	out := make([]sysService.KnowledgeRecord, 0, len(set))
	for _, r := range set {
		title, text := knowledgeRecordText(r, searched)
		if text == "" {
			continue
		}
		out = append(out, sysService.KnowledgeRecord{
			ID:          r.ID,
			NamespaceID: namespaceID,
			ModuleID:    moduleID,
			ModuleName:  mod.Name,
			Title:       title,
			Text:        text,
		})
	}
	return out, nil
}

// knowledgeFields are the named fields of a module a search may match: text
// kinds the caller can read, in the module's own order.
func knowledgeFields(mod *cmpTypes.Module, names []string, readable func(*cmpTypes.ModuleField) bool) []*cmpTypes.ModuleField {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}

	var out []*cmpTypes.ModuleField
	for _, f := range mod.Fields {
		if want[f.Name] && knowledgeTextKinds[f.Kind] && readable(f) {
			out = append(out, f)
		}
	}
	return out
}

// knowledgeQuery matches a record that holds any of the words in any of the
// fields. Words are letters and digits only, so they need no escaping.
func knowledgeQuery(fields []*cmpTypes.ModuleField, words []string) string {
	var or []string
	for _, f := range fields {
		for _, w := range words {
			if !plainWord(w) {
				continue
			}
			or = append(or, fmt.Sprintf("%s LIKE '%%%s%%'", f.Name, w))
		}
	}
	return strings.Join(or, " OR ")
}

func plainWord(w string) bool {
	if w == "" {
		return false
	}
	for _, r := range w {
		if r == '\'' || r == '%' || r == '_' || r == '\\' || r == '"' {
			return false
		}
	}
	return true
}

// knowledgeRecordText renders a record's searched values as "Label: value"
// lines; its title is the first value.
func knowledgeRecordText(r *cmpTypes.Record, fields []*cmpTypes.ModuleField) (title, text string) {
	var lines []string
	for _, f := range fields {
		var vals []string
		for _, v := range r.Values.FilterByName(f.Name) {
			if s := strings.TrimSpace(v.Value); s != "" {
				vals = append(vals, s)
			}
		}
		if len(vals) == 0 {
			continue
		}
		joined := strings.Join(vals, ", ")
		if title == "" {
			title = joined
		}
		label := f.Label
		if label == "" {
			label = f.Name
		}
		lines = append(lines, label+": "+joined)
	}
	return title, strings.Join(lines, "\n")
}

package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/revisions"
)

type (
	KnowledgePassage struct {
		ID              uint64 `json:"knowledgePassageID,string"`
		TenantID        uint64 `json:"tenantID,string,omitempty"`
		KnowledgeBaseID uint64 `json:"knowledgeBaseID,string"`
		SourceID        uint64 `json:"sourceID,string"`
		Ordinal         int    `json:"ordinal"`
		Ref             string `json:"ref,omitempty"`
		Heading         string `json:"heading,omitempty"`
		Text            string `json:"text"`
	}
)

func (r KnowledgePassage) Clone() *KnowledgePassage {
	dup := r
	return &dup
}

func (r KnowledgePassage) Diff(cmp *KnowledgePassage) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &KnowledgePassage{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "knowledgePassageID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.KnowledgeBaseID != cmp.KnowledgeBaseID {
		out = append(out, &revisions.Change{Key: "knowledgeBaseID", Old: []any{cmp.KnowledgeBaseID}, New: []any{r.KnowledgeBaseID}})
	}

	if r.SourceID != cmp.SourceID {
		out = append(out, &revisions.Change{Key: "sourceID", Old: []any{cmp.SourceID}, New: []any{r.SourceID}})
	}

	if r.Ordinal != cmp.Ordinal {
		out = append(out, &revisions.Change{Key: "ordinal", Old: []any{cmp.Ordinal}, New: []any{r.Ordinal}})
	}

	if r.Ref != cmp.Ref {
		out = append(out, &revisions.Change{Key: "ref", Old: []any{cmp.Ref}, New: []any{r.Ref}})
	}

	if r.Heading != cmp.Heading {
		out = append(out, &revisions.Change{Key: "heading", Old: []any{cmp.Heading}, New: []any{r.Heading}})
	}

	if r.Text != cmp.Text {
		out = append(out, &revisions.Change{Key: "text", Old: []any{cmp.Text}, New: []any{r.Text}})
	}

	return out
}

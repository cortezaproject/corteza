package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

// The kinds of knowledge source and the states one is in.
const (
	KnowledgeSourceKindFile = "file"
	KnowledgeSourceKindURL  = "url"

	// waiting: its scans wait for the first save of the agent that added it
	KnowledgeSourceStatusWaiting = "waiting"
	// pending: added, its text not read yet; for a scan, being read
	KnowledgeSourceStatusPending = "pending"
	// ready: its passages are searchable
	KnowledgeSourceStatusReady = "ready"
	// failed: its text could not be read; Error says why
	KnowledgeSourceStatusFailed = "failed"
)

type (
	KnowledgeSourceFilter struct {
		KnowledgeSourceID []uint64 `json:"knowledgeSourceID,omitempty"`
		KnowledgeBaseID   []uint64 `json:"knowledgeBaseID,omitempty"`
		AttachmentID      uint64   `json:"attachmentID,string,omitempty"`

		filter.Sorting
		filter.Paging
	}

	KnowledgePassageFilter struct {
		KnowledgeBaseID []uint64 `json:"knowledgeBaseID,omitempty"`
		SourceID        []uint64 `json:"sourceID,omitempty"`

		filter.Sorting
		filter.Paging
	}
)

// FieldsOf names the fields of a module a knowledge search reads; none when
// the context lists no fields for it.
func (c KnowledgeBaseNamespaceContext) FieldsOf(moduleID uint64) []string {
	for _, f := range c.Fields {
		if f.ModuleID == moduleID {
			return f.Fields
		}
	}
	return nil
}

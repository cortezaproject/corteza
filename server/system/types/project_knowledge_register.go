package types

import (
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	// ProjectKnowledgeRegisterFilter is the hand-written counterpart of the
	// filter.struct block in system/project_knowledge_register.cue.
	ProjectKnowledgeRegisterFilter struct {
		ProjectKnowledgeRegisterID []uint64 `json:"projectKnowledgeRegisterID"`
		TenantID                   uint64   `json:"tenantID,string,omitempty"`
		ProjectID                  uint64   `json:"projectID,string,omitempty"`
		Status                     string   `json:"status,omitempty"`
		IntendedUse                string   `json:"intendedUse,omitempty"`
		KnowledgeBaseID            uint64   `json:"knowledgeBaseID,string,omitempty"`
		OwnerID                    uint64   `json:"ownerID,string,omitempty"`
		Query                      string   `json:"query,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found; it can
		// modify the resource and return false if store should not return it.
		Check func(*ProjectKnowledgeRegister) (bool, error) `json:"-"`

		filter.Sorting
		filter.Paging
	}
)

package service

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	agenticRuntime "github.com/crusttech/human/server/system/agentic/runtime"
	"github.com/crusttech/human/server/system/llm"
	"github.com/crusttech/human/server/system/types"
)

// knowledgeScanPagesMax is the most scanned pages of one file a knowledge
// base has read; the file's text stops before the next one.
const knowledgeScanPagesMax = 100

// knowledgeScanJob is a scan job for a knowledge base, with the name of the
// provider that reads it.
type knowledgeScanJob struct {
	scanJob
	providerName string
}

// checkReader refuses an agent a knowledge base cannot be read for: one that
// does not exist, that the caller cannot read, or that belongs to another
// project.
func (svc *knowledgeService) checkReader(ctx context.Context, kb *types.KnowledgeBase, reader KnowledgeReader) error {
	if reader.AgentID == 0 {
		return nil
	}
	ag, err := store.LookupAgentByID(ctx, svc.store, reader.AgentID)
	if err != nil || ag.DeletedAt != nil {
		return AgentErrNotFound()
	}
	if !svc.ac.CanReadAgent(ctx, ag) {
		return AgentErrNotAllowedToRead()
	}
	if ag.ProjectID != kb.ProjectID {
		return AgentErrNotFound()
	}
	return nil
}

// scanJob is the reading of a knowledge base's scans by an agent's provider
// and model, or the default provider when the agent names none, where the
// knowledge base's project permits it.
func (svc *knowledgeService) scanJob(ctx context.Context, kb *types.KnowledgeBase, ag *types.Agent) (knowledgeScanJob, error) {
	providerID, model := ag.Execution.Model.LLMProviderID, ag.Execution.Model.Model
	if providerID == 0 {
		def, err := llm.DefaultProvider(ctx, svc.store)
		if err != nil {
			return knowledgeScanJob{}, err
		}
		if def == nil {
			return knowledgeScanJob{}, KnowledgeBaseErrScanNoProvider()
		}
		providerID, model = def.ID, ""
	}

	provider, err := store.LookupLlmProviderByID(ctx, svc.store, providerID)
	if err != nil || provider.DeletedAt != nil {
		return knowledgeScanJob{}, KnowledgeBaseErrScanNoProvider()
	}
	if kb.ProjectID != 0 {
		ok, err := aiProviderPermitted(ctx, svc.store, kb.ProjectID, providerID)
		if err != nil {
			return knowledgeScanJob{}, err
		}
		if !ok {
			return knowledgeScanJob{}, KnowledgeBaseErrScanNoProvider()
		}
	}

	name := firstNonEmpty(provider.Meta.Short, provider.Handle)
	notRead := func() *errors.Error {
		if name == "" {
			return KnowledgeBaseErrScanNotRead()
		}
		return errors.New(errors.KindInternal, fmt.Sprintf("%s could not read the scanned pages. Read it again to try once more.", name))
	}

	return knowledgeScanJob{
		providerName: name,
		scanJob: scanJob{
			config: agenticRuntime.LLMConfig{ProviderID: providerID, Model: model},
			owner: types.LlmUsage{
				TenantID:  kb.TenantID,
				ProjectID: kb.ProjectID,
				AgentID:   ag.ID,
			},
			maxPages:   knowledgeScanPagesMax,
			unreadable: func() *errors.Error { return KnowledgeBaseErrUnsupportedFile() },
			notRead:    notRead,
			noText:     func() *errors.Error { return KnowledgeBaseErrNoText() },
		},
	}, nil
}

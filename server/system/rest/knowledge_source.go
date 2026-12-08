package rest

import (
	"context"
	"io"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	knowledgeSourceService interface {
		Sources(ctx context.Context, knowledgeBaseID uint64, paging filter.Paging) (types.KnowledgeSourceSet, types.KnowledgeSourceFilter, error)
		AddFile(ctx context.Context, knowledgeBaseID uint64, name, title string, size int64, fh io.ReadSeeker, reader service.KnowledgeReader) (*types.KnowledgeSource, error)
		AddURL(ctx context.Context, knowledgeBaseID uint64, address, title string, reader service.KnowledgeReader) (*types.KnowledgeSource, error)
		Refresh(ctx context.Context, knowledgeBaseID, sourceID uint64, reader service.KnowledgeReader) (*types.KnowledgeSource, error)
		RemoveSource(ctx context.Context, knowledgeBaseID, sourceID uint64) error
		Search(ctx context.Context, knowledgeBaseIDs []uint64, query string, limit int) ([]service.KnowledgeHit, error)
	}

	knowledgeSourceSetPayload struct {
		Set types.KnowledgeSourceSet `json:"set"`
	}

	knowledgeSearchPayload struct {
		Set []service.KnowledgeHit `json:"set"`
	}
)

func (ctrl *KnowledgeBase) Sources(ctx context.Context, r *request.KnowledgeBaseSources) (interface{}, error) {
	set, _, err := ctrl.knowledge.Sources(ctx, r.KnowledgeBaseID, filter.Paging{})
	if err != nil {
		return nil, err
	}
	if set == nil {
		set = types.KnowledgeSourceSet{}
	}
	return knowledgeSourceSetPayload{Set: set}, nil
}

// SourceUpload adds a file. A file whose text cannot be read is kept, marked
// failed, and returned with the reason rather than as an error, so the person
// sees it in the list and can remove it or try another.
func (ctrl *KnowledgeBase) SourceUpload(ctx context.Context, r *request.KnowledgeBaseSourceUpload) (interface{}, error) {
	reader, err := service.ParseKnowledgeReader(r.AgentID)
	if err != nil {
		return nil, err
	}
	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	src, err := ctrl.knowledge.AddFile(ctx, r.KnowledgeBaseID, r.Upload.Filename, r.Title, r.Upload.Size, file, reader)
	return sourceOrError(src, err)
}

func (ctrl *KnowledgeBase) SourceAddURL(ctx context.Context, r *request.KnowledgeBaseSourceAddURL) (interface{}, error) {
	reader, err := service.ParseKnowledgeReader(r.AgentID)
	if err != nil {
		return nil, err
	}
	src, err := ctrl.knowledge.AddURL(ctx, r.KnowledgeBaseID, r.Url, r.Title, reader)
	return sourceOrError(src, err)
}

func (ctrl *KnowledgeBase) SourceRefresh(ctx context.Context, r *request.KnowledgeBaseSourceRefresh) (interface{}, error) {
	reader, err := service.ParseKnowledgeReader(r.AgentID)
	if err != nil {
		return nil, err
	}
	src, err := ctrl.knowledge.Refresh(ctx, r.KnowledgeBaseID, r.KnowledgeSourceID, reader)
	return sourceOrError(src, err)
}

func (ctrl *KnowledgeBase) SourceDelete(ctx context.Context, r *request.KnowledgeBaseSourceDelete) (interface{}, error) {
	return api.OK(), ctrl.knowledge.RemoveSource(ctx, r.KnowledgeBaseID, r.KnowledgeSourceID)
}

func (ctrl *KnowledgeBase) Search(ctx context.Context, r *request.KnowledgeBaseSearch) (interface{}, error) {
	hits, err := ctrl.knowledge.Search(ctx, []uint64{r.KnowledgeBaseID}, r.Query, int(r.Limit))
	if err != nil {
		return nil, err
	}
	if hits == nil {
		hits = []service.KnowledgeHit{}
	}
	return knowledgeSearchPayload{Set: hits}, nil
}

// sourceOrError returns a source that was stored, failed or not; only an
// error that left nothing stored is an error.
func sourceOrError(src *types.KnowledgeSource, err error) (interface{}, error) {
	if src != nil && src.Status == types.KnowledgeSourceStatusFailed {
		return src, nil
	}
	if err != nil {
		return nil, err
	}
	return src, nil
}

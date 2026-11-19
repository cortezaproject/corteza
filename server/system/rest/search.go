package rest

import (
	"context"

	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// searchRequestsPerMinute is how many searches one signed-in user may make
// in a minute before the rest are refused with 429
const searchRequestsPerMinute = 120

type (
	Search struct {
		svc searchService
	}

	searchService interface {
		Find(ctx context.Context, query string, kinds []string, limit uint) (*types.SearchResult, error)
	}
)

func (Search) New() *Search {
	return &Search{
		svc: service.DefaultSearch,
	}
}

func (ctrl *Search) List(ctx context.Context, r *request.SearchList) (interface{}, error) {
	return ctrl.svc.Find(ctx, r.Query, r.Kinds, r.Limit)
}

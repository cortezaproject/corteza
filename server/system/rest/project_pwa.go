package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectPwa struct {
		projectPwa service.ProjectPwaService
		ac         projectPwaAccessController
	}

	projectPwaPayload struct {
		*types.ProjectPwa

		Requirements []types.ProjectExternalRequirement `json:"requirements"`

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectPwaSetPayload struct {
		Filter types.ProjectPwaFilter `json:"filter"`
		Set    []*projectPwaPayload   `json:"set"`
	}

	projectPwaAccessController interface {
		CanUpdateProjectPwa(context.Context, *types.ProjectPwa) bool
		CanDeleteProjectPwa(context.Context, *types.ProjectPwa) bool
	}
)

func (ProjectPwa) New() *ProjectPwa {
	return &ProjectPwa{
		projectPwa: service.DefaultProjectPwa,
		ac:         service.DefaultAccessControl,
	}
}

func (ctrl *ProjectPwa) makeFilter(ctx context.Context, r *request.ProjectPwaList) (types.ProjectPwaFilter, error) {
	var (
		err error
		f   = types.ProjectPwaFilter{
			ProjectPwaID: payload.ParseUint64s(r.ProjectPwaID),
			Query:        r.Query,
			ProjectID:    r.ProjectID,
			Access:       r.Access,
			Deleted:      filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

func pwaMeta(description string, controls []string, stores []types.ProjectPwaStore, mType string, mUser uint64, mName, mContact, sVersion, sRepo, sRef, sNote string) types.ProjectPwaMeta {
	return types.ProjectPwaMeta{
		Description: description,
		Controls:    controls,
		Stores:      stores,
		Maintainer:  types.ProjectExternalMaintainer{Type: mType, UserID: mUser, Name: mName, Contact: mContact},
		Source:      types.ProjectExternalSource{Version: sVersion, Repo: sRepo, Ref: sRef, Note: sNote},
	}
}

// beforeCreate assembles the URL and res.Meta from the genHook params and restores
// projectID, a scope id the endpoint drops under compound:false.
func (ctrl *ProjectPwa) beforeCreate(ctx context.Context, res *types.ProjectPwa, r *request.ProjectPwaCreate) error {
	res.ProjectID = r.ProjectID
	res.URL = r.Url
	res.Meta = pwaMeta(r.Description, r.Controls, r.Stores, r.MaintainerType, r.MaintainerUserID, r.MaintainerName,
		r.MaintainerContact, r.SourceVersion, r.SourceRepo, r.SourceRef, r.SourceNote)
	return nil
}

// beforeUpdate takes the URL and rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectPwa) beforeUpdate(ctx context.Context, res *types.ProjectPwa, r *request.ProjectPwaUpdate) error {
	res.URL = r.Url
	res.Meta = pwaMeta(r.Description, r.Controls, r.Stores, r.MaintainerType, r.MaintainerUserID, r.MaintainerName,
		r.MaintainerContact, r.SourceVersion, r.SourceRepo, r.SourceRef, r.SourceNote)
	return nil
}

func (ctrl *ProjectPwa) makePayload(ctx context.Context, f *types.ProjectPwa, err error) (*projectPwaPayload, error) {
	if err != nil || f == nil {
		return nil, err
	}

	req, err := ctrl.projectPwa.Requirements(ctx, f)
	if err != nil {
		return nil, err
	}

	return &projectPwaPayload{
		ProjectPwa:   f,
		Requirements: req,
		CanUpdate:    ctrl.ac.CanUpdateProjectPwa(ctx, f),
		CanDelete:    ctrl.ac.CanDeleteProjectPwa(ctx, f),
	}, nil
}

func (ctrl *ProjectPwa) makeFilterPayload(ctx context.Context, nn types.ProjectPwaSet, f types.ProjectPwaFilter, err error) (*projectPwaSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectPwaSetPayload{Filter: f, Set: make([]*projectPwaPayload, len(nn))}
	for i := range nn {
		if msp.Set[i], err = ctrl.makePayload(ctx, nn[i], nil); err != nil {
			return nil, err
		}
	}

	return msp, nil
}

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
	ProjectExternalForm struct {
		projectExternalForm service.ProjectExternalFormService
		ac                  projectExternalFormAccessController
	}

	projectExternalFormPayload struct {
		*types.ProjectExternalForm

		Requirements []types.ProjectExternalFormRequirement `json:"requirements"`

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectExternalFormSetPayload struct {
		Filter types.ProjectExternalFormFilter `json:"filter"`
		Set    []*projectExternalFormPayload   `json:"set"`
	}

	projectExternalFormAccessController interface {
		CanUpdateProjectExternalForm(context.Context, *types.ProjectExternalForm) bool
		CanDeleteProjectExternalForm(context.Context, *types.ProjectExternalForm) bool
	}
)

func (ProjectExternalForm) New() *ProjectExternalForm {
	return &ProjectExternalForm{
		projectExternalForm: service.DefaultProjectExternalForm,
		ac:                  service.DefaultAccessControl,
	}
}

func (ctrl *ProjectExternalForm) makeFilter(ctx context.Context, r *request.ProjectExternalFormList) (types.ProjectExternalFormFilter, error) {
	var (
		err error
		f   = types.ProjectExternalFormFilter{
			ProjectExternalFormID: payload.ParseUint64s(r.ProjectExternalFormID),
			Query:                 r.Query,
			ProjectID:             r.ProjectID,
			Access:                r.Access,
			Deleted:               filter.State(r.Deleted),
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

func externalFormMeta(description string, controls []string, mType string, mUser uint64, mName, mContact, sVersion, sRepo, sRef, sNote string) types.ProjectExternalFormMeta {
	return types.ProjectExternalFormMeta{
		Description: description,
		Controls:    controls,
		Maintainer:  types.ProjectExternalFormMaintainer{Type: mType, UserID: mUser, Name: mName, Contact: mContact},
		Source:      types.ProjectExternalFormSource{Version: sVersion, Repo: sRepo, Ref: sRef, Note: sNote},
	}
}

// beforeCreate assembles the URL and res.Meta from the genHook params and restores
// projectID, a scope id the endpoint drops under compound:false.
func (ctrl *ProjectExternalForm) beforeCreate(ctx context.Context, res *types.ProjectExternalForm, r *request.ProjectExternalFormCreate) error {
	res.ProjectID = r.ProjectID
	res.URL = r.Url
	res.Meta = externalFormMeta(r.Description, r.Controls, r.MaintainerType, r.MaintainerUserID, r.MaintainerName,
		r.MaintainerContact, r.SourceVersion, r.SourceRepo, r.SourceRef, r.SourceNote)
	return nil
}

// beforeUpdate takes the URL and rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectExternalForm) beforeUpdate(ctx context.Context, res *types.ProjectExternalForm, r *request.ProjectExternalFormUpdate) error {
	res.URL = r.Url
	res.Meta = externalFormMeta(r.Description, r.Controls, r.MaintainerType, r.MaintainerUserID, r.MaintainerName,
		r.MaintainerContact, r.SourceVersion, r.SourceRepo, r.SourceRef, r.SourceNote)
	return nil
}

func (ctrl *ProjectExternalForm) makePayload(ctx context.Context, f *types.ProjectExternalForm, err error) (*projectExternalFormPayload, error) {
	if err != nil || f == nil {
		return nil, err
	}

	req, err := ctrl.projectExternalForm.Requirements(ctx, f)
	if err != nil {
		return nil, err
	}

	return &projectExternalFormPayload{
		ProjectExternalForm: f,
		Requirements:        req,
		CanUpdate:           ctrl.ac.CanUpdateProjectExternalForm(ctx, f),
		CanDelete:           ctrl.ac.CanDeleteProjectExternalForm(ctx, f),
	}, nil
}

func (ctrl *ProjectExternalForm) makeFilterPayload(ctx context.Context, nn types.ProjectExternalFormSet, f types.ProjectExternalFormFilter, err error) (*projectExternalFormSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectExternalFormSetPayload{Filter: f, Set: make([]*projectExternalFormPayload, len(nn))}
	for i := range nn {
		if msp.Set[i], err = ctrl.makePayload(ctx, nn[i], nil); err != nil {
			return nil, err
		}
	}

	return msp, nil
}

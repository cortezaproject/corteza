package rest

import (
	"context"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectKnowledgeRegister struct {
		projectKnowledgeRegister projectKnowledgeRegisterService
		ac                       projectKnowledgeRegisterAccessController
	}

	projectKnowledgeRegisterPayload struct {
		*types.ProjectKnowledgeRegister

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectKnowledgeRegisterSetPayload struct {
		Filter types.ProjectKnowledgeRegisterFilter `json:"filter"`
		Set    []*projectKnowledgeRegisterPayload   `json:"set"`
	}

	projectKnowledgeRegisterService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectKnowledgeRegister, error)
		Search(ctx context.Context, f types.ProjectKnowledgeRegisterFilter) (types.ProjectKnowledgeRegisterSet, types.ProjectKnowledgeRegisterFilter, error)
		Create(ctx context.Context, s *types.ProjectKnowledgeRegister) (*types.ProjectKnowledgeRegister, error)
		Update(ctx context.Context, s *types.ProjectKnowledgeRegister) (*types.ProjectKnowledgeRegister, error)
		DeleteByID(ctx context.Context, id uint64) error
	}

	projectKnowledgeRegisterAccessController interface {
		CanGrant(context.Context) bool
		CanUpdateProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool
		CanDeleteProjectKnowledgeRegister(context.Context, *types.ProjectKnowledgeRegister) bool
	}
)

func (ProjectKnowledgeRegister) New() *ProjectKnowledgeRegister {
	return &ProjectKnowledgeRegister{
		projectKnowledgeRegister: service.DefaultProjectKnowledgeRegister,
		ac:                       service.DefaultAccessControl,
	}
}

func (ctrl *ProjectKnowledgeRegister) makeFilter(ctx context.Context, r *request.ProjectKnowledgeRegisterList) (types.ProjectKnowledgeRegisterFilter, error) {
	var (
		err error
		f   = types.ProjectKnowledgeRegisterFilter{
			Query:           r.Query,
			ProjectID:       r.ProjectID,
			Status:          r.Status,
			IntendedUse:     r.IntendedUse,
			KnowledgeBaseID: r.KnowledgeBaseID,
			OwnerID:         r.OwnerID,
			Deleted:         filter.State(r.Deleted),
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

// metaOf is the meta blob the genHook params describe.
func metaOf(moduleIDs []string, docTypes, thirdParty, thirdPartyCategory, provenance string, createdOn, updatedOn *time.Time, importDates []string, country, businessUnit, legalDomain string, languages []string, notes string, reviews []types.ProjectKnowledgeRegisterReview) types.ProjectKnowledgeRegisterMeta {
	return types.ProjectKnowledgeRegisterMeta{
		ModuleIDs:          moduleIDs,
		DocTypes:           docTypes,
		ThirdParty:         thirdParty,
		ThirdPartyCategory: thirdPartyCategory,
		Provenance:         provenance,
		CreatedOn:          createdOn,
		UpdatedOn:          updatedOn,
		ImportDates:        importDates,
		Country:            country,
		BusinessUnit:       businessUnit,
		LegalDomain:        legalDomain,
		Languages:          languages,
		Notes:              notes,
		Reviews:            reviews,
	}
}

// beforeCreate maps the genHook params onto res.Meta and restores projectID,
// a scope id the endpoint drops under compound:false.
func (ctrl *ProjectKnowledgeRegister) beforeCreate(ctx context.Context, res *types.ProjectKnowledgeRegister, r *request.ProjectKnowledgeRegisterCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = metaOf(r.ModuleIDs, r.DocTypes, r.ThirdParty, r.ThirdPartyCategory, r.Provenance, r.CreatedOn, r.UpdatedOn, r.ImportDates, r.Country, r.BusinessUnit, r.LegalDomain, r.Languages, r.Notes, r.Reviews)
	res.Meta.Icon = r.Icon
	res.Meta.Color = r.Color
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectKnowledgeRegister) beforeUpdate(ctx context.Context, res *types.ProjectKnowledgeRegister, r *request.ProjectKnowledgeRegisterUpdate) error {
	res.Meta = metaOf(r.ModuleIDs, r.DocTypes, r.ThirdParty, r.ThirdPartyCategory, r.Provenance, r.CreatedOn, r.UpdatedOn, r.ImportDates, r.Country, r.BusinessUnit, r.LegalDomain, r.Languages, r.Notes, r.Reviews)
	res.Meta.Icon = r.Icon
	res.Meta.Color = r.Color
	return nil
}

func (ctrl *ProjectKnowledgeRegister) makePayload(ctx context.Context, s *types.ProjectKnowledgeRegister, err error) (*projectKnowledgeRegisterPayload, error) {
	if err != nil || s == nil {
		return nil, err
	}

	return &projectKnowledgeRegisterPayload{
		ProjectKnowledgeRegister: s,
		CanUpdate:                ctrl.ac.CanUpdateProjectKnowledgeRegister(ctx, s),
		CanDelete:                ctrl.ac.CanDeleteProjectKnowledgeRegister(ctx, s),
	}, nil
}

func (ctrl *ProjectKnowledgeRegister) makeFilterPayload(ctx context.Context, nn types.ProjectKnowledgeRegisterSet, f types.ProjectKnowledgeRegisterFilter, err error) (*projectKnowledgeRegisterSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &projectKnowledgeRegisterSetPayload{Filter: f, Set: make([]*projectKnowledgeRegisterPayload, len(nn))}
	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}

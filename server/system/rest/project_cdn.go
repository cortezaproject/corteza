package rest

import (
	"context"
	"strconv"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectCdn struct {
		projectCdn service.ProjectCdnService
		ac         projectCdnAccessController
	}

	projectCdnPayload struct {
		*types.ProjectCdn

		// What of the version's own code names one of its hosts.
		UsedBy []types.ProjectCdnUse `json:"usedBy"`

		CanUpdate bool `json:"canUpdate"`
		CanDelete bool `json:"canDelete"`
	}

	projectCdnSetPayload struct {
		Filter types.ProjectCdnFilter `json:"filter"`
		Set    []*projectCdnPayload   `json:"set"`

		// Whether the version's code may load from cdnjs, and what of it does.
		Cdnjs       bool                  `json:"cdnjs"`
		CdnjsUsedBy []types.ProjectCdnUse `json:"cdnjsUsedBy"`
	}

	projectCdnAccessController interface {
		CanUpdateProjectCdn(context.Context, *types.ProjectCdn) bool
		CanDeleteProjectCdn(context.Context, *types.ProjectCdn) bool
	}
)

func (ProjectCdn) New() *ProjectCdn {
	return &ProjectCdn{
		projectCdn: service.DefaultProjectCdn,
		ac:         service.DefaultAccessControl,
	}
}

func (ctrl *ProjectCdn) makeFilter(ctx context.Context, r *request.ProjectCdnList) (types.ProjectCdnFilter, error) {
	var (
		err error
		f   = types.ProjectCdnFilter{
			ProjectCdnID: payload.ParseUint64s(r.ProjectCdnID),
			Query:        r.Query,
			ProjectID:    r.ProjectID,
			Status:       r.Status,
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

func cdnMeta(hosts []string, operator, description, purpose, nature string, ai bool, aiWhy string, assets []types.ProjectCdnAsset, dataLeaves, region string, approverID uint64, declineReason string) types.ProjectCdnMeta {
	m := types.ProjectCdnMeta{
		Hosts:         hosts,
		Operator:      operator,
		Description:   description,
		Purpose:       purpose,
		Nature:        nature,
		AI:            ai,
		AIWhy:         aiWhy,
		Assets:        assets,
		DataLeaves:    dataLeaves,
		Region:        region,
		DeclineReason: declineReason,
	}
	if approverID != 0 {
		m.ApproverID = strconv.FormatUint(approverID, 10)
	}
	return m
}

// beforeCreate assembles res.Meta from the genHook params and restores
// projectID, a scope id the endpoint drops under compound:false.
func (ctrl *ProjectCdn) beforeCreate(ctx context.Context, res *types.ProjectCdn, r *request.ProjectCdnCreate) error {
	res.ProjectID = r.ProjectID
	res.Meta = cdnMeta(r.Hosts, r.Operator, r.Description, r.Purpose, r.Nature, r.Ai, r.AiWhy, r.Assets, r.DataLeaves, r.Region, r.ApproverID, r.DeclineReason)
	return nil
}

// beforeUpdate rebuilds res.Meta from the genHook params; the service replaces
// the stored blob with it wholesale.
func (ctrl *ProjectCdn) beforeUpdate(ctx context.Context, res *types.ProjectCdn, r *request.ProjectCdnUpdate) error {
	res.Meta = cdnMeta(r.Hosts, r.Operator, r.Description, r.Purpose, r.Nature, r.Ai, r.AiWhy, r.Assets, r.DataLeaves, r.Region, r.ApproverID, r.DeclineReason)
	return nil
}

// Cdnjs switches cdnjs on or off for the project draft.
func (ctrl *ProjectCdn) Cdnjs(ctx context.Context, r *request.ProjectCdnCdnjs) (interface{}, error) {
	p, err := ctrl.projectCdn.Cdnjs(ctx, r.ProjectID, r.Allowed)
	if err != nil {
		return nil, err
	}
	return map[string]bool{"cdnjs": !p.Config.CdnjsOff}, nil
}

// usedBy is what of uses names one of c's hosts, each once.
func usedBy(c *types.ProjectCdn, uses map[string][]types.ProjectCdnUse) []types.ProjectCdnUse {
	out := []types.ProjectCdnUse{}
	seen := map[types.ProjectCdnUse]bool{}
	for _, h := range c.Meta.Hosts {
		for _, u := range uses[h] {
			if !seen[u] {
				seen[u] = true
				out = append(out, u)
			}
		}
	}
	return out
}

func (ctrl *ProjectCdn) payloadOf(ctx context.Context, c *types.ProjectCdn, uses map[string][]types.ProjectCdnUse) *projectCdnPayload {
	return &projectCdnPayload{
		ProjectCdn: c,
		UsedBy:     usedBy(c, uses),
		CanUpdate:  ctrl.ac.CanUpdateProjectCdn(ctx, c),
		CanDelete:  ctrl.ac.CanDeleteProjectCdn(ctx, c),
	}
}

func (ctrl *ProjectCdn) makePayload(ctx context.Context, c *types.ProjectCdn, err error) (*projectCdnPayload, error) {
	if err != nil || c == nil {
		return nil, err
	}

	uses, err := ctrl.projectCdn.Uses(ctx, c.ProjectID)
	if err != nil {
		return nil, err
	}

	return ctrl.payloadOf(ctx, c, uses), nil
}

func (ctrl *ProjectCdn) makeFilterPayload(ctx context.Context, nn types.ProjectCdnSet, f types.ProjectCdnFilter, err error) (*projectCdnSetPayload, error) {
	if err != nil {
		return nil, err
	}

	uses, err := ctrl.projectCdn.Uses(ctx, f.ProjectID)
	if err != nil {
		return nil, err
	}

	cdnjs, err := ctrl.projectCdn.CdnjsAllowed(ctx, f.ProjectID)
	if err != nil {
		return nil, err
	}

	msp := &projectCdnSetPayload{Filter: f, Set: make([]*projectCdnPayload, len(nn)), Cdnjs: cdnjs, CdnjsUsedBy: uses[types.CdnjsOrigin]}
	if msp.CdnjsUsedBy == nil {
		msp.CdnjsUsedBy = []types.ProjectCdnUse{}
	}
	for i := range nn {
		msp.Set[i] = ctrl.payloadOf(ctx, nn[i], uses)
	}

	return msp, nil
}

package service

import (
	"context"
	"slices"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// SetDataGovernance replaces the Data Governance answers of a version. It
// takes Edit on Govern › Data Governance and a draft; the answers are the
// version's own and copied with it on branch.
func (svc *project) SetDataGovernance(ctx context.Context, projectID uint64, answers *types.ProjectDataGovernance) (*types.ProjectDataGovernance, error) {
	var aProps = &projectActionProps{project: &types.Project{ID: projectID}}

	out, err := func() (*types.ProjectDataGovernance, error) {
		p, err := svc.readableProject(ctx, projectID)
		if err != nil {
			return nil, err
		}
		aProps.setProject(p)

		acc, err := svc.callerAccess(ctx, p)
		if err != nil {
			return nil, err
		}
		if !acc.Can(types.ProjectStageGovern+".dataGovernance", types.ProjectCapabilityEdit) {
			return nil, ProjectErrNotAllowedToEditDataGovernance(aProps)
		}

		if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
			return nil, err
		}

		if answers == nil {
			answers = &types.ProjectDataGovernance{}
		}
		for _, v := range []string{answers.KnowledgeBases, answers.PersonalData} {
			if !slices.Contains(types.ProjectDataGovernanceAnswers, v) {
				return nil, ProjectErrInvalidDataGovernanceAnswer(aProps)
			}
		}

		p.Config.DataGovernance = answers
		p.UpdatedAt = now()
		if err = store.UpdateProject(ctx, svc.store, p); err != nil {
			return nil, err
		}
		return p.Config.DataGovernance, nil
	}()

	return out, svc.recordAction(ctx, aProps, ProjectActionUpdate, err)
}

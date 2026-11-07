package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

const requestAssignMax = 100

// Assign gives the requests of the chain projectID belongs to one assignee,
// the caller when assigneeID is 0, and moves a New one to Assigned; triaged
// also confirms each one awaiting triage. Either every request is assigned or
// none is: each must be the chain's, editable by the caller and not archived,
// and the assignee a member. One already the assignee's, past New and with
// nothing to confirm is left as it is. Each request it changed is logged as
// an update of its own.
func (svc *projectRequest) Assign(ctx context.Context, projectID uint64, IDs []uint64, assigneeID uint64, triaged bool) (types.ProjectRequestSet, error) {
	return svc.bulkUpdate(ctx, projectID, IDs, func(p *types.Project) (func(*types.ProjectRequest) bool, error) {
		if assigneeID == 0 {
			assigneeID = a.GetIdentityFromContext(ctx).Identity()
		}
		if ok, err := isProjectMember(ctx, svc.store, p, assigneeID); err != nil {
			return nil, err
		} else if !ok || assigneeID == 0 {
			return nil, ProjectRequestErrAssigneeNotMember()
		}
		return func(r *types.ProjectRequest) bool {
			if r.AssigneeID == assigneeID && r.Status != types.ProjectRequestStatusNew && !(triaged && r.Untriaged) {
				return false
			}
			r.AssigneeID = assigneeID
			if r.Status == types.ProjectRequestStatusNew {
				r.Status = types.ProjectRequestStatusAssigned
			}
			if triaged {
				r.Untriaged = false
			}
			return true
		}, nil
	})
}

// Triage confirms the requests of the chain projectID belongs to that await
// triage: with accept, each as its triage advisor recommends where it has a
// recommendation, otherwise as it is filed. One already triaged is left as it
// is. Either every request is confirmed or none is, as with Assign.
func (svc *projectRequest) Triage(ctx context.Context, projectID uint64, IDs []uint64, accept bool) (types.ProjectRequestSet, error) {
	return svc.bulkUpdate(ctx, projectID, IDs, func(p *types.Project) (func(*types.ProjectRequest) bool, error) {
		return func(r *types.ProjectRequest) bool {
			if !r.Untriaged {
				return false
			}
			if accept && r.Meta.Advice.Valid() {
				adv := *r.Meta.Advice
				// One who has left the project since is recommended no more.
				if adv.AssigneeID != 0 {
					if ok, err := isProjectMember(ctx, svc.store, p, adv.AssigneeID); err != nil || !ok {
						adv.AssigneeID = 0
					}
				}
				applyAdvice(r, adv)
			}
			r.Untriaged = false
			return true
		}, nil
	})
}

// bulkUpdate changes up to requestAssignMax requests of the chain projectID
// belongs to in one transaction: each must be the chain's, editable by the
// caller and not archived. prepare checks what the change needs of the chain
// and returns the change, which reports whether it changed a request. Each
// request changed is logged as an update of its own.
func (svc *projectRequest) bulkUpdate(ctx context.Context, projectID uint64, IDs []uint64, prepare func(*types.Project) (func(*types.ProjectRequest) bool, error)) (types.ProjectRequestSet, error) {
	var (
		aProps = &projectRequestActionProps{}
		set    types.ProjectRequestSet
		olds   types.ProjectRequestSet
	)

	err := func() (err error) {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		IDs = uniqueIDs(IDs)
		if len(IDs) == 0 {
			return ProjectRequestErrNoneToAssign()
		}
		if len(IDs) > requestAssignMax {
			return ProjectRequestErrTooManyToAssign()
		}

		root := rootProjectID(ctx, svc.store, projectID)
		vv, err := loadRequestVersions(ctx, svc.store, root)
		if err != nil {
			return err
		}

		for _, id := range IDs {
			r, err := loadProjectRequest(ctx, svc.store, id)
			if err != nil {
				return err
			}
			aProps.setProjectRequest(r)
			if r.ProjectID != root || r.DeletedAt != nil {
				return ProjectRequestErrNotFound()
			}
			if !svc.ac.CanUpdateProjectRequest(ctx, r) {
				return ProjectRequestErrNotAllowedToUpdate()
			}
			if vv.archived(r) {
				return ProjectRequestErrArchived()
			}
			set = append(set, r)
		}

		p, err := loadProject(ctx, svc.store, root)
		if err != nil {
			return err
		}
		change, err := prepare(p)
		if err != nil {
			return err
		}

		var changed types.ProjectRequestSet
		for _, r := range set {
			old := r.Clone()
			if !change(r) {
				continue
			}
			olds = append(olds, old)
			r.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
			r.UpdatedAt = now()
			r.ApplySLA(old, *r.UpdatedAt, slaSettings())
			changed = append(changed, r)
		}

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			for _, r := range changed {
				if err := store.UpdateProjectRequest(ctx, s, r); err != nil {
					return err
				}
			}
			return nil
		})
	}()
	if err != nil {
		return nil, svc.recordAction(ctx, aProps, ProjectRequestActionUpdate, err)
	}

	for _, old := range olds {
		r := set.FindByID(old.ID)
		_ = svc.recordAction(ctx, &projectRequestActionProps{projectRequest: r, update: r}, ProjectRequestActionUpdate, nil, old, r)
		svc.notifyChanged(ctx, old, r)
		svc.takeOffAssignee(ctx, old, r)
	}
	return set, nil
}

// uniqueIDs is IDs without zeros and repeats, in their order.
func uniqueIDs(IDs []uint64) []uint64 {
	seen := map[uint64]bool{}
	out := make([]uint64, 0, len(IDs))
	for _, id := range IDs {
		if id != 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

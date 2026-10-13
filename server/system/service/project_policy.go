package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_policy.gen.go from system/project_policy.cue; this file holds the
// constructor, the service contract and the hooks the generated CRUD calls.

type (
	ProjectPolicyService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectPolicy, error)
		Search(ctx context.Context, f types.ProjectPolicyFilter) (types.ProjectPolicySet, types.ProjectPolicyFilter, error)
		Create(ctx context.Context, s *types.ProjectPolicy) (*types.ProjectPolicy, error)
		Update(ctx context.Context, s *types.ProjectPolicy) (*types.ProjectPolicy, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

const (
	projectPolicyStatusDefault = "draft"
	projectPolicyKindDefault   = "text"
)

func ProjectPolicy() *projectPolicy {
	return &projectPolicy{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's policy as it was published.
func (svc *projectPolicy) guard(ctx context.Context, res *types.ProjectPolicy) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate resolves the owning tenant from the project and fills the
// status and kind defaults; a policy is drafted over several sittings, so
// nothing else is required.
func (svc *projectPolicy) beforeCreate(ctx context.Context, new *types.ProjectPolicy) error {
	if new.ProjectID == 0 {
		return ProjectPolicyErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	if new.Status == "" {
		new.Status = projectPolicyStatusDefault
	}

	if new.Kind == "" {
		new.Kind = projectPolicyKindDefault
	}

	if err = svc.checkOwner(ctx, p, new.OwnerID); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale, so an emptied clause list or
// history clears. The generated Update copies the plain columns afterwards.
func (svc *projectPolicy) beforeUpdate(ctx context.Context, upd, existing *types.ProjectPolicy) error {
	if upd.OwnerID != 0 && upd.OwnerID != existing.OwnerID {
		p, err := loadProject(ctx, svc.store, existing.ProjectID)
		if err != nil {
			return err
		}

		if err = svc.checkOwner(ctx, p, upd.OwnerID); err != nil {
			return err
		}
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectPolicy) beforeDelete(ctx context.Context, res *types.ProjectPolicy) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// checkOwner refuses an owner who is not a member of the project's chain.
func (svc *projectPolicy) checkOwner(ctx context.Context, p *types.Project, ownerID uint64) error {
	if ownerID == 0 {
		return nil
	}

	ok, err := isProjectMember(ctx, svc.store, p, ownerID)
	if err != nil {
		return err
	}

	if !ok {
		return ProjectPolicyErrOwnerNotMember()
	}

	return nil
}

// isProjectMember reports whether the user is a member of the project's chain;
// membership is held on the root project and shared by every revision.
func isProjectMember(ctx context.Context, s store.ProjectMembers, p *types.Project, userID uint64) (bool, error) {
	rows, err := projectMemberRows(ctx, s, p.RootProjectID(), userID)
	return len(rows) > 0, err
}

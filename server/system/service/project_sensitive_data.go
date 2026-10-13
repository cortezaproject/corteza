package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_sensitive_data.gen.go from system/project_sensitive_data.cue; this
// file holds the constructor, the service contract and the hooks the generated
// CRUD calls.

type (
	ProjectSensitiveDataService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectSensitiveData, error)
		Search(ctx context.Context, f types.ProjectSensitiveDataFilter) (types.ProjectSensitiveDataSet, types.ProjectSensitiveDataFilter, error)
		Create(ctx context.Context, s *types.ProjectSensitiveData) (*types.ProjectSensitiveData, error)
		Update(ctx context.Context, s *types.ProjectSensitiveData) (*types.ProjectSensitiveData, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func ProjectSensitiveData() *projectSensitiveData {
	return &projectSensitiveData{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's sensitive data as it was published.
func (svc *projectSensitiveData) guard(ctx context.Context, res *types.ProjectSensitiveData) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate resolves the owning tenant from the project; an entry is filled
// in over several sittings, so nothing else is required.
func (svc *projectSensitiveData) beforeCreate(ctx context.Context, new *types.ProjectSensitiveData) error {
	if new.ProjectID == 0 {
		return ProjectSensitiveDataErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	if err = svc.checkOwner(ctx, p, new.OwnerID); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale, so an emptied list clears.
// The generated Update copies the plain columns afterwards.
func (svc *projectSensitiveData) beforeUpdate(ctx context.Context, upd, existing *types.ProjectSensitiveData) error {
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

func (svc *projectSensitiveData) beforeDelete(ctx context.Context, res *types.ProjectSensitiveData) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// checkOwner refuses an owner who is not a member of the project's chain.
func (svc *projectSensitiveData) checkOwner(ctx context.Context, p *types.Project, ownerID uint64) error {
	if ownerID == 0 {
		return nil
	}

	ok, err := isProjectMember(ctx, svc.store, p, ownerID)
	if err != nil {
		return err
	}

	if !ok {
		return ProjectSensitiveDataErrOwnerNotMember()
	}

	return nil
}

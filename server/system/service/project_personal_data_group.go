package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_personal_data_group.gen.go from system/project_personal_data_group.cue;
// this file holds the constructor, the service contract and the hooks the
// generated CRUD calls.

type (
	ProjectPersonalDataGroupService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectPersonalDataGroup, error)
		Search(ctx context.Context, f types.ProjectPersonalDataGroupFilter) (types.ProjectPersonalDataGroupSet, types.ProjectPersonalDataGroupFilter, error)
		Create(ctx context.Context, s *types.ProjectPersonalDataGroup) (*types.ProjectPersonalDataGroup, error)
		Update(ctx context.Context, s *types.ProjectPersonalDataGroup) (*types.ProjectPersonalDataGroup, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func ProjectPersonalDataGroup() *projectPersonalDataGroup {
	return &projectPersonalDataGroup{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's field groups as they were published.
func (svc *projectPersonalDataGroup) guard(ctx context.Context, res *types.ProjectPersonalDataGroup) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate resolves the owning tenant from the project; a group is filled
// in over several sittings, so nothing else is required.
func (svc *projectPersonalDataGroup) beforeCreate(ctx context.Context, new *types.ProjectPersonalDataGroup) error {
	if new.ProjectID == 0 {
		return ProjectPersonalDataGroupErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale, so an emptied list clears.
// The generated Update copies the plain columns afterwards.
func (svc *projectPersonalDataGroup) beforeUpdate(ctx context.Context, upd, existing *types.ProjectPersonalDataGroup) error {
	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectPersonalDataGroup) beforeDelete(ctx context.Context, res *types.ProjectPersonalDataGroup) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

package service

import (
	"context"
	"slices"

	composeTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_field_classification.gen.go from
// system/project_field_classification.cue; this file holds the constructor,
// the service contract and the hooks the generated CRUD calls.

type (
	ProjectFieldClassificationService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectFieldClassification, error)
		Search(ctx context.Context, f types.ProjectFieldClassificationFilter) (types.ProjectFieldClassificationSet, types.ProjectFieldClassificationFilter, error)
		Create(ctx context.Context, s *types.ProjectFieldClassification) (*types.ProjectFieldClassification, error)
		Update(ctx context.Context, s *types.ProjectFieldClassification) (*types.ProjectFieldClassification, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func ProjectFieldClassification() *projectFieldClassification {
	return &projectFieldClassification{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's classifications as they were published.
func (svc *projectFieldClassification) guard(ctx context.Context, res *types.ProjectFieldClassification) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate requires a level, a field of one of the project's own modules
// and no live classification of that field yet.
func (svc *projectFieldClassification) beforeCreate(ctx context.Context, new *types.ProjectFieldClassification) error {
	if new.ProjectID == 0 {
		return ProjectFieldClassificationErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}
	if !slices.Contains(types.ProjectFieldClassificationLevels, new.Level) {
		return ProjectFieldClassificationErrInvalidLevel()
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}
	if err = svc.checkField(ctx, p, new.ModuleID, new.FieldName); err != nil {
		return err
	}

	set, _, err := store.SearchProjectFieldClassifications(ctx, svc.store, types.ProjectFieldClassificationFilter{
		ProjectID: new.ProjectID,
		ModuleID:  new.ModuleID,
		FieldName: new.FieldName,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}
	if len(set) > 0 {
		return ProjectFieldClassificationErrAlreadyClassified()
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate changes only the level; the field a row classifies stays.
func (svc *projectFieldClassification) beforeUpdate(ctx context.Context, upd, existing *types.ProjectFieldClassification) error {
	if !slices.Contains(types.ProjectFieldClassificationLevels, upd.Level) {
		return ProjectFieldClassificationErrInvalidLevel()
	}
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectFieldClassification) beforeDelete(ctx context.Context, res *types.ProjectFieldClassification) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// checkField requires the module to be one of the project's own and the field
// to be one of the module's.
func (svc *projectFieldClassification) checkField(ctx context.Context, p *types.Project, moduleID uint64, name string) error {
	if moduleID == 0 || name == "" {
		return ProjectFieldClassificationErrFieldNotInProject()
	}
	m, err := store.LookupComposeModuleByID(ctx, svc.store, moduleID)
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	if m == nil || m.DeletedAt != nil || m.NamespaceID != p.Config.NamespaceID {
		return ProjectFieldClassificationErrFieldNotInProject()
	}
	ff, _, err := store.SearchComposeModuleFields(ctx, svc.store, composeTypes.ModuleFieldFilter{ModuleID: []uint64{moduleID}})
	if err != nil {
		return err
	}
	for _, f := range ff {
		if f.Name == name {
			return nil
		}
	}
	return ProjectFieldClassificationErrFieldNotInProject()
}

package service

import (
	"context"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD skeleton, the struct and the access-controller interface are
// generated in label_definition.gen.go from system/label_definition.cue; this
// file holds the constructor, the project guard and the hooks.

type (
	LabelDefinitionService interface {
		FindByID(ctx context.Context, id uint64) (*types.LabelDefinition, error)
		Search(ctx context.Context, f types.LabelDefinitionFilter) (types.LabelDefinitionSet, types.LabelDefinitionFilter, error)
		Create(ctx context.Context, new *types.LabelDefinition) (*types.LabelDefinition, error)
		Update(ctx context.Context, upd *types.LabelDefinition) (*types.LabelDefinition, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func LabelDefinition() *labelDefinition {
	return &labelDefinition{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's labels as they were published.
func (svc *labelDefinition) guard(ctx context.Context, res *types.LabelDefinition) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate derives the key from the name when none is given, checks it is
// free in the label's scope, and fills the colour and icon defaults.
func (svc *labelDefinition) beforeCreate(ctx context.Context, new *types.LabelDefinition) (err error) {
	if err = svc.guard(ctx, new); err != nil {
		return err
	}

	if new.ProjectID > 0 {
		p, err := loadProject(ctx, svc.store, new.ProjectID)
		if err != nil {
			return err
		}
		new.TenantID = p.TenantID
	}

	if err = svc.normalize(new); err != nil {
		return err
	}

	if new.Key == "" {
		new.Key = types.LabelKeyFromName(new.Name)
	}

	if !handle.IsValid(new.Key) || new.Key == "" {
		return LabelDefinitionErrInvalidKey()
	}

	taken, err := labelKeyTaken(ctx, svc.store, new.ProjectID, new.Key)
	if err != nil {
		return err
	}
	if taken {
		return LabelDefinitionErrKeyTaken()
	}

	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate validates the incoming name, colour and icon; the key and the
// project are set at create and never move.
func (svc *labelDefinition) beforeUpdate(ctx context.Context, upd, _ *types.LabelDefinition) error {
	if err := svc.normalize(upd); err != nil {
		return err
	}

	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *labelDefinition) beforeDelete(ctx context.Context, res *types.LabelDefinition) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *labelDefinition) normalize(d *types.LabelDefinition) error {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return LabelDefinitionErrMissingName()
	}

	if d.Color == "" {
		d.Color = types.LabelHueDefault
	} else if !types.IsLabelHue(d.Color) {
		return LabelDefinitionErrInvalidColor()
	}

	if d.Icon == "" {
		d.Icon = types.LabelIconDefault
	} else if !types.IsLabelIcon(d.Icon) {
		return LabelDefinitionErrInvalidIcon()
	}

	d.Key = strings.TrimSpace(d.Key)
	return nil
}

// labelKeyTaken reports whether a live definition already holds the key where
// it would clash: a global key clashes with every scope, a project key with
// its own project and the global labels.
func labelKeyTaken(ctx context.Context, s store.LabelDefinitions, projectID uint64, key string) (bool, error) {
	f := types.LabelDefinitionFilter{
		Key:     []string{key},
		Deleted: filter.StateExcluded,
	}

	if projectID > 0 {
		f.ProjectID = projectID
		f.IncludeGlobal = true
	}

	set, _, err := store.SearchLabelDefinitions(ctx, s, f)
	return len(set) > 0, err
}

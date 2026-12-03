package rest

import (
	"context"

	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/service/event"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
)

type (
	moduleSetPayload struct {
		Filter types.ModuleFilter `json:"filter"`
		Set    []*modulePayload   `json:"set"`
	}

	modulePayload struct {
		*types.Module

		Fields []*moduleFieldPayload `json:"fields"`

		CanGrant             bool `json:"canGrant"`
		CanUpdateModule      bool `json:"canUpdateModule"`
		CanExportModule      bool `json:"canExportModule"`
		CanExportRecords     bool `json:"canExportRecords"`
		CanImportRecords     bool `json:"canImportRecords"`
		CanDeleteModule      bool `json:"canDeleteModule"`
		CanCreateRecord      bool `json:"canCreateRecord"`
		CanCreateOwnedRecord bool `json:"canCreateOwnedRecord"`

		// HasRecords is set on a single module for callers who can update it;
		// its fields' names and kinds are then locked.
		HasRecords bool `json:"hasRecords,omitempty"`
	}

	moduleFieldPayload struct {
		*types.ModuleField

		CanReadRecordValue   bool `json:"canReadRecordValue"`
		CanUpdateRecordValue bool `json:"canUpdateRecordValue"`
	}

	Module struct {
		module    service.ModuleService
		locale    service.ResourceTranslationsManagerService
		namespace service.NamespaceService
		ac        moduleAccessController
	}

	moduleAccessController interface {
		CanGrant(context.Context) bool

		CanUpdateModule(context.Context, *types.Module) bool
		CanExportModule(context.Context, *types.Module) bool
		CanExportRecordsOnModule(context.Context, *types.Module) bool
		CanImportRecordsOnModule(context.Context, *types.Module) bool
		CanManageResourceTranslations(context.Context) bool
		CanDeleteModule(context.Context, *types.Module) bool
		CanCreateRecordOnModule(context.Context, *types.Module) bool
		CanCreateOwnedRecordOnModule(context.Context, *types.Module) bool
		CanReadRecord(context.Context, *types.Record) bool

		CanReadRecordValueOnModuleField(context.Context, *types.ModuleField) bool
		CanUpdateRecordValueOnModuleField(context.Context, *types.ModuleField) bool
	}
)

func (Module) New() *Module {
	return &Module{
		module:    service.DefaultModule,
		namespace: service.DefaultNamespace,
		ac:        service.DefaultAccessControl,
		locale:    service.DefaultResourceTranslation,
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl Module) makeFilter(ctx context.Context, r *request.ModuleList) (types.ModuleFilter, error) {
	var (
		err error
		f   = types.ModuleFilter{
			NamespaceID: r.NamespaceID,
			ProjectID:   r.ProjectID,
			Query:       r.Query,
			Name:        r.Name,
			Handle:      r.Handle,
			Labels:      r.Labels,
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

// beforeCreate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Create controller
// already mapped the plain-value params and the compound (namespace) id.
func (ctrl Module) beforeCreate(ctx context.Context, res *types.Module, r *request.ModuleCreate) error {
	// Project-scoped: stamp the owning project so the module is created inside it.
	res.ProjectID = r.ProjectID
	res.Config = r.Config
	res.Meta = r.Meta
	res.Fields = r.Fields

	return nil
}

// beforeUpdate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Update controller
// already mapped the plain-value params, the compound (namespace) id and
// the resource ID/UpdatedAt.
func (ctrl Module) beforeUpdate(ctx context.Context, res *types.Module, r *request.ModuleUpdate) error {
	res.Config = r.Config
	res.Meta = r.Meta
	res.Fields = r.Fields
	res.FixUses = r.ConfirmConsequences && r.FixUses

	return ctrl.refuseConsequences(ctx, r.NamespaceID, r.ModuleID, r.Fields, false, r.ConfirmConsequences)
}

// Delete deletes the module once what it costs is confirmed, or costs nothing.
func (ctrl *Module) Delete(ctx context.Context, r *request.ModuleDelete) (interface{}, error) {
	if err := ctrl.refuseConsequences(ctx, r.NamespaceID, r.ModuleID, nil, true, r.ConfirmConsequences); err != nil {
		return nil, err
	}

	return api.OK(), ctrl.module.DeleteByID(ctx, r.NamespaceID, r.ModuleID)
}

// refuseConsequences refuses a save or delete that would lose data or break
// what uses the module unless confirmed, and one removing an option records
// hold without saying where their values go.
func (ctrl Module) refuseConsequences(ctx context.Context, namespaceID, moduleID uint64, fields types.ModuleFieldSet, deleting, confirmed bool) error {
	cc, err := ctrl.module.Consequences(ctx, namespaceID, moduleID, fields, deleting)
	if err != nil {
		return err
	}
	if c := cc.Unmoved(); c != nil {
		return service.ModuleErrOptionValuesUnmoved().Apply(errors.Meta("field", c.Field), errors.Meta("option", c.Option))
	}
	if len(cc.Changes) > 0 && !confirmed {
		return service.ModuleErrConsequencesUnconfirmed()
	}

	return nil
}

func (ctrl *Module) ListTranslations(ctx context.Context, r *request.ModuleListTranslations) (interface{}, error) {
	if _, err := ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return nil, err
	}

	return ctrl.locale.Module(ctx, r.NamespaceID, r.ModuleID)
}

func (ctrl *Module) UpdateTranslations(ctx context.Context, r *request.ModuleUpdateTranslations) (interface{}, error) {
	mod, err := ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID)
	if err != nil {
		return nil, err
	}

	if !ctrl.ac.CanUpdateModule(ctx, mod) && !ctrl.ac.CanManageResourceTranslations(ctx) {
		return nil, service.ModuleErrNotAllowedToUpdate()
	}

	// module and its fields
	allowed := []string{mod.ResourceTranslation()}
	for _, f := range mod.Fields {
		allowed = append(allowed, f.ResourceTranslation())
	}

	if err = checkTranslatedResources(r.Translations, allowed...); err != nil {
		return nil, err
	}

	return api.OK(), ctrl.locale.Upsert(ctx, r.Translations)
}

// Consequences is what saving the module with the given fields, or deleting
// it, would cost; nothing is changed.
func (ctrl *Module) Consequences(ctx context.Context, r *request.ModuleConsequences) (interface{}, error) {
	return ctrl.module.Consequences(ctx, r.NamespaceID, r.ModuleID, r.Fields, r.Deleting)
}

func (ctrl *Module) TriggerScript(ctx context.Context, r *request.ModuleTriggerScript) (rsp interface{}, err error) {
	var (
		module    *types.Module
		namespace *types.Namespace
	)

	if module, err = ctrl.module.FindByID(ctx, r.NamespaceID, r.ModuleID); err != nil {
		return
	}

	if namespace, err = ctrl.namespace.FindByID(ctx, r.NamespaceID); err != nil {
		return
	}

	// @todo implement same behaviour as we have on record - module+oldModule
	err = corredor.Service().Exec(ctx, r.Script, corredor.ExtendScriptArgs(event.ModuleOnManual(module, module, namespace), r.Args))
	return ctrl.makePayload(ctx, module, err)
}

func (ctrl Module) makePayload(ctx context.Context, m *types.Module, err error) (*modulePayload, error) {
	mp, err := ctrl.makeSetItemPayload(ctx, m, err)
	if mp != nil && mp.CanUpdateModule {
		mp.HasRecords = ctrl.module.HasRecords(ctx, m)
	}

	return mp, err
}

func (ctrl Module) makeSetItemPayload(ctx context.Context, m *types.Module, err error) (*modulePayload, error) {
	if err != nil || m == nil {
		return nil, err
	}

	mfp, err := ctrl.makeFieldsPayload(ctx, m)
	if err != nil {
		return nil, err
	}

	return &modulePayload{
		Module: m,

		Fields: mfp,

		CanGrant: ctrl.ac.CanGrant(ctx),

		CanUpdateModule:  ctrl.ac.CanUpdateModule(ctx, m),
		CanExportModule:  ctrl.ac.CanExportModule(ctx, m),
		CanExportRecords: ctrl.ac.CanExportRecordsOnModule(ctx, m),
		CanImportRecords: ctrl.ac.CanImportRecordsOnModule(ctx, m),
		CanDeleteModule:  ctrl.ac.CanDeleteModule(ctx, m),

		CanCreateRecord:      ctrl.ac.CanCreateRecordOnModule(ctx, m),
		CanCreateOwnedRecord: ctrl.ac.CanCreateOwnedRecordOnModule(ctx, m),
	}, nil
}

func (ctrl Module) makeFieldsPayload(ctx context.Context, m *types.Module) (out []*moduleFieldPayload, err error) {
	out = make([]*moduleFieldPayload, len(m.Fields))

	for i, f := range m.Fields {
		out[i] = &moduleFieldPayload{
			ModuleField: f,

			CanReadRecordValue:   ctrl.ac.CanReadRecordValueOnModuleField(ctx, f),
			CanUpdateRecordValue: ctrl.ac.CanUpdateRecordValueOnModuleField(ctx, f),
		}
	}

	return
}

func (ctrl Module) makeFilterPayload(ctx context.Context, nn types.ModuleSet, f types.ModuleFilter, err error) (*moduleSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &moduleSetPayload{Filter: f, Set: make([]*modulePayload, len(nn))}

	for i := range nn {
		msp.Set[i], _ = ctrl.makeSetItemPayload(ctx, nn[i], nil)
	}

	return msp, nil
}

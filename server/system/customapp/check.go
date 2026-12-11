package customapp

import (
	"context"
	"slices"
	"strconv"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	// ModuleAccess is what the identity on the context may do with one module
	// a page declares, beside what the page declares it does there.
	ModuleAccess struct {
		Handle   string `json:"handle"`
		ModuleID string `json:"moduleID,omitempty"`
		Name     string `json:"name,omitempty"`

		// The page declares it changes or deletes records here.
		Writes  bool `json:"writes"`
		Deletes bool `json:"deletes"`

		// Missing is set when the module cannot be read at all: it is gone, or
		// the identity may not read it.
		Missing bool `json:"missing,omitempty"`

		Read   bool `json:"read"`
		List   bool `json:"list"`
		Create bool `json:"create"`
		Update bool `json:"update"`
		Delete bool `json:"delete"`

		// What the identity may do with a record it owns and created — every
		// record a visitor sends is one — beyond the module-wide rights:
		// contextual roles such as owner or creator hand every visitor what
		// other visitors sent.
		OwnRead   bool `json:"ownRead"`
		OwnUpdate bool `json:"ownUpdate"`
		OwnDelete bool `json:"ownDelete"`

		Fields []FieldAccess `json:"fields"`
	}

	FieldAccess struct {
		Name  string `json:"name"`
		Label string `json:"label,omitempty"`
		Read  bool   `json:"read"`
		Write bool   `json:"write"`
	}
)

// probeRecordID stands for "a record in this module": a record with no ID is
// the module-wide wildcard resource, which rules on records do not match the
// way they match a real one.
const probeRecordID = uint64(1) << 62

// Check answers, for every module a page declares, what the identity on ctx
// may do with its records and fields: the checks the bridge's calls meet, run
// ahead of time, so whoever opens an app to visitors sees what is missing
// before a visitor does. Record rights are the module-wide ones.
func Check(ctx context.Context, meta *types.ApplicationSourceMeta) []ModuleAccess {
	out := make([]ModuleAccess, 0)
	if meta == nil {
		return out
	}

	ac := cmpService.DefaultAccessControl
	b := &bridge{meta: meta}
	me := auth.GetIdentityFromContext(ctx).Identity()

	for _, handle := range meta.Modules {
		row := ModuleAccess{
			Handle:  handle,
			Writes:  slices.Contains(meta.Writes, handle),
			Deletes: slices.Contains(meta.Deletes, handle),
			Fields:  []FieldAccess{},
		}

		m, err := b.module(ctx, handle)
		if err != nil || m == nil {
			row.Missing = true
			out = append(out, row)
			continue
		}

		row.ModuleID = strconv.FormatUint(m.ID, 10)
		row.Name = m.Name

		inModule := &cmpTypes.Record{ID: probeRecordID, NamespaceID: m.NamespaceID, ModuleID: m.ID}
		row.Read = ac.CanReadModule(ctx, m) && ac.CanReadRecord(ctx, inModule)
		row.List = ac.CanSearchRecordsOnModule(ctx, m)
		row.Create = ac.CanCreateRecordOnModule(ctx, m)
		row.Update = ac.CanUpdateRecord(ctx, inModule)
		row.Delete = ac.CanDeleteRecord(ctx, inModule)

		own := &cmpTypes.Record{ID: probeRecordID, NamespaceID: m.NamespaceID, ModuleID: m.ID, OwnedBy: me, CreatedBy: me}
		row.OwnRead = !row.Read && ac.CanReadModule(ctx, m) && ac.CanReadRecord(ctx, own)
		row.OwnUpdate = !row.Update && ac.CanUpdateRecord(ctx, own)
		row.OwnDelete = !row.Delete && ac.CanDeleteRecord(ctx, own)

		for _, f := range m.Fields {
			row.Fields = append(row.Fields, FieldAccess{
				Name:  f.Name,
				Label: f.Label,
				Read:  ac.CanReadRecordValueOnModuleField(ctx, f),
				Write: ac.CanUpdateRecordValueOnModuleField(ctx, f),
			})
		}

		out = append(out, row)
	}

	return out
}

// CheckFor is Check run as the user an application's visitors run as — or as
// runAs instead, when it is not zero — for a caller who may change the
// application's public settings. Checking somebody other than the stored user
// needs the right to impersonate them, as naming them would.
func CheckFor(ctx context.Context, app *types.Application, runAs uint64) ([]ModuleAccess, error) {
	ac := sysService.DefaultAccessControl
	if !ac.CanManagePublicOnApplication(ctx, app) {
		return nil, sysService.ApplicationErrNotAllowedToManagePublic()
	}

	stored := uint64(0)
	if app.Public != nil {
		stored = app.Public.RunAs
	}
	if runAs == 0 {
		runAs = stored
	}
	if runAs == 0 {
		return nil, sysService.ApplicationErrPublicRunAsMissing()
	}

	if runAs != stored && runAs != auth.GetIdentityFromContext(ctx).Identity() {
		if !ac.CanImpersonateUser(ctx, &types.User{ID: runAs}) {
			return nil, sysService.ApplicationErrNotAllowedToSetPublicRunAs()
		}
	}

	asRunAs, err := sysService.ImpersonateServiceAccount(ctx, sysService.DefaultStore, runAs)
	if err != nil {
		return nil, sysService.ApplicationErrPublicRunAsInvalid()
	}
	return Check(asRunAs, app.SourceMeta), nil
}

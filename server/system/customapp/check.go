package customapp

import (
	"context"
	"slices"
	"strconv"

	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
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

		Fields []FieldAccess `json:"fields"`
	}

	FieldAccess struct {
		Name  string `json:"name"`
		Label string `json:"label,omitempty"`
		Read  bool   `json:"read"`
		Write bool   `json:"write"`
	}
)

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

		inModule := &cmpTypes.Record{NamespaceID: m.NamespaceID, ModuleID: m.ID}
		row.Read = ac.CanReadModule(ctx, m) && ac.CanReadRecord(ctx, inModule)
		row.List = ac.CanSearchRecordsOnModule(ctx, m)
		row.Create = ac.CanCreateRecordOnModule(ctx, m)
		row.Update = ac.CanUpdateRecord(ctx, inModule)
		row.Delete = ac.CanDeleteRecord(ctx, inModule)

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

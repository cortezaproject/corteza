package service

import (
	"context"
	"errors"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/reporting"
	"github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
)

// canReadReportSources reports whether the caller may search the records of
// every module the steps load and read each of those modules' field values
func canReadReportSources(ctx context.Context, s store.Storer, steps types.ReportStepSet) (bool, error) {
	var (
		session = rbac.ContextToSession(ctx)
		can     = func(op string, res rbac.Resource) bool { return rbac.Global().Can(session, op, res) }
		checked = make(map[uint64]bool)
	)

	for _, step := range steps {
		if step == nil || step.Load == nil {
			continue
		}

		mod, err := reportStepModule(ctx, s, *step.Load)
		if err != nil {
			return false, err
		}
		if mod == nil {
			return false, nil
		}
		if checked[mod.ID] {
			continue
		}
		checked[mod.ID] = true

		if !can("records.search", mod) {
			return false, nil
		}

		ff, _, err := store.SearchComposeModuleFields(ctx, s, composeTypes.ModuleFieldFilter{ModuleID: []uint64{mod.ID}})
		if err != nil {
			return false, err
		}
		for _, f := range ff {
			f.NamespaceID = mod.NamespaceID
			if !can("record.value.read", f) {
				return false, nil
			}
		}
	}

	return true, nil
}

// reportStepModule is the module a load step reads, or nil when it names none
// that exists
func reportStepModule(ctx context.Context, s store.Storer, step types.ReportStepLoad) (*composeTypes.Module, error) {
	ref, err := reporting.LoadModelRef(step)
	if err != nil {
		return nil, err
	}

	var mod *composeTypes.Module
	if moduleID := cast.ToUint64(ref.Refs["moduleID"]); moduleID > 0 {
		mod, err = store.LookupComposeModuleByID(ctx, s, moduleID)
	} else {
		namespaceID := cast.ToUint64(ref.Refs["namespaceID"])
		if namespaceID == 0 {
			var ns *composeTypes.Namespace
			if ns, err = store.LookupComposeNamespaceBySlug(ctx, s, cast.ToString(ref.Refs["namespace"])); err != nil {
				return notFoundIsNil(nil, err)
			}
			namespaceID = ns.ID
		}
		mod, err = store.LookupComposeModuleByNamespaceIDHandle(ctx, s, namespaceID, cast.ToString(ref.Refs["module"]))
	}

	return notFoundIsNil(mod, err)
}

func notFoundIsNil(mod *composeTypes.Module, err error) (*composeTypes.Module, error) {
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	return mod, err
}

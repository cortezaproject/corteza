package commands

import (
	"context"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
)

type (
	// ImportChange is one field an update changes: its value here before
	// the import, and as the import writes it
	ImportChange struct {
		Field string `json:"field"`
		Here  any    `json:"here,omitempty"`
		File  any    `json:"file,omitempty"`
	}

	// importStates holds what each updated plan line's resource was before
	// the import, by its place in the plan
	importStates map[int]any
)

// snapshotUpdates reads the resources the plan updates as they are stored now
func snapshotUpdates(ctx context.Context, s store.Storer, items []ImportItem) (importStates, error) {
	out := importStates{}
	for i, it := range items {
		if it.Action != ImportActionUpdate || it.stored == 0 {
			continue
		}
		state, err := storedState(ctx, s, it.Kind, it.stored)
		if err != nil {
			return nil, err
		}
		if state != nil {
			out[i] = state
		}
	}
	return out, nil
}

// addChanges gives each updated plan line the fields the import changed,
// comparing what was stored before with what is stored now
func addChanges(ctx context.Context, s store.Storer, items []ImportItem, before importStates) error {
	for i, was := range before {
		now, err := storedState(ctx, s, items[i].Kind, items[i].stored)
		if err != nil {
			return err
		}
		for _, c := range actionlog.DiffResourceState(was, now) {
			items[i].Changes = append(items[i].Changes, ImportChange{Field: c.Key, Here: oneValue(c.Old), File: oneValue(c.New)})
		}
	}
	return nil
}

func oneValue(vv []any) any {
	switch len(vv) {
	case 0:
		return nil
	case 1:
		return vv[0]
	}
	return vv
}

// storedState is the resource of a plan line's kind as the store holds it, a
// module with its fields; nil when it is not there
func storedState(ctx context.Context, s store.Storer, kind string, id uint64) (out any, err error) {
	switch kind {
	case selectionNamespace:
		out, err = store.LookupComposeNamespaceByID(ctx, s, id)
	case selectionModule:
		var m *composeTypes.Module
		if m, err = store.LookupComposeModuleByID(ctx, s, id); err == nil {
			if m.Fields, _, err = store.SearchComposeModuleFields(ctx, s, composeTypes.ModuleFieldFilter{ModuleID: []uint64{id}}); err == nil {
				out = m
			}
		}
	case selectionPage:
		out, err = store.LookupComposePageByID(ctx, s, id)
	case selectionChart:
		out, err = store.LookupComposeChartByID(ctx, s, id)
	case selectionRole:
		out, err = store.LookupRoleByID(ctx, s, id)
	case selectionApplication:
		out, err = store.LookupApplicationByID(ctx, s, id)
	case selectionTemplate:
		out, err = store.LookupTemplateByID(ctx, s, id)
	case selectionWorkflow:
		out, err = store.LookupAutomationWorkflowByID(ctx, s, id)
	case selectionTAQ:
		out, err = store.LookupAutomationNgAutomationByID(ctx, s, id)
	}
	if errors.IsNotFound(err) {
		return nil, nil
	}
	return out, err
}

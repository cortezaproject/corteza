package envoy

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
)

func TestPromotionImportNamesTheFieldsAnUpdateChanges(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	bundle := promoExport(ctx, t, promoComposeFilter)

	// production renamed a module and a field's label since
	crm := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, crm.ID, "deal")
	deal.Name = "Deal in production"
	req.NoError(store.UpdateComposeModule(ctx, defaultStore, deal))
	ff, _, err := store.SearchComposeModuleFields(ctx, defaultStore, types.ModuleFieldFilter{ModuleID: []uint64{deal.ID}})
	req.NoError(err)
	for _, f := range ff {
		if f.Name == "title" {
			f.Label = "Title in production"
			req.NoError(store.UpdateComposeModuleField(ctx, defaultStore, f))
		}
	}

	plan, err := promoReport(ctx, t, bundle, commands.ImportOptions{CheckOnly: true})
	req.NoError(err)
	for _, it := range plan.Items {
		req.Empty(it.Changes, "a plan not asked for changes carries none: %s %s", it.Kind, it.Handle)
	}

	// the test database cannot undo a write, so a plan cannot try the import
	_, err = promoReport(ctx, t, bundle, commands.ImportOptions{CheckOnly: true, Diff: true})
	req.Error(err)
	req.Contains(err.Error(), "cannot undo a trial import")
	req.Equal("Deal in production", promoModule(ctx, t, crm.ID, "deal").Name, "a refused plan writes nothing")

	rep, err := promoReport(ctx, t, bundle, commands.ImportOptions{Diff: true})
	req.NoError(err)
	changes := map[string]map[string]commands.ImportChange{}
	for _, it := range rep.Items {
		for _, c := range it.Changes {
			if changes[it.Kind+" "+it.Handle] == nil {
				changes[it.Kind+" "+it.Handle] = map[string]commands.ImportChange{}
			}
			changes[it.Kind+" "+it.Handle][c.Field] = c
		}
	}
	got := changes["module crm/deal"]
	req.NotNil(got, "the module production changed is listed with its changes; got %v", changes)
	req.Equal(commands.ImportChange{Field: "name", Here: "Deal in production", File: "Deal from staging"}, got["name"])
	req.Equal(commands.ImportChange{Field: "fields.title.label", Here: "Title in production", File: "Deal title"}, got["fields.title.label"])
	for f := range got {
		req.NotContains([]string{"createdAt", "updatedAt"}, f, "when it was stored is no change")
	}
	req.Nil(changes["module crm/account"], "a module the release leaves as it is lists no change")

	req.Equal("Deal from staging", promoModule(ctx, t, crm.ID, "deal").Name, "the import wrote what it listed")
	cleanup(t)
}

func TestInstanceExportRefusesWhatTheCallerMayNotRead(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))

	var buf bytes.Buffer
	_, err := commands.ExportInstanceFileAs(ctx, defaultStore, defaultDal, defaultEnvoy, commands.ExportAccess{}, &buf)
	req.NoError(err, "one who may read everything exports it")
	req.Contains(buf.String(), "crm")

	buf.Reset()
	_, err = commands.ExportInstanceFileAs(ctx, defaultStore, defaultDal, defaultEnvoy, commands.ExportAccess{
		Namespace: func(ns *types.Namespace) bool { return ns.Slug != "crm" },
	}, &buf)
	req.Error(err)
	req.Contains(err.Error(), "namespace crm")
	req.Empty(buf.String(), "nothing is written for a refused export")
	cleanup(t)
}

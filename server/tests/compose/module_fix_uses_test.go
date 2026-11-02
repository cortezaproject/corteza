package compose

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
)

// A confirmed save that fixes uses takes the fields it drops out of the lists
// naming them, in the pages, layouts and modules the person may update; a
// single setting, and what the person may not update, stay as they are.
func TestModuleConsequencesFixUses(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")
	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read", "update")
	helpers.AllowMe(h, types.PageLayoutRbacResource(0, 0, 0), "read", "update")

	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	ns := h.makeNamespace("fix-uses-" + rs())
	m := h.makeModule(ns, "Invoice",
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "amount"},
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "note"},
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "status"},
	)
	byName := map[string]*types.ModuleField{}
	for _, f := range m.Fields {
		byName[f.Name] = f
	}
	mid := fmt.Sprint(m.ID)

	line := h.makeModule(ns, "Line", &types.ModuleField{ID: id.Next(), Kind: "Record", Name: "invoice",
		Options: types.ModuleFieldOptions{"moduleID": mid, "queryFields": []interface{}{"amount", "note"}}})

	list := &types.Page{ID: id.Next(), NamespaceID: ns.ID, Title: "Invoices", CreatedAt: time.Now(), Blocks: types.PageBlocks{
		{Kind: "RecordList", Options: map[string]interface{}{
			"moduleID": mid,
			"fields":   []interface{}{"amount", "note"},
			"presort":  "amount DESC, note",
			"filterPresets": []interface{}{map[string]interface{}{"filter": []interface{}{map[string]interface{}{
				"filter": []interface{}{
					map[string]interface{}{"name": "amount", "operator": "=", "value": "1"},
					map[string]interface{}{"name": "note", "operator": "=", "value": "x"},
				},
			}}}},
		}},
	}}
	h.noError(store.CreateComposePage(ctx, s, list))

	record := &types.Page{ID: id.Next(), NamespaceID: ns.ID, ModuleID: m.ID, Title: "Invoice", CreatedAt: time.Now(), Blocks: types.PageBlocks{
		{Kind: "Record", Options: map[string]interface{}{"fields": []interface{}{map[string]interface{}{"name": "amount"}, map[string]interface{}{"name": "note"}}}},
	}}
	h.noError(store.CreateComposePage(ctx, s, record))

	layout := &types.PageLayout{ID: id.Next(), NamespaceID: ns.ID, PageID: record.ID, CreatedAt: time.Now()}
	layout.Config.Validation.RequiredFields = []types.PageLayoutRequiredField{
		{Field: fmt.Sprint(byName["amount"].ID)}, {Field: fmt.Sprint(byName["note"].ID)},
	}
	h.noError(store.CreateComposePageLayout(ctx, s, layout))

	locked := &types.Page{ID: id.Next(), NamespaceID: ns.ID, Title: "Locked", CreatedAt: time.Now(), Blocks: types.PageBlocks{
		{Kind: "RecordList", Options: map[string]interface{}{"moduleID": mid, "fields": []interface{}{"amount"}}},
	}}
	h.noError(store.CreateComposePage(ctx, s, locked))
	helpers.DenyMe(h, types.PageRbacResource(ns.ID, locked.ID), "update")

	chart := &types.Chart{ID: id.Next(), NamespaceID: ns.ID, Name: "Revenue", CreatedAt: time.Now(), Config: types.ChartConfig{Reports: []*types.ChartConfigReport{{
		ModuleID: m.ID, Metrics: []map[string]interface{}{{"field": "amount"}}, Dimensions: []map[string]interface{}{{"field": "status"}},
	}}}}
	h.noError(store.CreateComposeChart(ctx, s, chart))

	workflowID := id.Next()
	trigger := &automationTypes.Trigger{ID: id.Next(), WorkflowID: workflowID, Enabled: true, ResourceType: "compose:record", EventType: "onAfterUpdate", CreatedAt: time.Now(),
		Constraints: automationTypes.TriggerConstraintSet{
			{Name: "module", Op: "=", Values: []string{mid}},
			{Name: "record.values.amount", Op: "=", Values: []string{"1"}},
		}}
	h.noError(store.CreateAutomationTrigger(ctx, s, trigger))

	fieldsJSON := func(names ...string) string {
		var ff []string
		for _, n := range names {
			ff = append(ff, fmt.Sprintf(`{"fieldID":"%d","name":"%s","kind":"String"}`, byName[n].ID, n))
		}
		return "[" + strings.Join(ff, ",") + "]"
	}
	save := func(fix bool, names ...string) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"name":"Invoice","confirmConsequences":true,"fixUses":%t,"fields":%s}`, fix, fieldsJSON(names...))).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()
	}
	page := func(p *types.Page) map[string]interface{} {
		got, err := store.LookupComposePageByID(ctx, s, p.ID)
		h.noError(err)
		return got.Blocks[0].Options
	}
	names := func(v interface{}) (out []string) {
		raw, _ := v.([]interface{})
		for _, e := range raw {
			if o, ok := e.(map[string]interface{}); ok {
				e = o["name"]
			}
			out = append(out, fmt.Sprint(e))
		}
		return
	}

	t.Run("the consequences mark what a fix takes out", func(t *testing.T) {
		var payload struct {
			Response types.ModuleConsequences `json:"response"`
		}
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d/consequences", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"fields":%s}`, fieldsJSON("note", "status"))).
			Expect(t).
			Status(http.StatusOK).
			End().
			JSON(&payload)

		h.a.Len(payload.Response.Changes, 1)
		fixable := map[string]bool{}
		parents := map[string]uint64{}
		for _, u := range payload.Response.Changes[0].Uses {
			if u.Path == "" {
				// Mentions, which other tests' agents may make.
				continue
			}
			if u.ParentID != 0 {
				parents[u.Name] = u.ParentID
			}
			key := u.Name + " " + u.Path
			h.a.False(fixable[key], "use %s listed once", key)
			fixable[key] = u.Fixable
		}
		raw, _ := json.Marshal(fixable)
		h.a.Equal(map[string]bool{
			"Invoices Blocks.0.Options.fields.0":                               true,
			"Invoices Blocks.0.Options.presort":                                true,
			"Invoices Blocks.0.Options.filterPresets.0.filter.0.filter.0.name": true,
			"Invoice Blocks.0.Options.fields.0":                                true,
			"Invoice Config.Validation.RequiredFields.0.Field":                 true,
			"Line Fields.0.Options.queryFields.0":                              true,
			"Locked Blocks.0.Options.fields.0":                                 false,
			"Revenue Config.Reports.0.Metrics.0.field":                         false,
			"onAfterUpdate Constraints.1.Name":                                 false,
		}, fixable, string(raw))
		h.a.Equal(map[string]uint64{"Invoice": record.ID, "onAfterUpdate": workflowID}, parents,
			"a layout is edited in its page, a trigger in its workflow")
	})

	t.Run("a save that does not fix leaves the uses", func(t *testing.T) {
		save(false, "amount", "status")
		h.a.Equal([]string{"amount", "note"}, names(page(list)["fields"]))
	})

	t.Run("a save that fixes takes the dropped field out of every list it may update", func(t *testing.T) {
		save(true, "status")

		opt := page(list)
		h.a.Equal([]string{"note"}, names(opt["fields"]))
		h.a.Equal("note", opt["presort"])
		preset := opt["filterPresets"].([]interface{})[0].(map[string]interface{})["filter"].([]interface{})[0].(map[string]interface{})
		h.a.Equal([]string{"note"}, names(preset["filter"]))

		h.a.Equal([]string{"note"}, names(page(record)["fields"]))

		gotLayout, err := store.LookupComposePageLayoutByID(ctx, s, layout.ID)
		h.noError(err)
		h.a.Equal([]types.PageLayoutRequiredField{{Field: fmt.Sprint(byName["note"].ID)}}, gotLayout.Config.Validation.RequiredFields)

		gotLine := h.lookupModuleByID(line.ID)
		h.a.Equal([]string{"note"}, names(gotLine.Fields[0].Options["queryFields"]))

		h.a.Equal([]string{"amount"}, names(page(locked)["fields"]), "a page the person may not update")

		gotChart, err := store.LookupComposeChartByID(ctx, s, chart.ID)
		h.noError(err)
		h.a.Equal("amount", gotChart.Config.Reports[0].Metrics[0]["field"], "a single setting")
	})
}

package compose

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// On a draft, a field's consequences count the records of the live version it
// publishes over, and list every configuration of the draft that uses it.
func TestModuleConsequences(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update", "delete")

	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	live := &sysTypes.Project{ID: id.Next(), Handle: "conseq_" + rs(), Status: sysTypes.ProjectStatusActive}
	ns := &types.Namespace{ID: id.Next(), Name: "Consequences", Slug: live.Handle, Enabled: true, ProjectID: live.ID, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	live.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, live))

	m := h.createModule(ns, &types.Module{
		Name: "Invoice", Handle: "invoice", NamespaceID: ns.ID, ProjectID: live.ID,
		Fields: types.ModuleFieldSet{{Kind: "String", Name: "amount", Label: "Amount"}, {Kind: "String", Name: "status"}, {Kind: "String", Name: "note"}},
	})
	h.makeRecord(m, &types.RecordValue{Name: "amount", Value: "12"})
	h.makeRecord(m, &types.RecordValue{Name: "status", Value: "open"})

	draft, err := sysService.DefaultProject.CreateRevision(ctx, live.ID)
	h.noError(err)
	dns := draft.Config.NamespaceID

	mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: dns})
	h.noError(err)
	h.a.Len(mm, 1)
	dm := mm[0]
	ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{dm.ID}})
	h.noError(err)
	byName := map[string]*types.ModuleField{}
	for _, f := range ff {
		byName[f.Name] = f
	}
	mid := fmt.Sprint(dm.ID)

	page := &types.Page{ID: id.Next(), NamespaceID: dns, ProjectID: draft.ID, Title: "Invoices", Blocks: types.PageBlocks{
		{Kind: "RecordList", Options: map[string]interface{}{"moduleID": mid, "fields": []interface{}{"amount", "status"}}},
	}}
	h.noError(store.CreateComposePage(ctx, s, page))

	recordPage := &types.Page{ID: id.Next(), NamespaceID: dns, ProjectID: draft.ID, ModuleID: dm.ID, Title: "Invoice"}
	h.noError(store.CreateComposePage(ctx, s, recordPage))

	chart := &types.Chart{ID: id.Next(), NamespaceID: dns, ProjectID: draft.ID, Name: "Revenue", Config: types.ChartConfig{Reports: []*types.ChartConfigReport{{
		ModuleID: dm.ID, Metrics: []map[string]interface{}{{"field": "amount"}}, Dimensions: []map[string]interface{}{{"field": "status"}},
	}}}}
	h.noError(store.CreateComposeChart(ctx, s, chart))

	taq := &automationTypes.NgAutomation{ID: id.Next(), ProjectID: draft.ID, Handle: "flag_" + rs(), Meta: &automationTypes.NgAutomationMeta{Short: "Flag large invoices"},
		Steps: automationTypes.NgAutomationStepSet{{ID: id.Next(), Ref: "composeRecordsCreate", Arguments: []*automationTypes.Expr{
			{Target: "module", Value: mid}, {ArgumentName: "values", Target: "amount", Value: "0"},
		}}}}
	h.noError(store.CreateAutomationNgAutomation(ctx, s, taq))

	entry := &sysTypes.ProjectSensitiveData{ID: id.Next(), ProjectID: draft.ID, Name: "Financial"}
	entry.Meta.Locations = []sysTypes.ProjectSensitiveDataLocation{{Kind: "Database field", ModuleID: mid, Field: "amount"}}
	h.noError(store.CreateProjectSensitiveData(ctx, s, entry))

	agent := &sysTypes.Agent{ID: id.Next(), ProjectID: draft.ID, Handle: "clerk_" + rs(), Meta: sysTypes.AgentMeta{Short: "Clerk"}}
	agent.Behavior.SystemPrompt = "Summarise each invoice by its amount and customer."
	h.noError(store.CreateAgent(ctx, s, agent))

	type use struct {
		ResourceType string `json:"resourceType"`
		Name         string `json:"name"`
		Path         string `json:"path"`
		Form         string `json:"form"`
	}
	type change struct {
		Kind        string `json:"kind"`
		Field       string `json:"field"`
		Records     uint64 `json:"records"`
		LiveRecords uint64 `json:"liveRecords"`
		Uses        []use  `json:"uses"`
	}

	consequences := func(t *testing.T, body string) []change {
		var aux struct {
			Response struct {
				Changes []change `json:"changes"`
			} `json:"response"`
		}
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d/consequences", dns, dm.ID)).
			Header("Accept", "application/json").
			JSON(body).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(&aux)
		for _, c := range aux.Response.Changes {
			sort.Slice(c.Uses, func(i, j int) bool {
				return c.Uses[i].ResourceType+c.Uses[i].Path < c.Uses[j].ResourceType+c.Uses[j].Path
			})
		}
		return aux.Response.Changes
	}

	fields := func(names ...string) string {
		var out []string
		for _, n := range names {
			out = append(out, fmt.Sprintf(`{"fieldID":"%d","name":"%s","kind":"String"}`, byName[n].ID, n))
		}
		return "[" + strings.Join(out, ",") + "]"
	}

	t.Run("deleting a used field with live values", func(t *testing.T) {
		cc := consequences(t, `{"fields":`+fields("status", "note")+`}`)
		h.a.Len(cc, 1)
		c := cc[0]
		h.a.Equal(types.ModuleConsequenceFieldDeleted, c.Kind)
		h.a.Equal("amount", c.Field)
		h.a.Equal(uint64(0), c.Records, "the draft holds no records")
		h.a.Equal(uint64(1), c.LiveRecords, "one live record holds an amount")
		h.a.Equal([]use{
			{"corteza::automation:ng-automation", "Flag large invoices", "Steps.0.Arguments.1.Target", "setting"},
			{"corteza::compose:chart", "Revenue", "Config.Reports.0.Metrics.0.field", "setting"},
			{"corteza::compose:page", "Invoices", "Blocks.0.Options.fields.0", "setting"},
			{"corteza::system:agent", "Clerk", "", "mention"},
			{"corteza::system:project-sensitive-data", "Financial", "Meta.Locations.0.Field", "setting"},
		}, c.Uses)
	})

	t.Run("deleting an unused field without values costs nothing", func(t *testing.T) {
		h.a.Empty(consequences(t, `{"fields":`+fields("amount", "status")+`}`))
	})

	t.Run("deleting the module", func(t *testing.T) {
		cc := consequences(t, `{"deleting":true}`)
		h.a.Len(cc, 1)
		c := cc[0]
		h.a.Equal(types.ModuleConsequenceModuleDeleted, c.Kind)
		h.a.Equal(uint64(2), c.LiveRecords)
		kinds := map[string]bool{}
		for _, u := range c.Uses {
			kinds[u.ResourceType] = true
		}
		h.a.Contains(c.Uses, use{"corteza::compose:page", "Invoice", "", "module"}, "the record page, which names no field")
		h.a.Contains(c.Uses, use{"corteza::system:agent", "Clerk", "", "mention"}, "the agent whose prompt speaks of invoices")
		h.a.True(kinds["corteza::compose:page"], "the list block")
		h.a.True(kinds["corteza::compose:chart"], "the chart report")
		h.a.True(kinds["corteza::automation:ng-automation"], "the TAQ step")
		h.a.True(kinds["corteza::system:project-sensitive-data"], "the sensitive data location")
	})

	t.Run("a module asked for under another namespace is not found", func(t *testing.T) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d/consequences", ns.ID, dm.ID)).
			Header("Accept", "application/json").
			JSON(`{"fields":[]}`).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("module.errors.notFound")).
			End()
	})

	t.Run("deleting refused without delete rights", func(t *testing.T) {
		helpers.DenyMe(h, types.ModuleRbacResource(0, 0), "delete")
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d/consequences", dns, dm.ID)).
			Header("Accept", "application/json").
			JSON(`{"deleting":true}`).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("module.errors.notAllowedToDelete")).
			End()
	})

	t.Run("refused without update rights", func(t *testing.T) {
		helpers.DenyMe(h, types.ModuleRbacResource(0, 0), "update")
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d/consequences", dns, dm.ID)).
			Header("Accept", "application/json").
			JSON(`{"fields":[]}`).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("module.errors.notAllowedToUpdate")).
			End()
	})
}

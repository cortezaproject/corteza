package compose

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/steinfletcher/apitest"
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

// A save or delete that would lose data or break what uses the module is
// refused until the caller confirms it; one that costs nothing goes through.
func TestModuleConsequencesGate(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update", "delete")

	ns := h.makeNamespace("gate-" + rs())
	m := h.makeModule(ns, "gate",
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "amount"},
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "note"},
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "spare"},
	)
	h.makeRecord(m, &types.RecordValue{Name: "amount", Value: "12"})

	byName := map[string]*types.ModuleField{}
	for _, f := range m.Fields {
		byName[f.Name] = f
	}
	save := func(confirm bool, names ...string) *apitest.Response {
		var ff []string
		for _, n := range names {
			ff = append(ff, fmt.Sprintf(`{"fieldID":"%d","name":"%s","kind":"String"}`, byName[n].ID, n))
		}
		return h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"name":"gate","confirmConsequences":%t,"fields":[%s]}`, confirm, strings.Join(ff, ","))).
			Expect(t).
			Status(http.StatusOK)
	}
	fieldNames := func() (out []string) {
		for _, f := range h.lookupModuleByID(m.ID).Fields {
			out = append(out, f.Name)
		}
		sort.Strings(out)
		return
	}

	t.Run("a save dropping nothing goes through", func(t *testing.T) {
		save(false, "amount", "note", "spare").Assert(helpers.AssertNoErrors).End()
	})

	t.Run("a save dropping a field without values or uses goes through", func(t *testing.T) {
		save(false, "amount", "note").Assert(helpers.AssertNoErrors).End()
		h.a.Equal([]string{"amount", "note"}, fieldNames())
	})

	t.Run("a save dropping a field with values is refused", func(t *testing.T) {
		save(false, "note").Assert(helpers.AssertError("module.errors.consequencesUnconfirmed")).End()
		h.a.Equal([]string{"amount", "note"}, fieldNames())
	})

	t.Run("a confirmed save drops it", func(t *testing.T) {
		save(true, "note").Assert(helpers.AssertNoErrors).End()
		h.a.Equal([]string{"note"}, fieldNames())
	})

	del := func(confirm bool) *apitest.Response {
		return h.apiInit().
			Delete(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			QueryParams(map[string]string{"confirmConsequences": fmt.Sprint(confirm)}).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK)
	}

	t.Run("deleting a module with records is refused", func(t *testing.T) {
		del(false).Assert(helpers.AssertError("module.errors.consequencesUnconfirmed")).End()
		h.a.Nil(h.lookupModuleByID(m.ID).DeletedAt)
	})

	t.Run("a confirmed delete deletes it", func(t *testing.T) {
		del(true).Assert(helpers.AssertNoErrors).End()
		h.a.NotNil(h.lookupModuleByID(m.ID).DeletedAt)
	})
}

// The MCP module tools refuse a removal or delete that would lose data, naming
// what, until the call confirms it.
func TestModuleConsequencesGateMCP(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update", "delete")

	ns := h.makeNamespace("gate-mcp-" + rs())
	m := h.makeModule(ns, "gate",
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "amount"},
		&types.ModuleField{ID: id.Next(), Kind: "String", Name: "note"},
	)
	h.makeRecord(m, &types.RecordValue{Name: "amount", Value: "12"})

	helpers.AllowMe(h, types.PageRbacResource(0, 0), "read", "update")
	list := &types.Page{ID: id.Next(), NamespaceID: ns.ID, Title: "Gates", CreatedAt: time.Now(), Blocks: types.PageBlocks{
		{Kind: "RecordList", Options: map[string]interface{}{"moduleID": fmt.Sprint(m.ID), "fields": []interface{}{"amount", "note"}}},
	}}
	h.noError(store.CreateComposePage(context.Background(), service.DefaultStore, list))

	tools := toolCapture{}
	agentic.ModuleHandler(tools, nil)
	call := func(tool string, args map[string]any) (*mcp.CallToolResult, error) {
		args["namespace"] = fmt.Sprint(ns.ID)
		args["module"] = fmt.Sprint(m.ID)
		req := mcp.CallToolRequest{}
		req.Params.Name = tool
		req.Params.Arguments = args
		return tools[tool](h.secCtx(), req)
	}
	fieldNames := func() (out []string) {
		for _, f := range h.lookupModuleByID(m.ID).Fields {
			out = append(out, f.Name)
		}
		sort.Strings(out)
		return
	}

	_, err := call("compose_module_update", map[string]any{"removeFields": `["amount"]`})
	h.a.ErrorContains(err, `field "amount": 1 records hold values here`)
	h.a.ErrorContains(err, `"Gates" (Blocks.0.Options.fields.0) — fixUses takes it out`)
	h.a.Equal([]string{"amount", "note"}, fieldNames())

	_, err = call("compose_module_update", map[string]any{"removeFields": `["amount"]`, "confirmConsequences": true, "fixUses": true})
	h.a.NoError(err)
	h.a.Equal([]string{"note"}, fieldNames())
	got, err := store.LookupComposePageByID(context.Background(), service.DefaultStore, list.ID)
	h.noError(err)
	h.a.Equal([]interface{}{"note"}, got.Blocks[0].Options["fields"], "fixUses took it out of the page")

	_, err = call("compose_module_delete", map[string]any{})
	h.a.ErrorContains(err, "the module: 1 records hold values here")
	h.a.Nil(h.lookupModuleByID(m.ID).DeletedAt)

	_, err = call("compose_module_delete", map[string]any{"confirmConsequences": true})
	h.a.NoError(err)
	h.a.NotNil(h.lookupModuleByID(m.ID).DeletedAt)
}

// Removing a Select option records hold costs their values unless the save
// says where they go; a draft keeps the moves for publish, any other module
// moves its records' values on save.
func TestModuleConsequencesOptionRemoved(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read")

	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())
	s := service.DefaultStore

	statusOptions := `[{"value":"open","text":"Open"},{"value":"hold","text":"On hold"},{"value":"spam","text":"Spam"}]`
	var options []interface{}
	h.noError(json.Unmarshal([]byte(statusOptions), &options))
	status := func() *types.ModuleField {
		return &types.ModuleField{Kind: "Select", Name: "status", Label: "Status", Options: types.ModuleFieldOptions{"options": options}}
	}

	// A live project whose ticket holds "hold", and its draft.
	live := &sysTypes.Project{ID: id.Next(), Handle: "options_" + rs(), Status: sysTypes.ProjectStatusActive}
	liveNs := &types.Namespace{ID: id.Next(), Name: "Options", Slug: live.Handle, Enabled: true, ProjectID: live.ID, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, s, liveNs))
	live.Config.NamespaceID = liveNs.ID
	h.noError(store.CreateProject(ctx, s, live))
	lm := h.createModule(liveNs, &types.Module{Name: "Ticket", Handle: "ticket", NamespaceID: liveNs.ID, ProjectID: live.ID, Fields: types.ModuleFieldSet{status()}})
	h.makeRecord(lm, &types.RecordValue{Name: "status", Value: "hold"})

	draft, err := sysService.DefaultProject.CreateRevision(ctx, live.ID)
	h.noError(err)
	dns := draft.Config.NamespaceID
	mm, _, err := store.SearchComposeModules(ctx, s, types.ModuleFilter{NamespaceID: dns})
	h.noError(err)
	dm := mm[0]
	h.noError(store.CreateComposePage(ctx, s, &types.Page{ID: id.Next(), NamespaceID: dns, ProjectID: draft.ID, Title: "Waiting", Blocks: types.PageBlocks{
		{Kind: "RecordList", Options: map[string]interface{}{"moduleID": fmt.Sprint(dm.ID), "prefilter": "status = 'hold'"}},
		{Kind: "RecordList", Options: map[string]interface{}{"moduleID": fmt.Sprint(dm.ID), "prefilter": "status = 'open'"}},
	}}))
	ff, _, err := store.SearchComposeModuleFields(ctx, s, types.ModuleFieldFilter{ModuleID: []uint64{dm.ID}})
	h.noError(err)
	fieldID := ff[0].ID

	without := func(moves string) string {
		return fmt.Sprintf(`[{"fieldID":"%d","name":"status","kind":"Select","options":{"options":[{"value":"open","text":"Open"}],"optionMoves":%s}}]`, fieldID, moves)
	}

	type change struct {
		Kind        string  `json:"kind"`
		Option      string  `json:"option"`
		OptionLabel string  `json:"optionLabel"`
		LiveRecords uint64  `json:"liveRecords"`
		MovedTo     *string `json:"movedTo"`
		Remaining   []struct {
			Value string `json:"value"`
		} `json:"remaining"`
		Uses []struct {
			Name string `json:"name"`
			Path string `json:"path"`
		} `json:"uses"`
	}
	consequences := func(t *testing.T, fields string) []change {
		var aux struct {
			Response struct {
				Changes []change `json:"changes"`
			} `json:"response"`
		}
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d/consequences", dns, dm.ID)).
			Header("Accept", "application/json").
			JSON(`{"fields":` + fields + `}`).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(&aux)
		return aux.Response.Changes
	}
	save := func(t *testing.T, fields string, confirm bool) *apitest.Response {
		return h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", dns, dm.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"name":"Ticket","handle":"ticket","confirmConsequences":%t,"fields":%s}`, confirm, fields)).
			Expect(t).
			Status(http.StatusOK)
	}

	t.Run("each removed option the live records hold is a change, with its uses", func(t *testing.T) {
		cc := consequences(t, without("null"))
		h.a.Len(cc, 1, "spam is held by nothing and used nowhere")
		c := cc[0]
		h.a.Equal(types.ModuleConsequenceOptionRemoved, c.Kind)
		h.a.Equal("hold", c.Option)
		h.a.Equal("On hold", c.OptionLabel)
		h.a.Equal(uint64(1), c.LiveRecords)
		h.a.Nil(c.MovedTo)
		h.a.Len(c.Remaining, 1)
		h.a.Equal("open", c.Remaining[0].Value)
		h.a.Len(c.Uses, 1)
		h.a.Equal("Blocks.0.Options.prefilter", c.Uses[0].Path)
	})

	t.Run("the move a save carries is reported", func(t *testing.T) {
		c := consequences(t, without(`{"hold":"open"}`))[0]
		h.a.NotNil(c.MovedTo)
		h.a.Equal("open", *c.MovedTo)
	})

	t.Run("a save not saying where the values go is refused, confirmed or not", func(t *testing.T) {
		save(t, without("null"), true).Assert(helpers.AssertError("module.errors.optionValuesUnmoved")).End()
	})

	t.Run("a move to an option the field does not keep is refused", func(t *testing.T) {
		save(t, without(`{"hold":"spam"}`), true).Assert(helpers.AssertError("module.errors.optionMoveInvalid")).End()
	})

	t.Run("a draft keeps the move for publish", func(t *testing.T) {
		save(t, without(`{"hold":"open"}`), true).Assert(helpers.AssertNoErrors).End()
		f := h.lookupModuleByID(dm.ID).Fields[0]
		h.a.Equal(map[string]string{"hold": "open"}, f.OptionMoves())
		h.a.Equal([]string{"open"}, f.SelectOptions())
	})

	t.Run("a module without a live version moves its records on save", func(t *testing.T) {
		ns := h.makeNamespace("options-plain-" + rs())
		m := h.createModule(ns, &types.Module{Name: "Ticket", Handle: "ticket", NamespaceID: ns.ID, Fields: types.ModuleFieldSet{status()}})
		held := h.makeRecord(m, &types.RecordValue{Name: "status", Value: "hold"})
		spam := h.makeRecord(m, &types.RecordValue{Name: "status", Value: "spam"})

		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{"name":"Ticket","handle":"ticket","confirmConsequences":true,"fields":[{"fieldID":"%d","name":"status","kind":"Select","options":{"options":[{"value":"open","text":"Open"}],"optionMoves":{"hold":"open","spam":""}}}]}`, m.Fields[0].ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		m = h.lookupModuleByID(m.ID)
		h.a.Nil(m.Fields[0].OptionMoves(), "nothing is left for a publish to do")
		h.a.Equal("open", h.lookupRecordByID(m, held.ID).Values.Get("status", 0).Value)
		h.a.Nil(h.lookupRecordByID(m, spam.ID).Values.Get("status", 0))
	})
}

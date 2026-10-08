package compose

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service/values"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/require"
)

type reportDimRow = map[string]any

// makeRecordAt stores a record created at the given time.
func (h helper) makeRecordAt(module *types.Module, at time.Time, rvs ...*types.RecordValue) *types.Record {
	recID := id.Next()
	for _, rv := range rvs {
		rv.RecordID = recID
	}

	rec := &types.Record{
		ID:          recID,
		CreatedAt:   at,
		ModuleID:    module.ID,
		NamespaceID: module.NamespaceID,
		OwnedBy:     h.cUser.ID,
		Values:      values.Formatter().Run(module, rvs),
	}
	rec.SetModule(module)

	_, err := dalutils.ComposeRecordCreate(context.Background(), defDal, module, rec)
	h.noError(err)
	return rec
}

func (h helper) allowReports() {
	helpers.AllowMe(h, types.ComponentRbacResource(), "namespaces.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read")
}

func (h helper) reportRows(mod *types.Module, metrics, dimensions string) []reportDimRow {
	var payload struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
		Response []reportDimRow `json:"response"`
	}

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d/record/report", mod.NamespaceID, mod.ID)).
		Query("metrics", metrics).
		Query("dimensions", dimensions).
		Header("Accept", "application/json").
		Expect(h.t).
		Status(http.StatusOK).
		End().
		JSON(&payload)

	if payload.Error != nil {
		h.t.Fatalf("report failed: %s", payload.Error.Message)
	}
	return payload.Response
}

func TestRecordReportDimensions(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	mod := h.repoMakeRecordModuleWithFields(
		"record report dimensions module",
		&types.ModuleField{Name: "region", Kind: "String"},
		&types.ModuleField{Name: "amount", Kind: "Number"},
	)
	h.allowReports()

	var (
		jan = time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
		feb = time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC)
	)

	h.makeRecordAt(mod, jan, &types.RecordValue{Name: "region", Value: "north"}, &types.RecordValue{Name: "amount", Value: "10"})
	h.makeRecordAt(mod, jan, &types.RecordValue{Name: "region", Value: "north"}, &types.RecordValue{Name: "amount", Value: "5"})
	h.makeRecordAt(mod, feb, &types.RecordValue{Name: "region", Value: "north"}, &types.RecordValue{Name: "amount", Value: "7"})
	h.makeRecordAt(mod, jan, &types.RecordValue{Name: "region", Value: "south"}, &types.RecordValue{Name: "amount", Value: "1"})

	t.Run("a field and a date bucket", func(t *testing.T) {
		rows := h.reportRows(mod, "SUM(amount) AS total", "region, DATE_FORMAT(created_at, '%Y-%m-01')")

		require.Equal(t, []reportDimRow{
			{"dimension_0": "north", "dimension_1": "2026-01-01", "count": float64(2), "total": float64(15)},
			{"dimension_0": "north", "dimension_1": "2026-02-01", "count": float64(1), "total": float64(7)},
			{"dimension_0": "south", "dimension_1": "2026-01-01", "count": float64(1), "total": float64(1)},
		}, rows)
	})

	t.Run("a literal holding a comma and a parenthesis", func(t *testing.T) {
		rows := h.reportRows(mod, "", "DATE_FORMAT(created_at, '%Y), %m'), region")

		require.Equal(t, []reportDimRow{
			{"dimension_0": "2026), 01", "dimension_1": "north", "count": float64(2)},
			{"dimension_0": "2026), 01", "dimension_1": "south", "count": float64(1)},
			{"dimension_0": "2026), 02", "dimension_1": "north", "count": float64(1)},
		}, rows)
	})

	t.Run("one dimension", func(t *testing.T) {
		rows := h.reportRows(mod, "", "region")

		require.Equal(t, []reportDimRow{
			{"dimension_0": "north", "count": float64(3)},
			{"dimension_0": "south", "count": float64(1)},
		}, rows)
	})

	t.Run("no dimension", func(t *testing.T) {
		rows := h.reportRows(mod, "SUM(amount) AS total", "")

		require.Equal(t, []reportDimRow{
			{"dimension_0": "*", "count": float64(4), "total": float64(23)},
		}, rows)
	})
}

// toolCapture keeps the handlers the compose record tools register.
type toolCapture map[string]server.ToolHandlerFunc

func (c toolCapture) RegisterTool(tool mcp.Tool, _ string, handler server.ToolHandlerFunc, _ ...hmcp.RegisterOption) {
	c[tool.Name] = handler
}

func (c toolCapture) RegisterUIResource(hmcp.UIResource) {}

func TestRecordReportToolDimensions(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	ns := h.makeNamespace("record report tool namespace")
	account := h.makeModule(ns, "account", &types.ModuleField{Name: "name", Kind: "String"})
	deal := h.makeModule(ns, "deal",
		&types.ModuleField{Name: "account", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":   strconv.FormatUint(account.ID, 10),
			"labelField": "name",
		}},
		&types.ModuleField{Name: "region", Kind: "String"},
	)
	h.allowReports()

	acme := h.makeRecord(account, &types.RecordValue{Name: "name", Value: "Acme"})
	globex := h.makeRecord(account, &types.RecordValue{Name: "name", Value: "Globex"})

	acmeID := strconv.FormatUint(acme.ID, 10)
	globexID := strconv.FormatUint(globex.ID, 10)

	refTo := func(r *types.Record) *types.RecordValue {
		return &types.RecordValue{Name: "account", Value: strconv.FormatUint(r.ID, 10), Ref: r.ID}
	}
	h.makeRecord(deal, refTo(acme), &types.RecordValue{Name: "region", Value: "north"})
	h.makeRecord(deal, refTo(acme), &types.RecordValue{Name: "region", Value: "north"})
	h.makeRecord(deal, refTo(globex), &types.RecordValue{Name: "region", Value: "south"})

	tools := toolCapture{}
	agentic.RecordHandler(tools)
	report := tools["compose_record_report"]
	require.NotNil(t, report)

	call := func(args map[string]any) (*mcp.CallToolResult, error) {
		args["namespace"] = strconv.FormatUint(ns.ID, 10)
		args["module"] = strconv.FormatUint(deal.ID, 10)

		req := mcp.CallToolRequest{}
		req.Params.Name = "compose_record_report"
		req.Params.Arguments = args
		return report(h.secCtx(), req)
	}

	decode := func(res *mcp.CallToolResult) (out struct {
		Rows []reportDimRow    `json:"rows"`
		Refs map[string]string `json:"refs"`
	}) {
		require.NotEmpty(t, res.Content)
		text, ok := res.Content[0].(mcp.TextContent)
		require.True(t, ok)
		require.NoError(t, json.Unmarshal([]byte(text.Text), &out))
		return
	}

	t.Run("dimensions groups by each and labels every reference", func(t *testing.T) {
		res, err := call(map[string]any{"dimensions": "region, account"})
		require.NoError(t, err)

		out := decode(res)
		require.ElementsMatch(t, []reportDimRow{
			{"dimension_0": "north", "dimension_1": acmeID, "count": float64(2)},
			{"dimension_0": "south", "dimension_1": globexID, "count": float64(1)},
		}, out.Rows)
		require.Equal(t, map[string]string{acmeID: "Acme", globexID: "Globex"}, out.Refs)
	})

	t.Run("dimension alone still works", func(t *testing.T) {
		res, err := call(map[string]any{"dimension": "account"})
		require.NoError(t, err)

		out := decode(res)
		require.ElementsMatch(t, []reportDimRow{
			{"dimension_0": acmeID, "count": float64(2)},
			{"dimension_0": globexID, "count": float64(1)},
		}, out.Rows)
		require.Equal(t, map[string]string{acmeID: "Acme", globexID: "Globex"}, out.Refs)
	})

	t.Run("dimension and dimensions together are refused", func(t *testing.T) {
		_, err := call(map[string]any{"dimension": "region", "dimensions": "account"})
		require.Error(t, err)
		require.Contains(t, err.Error(), "not both")
	})
}

// An unreadable field is refused wherever it sits in a list of dimensions.
func TestRecordReportDimensionsUnreadableField(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	mod := h.repoMakeRecordModuleWithFields(
		"record report dimensions unreadable module",
		&types.ModuleField{Name: "region", Kind: "String"},
		&types.ModuleField{Name: "salary", Kind: "Number"},
	)

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read")
	helpers.DenyMe(h, types.ModuleFieldRbacResource(0, 0, mod.Fields.FindByName("salary").ID), "record.value.read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d/record/report", mod.NamespaceID, mod.ID)).
		Query("dimensions", "region, DATE_FORMAT(created_at, '%Y-%m-01'), salary").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("record.errors.notAllowedToReportOnField")).
		End()
}

package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/logger"
	sysEvent "github.com/crusttech/human/server/system/service/event"
)

func TestDeclaredValue(t *testing.T) {
	at := time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)
	for _, c := range []struct {
		name string
		typ  string
		in   any
		want any
		fits bool
	}{
		{"JSON number as Integer", "Integer", float64(1540294379), int64(1540294379), true},
		{"poll number as Integer", "Integer", json.Number("1540294379"), int64(1540294379), true},
		{"numeric string as Integer", "Integer", "42", int64(42), true},
		{"fraction is no Integer", "Integer", 1.5, 1.5, false},
		{"text is no Integer", "Integer", "abc", "abc", false},
		{"true is no Integer", "Integer", true, true, false},
		{"poll number as Float", "Float", json.Number("2.5"), 2.5, true},
		{"whole number as Float", "Float", int64(3), float64(3), true},
		{"text as Boolean", "Boolean", "true", true, true},
		{"number is no Boolean", "Boolean", float64(1), float64(1), false},
		{"number as String", "String", float64(1540294379), "1540294379", true},
		{"poll number as String", "String", json.Number("7"), "7", true},
		{"flag as String", "String", false, "false", true},
		{"object is no String", "String", map[string]any{"a": 1}, map[string]any{"a": 1}, false},
		{"RFC 3339 as DateTime", "DateTime", "2026-12-10T09:30:00Z", at, true},
		{"a date alone is no DateTime", "DateTime", "2026-12-10", "2026-12-10", false},
		{"nothing stays nothing", "Integer", nil, nil, true},
		{"the missing-field marker stays", "Integer", "", "", true},
		{"a list is not cast", "Array", []any{float64(1)}, []any{float64(1)}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, fits := declaredValue(c.typ, c.in)
			require.Equal(t, c.fits, fits)
			require.Equal(t, c.want, got)
		})
	}

	t.Run("a typed value of another type", func(t *testing.T) {
		got, fits := declaredValue("Integer", expr.Must(expr.NewFloat(float64(4242))))
		require.True(t, fits)
		require.Equal(t, int64(4242), got)
	})
}

// An operation output reaches the TAQ as the type the catalog declares, not
// as the type JSON decoding gave it.
func TestCatalogOperation_OutputsTakeTheDeclaredType(t *testing.T) {
	newFakeGoogle(t).reply(200, `{"spreadsheetId":"sheet-1","replies":[{"duplicateSheet":{"properties":{"sheetId":1540294379,"title":"Orders copy","index":1}}}]}`)
	conn := loadCatalogConnector(t, "google-sheets-v4")
	op := catalogOperation(t, conn, "copy-worksheet")

	out := runCatalogOperationTyped(t, conn, op, map[string]any{
		"spreadsheetId": "sheet-1", "sheetId": 777, "newSheetName": "Orders copy"})

	v, err := out.Select("newSheetId")
	require.NoError(t, err)
	require.Equal(t, "Integer", v.Type())
	require.Equal(t, int64(1540294379), v.Get())
}

// A trigger field reaches the TAQ as the type the catalog declares: the poll
// decodes numbers as json.Number, which no expression type holds.
func TestPollEventVars_FieldsTakeTheDeclaredType(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	wh := catalogTrigger(t, conn, "sheet.created")

	dec := json.NewDecoder(strings.NewReader(`{"properties":{"sheetId":1540294379,"index":2,"title":"Q1"}}`))
	dec.UseNumber()
	var item any
	require.NoError(t, dec.Decode(&item))

	vars, err := sysEvent.ConnectionWebhookEvent(conn.ID, 9004, wh.Event, pollEventVars(item, 9004, wh, sheetScope)).EncodeVars()
	require.NoError(t, err)

	for name, want := range map[string]any{"sheetId": int64(1540294379), "index": int64(2)} {
		v, err := vars.Select(name)
		require.NoError(t, err)
		require.Equal(t, "Integer", v.Type(), name)
		require.Equal(t, want, v.Get(), name)
	}
	title, err := vars.Select("title")
	require.NoError(t, err)
	require.Equal(t, "String", title.Type())

	t.Run("a field the item lacks stays empty", func(t *testing.T) {
		vars := pollEventVars(map[string]any{"properties": map[string]any{"title": "Q1"}}, 9004, wh, sheetScope)
		require.Equal(t, "", vars["sheetId"])
	})
}

// A value that does not fit its declared type is kept as it came and logged,
// naming where it came from.
func TestDeclaredField_LogsAMisfit(t *testing.T) {
	core, logs := observer.New(zapcore.WarnLevel)
	prev := logger.Default()
	logger.SetDefault(zap.New(core))
	t.Cleanup(func() { logger.SetDefault(prev) })

	newFakeGoogle(t).reply(200, `{"spreadsheetId":"sheet-1","replies":[{"duplicateSheet":{"properties":{"sheetId":"not-a-number"}}}]}`)
	conn := loadCatalogConnector(t, "google-sheets-v4")
	op := catalogOperation(t, conn, "copy-worksheet")

	out := runCatalogOperationTyped(t, conn, op, map[string]any{
		"spreadsheetId": "sheet-1", "sheetId": 777, "newSheetName": "Orders copy"})

	v, err := out.Select("newSheetId")
	require.NoError(t, err)
	require.Equal(t, "String", v.Type())
	require.Equal(t, "not-a-number", v.Get())

	entries := logs.FilterMessage("connector value does not fit its declared type").All()
	require.Len(t, entries, 1)
	require.Equal(t, map[string]any{
		"in": "google-sheets-v4 copy-worksheet", "field": "newSheetId", "declared": "Integer", "got": "string",
	}, entries[0].ContextMap())
}

// A list a connector gives reaches the TAQ as a plain list (@type Any):
// expressions count, index, search and push onto it, whatever is pushed, an
// argument typed Array takes it, and toJSON writes it as plain JSON, which a
// cast to Array would turn into the typed wrapper.
func TestCatalogOperation_ListOutputsWorkInExpressions(t *testing.T) {
	headings := `{"range":"'Orders 2026'!A1:Z1","majorDimension":"ROWS","values":[["Order","Customer","Status"]]}`
	newFakeGoogle(t).reply(200, headings).reply(200, sheetsTab)
	conn := loadCatalogConnector(t, "google-sheets-v4")
	op := catalogOperation(t, conn, "get-spreadsheet-rows")

	out := runCatalogOperationTyped(t, conn, op, map[string]any{"spreadsheetId": "sheet-1", "sheetName": "Orders 2026"})
	scope := &expr.Vars{}
	require.NoError(t, scope.Set("getRows", out))
	require.NoError(t, scope.Set("row", map[string]any{"Order": "1003"}))

	for src, want := range map[string]any{
		"count(getRows.rows)":                                 2,
		"count(getRows.values)":                               4,
		"getRows.values[1][1]":                                "Ana",
		"getRows.rows[1].row.Customer":                        "Bo ",
		"getRows.rows[0].rowNumber":                           2,
		`has(getRows.values[3], "rush")`:                      true,
		`count(push(getRows.rows, "extra"))`:                  3,
		`count(push(getRows.rows, row))`:                      3,
		`count(push(getRows.values, getRows.rows[0].values))`: 5,
		"toJSON(getRows.values)":                              `[["Order","Customer","Status",""],["1001","Ana","paid"],[],["1002","Bo ","Open","rush"]]`,
		"toJSON(getRows.rows[0].values)":                      `["1001","Ana","paid"]`,
		"toJSON(getRows.rows[0])":                             `{"row":{"Customer":"Ana","Order":"1001","Status":"paid"},"rowNumber":2,"values":["1001","Ana","paid"]}`,
	} {
		require.EqualValues(t, want, evalTAQ(t, scope, src), src)
	}

	arg := &atypes.Expr{ArgumentName: "items", Target: "items", Scope: "getRows", Source: "rows"}
	require.NoError(t, arg.SetType(func(string) (expr.Type, error) { return &expr.Array{}, nil }))
	items, err := atypes.ExprSet{arg}.EvalN(context.Background(), map[string]*expr.Vars{"getRows": out})
	require.NoError(t, err)
	require.Equal(t, "Array", items[0].Type())
	require.Len(t, items[0].Get(), 2)
}

// A row trigger's cells reach the TAQ the same way as a list output.
func TestPollEventVars_ListFieldsWorkInExpressions(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	wh := catalogTrigger(t, conn, "values.appended")
	pass := func(body, cursor string) ([]any, string) {
		newFakeGoogle(t).reply(200, body)
		fire, next, err := pollCountPass(context.Background(), sheetsRunner(t, conn.Service.BaseURL.Value), wh.Poll, sheetScope, cursor)
		require.NoError(t, err)
		return fire, next
	}
	_, cursor := pass(sheetBefore, "")
	fire, _ := pass(sheetAfter, cursor)
	require.Len(t, fire, 2)

	vars, err := sysEvent.ConnectionWebhookEvent(conn.ID, 9004, wh.Event, pollEventVars(fire[0], 9004, wh, sheetScope)).EncodeVars()
	require.NoError(t, err)

	for src, want := range map[string]any{
		"count(values)":      2,
		"values[0]":          "Dee",
		`has(values, "Dee")`: true,
		"toJSON(values)":     `["Dee","dee@example.com"]`,
	} {
		require.EqualValues(t, want, evalTAQ(t, vars, src), src)
	}
}

// evalTAQ is expression src evaluated on scope as a TAQ evaluates it.
func evalTAQ(t *testing.T, scope *expr.Vars, src string) any {
	t.Helper()
	ev, err := expr.NewGvalParser().Parse(src)
	require.NoError(t, err, src)
	v, err := ev.Eval(context.Background(), scope)
	require.NoError(t, err, src)
	return expr.UntypedValue(v)
}

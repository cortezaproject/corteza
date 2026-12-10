package service

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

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

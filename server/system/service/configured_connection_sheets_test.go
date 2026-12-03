package service

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	sheetsTabURL = "https://sheets.googleapis.com/v4/spreadsheets/sheet-1/values/'Orders%202026'"
	sheetsTab    = `{"range":"'Orders 2026'!A1:Z1000","majorDimension":"ROWS","values":[
		["Order","Customer","Status",""],
		["1001","Ana","paid"],
		[],
		["1002","Bo ","Open","rush"]]}`
)

func TestCatalogOperation_SheetsGetRows(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	headings := `{"range":"'Orders 2026'!A1:Z1","majorDimension":"ROWS","values":[["Order","Customer","Status"]]}`

	t.Run("the whole tab", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, headings).reply(200, sheetsTab)
		out, err := runCatalogOperation(t, conn, "get-spreadsheet-rows", map[string]any{"spreadsheetId": "sheet-1", "sheetName": "Orders 2026"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, "GET", sent[0].Method)
		require.Equal(t, sheetsTabURL+"!1:1", sent[0].URL)
		require.Equal(t, "GET", sent[1].Method)
		require.Equal(t, sheetsTabURL, sent[1].URL)

		require.JSONEq(t, `[
			{"rowNumber":2,"values":["1001","Ana","paid"],"row":{"Order":"1001","Customer":"Ana","Status":"paid"}},
			{"rowNumber":4,"values":["1002","Bo ","Open","rush"],"row":{"Order":"1002","Customer":"Bo ","Status":"Open","D":"rush"}}]`,
			sheetOutJSON(t, out["rows"]))
		require.Equal(t, "'Orders 2026'!A1:Z1000", out["range"])
	})

	t.Run("a range below the headings", func(t *testing.T) {
		g := newFakeGoogle(t).
			reply(200, headings).
			reply(200, `{"range":"'Orders 2026'!B3:C4","majorDimension":"ROWS","values":[[],["Bo "]]}`)
		out, err := runCatalogOperation(t, conn, "get-spreadsheet-rows", map[string]any{"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "cellRange": "B3:C4"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, sheetsTabURL+"!B3:C4", sent[1].URL)

		require.JSONEq(t, `[{"rowNumber":4,"values":["Bo ",""],"row":{"Customer":"Bo ","Status":""}}]`,
			sheetOutJSON(t, out["rows"]))
	})
}

func TestCatalogOperation_SheetsLookupRow(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	lookup := func(t *testing.T, column, value string) map[string]any {
		g := newFakeGoogle(t).reply(200, sheetsTab)
		out, err := runCatalogOperation(t, conn, "lookup-spreadsheet-row", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "column": column, "value": value})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 1)
		require.Equal(t, "GET", sent[0].Method)
		require.Equal(t, sheetsTabURL, sent[0].URL)
		return out
	}

	t.Run("by heading, ignoring case and outer spaces", func(t *testing.T) {
		out := lookup(t, "status", " PAID ")
		require.Equal(t, true, out["found"])
		require.EqualValues(t, 2, out["rowNumber"])
		require.JSONEq(t, `["1001","Ana","paid",""]`, sheetOutJSON(t, out["values"]))
		require.JSONEq(t, `{"Order":"1001","Customer":"Ana","Status":"paid","D":""}`, sheetOutJSON(t, out["row"]))
	})

	t.Run("by column letter", func(t *testing.T) {
		out := lookup(t, "B", "bo")
		require.Equal(t, true, out["found"])
		require.EqualValues(t, 4, out["rowNumber"])
	})

	t.Run("the heading row is not a row", func(t *testing.T) {
		out := lookup(t, "Order", "Order")
		require.Equal(t, false, out["found"])
	})

	t.Run("no row matches", func(t *testing.T) {
		out := lookup(t, "Status", "cancelled")
		require.Equal(t, false, out["found"])
		require.Nil(t, out["rowNumber"])
		require.Nil(t, out["row"])
	})
}

func TestCatalogOperation_SheetsUpdateRow(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")

	g := newFakeGoogle(t).reply(200, `{"spreadsheetId":"sheet-1","updatedRange":"'Orders 2026'!A4:C4","updatedRows":1,"updatedColumns":1,"updatedCells":1}`)
	out, err := runCatalogOperation(t, conn, "update-spreadsheet-row", map[string]any{
		"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "rowNumber": 4,
		"values": []any{[]any{"", " ", "Paid"}}})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "PUT", sent[0].Method)
	require.Equal(t, sheetsTabURL+"!A4?valueInputOption=USER_ENTERED", sent[0].URL)
	require.JSONEq(t, `{"values":[[null,null,"Paid"]]}`, sent[0].Body)

	require.Equal(t, "'Orders 2026'!A4:C4", out["updatedRange"])
	require.EqualValues(t, 1, out["updatedCells"])

	t.Run("values given as JSON text", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, `{"spreadsheetId":"sheet-1","updatedRange":"'Orders 2026'!C4","updatedCells":1}`)
		_, err := runCatalogOperation(t, conn, "update-spreadsheet-row", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "rowNumber": "4",
			"values": `[["", "", "Paid"]]`})
		require.NoError(t, err)
		require.JSONEq(t, `{"values":[[null,null,"Paid"]]}`, g.sent()[0].Body)
	})
}

func TestCatalogOperation_SheetsDeleteRow(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	tabs := `{"sheets":[{"properties":{"sheetId":0,"title":"Sheet1"}},{"properties":{"sheetId":777,"title":"Orders 2026"}}]}`

	t.Run("removes the row", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, tabs).reply(200, `{"spreadsheetId":"sheet-1","replies":[{}]}`)
		out, err := runCatalogOperation(t, conn, "delete-spreadsheet-row", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "rowNumber": "4"})
		require.NoError(t, err)

		sent := g.sent()
		require.Len(t, sent, 2)
		require.Equal(t, "GET", sent[0].Method)
		require.Equal(t, "https://sheets.googleapis.com/v4/spreadsheets/sheet-1?fields=sheets.properties%28sheetId%2Ctitle%29", sent[0].URL)
		require.Equal(t, "POST", sent[1].Method)
		require.Equal(t, "https://sheets.googleapis.com/v4/spreadsheets/sheet-1:batchUpdate", sent[1].URL)
		require.JSONEq(t, `{"requests":[{"deleteDimension":{"range":{"sheetId":777,"dimension":"ROWS","startIndex":3,"endIndex":4}}}]}`, sent[1].Body)

		require.Equal(t, "sheet-1", out["spreadsheetId"])
	})

	t.Run("a tab the spreadsheet does not have", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, tabs)
		_, err := runCatalogOperation(t, conn, "delete-spreadsheet-row", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Archive", "rowNumber": 4})
		require.ErrorContains(t, err, `no tab named "Archive"`)
		require.Len(t, g.sent(), 1)
	})

	t.Run("a row number below 1", func(t *testing.T) {
		g := newFakeGoogle(t)
		_, err := runCatalogOperation(t, conn, "delete-spreadsheet-row", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "rowNumber": 0})
		require.ErrorContains(t, err, "rowNumber must be a row number")
		require.Empty(t, g.sent())
	})
}

// Appending at the bottom sends no sheetId, so it reads no tabs.
func TestCatalogOperation_SheetsAppendReadsNoTabs(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")

	g := newFakeGoogle(t).reply(200, `{"spreadsheetId":"sheet-1","updates":{"updatedRange":"'Orders 2026'!A5:B5","updatedRows":1}}`)
	out, err := runCatalogOperation(t, conn, "create-spreadsheet-rows", map[string]any{
		"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "values": []any{[]any{"1003", "Cy"}}})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "POST", sent[0].Method)
	require.JSONEq(t, `{"values":[["1003","Cy"]]}`, sent[0].Body)
	require.EqualValues(t, 1, out["updatedRows"])
}

func TestA1Start(t *testing.T) {
	for rng, want := range map[string][2]int{
		"'Orders 2026'!A1:Z1000": {0, 1},
		"Tab!C2:F9":              {2, 2},
		"Tab!AB17":               {27, 17},
		"Tab!B:D":                {1, 1},
		"Tab":                    {0, 1},
	} {
		col, row := a1Start(rng)
		require.Equal(t, want, [2]int{col, row}, rng)
	}
}

// sheetOutJSON is an operation output as JSON.
func sheetOutJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

func TestCatalogOperation_SheetsCreateColumn(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	tabs := `{"sheets":[{"properties":{"sheetId":0,"title":"Sheet1"}},{"properties":{"sheetId":777,"title":"Orders 2026"}}]}`
	headings := `{"range":"'Orders 2026'!A1:Z1","majorDimension":"ROWS","values":[["Order","","Status"]]}`
	headingsURL := "https://sheets.googleapis.com/v4/spreadsheets/sheet-1/values/%27Orders%202026%27%211:1"

	run := func(t *testing.T, before string) []fakeRequest {
		t.Helper()
		g := newFakeGoogle(t).reply(200, tabs).reply(200, headings).
			reply(200, `{"spreadsheetId":"sheet-1","replies":[{}]}`).
			reply(200, `{"spreadsheetId":"sheet-1","updatedRange":"'Orders 2026'!D1","updatedCells":1}`)
		out, err := runCatalogOperation(t, conn, "create-spreadsheet-column", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "heading": "Rush", "beforeColumn": before})
		require.NoError(t, err)
		require.Equal(t, "'Orders 2026'!D1", out["cellRange"])

		sent := g.sent()
		require.Len(t, sent, 4)
		require.Equal(t, headingsURL, sent[1].URL)
		require.Equal(t, "POST", sent[2].Method)
		require.Equal(t, "https://sheets.googleapis.com/v4/spreadsheets/sheet-1:batchUpdate", sent[2].URL)
		require.Equal(t, "PUT", sent[3].Method)
		require.JSONEq(t, `{"values":[["Rush"]]}`, sent[3].Body)
		return sent
	}
	insert := func(i int) string {
		b, _ := json.Marshal(map[string]any{"requests": []any{map[string]any{"insertDimension": map[string]any{
			"range":             map[string]any{"sheetId": 777, "dimension": "COLUMNS", "startIndex": i, "endIndex": i + 1},
			"inheritFromBefore": false}}}})
		return string(b)
	}

	t.Run("after the last heading", func(t *testing.T) {
		sent := run(t, "")
		require.JSONEq(t, insert(3), sent[2].Body)
		require.Equal(t, "https://sheets.googleapis.com/v4/spreadsheets/sheet-1/values/'Orders%202026'!D1?valueInputOption=RAW", sent[3].URL)
	})

	t.Run("before a heading", func(t *testing.T) {
		sent := run(t, " status ")
		require.JSONEq(t, insert(2), sent[2].Body)
		require.Equal(t, "https://sheets.googleapis.com/v4/spreadsheets/sheet-1/values/'Orders%202026'!C1?valueInputOption=RAW", sent[3].URL)
	})

	t.Run("before a column letter", func(t *testing.T) {
		sent := run(t, "B")
		require.JSONEq(t, insert(1), sent[2].Body)
		require.Equal(t, "https://sheets.googleapis.com/v4/spreadsheets/sheet-1/values/'Orders%202026'!B1?valueInputOption=RAW", sent[3].URL)
	})

	t.Run("a column the tab does not have", func(t *testing.T) {
		g := newFakeGoogle(t).reply(200, tabs).reply(200, headings)
		_, err := runCatalogOperation(t, conn, "create-spreadsheet-column", map[string]any{
			"spreadsheetId": "sheet-1", "sheetName": "Orders 2026", "heading": "Rush", "beforeColumn": "Customer"})
		require.ErrorContains(t, err, `no column headed or lettered "Customer"`)
		require.Len(t, g.sent(), 2)
	})
}

func TestCatalogOperation_SheetsCopyWorksheet(t *testing.T) {
	g := newFakeGoogle(t).reply(200, `{"spreadsheetId":"sheet-1","replies":[{"duplicateSheet":{"properties":{"sheetId":4242,"title":"Orders copy","index":1}}}]}`)
	conn := loadCatalogConnector(t, "google-sheets-v4")

	out, err := runCatalogOperation(t, conn, "copy-worksheet", map[string]any{
		"spreadsheetId": "sheet-1", "sheetId": 777, "newSheetName": "Orders copy"})
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.JSONEq(t, `{"requests":[{"duplicateSheet":{"sourceSheetId":777,"newSheetName":"Orders copy"}}]}`, sent[0].Body)
	require.EqualValues(t, 4242, out["newSheetId"])
}

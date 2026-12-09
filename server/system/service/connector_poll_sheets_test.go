package service

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store/adapters/api/drivers/google"
	"github.com/crusttech/human/server/system/types"
)

// The Sheets row triggers as the app store serves them, polled against fake
// Google: the tab's values read whole, each row firing with its cells, its row
// number and its cells keyed by the row-1 headings. Google lists a blank row
// above the last filled one as an empty list and leaves out blank rows below it.

const (
	sheetBefore = `{"range": "Sheet1!A1:Z1000", "majorDimension": "ROWS", "values": [
		["Name", "Email"],
		["Ana", "ana@example.com"],
		["Bo", "bo@example.com"],
		["Cy", "cy@example.com"]
	]}`
	// Bo's row was cleared, Cy's email changed, and Dee and Eve were added
	// with a blank row between them.
	sheetAfter = `{"range": "Sheet1!A1:Z1000", "majorDimension": "ROWS", "values": [
		["Name", "Email"],
		["Ana", "ana@example.com"],
		[],
		["Cy", "cy@example.net"],
		["Dee", "dee@example.com"],
		[],
		["Eve", "eve@example.com"]
	]}`
	// Bo's row was filled again and Eve's, the last, cleared, so the blank
	// row above it is now below the last filled one and left out too.
	sheetLater = `{"range": "Sheet1!A1:Z1000", "majorDimension": "ROWS", "values": [
		["Name", "Email"],
		["Ana", "ana@example.com"],
		["Bo", "bo@example.org"],
		["Cy", "cy@example.net"],
		["Dee", "dee@example.com"]
	]}`
)

var sheetScope = map[string]string{"spreadsheetId": "sheet-1", "sheetName": "Sheet1"}

func sheetsRunner(t *testing.T, base string) connectionRunner {
	t.Helper()
	fakeSignIn(t, 9004)
	return google.NewWrapper(base, 9004)
}

// sheetPass runs one pass of a row trigger against body, from the previous
// pass's state, and returns the events it fires and the state to keep.
func sheetPass(t *testing.T, conn *types.Connection, event, body string, prev any) ([]map[string]any, any) {
	t.Helper()
	wh := catalogTrigger(t, conn, event)
	g := newFakeGoogle(t).reply(200, body)
	runner := sheetsRunner(t, conn.Service.BaseURL.Value)

	var (
		fire []any
		next any
		err  error
	)
	switch wh.Poll.CursorMode {
	case "count":
		cursor, _ := prev.(string)
		fire, next, err = pollCountPass(context.Background(), runner, wh.Poll, sheetScope, cursor)
	case "snapshot":
		old, _ := prev.(map[string]string)
		fire, next, err = pollSnapshotPass(context.Background(), runner, wh.Poll, sheetScope, old)
	default:
		t.Fatalf("%s polls in %q mode", event, wh.Poll.CursorMode)
	}
	require.NoError(t, err)

	sent := g.sent()
	require.Len(t, sent, 1)
	require.Equal(t, "GET", sent[0].Method)
	require.Equal(t, "https://sheets.googleapis.com/v4/spreadsheets/sheet-1/values/'Sheet1'", sent[0].URL)

	events := make([]map[string]any, 0, len(fire))
	for _, item := range fire {
		events = append(events, plainVars(t, pollEventVars(item, 9004, wh, sheetScope)))
	}
	return events, next
}

// plainVars is an event's vars as a workflow reads them, numbers as float64.
func plainVars(t *testing.T, vars map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(vars)
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out))
	delete(out, "configuredConnectionID")
	return out
}

func rowEvent(number int, cells ...string) map[string]any {
	values := make([]any, len(cells))
	for i, c := range cells {
		values[i] = c
	}
	row := map[string]any{"Name": cells[0], "Email": cells[1]}
	return map[string]any{
		"spreadsheetId": "sheet-1",
		"sheetName":     "Sheet1",
		"values":        values,
		"rowNumber":     float64(number),
		"row":           row,
	}
}

func TestSheetsPoll_RowTriggersCarryTheRow(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")

	for event, want := range map[string][2][]map[string]any{
		"values.appended": {
			{rowEvent(5, "Dee", "dee@example.com"), rowEvent(7, "Eve", "eve@example.com")}, // not the blank row 6
			nil, // a shorter list adds nothing
		},
		"values.updated": {
			{rowEvent(4, "Cy", "cy@example.net")}, // not Bo's row, which was cleared
			{rowEvent(3, "Bo", "bo@example.org")}, // filled again
		},
		"values.cleared": {
			{rowEvent(3, "Bo", "bo@example.com")},   // with the cells it held
			{rowEvent(7, "Eve", "eve@example.com")}, // not the blank row 6 that went with it
		},
	} {
		t.Run(event, func(t *testing.T) {
			fired, state := sheetPass(t, conn, event, sheetBefore, nil)
			require.Empty(t, fired, "the first check fires nothing")

			fired, state = sheetPass(t, conn, event, sheetAfter, state)
			require.Equal(t, want[0], nilIfEmpty(fired))

			fired, _ = sheetPass(t, conn, event, sheetLater, state)
			require.Equal(t, want[1], nilIfEmpty(fired))
		})
	}
}

func nilIfEmpty(events []map[string]any) []map[string]any {
	if len(events) == 0 {
		return nil
	}
	return events
}

func TestSheetsPoll_RowTriggersOfferNoScopeOnTheRow(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	for _, event := range []string{"values.appended", "values.updated", "values.cleared"} {
		wh := catalogTrigger(t, conn, event)
		require.ElementsMatch(t, []string{"sheetName", "spreadsheetId"}, PollScopeParams(wh), event)
		var names []string
		for _, f := range wh.Payload {
			names = append(names, f.Name)
		}
		require.Equal(t, []string{"spreadsheetId", "sheetName", "values", "rowNumber", "row"}, names, event)
	}
}

// A row fires with what Get rows gives for it: Google leaves out a row's
// trailing blank cells, and the trigger carries "" for each, in its cells and
// under its heading.
func TestSheetsPoll_AShortRowCarriesEveryHeading(t *testing.T) {
	conn := loadCatalogConnector(t, "google-sheets-v4")
	before := `{"range": "Sheet1!A1:Z1000", "values": [["Name", "Email", "Phone"], ["Ana", "ana@example.com", "1"], ["Cy", "cy@example.com"]]}`
	// Ana's phone and the whole of Cy's row were cleared, and Bo added with a name only.
	after := `{"range": "Sheet1!A1:Z1000", "values": [["Name", "Email", "Phone"], ["Ana", "ana@example.com"], [], ["Bo"]]}`

	short := func(number int, name, email string) []map[string]any {
		return []map[string]any{{
			"spreadsheetId": "sheet-1",
			"sheetName":     "Sheet1",
			"values":        []any{name, email, ""},
			"rowNumber":     float64(number),
			"row":           map[string]any{"Name": name, "Email": email, "Phone": ""},
		}}
	}
	for event, want := range map[string][]map[string]any{
		"values.appended": short(4, "Bo", ""),
		"values.updated":  short(2, "Ana", "ana@example.com"),
		"values.cleared":  short(3, "Cy", "cy@example.com"),
	} {
		t.Run(event, func(t *testing.T) {
			_, state := sheetPass(t, conn, event, before, nil)
			fired, _ := sheetPass(t, conn, event, after, state)
			require.Equal(t, want, fired)
		})
	}

	g := newFakeGoogle(t).reply(200, `{"values":[["Name","Email","Phone"]]}`).reply(200, after)
	out, err := runCatalogOperation(t, conn, "get-spreadsheet-rows", map[string]any{"spreadsheetId": "sheet-1", "sheetName": "Sheet1"})
	require.NoError(t, err)
	require.Len(t, g.sent(), 2)
	require.JSONEq(t, `[
		{"rowNumber":2,"values":["Ana","ana@example.com",""],"row":{"Name":"Ana","Email":"ana@example.com","Phone":""}},
		{"rowNumber":4,"values":["Bo","",""],"row":{"Name":"Bo","Email":"","Phone":""}}]`,
		sheetOutJSON(t, out["rows"]))
}

func TestSheetRow_BlankRepeatedAndMissingHeadingsTakeTheColumnLetter(t *testing.T) {
	headings := []any{"Name", "", " Name ", "Email"}
	row := listedItem{body: []any{"Ana", "x", "Ann", "ana@example.com", "extra"}, position: 2, first: headings}
	require.Equal(t, map[string]any{
		"Name":  "Ana",
		"B":     "x",
		"C":     "Ann",
		"Email": "ana@example.com",
		"E":     "extra",
	}, payloadValue(row, []string{"$byHeading"}))

	short := listedItem{body: []any{"Ana"}, position: 2, first: headings}
	require.Equal(t, []any{"Ana", "", "", ""}, payloadValue(short, []string{"$item"}))
	require.Equal(t, map[string]any{"Name": "Ana", "B": "", "C": "", "Email": ""}, payloadValue(short, []string{"$byHeading"}))

	// An item that is not a list of values is carried as it is.
	keyed := listedItem{body: map[string]any{"id": "1"}, position: 1, first: map[string]any{"id": "0"}}
	require.Equal(t, map[string]any{"id": "1"}, payloadValue(keyed, []string{"$item"}))
	require.Nil(t, payloadValue(keyed, []string{"$byHeading"}))

	for i, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 51: "AZ", 701: "ZZ", 702: "AAA"} {
		require.Equal(t, want, columnLetter(i), i)
	}
}

func TestDiffSnapshots_AnEmptyItemIsNoItem(t *testing.T) {
	old := map[string]string{"0": `["a"]`, "1": `["b"]`, "2": `[]`, "3": `[]`, "4": `["e"]`}
	cur := map[string]string{"0": `["a"]`, "1": `[]`, "2": `["c"]`, "5": `[]`}
	added, removed, changed := diffSnapshots(old, cur, nil)
	require.Empty(t, added, "a blank row that appears is not added")
	require.Equal(t, []string{"1", "4"}, removed, "a row emptied or gone; not the blank row 3 that went")
	require.Equal(t, []string{"2"}, changed, "a blank row filled")
}

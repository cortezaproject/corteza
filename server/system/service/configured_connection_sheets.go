package service

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/system/types"
)

// sheetRowsSelector is the output selector that reads a Sheets values
// response as rows: every row below the heading row, each with its rowNumber,
// its cells and the cells keyed by heading. A filter segment on it,
// $rows[column=value], keeps the first row whose cell under that heading (or
// column letter) equals the value, ignoring case and outer spaces.
const sheetRowsSelector = "$rows"

// stepRuns reports whether a step's when-condition lets it run: the named
// arg equals the value, or with not, it does not.
func stepRuns(step types.ConnectionOperationStep, vars map[string]any) bool {
	if step.When == nil {
		return true
	}
	return (varString(vars[step.When.Arg]) == step.When.Equals) != step.When.Not
}

// stepsSend reports whether a step that runs puts {{name}} in its path, query
// or body.
func stepsSend(op types.ConnectionOperation, vars map[string]any, name string) bool {
	placeholder := "{{" + name + "}}"
	for _, step := range op.Steps {
		if !stepRuns(step, vars) {
			continue
		}
		for _, http := range []*types.ConnectionHTTPAction{step.HTTP, step.Fetch} {
			if http == nil {
				continue
			}
			if strings.Contains(http.Path.Value, placeholder) || strings.Contains(http.BodyTemplate.Value, placeholder) {
				return true
			}
			for _, q := range http.QueryParams {
				if strings.Contains(q.Value, placeholder) {
					return true
				}
			}
		}
	}
	return false
}

// operationInput is the operation's input of that name, or nil.
func operationInput(op types.ConnectionOperation, name string) *types.ConnectionOperationInputField {
	for i := range op.Input {
		if op.Input[i].Name == name {
			return &op.Input[i]
		}
	}
	return nil
}

// blankCellsToNull turns a 2-D array of cells, or its JSON text, into plain
// JSON values with every blank cell null, which values.update skips.
func blankCellsToNull(v any) any {
	if s, ok := v.(interface{ Slice() []any }); ok {
		v = s.Slice()
	}
	b, err := json.Marshal(v)
	if text := varString(v); err == nil && json.Valid([]byte(text)) && strings.HasPrefix(strings.TrimSpace(text), "[") {
		b = []byte(text)
	}
	if err != nil {
		return v
	}
	var rows []any
	if json.Unmarshal(b, &rows) != nil {
		return v
	}
	for _, r := range rows {
		cells, ok := r.([]any)
		if !ok {
			continue
		}
		for j, c := range cells {
			if c == nil || strings.TrimSpace(fmt.Sprint(c)) == "" {
				cells[j] = nil
			}
		}
	}
	return rows
}

// isSheetRowsSelector reports whether an output selector reads $rows.
func isSheetRowsSelector(selector []string) bool {
	return len(selector) > 0 && (selector[0] == sheetRowsSelector || strings.HasPrefix(selector[0], sheetRowsSelector+"["))
}

// sheetRowsOutput reads a $rows output off a values response, the rows as a
// plain list. The heading row is the mapped headings value when a step set
// one, else the response's own row 1. A Boolean output says whether a row was
// found.
func sheetRowsOutput(field types.ConnectionOperationOutputField, respData any, vars map[string]any) any {
	sel := resolveSelector(field.Selector, vars)
	rows, startCol, headings := sheetRows(respData, vars["headings"])

	list := make([]any, len(rows))
	for i, r := range rows {
		list[i] = r
	}
	var v any = list
	if _, column, value, ok := parsePathFilter(sel[0]); ok {
		v = nil
		if col := sheetColumnIndex(column, headings, startCol); col >= 0 {
			for _, r := range rows {
				cells := r["values"].([]any)
				if col < len(cells) && strings.EqualFold(strings.TrimSpace(fmt.Sprint(cells[col])), strings.TrimSpace(value)) {
					v = r
					break
				}
			}
		}
	}
	if len(sel) > 1 && v != nil {
		v = extractByPath(v, sel[1:])
	}

	if field.Type == "Boolean" {
		return v != nil
	}
	return v
}

// sheetRows reads a values response ({range, values}) as the rows below the
// heading row, blank rows left out. A row's cells are padded with "" to the
// headings' width, and its row keys each cell by its heading, a blank or
// repeated heading by its column letter. headings is the response's row 1,
// unless mapped holds the tab's first row, which starts at column A.
func sheetRows(respData, mapped any) (rows []map[string]any, startCol int, headings []any) {
	m, _ := respData.(map[string]any)
	values, _ := m["values"].([]any)
	rng, _ := m["range"].(string)
	startCol, startRow := a1Start(rng)

	if full, ok := toSlice(mapped); ok {
		if startCol < len(full) {
			headings = full[startCol:]
		}
	} else if startRow == 1 && len(values) > 0 {
		headings, _ = values[0].([]any)
	}

	for i, raw := range values {
		number := startRow + i
		cells, _ := raw.([]any)
		if number == 1 || blankRow(cells) {
			continue
		}
		padded, byHeading := sheetRow(cells, headings, startCol)
		rows = append(rows, map[string]any{
			"rowNumber": int64(number),
			"values":    padded,
			"row":       byHeading,
		})
	}
	return rows, startCol, headings
}

// sheetRow is a row's cells as a row operation and a row trigger give them:
// padded with "" to the headings' width, and the same cells keyed by heading.
// Google leaves out a row's trailing blank cells.
func sheetRow(cells, headings []any, startCol int) (padded []any, byHeading map[string]any) {
	padded = make([]any, max(len(cells), len(headings)))
	for j := range padded {
		padded[j] = ""
		if j < len(cells) && cells[j] != nil {
			padded[j] = cells[j]
		}
	}
	return padded, cellsByHeading(padded, headings, startCol)
}

// cellsByHeading keys cells by the heading at the same index; a blank or
// repeated heading by the cell's column letter, counted from startCol.
func cellsByHeading(cells, headings []any, startCol int) map[string]any {
	out := make(map[string]any, len(cells))
	for i, cell := range cells {
		name := ""
		if i < len(headings) && headings[i] != nil {
			name = strings.TrimSpace(fmt.Sprint(headings[i]))
		}
		if _, taken := out[name]; name == "" || taken {
			name = columnLetter(startCol + i)
		}
		out[name] = cell
	}
	return out
}

// sheetColumnIndex is the index, within a row read from startCol, of the
// column a lookup names: the first heading equal to it (ignoring case and
// outer spaces), else its column letter. -1 when it names neither.
func sheetColumnIndex(column string, headings []any, startCol int) int {
	column = strings.TrimSpace(column)
	for i, h := range headings {
		if h != nil && strings.EqualFold(strings.TrimSpace(fmt.Sprint(h)), column) {
			return i
		}
	}
	if n := columnNumber(column); n > 0 && n-1 >= startCol {
		return n - 1 - startCol
	}
	return -1
}

// a1Start is the 0-based column and 1-based row of an A1 range's first cell,
// as Google returns it ('Tab'!C2:F9 → 2, 2); a range with no row (A:D)
// starts at row 1, and one with no cells (a bare tab) at A1.
func a1Start(rng string) (col, row int) {
	i := strings.LastIndexByte(rng, '!')
	if i < 0 {
		return 0, 1
	}
	rng = rng[i+1:]
	if i := strings.IndexByte(rng, ':'); i >= 0 {
		rng = rng[:i]
	}
	letters := strings.TrimRight(rng, "0123456789")
	if n := columnNumber(letters); n > 0 {
		col = n - 1
	}
	row, err := strconv.Atoi(rng[len(letters):])
	if err != nil || row < 1 {
		row = 1
	}
	return col, row
}

// columnNumber is the 1-based number of a column letter (A → 1, AA → 27), 0
// when s is not one.
func columnNumber(s string) int {
	if s == "" || len(s) > 3 {
		return 0
	}
	n := 0
	for _, r := range strings.ToUpper(s) {
		if r < 'A' || r > 'Z' {
			return 0
		}
		n = n*26 + int(r-'A'+1)
	}
	return n
}

// blankRow reports whether a row has no cell with text in it.
func blankRow(cells []any) bool {
	for _, c := range cells {
		if c != nil && strings.TrimSpace(fmt.Sprint(c)) != "" {
			return false
		}
	}
	return true
}

// toSlice reads a list var, plain or expr-wrapped.
func toSlice(v any) ([]any, bool) {
	switch s := v.(type) {
	case []any:
		return s, true
	case interface{ Slice() []any }:
		return s.Slice(), true
	}
	return nil, false
}

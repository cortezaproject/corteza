package service

import (
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestResolveBody(t *testing.T) {
	optional := func(names ...string) []types.ConnectionPlaceholder {
		out := make([]types.ConnectionPlaceholder, len(names))
		for i, n := range names {
			out[i] = types.ConnectionPlaceholder{Name: n}
		}
		return out
	}

	cases := []struct {
		name        string
		value       string
		contentType string
		vars        map[string]any
		want        string
	}{
		{
			name:  "set values are sent as written",
			value: `{"title": "{{title}}", "due": "{{due}}"}`,
			vars:  map[string]any{"title": "Buy milk", "due": "2026-12-03T00:00:00Z"},
			want:  `{"title": "Buy milk", "due": "2026-12-03T00:00:00Z"}`,
		},
		{
			name:  "an unset field is left out",
			value: `{"title": "{{title}}", "notes": "{{notes}}", "due": "{{due}}"}`,
			vars:  map[string]any{"title": "Buy milk", "notes": ""},
			want:  `{"title":"Buy milk"}`,
		},
		{
			name:  "an array emptied by unset values is left out, a written one is kept",
			value: `{"name": "F", "parents": ["{{folderId}}"], "labels": []}`,
			vars:  map[string]any{},
			want:  `{"labels":[],"name":"F"}`,
		},
		{
			name:  "an unset placeholder inside a longer string resolves to empty",
			value: `{"summary": "Call {{who}} <now>"}`,
			vars:  map[string]any{},
			want:  `{"summary":"Call  <now>"}`,
		},
		{
			name:        "a body that is not JSON gets empty strings",
			value:       `name={{title}}&due={{due}}`,
			contentType: "application/x-www-form-urlencoded",
			vars:        map[string]any{"title": "x"},
			want:        `name=x&due=`,
		},
		{
			name:  "a value inside a string is escaped for it",
			value: `{"title": "{{title}}", "notes": "{{notes}}"}`,
			vars:  map[string]any{"title": `Call "Ana" at C:\new`, "notes": "one\ntwo\tthree"},
			want:  `{"title": "Call \"Ana\" at C:\\new", "notes": "one\ntwo\tthree"}`,
		},
		{
			name:  "a typed escape sequence stays as typed",
			value: `{"title": "{{title}}"}`,
			vars:  map[string]any{"title": `one\ntwo \u0041 \"`},
			want:  `{"title": "one\\ntwo \\u0041 \\\""}`,
		},
		{
			name:  "a value inside a longer string is escaped",
			value: `{"range": "'{{title}}'!A1", "title": "{{title}}{{notes}}"}`,
			vars:  map[string]any{"title": `a"b`, "notes": `c\`},
			want:  `{"range": "'a\"b'!A1", "title": "a\"bc\\"}`,
		},
		{
			name:  "a value that stands alone is written as given",
			value: `{"sheetId": {{sheetId}}, "values": {{values}}, "event": {{event}}, "note": "\"{{title}}\""}`,
			vars:  map[string]any{"sheetId": 7, "values": []any{[]any{`say "hi"`, `C:\new`}}, "event": `{"summary": "a \"b\""}`, "title": `x"y`},
			want:  `{"sheetId": 7, "values": [["say \"hi\"","C:\\new"]], "event": {"summary": "a \"b\""}, "note": "\"x\"y\""}`,
		},
		{
			name:  "an unset field is left out beside an escaped value",
			value: `{"title": "{{title}}", "notes": "{{notes}}", "due": "{{due}}"}`,
			vars:  map[string]any{"title": `say "hi"`},
			want:  `{"title":"say \"hi\""}`,
		},
		{
			name:        "a JSON content type with parameters is JSON",
			value:       `{"title": "{{title}}"}`,
			contentType: "application/json; charset=UTF-8",
			vars:        map[string]any{"title": `a"b`},
			want:        `{"title": "a\"b"}`,
		},
		{
			name:        "a body that is not JSON is written as given",
			value:       `He said "{{title}}"`,
			contentType: "text/plain",
			vars:        map[string]any{"title": `a"b\c`},
			want:        `He said "a"b\c"`,
		},
		{
			name:        "in a multipart body only the content of the JSON part is escaped",
			value:       "--b\r\nContent-Type: application/json\r\n\r\n{\"name\": \"{{title}}\"}\r\n--b\r\nContent-Type: {{due}}\r\n\r\n\"{{notes}}\"\r\n--b--",
			contentType: "multipart/related; boundary=b",
			vars:        map[string]any{"title": `a "b".txt`, "due": "text/plain", "notes": "say \"hi\" \\\nbye"},
			want:        "--b\r\nContent-Type: application/json\r\n\r\n{\"name\": \"a \\\"b\\\".txt\"}\r\n--b\r\nContent-Type: text/plain\r\n\r\n\"say \"hi\" \\\nbye\"\r\n--b--",
		},
		{
			name:        "the JSON part of a multipart body is pruned, the rest kept",
			value:       "--b\r\nContent-Type: application/json\r\n\r\n{\"name\": \"{{title}}\", \"parents\": [\"{{folderId}}\"]}\r\n--b\r\nContent-Type: text/plain\r\n\r\n{{notes}}\r\n--b--",
			contentType: "multipart/related; boundary=b",
			vars:        map[string]any{"title": "a.txt"},
			want:        "--b\r\nContent-Type: application/json\r\n\r\n{\"name\":\"a.txt\"}\r\n--b\r\nContent-Type: text/plain\r\n\r\n\r\n--b--",
		},
		{
			name:        "a part whose type is filled in as JSON is sent as given",
			value:       "--b\r\nContent-Type: application/json\r\n\r\n{\"name\": \"{{title}}\", \"parents\": [\"{{folderId}}\"]}\r\n--b\r\nContent-Type: {{due}}\r\n\r\n{{notes}}\r\n--b--",
			contentType: "multipart/related; boundary=b",
			vars:        map[string]any{"title": "a.json", "due": "application/json", "notes": "{ \"b\": 1,\n  \"a\": 2 }"},
			want:        "--b\r\nContent-Type: application/json\r\n\r\n{\"name\":\"a.json\"}\r\n--b\r\nContent-Type: application/json\r\n\r\n{ \"b\": 1,\n  \"a\": 2 }\r\n--b--",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tpl := types.ConnectionTemplate{Value: c.value, Placeholders: optional("title", "notes", "due", "folderId", "who")}
			got, err := resolveBody(tpl, c.vars, c.contentType)
			require.NoError(t, err)
			require.Equal(t, c.want, got)
		})
	}

	t.Run("an optional placeholder with a default sends the default", func(t *testing.T) {
		tpl := types.ConnectionTemplate{Value: `{"mimeType": "{{mimeType}}"}`, Placeholders: []types.ConnectionPlaceholder{{Name: "mimeType", Default: "text/plain"}}}
		got, err := resolveBody(tpl, map[string]any{"mimeType": ""}, "")
		require.NoError(t, err)
		require.Equal(t, `{"mimeType": "text/plain"}`, got)
	})

	t.Run("a default inside a string is escaped like a value", func(t *testing.T) {
		tpl := types.ConnectionTemplate{Value: `{"format": "{{format}}"}`, Placeholders: []types.ConnectionPlaceholder{{Name: "format", Default: `d "of" M`}}}
		got, err := resolveBody(tpl, map[string]any{}, "")
		require.NoError(t, err)
		require.Equal(t, `{"format": "d \"of\" M"}`, got)
	})

	t.Run("a line break in a part's header lines is refused", func(t *testing.T) {
		tpl := types.ConnectionTemplate{
			Value:        "--b\r\nContent-Type: application/json\r\n\r\n{\"name\": \"{{title}}\"}\r\n--b\r\nContent-Type: {{due}}\r\n\r\n{{notes}}\r\n--b--",
			Placeholders: optional("title", "notes", "due"),
		}
		for _, due := range []string{"text/plain\r\nX-Extra: 1", "text/plain\nX-Extra: 1", "text/plain\r"} {
			_, err := resolveBody(tpl, map[string]any{"title": "a", "due": due, "notes": "one\r\ntwo"}, "multipart/related; boundary=b")
			require.EqualError(t, err, "due: a value in a part's header lines cannot hold a line break", "%q", due)
		}
	})

	t.Run("a required placeholder left unset is an error", func(t *testing.T) {
		tpl := types.ConnectionTemplate{Value: `{"title": "{{title}}"}`, Placeholders: []types.ConnectionPlaceholder{{Name: "title", Required: true}}}
		_, err := resolveBody(tpl, map[string]any{}, "")
		require.ErrorContains(t, err, `missing required placeholder "title"`)
	})
}

func TestResolveSelector(t *testing.T) {
	vars := map[string]any{"title": "Buy milk"}
	require.Equal(t, []string{"items[title=Buy milk]", "id"}, resolveSelector([]string{"items[title={{title}}]", "id"}, vars))
	require.Equal(t, []string{"items[title={{missing}}]", "id"}, resolveSelector([]string{"items[title={{missing}}]", "id"}, vars))
}

func TestTextResponse(t *testing.T) {
	h := func(ct string) map[string][]string { return map[string][]string{"Content-Type": {ct}} }

	got, ok, err := textResponse(h("text/csv; charset=utf-8"), []byte("a,b\n"))
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, map[string]any{"content": "a,b\n", "contentType": "text/csv"}, got)

	got, _, err = textResponse(h("text/plain"), []byte("\ufeffExport me"))
	require.NoError(t, err)
	require.Equal(t, "Export me", got["content"], "a leading byte-order mark is dropped")

	_, ok, err = textResponse(h("application/json; charset=UTF-8"), []byte("{}"))
	require.NoError(t, err)
	require.False(t, ok)

	_, ok, err = textResponse(nil, []byte("{}"))
	require.NoError(t, err)
	require.False(t, ok)

	_, ok, err = textResponse(h("application/pdf"), []byte("%PDF"))
	require.True(t, ok)
	require.ErrorContains(t, err, "a file of type application/pdf")
}

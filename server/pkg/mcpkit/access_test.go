package mcpkit

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type thing struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (t thing) RbacResource() string { return "thing/" + t.ID }

// access allows everything on thing/1, nothing on thing/2, locks thing/3 and
// does not know thing/4.
func access(context.Context) func(toolkit.Resource) ([]string, string, bool) {
	return func(r toolkit.Resource) ([]string, string, bool) {
		switch r.RbacResource() {
		case "thing/1":
			return []string{"update", "read"}, "", true
		case "thing/2":
			return nil, "", true
		case "thing/3":
			return []string{"read"}, "active", true
		}
		return nil, "", false
	}
}

func registryWith(result any) *Registry {
	r := NewRegistry()
	h := func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return toolkit.JSONResult(result)
	}
	r.RegisterTool(mcp.NewTool("thing_lookup"), "Look up", h)
	r.RegisterTool(mcp.NewTool("thing_update"), "Update", h)
	r.SetItemAccess(access)
	return r
}

func callItems(t *testing.T, r *Registry, name string) (string, *mcp.CallToolResult) {
	t.Helper()
	res, err := r.tools[name].Handler(context.Background(), mcp.CallToolRequest{})
	require.NoError(t, err)
	return res.Content[0].(mcp.TextContent).Text, res
}

// A lookup's items gain "can" (sorted) and, when locked, "locked", appended
// to the object so every key the handler wrote keeps its place.
func TestLookupItemsListWhatTheCallerCanDo(t *testing.T) {
	r := registryWith(map[string]any{"things": []thing{
		{ID: "1", Name: "a"}, {ID: "2", Name: "b"}, {ID: "3", Name: "c"}, {ID: "4", Name: "d"},
	}})

	text, res := callItems(t, r, "thing_lookup")
	assert.Nil(t, res.Meta, "the item record never leaves the registry")
	assert.Equal(t, `{"things":[`+
		`{"id":"1","name":"a","can":["read","update"]},`+
		`{"id":"2","name":"b","can":[]},`+
		`{"id":"3","name":"c","can":["read"],"locked":"active"},`+
		`{"id":"4","name":"d"}]}`, text)
}

func TestOnlyLookupsAreAnnotated(t *testing.T) {
	r := registryWith(thing{ID: "1"})
	text, res := callItems(t, r, "thing_update")
	assert.Equal(t, `{"id":"1","name":""}`, text)
	assert.Nil(t, res.Meta)
}

func TestARootItemAndExtraFieldsAreAnnotated(t *testing.T) {
	r := NewRegistry()
	r.RegisterTool(mcp.NewTool("thing_lookup"), "Look up", func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return toolkit.JSONResultWith(thing{ID: "3"}, map[string]string{"url": "u"})
	})
	r.SetItemAccess(access)

	text, _ := callItems(t, r, "thing_lookup")
	var got map[string]any
	require.NoError(t, json.Unmarshal([]byte(text), &got))
	assert.Equal(t, []any{"read"}, got["can"])
	assert.Equal(t, "active", got["locked"])
	assert.Equal(t, "u", got["url"])
}

func TestAnnotateSkipsAPathThatIsNotAnObject(t *testing.T) {
	items := []toolkit.Item{{Path: []any{"gone"}, Value: thing{ID: "1"}}, {Path: []any{"s"}, Value: thing{ID: "1"}}, {Path: []any{"e"}, Value: thing{ID: "1"}}}
	out := annotateItems([]byte(` {"s":"x", "e":{ } } `), items, access(context.Background()))
	assert.Equal(t, ` {"s":"x", "e":{ "can":["read","update"]} } `, string(out))
}

func TestSetItemAccessTellsClients(t *testing.T) {
	r := registryWith(nil)
	r.SetItemAccess(access)
	assert.Equal(t, []string{itemAccessNote}, r.Instructions(), "once, however often it is set")
}

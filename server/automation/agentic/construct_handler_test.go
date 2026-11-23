package agentic

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	autoService "github.com/crusttech/human/server/automation/service"
	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// connectionInput is the form input a connector's step or trigger picks its
// configured connection with: one instance connection and one of project 7.
func connectionInput() []autoTypes.ConstructSegment {
	el := autoTypes.SectionElement{}
	el.Input.Argument = "configurationID"
	el.Input.Options = []autoTypes.SelectItem{
		{Label: "Instance sheets", Value: "11", Scoped: true},
		{Label: "Claims sheets", Value: "12", Scoped: true, ProjectID: 7},
	}
	other := autoTypes.SectionElement{}
	other.Input.Argument = "spreadsheetId"
	other.Input.Options = []autoTypes.SelectItem{{Label: "Budget", Value: "abc"}}

	return []autoTypes.ConstructSegment{{Sections: []autoTypes.ConstructSection{{
		Elements: []autoTypes.SectionElement{el, other},
	}}}}
}

func constructLookup(t *testing.T, args map[string]any) map[string]any {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := (&constructHandler{}).taqConstructLookup(context.Background(), req)
	require.NoError(t, err)

	text, ok := mcp.AsTextContent(res.Content[0])
	require.True(t, ok)
	out := map[string]any{}
	require.NoError(t, json.Unmarshal([]byte(text.Text), &out))
	return out
}

func connectionsOf(t *testing.T, entry any) []any {
	t.Helper()
	cc, ok := entry.(map[string]any)["connections"].([]any)
	require.True(t, ok, "a connector's entry lists its connections")
	return cc
}

// TL;DR: a connector's step and trigger name the connections an automation
// may give as configurationID: a project sees its own, an automation outside
// projects the instance's, and neither sees the rest of the form layout.
func TestConstructLookupNamesAStepsConnections(t *testing.T) {
	lib := autoService.ConstructLibrary()
	const resourceType = "corteza::system:connection-webhook/999001"
	lib.AddFunctions(autoTypes.ConstructFunction{Ref: "conn_999001_add-rows", Segments: connectionInput()})
	lib.AddTriggers(autoTypes.ConstructTrigger{ResourceType: resourceType, EventType: "values.updated", Segments: connectionInput()})
	readable := ProjectReadable
	ProjectReadable = func(_ context.Context, projectID uint64) error {
		if projectID == 9 {
			return errors.New("not allowed to read this project")
		}
		return nil
	}
	t.Cleanup(func() {
		lib.RemoveFunctions("conn_999001_")
		lib.RemoveTriggers(resourceType)
		ProjectReadable = readable
	})

	out := constructLookup(t, map[string]any{"ref": "conn_999001_add-rows", "resourceType": resourceType})
	fn := out["functions"].([]any)[0]
	assert.Equal(t, []any{map[string]any{"configurationID": "11", "name": "Instance sheets"}}, connectionsOf(t, fn))
	assert.NotContains(t, fn, "segments")
	assert.Equal(t, []any{map[string]any{"configurationID": "11", "name": "Instance sheets"}}, connectionsOf(t, out["triggers"].([]any)[0]))

	out = constructLookup(t, map[string]any{"ref": "conn_999001_add-rows", "resourceType": resourceType, "projectID": "7"})
	want := []any{map[string]any{"configurationID": "12", "name": "Claims sheets"}}
	assert.Equal(t, want, connectionsOf(t, out["functions"].([]any)[0]), "a project sees only its own connections")
	assert.Equal(t, want, connectionsOf(t, out["triggers"].([]any)[0]))

	out = constructLookup(t, map[string]any{"ref": "conn_999001_add-rows", "projectID": "8"})
	assert.Empty(t, connectionsOf(t, out["functions"].([]any)[0]), "a project with none is told there are none")

	// A project the caller may not read lists nothing.
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"ref": "conn_999001_add-rows", "projectID": "9"}
	_, err := (&constructHandler{}).taqConstructLookup(context.Background(), req)
	require.ErrorContains(t, err, "not allowed to read this project")

	// An entry that takes no configurationID is left as it was.
	for _, f := range constructLookup(t, map[string]any{"catalogue": "functions"})["functions"].([]any) {
		if ref, _ := f.(map[string]any)["ref"].(string); ref != "conn_999001_add-rows" {
			assert.NotContains(t, f, "connections", ref)
		}
	}
}

package compose

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/compose/agentic"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
)

// A module takes catalogue labels through its create and update tools, and a
// lookup narrows by them.
func TestModuleToolsSetAndFilterLabels(t *testing.T) {
	h := newHelper(t)
	h.noError(store.TruncateLabelDefinitions(context.Background(), sysService.DefaultStore))
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "label-definition.create", "label-definitions.search")
	helpers.AllowMe(h, sysTypes.LabelDefinitionRbacResource(0), "read")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "module.create", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")
	ctx := h.secCtx()

	for _, n := range []string{"GDPR", "VIP"} {
		_, err := sysService.DefaultLabelDefinition.Create(ctx, &sysTypes.LabelDefinition{Name: n})
		h.noError(err)
	}
	ns := h.makeNamespace("lbl_" + rs())

	tools := toolCapture{}
	agentic.ModuleHandler(tools, nil)
	call := func(name string, args map[string]any) (string, error) {
		req := mcp.CallToolRequest{}
		req.Params.Name = name
		req.Params.Arguments = args
		res, err := tools[name](ctx, req)
		if err != nil {
			return "", err
		}
		return res.Content[0].(mcp.TextContent).Text, nil
	}

	out, err := call("compose_module_create", map[string]any{
		"namespace": ns.Slug, "name": "Deals", "handle": "deals", "labels": `["gdpr"]`,
	})
	require.NoError(t, err)
	var mod struct {
		ID     string   `json:"moduleID"`
		Labels []string `json:"labels"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &mod))
	require.Equal(t, []string{"gdpr"}, mod.Labels)

	out, err = call("compose_module_update", map[string]any{"namespace": ns.Slug, "module": mod.ID, "labels": `["vip"]`})
	require.NoError(t, err)
	require.Contains(t, out, `"labels":["vip"]`)

	out, err = call("compose_module_lookup", map[string]any{"namespace": ns.Slug, "labels": `["vip"]`})
	require.NoError(t, err)
	require.Contains(t, out, mod.ID)
	out, err = call("compose_module_lookup", map[string]any{"namespace": ns.Slug, "labels": `["gdpr"]`})
	require.NoError(t, err)
	require.NotContains(t, out, mod.ID, "the replaced label no longer finds it")

	_, err = call("compose_module_update", map[string]any{"namespace": ns.Slug, "module": mod.ID, "labels": `["nope"]`})
	require.ErrorContains(t, err, "not in the label catalogue")
}

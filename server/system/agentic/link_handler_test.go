package agentic

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func linkTools(t *testing.T, readable bool) *callRegistrar {
	t.Helper()
	orig := resolveLink
	t.Cleanup(func() { resolveLink = orig })
	resolveLink = func(_ context.Context, link string) weblink.Preview {
		p := weblink.Preview{URL: link, Kind: "compose:record"}
		if readable {
			p.Readable, p.Label, p.Context = true, "Acme", "Accounts"
		}
		return p
	}
	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	LinkHandler(reg)
	return reg
}

const recordLink = "https://example.test/compose/namespace/crm/pages/11/records/42"

func TestLinkResolve_NamesTheThingAndTheToolThatReadsIt(t *testing.T) {
	out, err := linkTools(t, true).call(t, "system_link_resolve", map[string]any{"url": recordLink})
	require.NoError(t, err)

	assert.Equal(t, "compose:record", out["kind"])
	assert.Equal(t, true, out["readable"])
	assert.Equal(t, "Acme", out["name"])
	assert.Equal(t, "Accounts", out["context"])
	assert.Equal(t, "42", out["id"])
	assert.Equal(t, "11", out["pageID"])
	assert.Equal(t, "crm", out["namespace"])
	assert.Equal(t, "compose_record_lookup", out["lookup"])
}

// A link to something the caller may not read gives where it points and no
// name.
func TestLinkResolve_UnreadableGivesNoName(t *testing.T) {
	out, err := linkTools(t, false).call(t, "system_link_resolve", map[string]any{"url": recordLink})
	require.NoError(t, err)

	assert.Equal(t, false, out["readable"])
	assert.Equal(t, "42", out["id"])
	assert.NotContains(t, out, "name")
	assert.NotContains(t, out, "context")
}

func TestLinkResolve_NotAnAtHumanLink(t *testing.T) {
	orig := resolveLink
	t.Cleanup(func() { resolveLink = orig })
	reg := &callRegistrar{handlers: map[string]server.ToolHandlerFunc{}, tools: map[string]mcp.Tool{}}
	LinkHandler(reg)

	out, err := reg.call(t, "system_link_resolve", map[string]any{"url": "https://example.test/pricing"})
	require.NoError(t, err)
	assert.NotContains(t, out, "kind")
	assert.NotContains(t, out, "lookup")
}

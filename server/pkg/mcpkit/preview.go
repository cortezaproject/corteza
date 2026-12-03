package mcpkit

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
)

// A preview is what a write would change, worked out without making it, so a
// person asked to approve the call can see it first. A tool offers one only
// when registered WithPreview: its handler, called with a context IsPreview
// reports true for, writes nothing and returns the change as view data. A
// tool registered without it is never called in preview mode.

type previewCtxKey struct{}

// WithPreview registers a tool whose handler answers a preview call.
func WithPreview() RegisterOption {
	return func(t *registeredTool) { t.Previews = true }
}

// PreviewMode returns ctx for a preview call.
func PreviewMode(ctx context.Context) context.Context {
	return context.WithValue(ctx, previewCtxKey{}, true)
}

// IsPreview reports whether a handler is asked for a preview rather than the
// write.
func IsPreview(ctx context.Context) bool {
	v, _ := ctx.Value(previewCtxKey{}).(bool)
	return v
}

// Preview returns what a call of the tool with args would change: nil for a
// tool registered without WithPreview, and for a call its handler has no
// preview of.
func (r *Registry) Preview(ctx context.Context, toolName string, args map[string]any) (out any, err error) {
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, fmt.Errorf("tool %s preview failed unexpectedly: %v", toolName, p)
		}
	}()

	t, ok := r.tools[ResolveToolAlias(toolName)]
	if !ok || !t.Previews {
		return nil, nil
	}

	req := mcp.CallToolRequest{}
	req.Params.Name = t.Tool.Name
	req.Params.Arguments = args

	res, err := t.Handler(PreviewMode(ctx), req)
	if err != nil || res == nil || res.IsError || res.Meta == nil {
		return nil, err
	}
	return res.Meta.AdditionalFields[MetaViewData], nil
}

package runtime

import (
	"context"

	"github.com/crusttech/human/server/pkg/logger"
	"go.uber.org/zap"
)

// approvalPreview is what a waiting call would change, for the person asked to
// approve it: nil when its tool cannot say, or fails to. A preview that fails
// leaves the approval as it would be without one.
func (r *runtime) approvalPreview(ctx context.Context, tool string, args map[string]any) any {
	p, ok := r.mcp.(Previewer)
	if !ok {
		return nil
	}

	out, err := p.Preview(ctx, tool, toolCallArgs(tool, args))
	if err != nil {
		logger.Default().Debug("approval preview failed", zap.String("tool", tool), zap.Error(err))
		return nil
	}
	return out
}

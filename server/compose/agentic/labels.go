package agentic

import (
	"context"

	cmpService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/labelargs"
)

// applyLabels is labelargs.Apply for a resource of namespace namespaceID,
// which takes its project's labels from the namespace's project.
func applyLabels(ctx context.Context, args map[string]any, namespaceID uint64, r label.LabeledResource) (map[string]labelTypes.LabelValue, error) {
	if !labelargs.Named(args) {
		return r.GetLabels(), nil
	}

	ns, err := cmpService.DefaultNamespace.FindByID(ctx, namespaceID)
	if err != nil {
		return nil, toolkit.Errf("namespace lookup", err)
	}

	return labelargs.Apply(ctx, args, ns.ProjectID, r)
}

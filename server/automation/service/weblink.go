package service

import (
	"context"

	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/pkg/weburl"
)

// registerWeblinks teaches weblink to name links to workflows and TAQs,
// through their services and so under the asker's access.
func registerWeblinks() {
	weblink.Register("automation:workflow", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		wf, err := DefaultWorkflow.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		if wf.Meta != nil && wf.Meta.Name != "" {
			return wf.Meta.Name, "", nil
		}
		return wf.Handle, "", nil
	})

	weblink.Register("automation:ng-automation", func(ctx context.Context, ref weburl.Ref) (string, string, error) {
		taq, err := DefaultNgAutomation.FindByID(ctx, ref.ID)
		if err != nil {
			return "", "", err
		}
		if taq.Meta != nil && taq.Meta.Short != "" {
			return taq.Meta.Short, "", nil
		}
		return taq.Handle, "", nil
	})
}

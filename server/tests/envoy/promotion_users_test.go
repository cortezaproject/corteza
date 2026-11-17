package envoy

import (
	"context"
	"fmt"
	"strings"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func promoUser(ctx context.Context, t *testing.T, handle string) *systemTypes.User {
	u := &systemTypes.User{ID: id.Next(), Handle: handle, Email: handle + "@example.tld"}
	require.NoError(t, store.CreateUser(ctx, defaultStore, u))
	return u
}

const promoRunAsWorkflow = `
workflow:
  wf_bot:
    enabled: true
    meta: { name: Runs as the bot }
    steps:
      - { id: 1, kind: termination }
`

// promoRunAsBundle exports a workflow that runs as, and is owned by, a user
// the export does not carry
func promoRunAsBundle(ctx context.Context, t *testing.T) string {
	req := require.New(t)
	cleanup(t)
	req.NoError(store.TruncateUsers(ctx, defaultStore))
	bot := promoUser(ctx, t, "bot")
	owner := promoUser(ctx, t, "owner")
	req.NoError(promoImport(ctx, t, promoRunAsWorkflow))
	w, err := store.LookupAutomationWorkflowByHandle(ctx, defaultStore, "wf_bot")
	req.NoError(err)
	w.RunAs, w.OwnedBy = bot.ID, owner.ID
	req.NoError(store.UpdateAutomationWorkflow(ctx, defaultStore, w))

	bundle := promoExport(ctx, t, map[string]envoyx.ResourceFilter{automationTypes.WorkflowResourceType: {}})
	req.Contains(bundle, "runAs: bot@example.tld")
	req.NotContains(bundle, fmt.Sprint(bot.ID), "the run-as user travels by email")
	req.NotContains(bundle, fmt.Sprint(owner.ID), "the owner stays behind")
	return bundle
}

func TestPromotionRunsWorkflowsAsTheSameUserHere(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoRunAsBundle(ctx, t)

	// production has the bot under another ID
	cleanup(t)
	req.NoError(store.TruncateUsers(ctx, defaultStore))
	promoUser(ctx, t, "someone")
	bot := promoUser(ctx, t, "bot")
	bot.Handle = "automation-bot"
	req.NoError(store.UpdateUser(ctx, defaultStore, bot))

	req.NoError(promoImport(ctx, t, bundle))
	w, err := store.LookupAutomationWorkflowByHandle(ctx, defaultStore, "wf_bot")
	req.NoError(err)
	req.Equal(bot.ID, w.RunAs)
	req.Zero(w.OwnedBy)
	cleanup(t)
}

func TestPromotionRefusesARunAsUserMissingHere(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	bundle := promoRunAsBundle(ctx, t)

	cleanup(t)
	req.NoError(store.TruncateUsers(ctx, defaultStore))
	err := promoImport(ctx, t, bundle)
	req.Error(err)
	req.True(strings.Contains(err.Error(), `user "bot@example.tld"`), err.Error())

	cleanup(t)
	req.NoError(promoImportParams(ctx, t, bundle, map[string]any{"allowUnresolved": true}))
	w, err := store.LookupAutomationWorkflowByHandle(ctx, defaultStore, "wf_bot")
	req.NoError(err)
	req.Zero(w.RunAs, "an unresolved run-as user is not kept as a foreign ID")
	cleanup(t)
}

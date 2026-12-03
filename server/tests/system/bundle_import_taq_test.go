package system

import (
	"context"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A TAQ an API import writes needs what writing it by hand needs: ng-automation
// create when it is new, update on the TAQ of no project it is matched to,
// which covers the triggers it carries, and impersonate on a user it runs as
// other than the caller
func TestBundleImportTAQRights(t *testing.T) {
	ctx := context.Background()
	h := newHelper(t)
	h.grantImports()
	s := service.DefaultStore
	h.noError(store.TruncateAutomationNgAutomations(ctx, s))

	now := time.Now()
	held := &automationTypes.NgAutomation{ID: id.Next(), Handle: "held_taq", Meta: &automationTypes.NgAutomationMeta{Short: "Held"}, CreatedAt: now}
	theirs := &automationTypes.NgAutomation{ID: id.Next(), Handle: "their_taq", ProjectID: id.Next(), Meta: &automationTypes.NgAutomationMeta{Short: "A project's"}, CreatedAt: now}
	h.noError(store.CreateAutomationNgAutomation(ctx, s, held, theirs))

	bot := &types.User{ID: id.Next(), Email: "taq-bot@example.com", Handle: "taq_bot", CreatedAt: now}
	h.noError(store.CreateUser(ctx, s, bot))

	trigger := "triggers: [{ handle: nightly, resourceType: system, eventType: onInterval, enabled: true }]"

	t.Run("a new one needs ng-automation create", func(t *testing.T) {
		h := newHelper(t)
		h.grantImports()
		sessionID := h.bundleImportUpload("taqs:\n  imp_taq: { meta: { short: Imported }, "+trigger+" }\n", "taq.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)
		h.a.Contains(plan.Refusals[0], "ng-automation.create")
		h.a.Contains(plan.Refusals[0], `TAQ "imp_taq"`, "the refusal names the kind as people know it")
		h.a.NotContains(plan.Refusals[0], `ng-automation "`)

		helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "ng-automation.create")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"create taq imp_taq"}, plan.lines())
	})

	t.Run("one here needs update on it, triggers included", func(t *testing.T) {
		h := newHelper(t)
		h.grantImports()
		helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "ng-automation.create")
		sessionID := h.bundleImportUpload("taqs:\n  held_taq: { meta: { short: Held, changed }, "+trigger+" }\n", "taq-held.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals, "creating is not updating the TAQ that is here")
		h.a.Contains(plan.Refusals[0], "update")

		helpers.AllowMe(h, held.RbacResource(), "update")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"update taq held_taq"}, plan.lines())
	})

	t.Run("a project's TAQ of the same handle is not the one it updates", func(t *testing.T) {
		h := newHelper(t)
		h.grantImports()
		helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "ng-automation.create")
		sessionID := h.bundleImportUpload("taqs:\n  their_taq: { meta: { short: Ours } }\n", "taq-theirs.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"create taq their_taq"}, plan.lines())
	})

	t.Run("running as somebody else needs impersonate on them", func(t *testing.T) {
		h := newHelper(t)
		h.grantImports()
		helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "ng-automation.create")
		sessionID := h.bundleImportUpload("taqs:\n  bot_taq: { meta: { short: Bot }, runAs: taq-bot@example.com }\n", "taq-bot.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)
		h.a.Contains(plan.Refusals[0], "impersonate")

		helpers.AllowMe(h, bot.RbacResource(), "impersonate")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"create taq bot_taq"}, plan.lines())
	})
}

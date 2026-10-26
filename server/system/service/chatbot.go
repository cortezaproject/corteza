package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/projectref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func Chatbot() *chatbot {
	return &chatbot{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

func (svc *chatbot) Get(ctx context.Context, ID uint64) (*types.Chatbot, error) {
	return svc.FindByID(ctx, ID)
}

func (svc *chatbot) guard(ctx context.Context, res *types.Chatbot) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

func (svc *chatbot) onLookup(ctx context.Context, ID uint64, aProps *chatbotActionProps) (c *types.Chatbot, err error) {
	if c, err = loadChatbot(ctx, svc.store, ID); err != nil {
		return nil, err
	}

	aProps.setChatbot(c)

	if !svc.ac.CanReadChatbot(ctx, c) {
		return nil, ChatbotErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, c); err != nil {
		return nil, err
	}

	return c, nil
}

// onCreate is the custom body for the generated Create: the project guard,
// handle check, defaults and persistence.
func (svc *chatbot) onCreate(ctx context.Context, new *types.Chatbot) (err error) {
	if err = svc.guard(ctx, new); err != nil {
		return
	}

	if new.Handle != "" && !handle.IsValid(new.Handle) {
		return ChatbotErrInvalidHandle()
	}

	if err = svc.checkScenarioRunAs(ctx, new.Scenarios, nil); err != nil {
		return
	}

	if err = svc.checkHooks(ctx, new, nil); err != nil {
		return
	}

	new.ID = nextID()
	new.CreatedAt = *now()
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()

	if err = prepareChatbotOnCreate(ctx, svc.store, new); err != nil {
		return
	}

	if err = store.CreateChatbot(ctx, svc.store, new); err != nil {
		return
	}

	if err = label.Create(ctx, svc.store, new); err != nil {
		return
	}

	return nil
}

func (svc *chatbot) onUpdate(ctx context.Context, s store.Storer, upd, c *types.Chatbot, aProps *chatbotActionProps, _ func() error, _ func() error) error {
	if !svc.ac.CanUpdateChatbot(ctx, upd) {
		return ChatbotErrNotAllowedToUpdate()
	}

	aProps.setChatbot(c)

	if err := svc.checkScenarioRunAs(ctx, upd.Scenarios, c.Scenarios); err != nil {
		return err
	}

	if err := svc.checkHooks(ctx, upd, c); err != nil {
		return err
	}

	upd.UpdatedAt = now()
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	upd.CreatedAt = c.CreatedAt
	upd.CreatedBy = c.CreatedBy
	upd.DeletedAt = c.DeletedAt
	upd.DeletedBy = c.DeletedBy
	// ProjectID is set at create and isn't part of the update payload; preserve
	// the existing owning project so an update never unlinks the chatbot from it
	// (otherwise it would vanish from the project-scoped resource graph).
	upd.ProjectID = c.ProjectID

	if err := prepareChatbotOnUpdate(ctx, s, upd, c); err != nil {
		return err
	}

	if err := store.UpdateChatbot(ctx, s, upd); err != nil {
		return err
	}

	// reflect updated record back into res
	*c = *upd

	return label.Update(ctx, s, upd)
}

// checkScenarioRunAs refuses a scenario the caller may not make run as its
// runAs user: as nobody or themselves always, as anybody else only with the
// right to impersonate them, the rule workflows and TAQs keep. Only scenarios
// that differ from existing are checked, so an unchanged one keeps working
// for an editor, and a changed one, its agent included, needs the right.
func (svc *chatbot) checkScenarioRunAs(ctx context.Context, scenarios, existing types.ChatbotScenarios) error {
	unchanged := make(map[string]string, len(existing))
	for _, s := range existing {
		if b, err := json.Marshal(s); err == nil {
			unchanged[s.ID] = string(b)
		}
	}

	caller := a.GetIdentityFromContext(ctx).Identity()
	ac, _ := svc.ac.(interface {
		CanImpersonateUser(context.Context, *types.User) bool
	})

	for _, s := range scenarios {
		if s.RunAs == 0 || s.RunAs == caller {
			continue
		}
		if b, err := json.Marshal(s); err == nil && unchanged[s.ID] == string(b) {
			continue
		}
		if ac == nil || !ac.CanImpersonateUser(ctx, &types.User{ID: s.RunAs}) {
			return ChatbotErrNotAllowedToSetRunAs()
		}
	}
	return nil
}

// CanPreview answers whether the caller may run draft cb in the preview: the
// rights saving it would take, scenarios that run as someone else included
func (svc *chatbot) CanPreview(ctx context.Context, cb *types.Chatbot) error {
	var existing *types.Chatbot

	if cb.ID == 0 {
		if !svc.ac.CanCreateChatbot(ctx) && !svc.ac.CanBuildInProject(ctx, cb.ProjectID) {
			return ChatbotErrNotAllowedToCreate()
		}
	} else {
		c, err := loadChatbot(ctx, svc.store, cb.ID)
		if err != nil {
			return err
		}
		if !svc.ac.CanUpdateChatbot(ctx, c) {
			return ChatbotErrNotAllowedToUpdate()
		}
		existing = c
	}

	var scenarios types.ChatbotScenarios
	if existing != nil {
		scenarios = existing.Scenarios
	}
	if err := svc.checkScenarioRunAs(ctx, cb.Scenarios, scenarios); err != nil {
		return err
	}
	return svc.checkHooks(ctx, cb, existing)
}

type (
	chatbotHookAccessController interface {
		CanReadNgAutomation(context.Context, *automationTypes.NgAutomation) bool
		CanExecuteNgAutomation(context.Context, *automationTypes.NgAutomation) bool
	}

	// chatbotHookRef is a hook and the run-as users of the scenarios it may run in
	chatbotHookRef struct {
		hook  types.ChatbotAutomationHook
		runAs []uint64
	}
)

// chatbotHookAccess answers who may hook a TAQ; nil means automationService.DefaultAccessControl
var chatbotHookAccess chatbotHookAccessController

// chatbotHookRefs are c's hooks by where they sit; a handoff hook may run in
// any scenario
func chatbotHookRefs(c *types.Chatbot) map[string]chatbotHookRef {
	all := make([]uint64, 0, len(c.Scenarios))
	for _, sc := range c.Scenarios {
		all = append(all, sc.RunAs)
	}
	if len(all) == 0 {
		all = []uint64{0}
	}

	refs := map[string]chatbotHookRef{
		"handoff.automation.onRequested": {c.Handoff.Automation.OnRequested, all},
		"handoff.automation.onAccepted":  {c.Handoff.Automation.OnAccepted, all},
	}
	for _, sc := range c.Scenarios {
		refs[fmt.Sprintf("scenarios[%q].automation.before", sc.ID)] = chatbotHookRef{sc.Automation.Before, []uint64{sc.RunAs}}
		refs[fmt.Sprintf("scenarios[%q].automation.after", sc.ID)] = chatbotHookRef{sc.Automation.After, []uint64{sc.RunAs}}
	}
	return refs
}

// checkHooks refuses a hook that has no user to run as, neither the TAQ's
// run-as user nor its scenario's, and a new or changed hook on a TAQ the
// caller may not read and execute
func (svc *chatbot) checkHooks(ctx context.Context, c, existing *types.Chatbot) error {
	ac := chatbotHookAccess
	if ac == nil && automationService.DefaultAccessControl != nil {
		ac = automationService.DefaultAccessControl
	}

	var before map[string]chatbotHookRef
	if existing != nil {
		before = chatbotHookRefs(existing)
	}

	for where, ref := range chatbotHookRefs(c) {
		if ref.hook.Automation == "" {
			continue
		}
		changed := before[where].hook.Automation != ref.hook.Automation

		id, err := chatbotHookAutomationID(ref.hook.Automation)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		atm, err := store.LookupAutomationNgAutomationByID(ctx, svc.store, id)
		if err != nil || atm == nil {
			if changed {
				return ChatbotErrNotAllowedToHookAutomation()
			}
			continue
		}

		if changed && (ac == nil || !ac.CanReadNgAutomation(ctx, atm) || !ac.CanExecuteNgAutomation(ctx, atm)) {
			return ChatbotErrNotAllowedToHookAutomation()
		}
		if atm.RunAs == 0 && slices.Contains(ref.runAs, 0) {
			return ChatbotErrHookWithoutRunAs()
		}
	}
	return nil
}

func (svc *chatbot) onRegenerateWidgetKey(ctx context.Context, _ *chatbotActionProps, ID uint64) (c *types.Chatbot, err error) {
	var existing *types.Chatbot
	if existing, err = loadChatbot(ctx, svc.store, ID); err != nil {
		return
	}

	if err = svc.guard(ctx, existing); err != nil {
		return nil, err
	}

	if !svc.ac.CanUpdateChatbot(ctx, existing) {
		return nil, ChatbotErrNotAllowedToUpdate()
	}

	key, err := generateChatbotWidgetKey()
	if err != nil {
		return nil, err
	}
	existing.WidgetKey = key
	existing.UpdatedAt = now()

	if err = store.UpdateChatbot(ctx, svc.store, existing); err != nil {
		return
	}

	return existing, nil
}

func (svc *chatbot) onDelete(ctx context.Context, s store.Storer, c *types.Chatbot, aProps *chatbotActionProps) error {
	aProps.setChatbot(c)

	if !svc.ac.CanDeleteChatbot(ctx, c) {
		return ChatbotErrNotAllowedToDelete()
	}

	c.DeletedAt = now()
	c.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	if err := store.UpdateChatbot(ctx, s, c); err != nil {
		return err
	}

	svc.softDeleteChatbotAttachments(ctx, c.ID)

	return nil
}

// softDeleteChatbotAttachments marks every chatbot-kind attachment whose
// Meta.Labels["chatbotID"] matches ID as deleted. Errors are logged but don't
// fail the chatbot delete — the attachments are orphaned at worst.
func (svc *chatbot) softDeleteChatbotAttachments(ctx context.Context, ID uint64) {
	idStr := strconv.FormatUint(ID, 10)
	aa, _, err := store.SearchAttachments(ctx, svc.store, types.AttachmentFilter{
		Kind: types.AttachmentKindChatbot,
		Check: func(a *types.Attachment) (bool, error) {
			return a.Meta.Labels["chatbotID"] == idStr, nil
		},
	})
	if err != nil {
		return
	}
	for _, a := range aa {
		a.DeletedAt = now()
		_ = store.UpdateAttachment(ctx, svc.store, a)
	}
}

func (svc *chatbot) onUndelete(ctx context.Context, s store.Storer, c *types.Chatbot, aProps *chatbotActionProps) error {
	aProps.setChatbot(c)

	if !svc.ac.CanDeleteChatbot(ctx, c) {
		return ChatbotErrNotAllowedToDelete()
	}

	c.DeletedAt = nil
	c.DeletedBy = 0
	return store.UpdateChatbot(ctx, s, c)
}

func (svc *chatbot) onSearch(ctx context.Context, filter types.ChatbotFilter, aProps *chatbotActionProps) (set types.ChatbotSet, f types.ChatbotFilter, err error) {
	filter.Check = func(res *types.Chatbot) (bool, error) {
		if !svc.ac.CanReadChatbot(ctx, res) {
			return false, nil
		}
		return true, nil
	}

	if len(filter.Labels) > 0 {
		filter.LabeledIDs, err = label.Search(
			ctx,
			svc.store,
			types.Chatbot{}.LabelResourceKind(),
			filter.Labels,
		)

		if err != nil {
			return set, f, err
		}

		if len(filter.LabeledIDs) == 0 {
			return set, f, nil
		}
	}

	if set, f, err = store.SearchChatbots(ctx, svc.store, filter); err != nil {
		return set, f, err
	}

	if err = label.Load(ctx, svc.store, toLabeledChatbots(set)...); err != nil {
		return set, f, err
	}

	return set, f, nil
}

func prepareChatbotOnCreate(ctx context.Context, s store.Storer, c *types.Chatbot) error {
	if err := validateChatbotScenarios(ctx, s, c.Scenarios); err != nil {
		return err
	}
	if err := validateChatbotScenarioProject(ctx, s, c); err != nil {
		return err
	}
	if c.WidgetKey == "" {
		k, err := generateChatbotWidgetKey()
		if err != nil {
			return err
		}
		c.WidgetKey = k
	}
	return nil
}

func prepareChatbotOnUpdate(ctx context.Context, s store.Storer, upd, existing *types.Chatbot) error {
	if err := validateChatbotScenarios(ctx, s, upd.Scenarios); err != nil {
		return err
	}
	if err := validateChatbotScenarioProject(ctx, s, upd); err != nil {
		return err
	}
	if upd.WidgetKey == "" {
		upd.WidgetKey = existing.WidgetKey
	}
	if upd.WidgetKey == "" {
		k, err := generateChatbotWidgetKey()
		if err != nil {
			return err
		}
		upd.WidgetKey = k
	}
	return nil
}

// chatbotScenarioTypes are the scenario types the widget can play.
var chatbotScenarioTypes = []string{"static_message", "form", "consent", "conversation"}

// validateChatbotScenarios rejects a conversation scenario that has no agent to
// hand the visitor to.
//
// The agent is resolved when a visitor first writes, not when the chatbot is
// saved, so a scenario naming an agent that was never created or has since been
// deleted looks entirely healthy in the admin list and fails the conversation
// in front of whoever is using it.
func validateChatbotScenarios(ctx context.Context, s store.Storer, ss types.ChatbotScenarios) error {
	for _, sc := range ss {
		if !slices.Contains(chatbotScenarioTypes, sc.Type) {
			return fmt.Errorf("scenario %q has type %q; a scenario is one of %s", sc.ID, sc.Type, strings.Join(chatbotScenarioTypes, ", "))
		}
		if sc.Type != "conversation" {
			continue
		}

		if sc.AgentID == 0 {
			return ChatbotErrConversationScenarioMissingAgent()
		}

		a, err := store.LookupAgentByID(ctx, s, sc.AgentID)
		if err != nil || a == nil {
			return fmt.Errorf(
				"scenario %q names agent %d, which does not exist — a conversation scenario is resolved when a visitor writes, so this fails in front of them rather than here",
				sc.ID, sc.AgentID,
			)
		}

		if a.DeletedAt != nil {
			return fmt.Errorf("scenario %q names agent %d, which is deleted", sc.ID, sc.AgentID)
		}
	}

	return nil
}

// validateChatbotScenarioProject refuses a project chatbot whose scenario hands
// visitors to another project's agent.
func validateChatbotScenarioProject(ctx context.Context, s store.Storer, c *types.Chatbot) error {
	if c.ProjectID == 0 {
		return nil
	}
	for i, sc := range c.Scenarios {
		if sc.AgentID == 0 {
			continue
		}
		a, err := store.LookupAgentByID(ctx, s, sc.AgentID)
		if err != nil || a == nil {
			continue
		}
		where := fmt.Sprintf("scenarios[%d] %q agentID", i, sc.ID)
		if err = projectref.Check(c.ProjectID, a.ProjectID, "chatbot", where, "agent", a.ID); err != nil {
			return err
		}
	}

	hooks := map[string]types.ChatbotAutomationHook{
		"handoff.automation.onRequested": c.Handoff.Automation.OnRequested,
		"handoff.automation.onAccepted":  c.Handoff.Automation.OnAccepted,
	}
	for i, sc := range c.Scenarios {
		hooks[fmt.Sprintf("scenarios[%d] %q automation.before", i, sc.ID)] = sc.Automation.Before
		hooks[fmt.Sprintf("scenarios[%d] %q automation.after", i, sc.ID)] = sc.Automation.After
	}
	for where, h := range hooks {
		if h.Automation == "" {
			continue
		}
		id, err := chatbotHookAutomationID(h.Automation)
		if err != nil {
			return fmt.Errorf("%s: %w", where, err)
		}
		if err = checkChatbotHookProject(ctx, s, c.ProjectID, where, id); err != nil {
			return err
		}
	}
	return nil
}

// chatbotHookAutomationID parses a hook's automation reference
// (corteza::automation:ng-automation/{ID}) into the TAQ ID.
func chatbotHookAutomationID(resource string) (uint64, error) {
	id, err := strconv.ParseUint(strings.TrimPrefix(resource, automationTypes.NgAutomationResourceType+"/"), 10, 64)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid automation resource identifier: %s", resource)
	}
	return id, nil
}

// checkChatbotHookProject refuses a hook of a project chatbot that runs
// another project's TAQ.
func checkChatbotHookProject(ctx context.Context, s store.Storer, projectID uint64, where string, automationID uint64) error {
	if projectID == 0 {
		return nil
	}
	a, err := store.LookupAutomationNgAutomationByID(ctx, s, automationID)
	if err != nil || a == nil {
		return nil
	}
	return projectref.Check(projectID, a.ProjectID, "chatbot", where, "TAQ", a.ID)
}

func generateChatbotWidgetKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

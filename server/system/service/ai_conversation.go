package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/pkg/weblink"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func AiConversation() *aiConversation {
	return &aiConversation{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// startedBy reports whether the person acting started the conversation. A
// conversation is its starter's: they read, continue and delete it whatever
// their roles say about conversations in general.
func startedBy(ctx context.Context, conv *types.AiConversation) bool {
	me := a.GetIdentityFromContext(ctx).Identity()
	return conv != nil && me != 0 && conv.CreatedBy == me
}

func (svc *aiConversation) onLookup(ctx context.Context, ID uint64, aProps *aiConversationActionProps) (conv *types.AiConversation, err error) {
	conv, err = store.LookupAiConversationByID(ctx, svc.store, ID)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	checked := conv
	if checked == nil {
		checked = &types.AiConversation{ID: ID}
	}
	if !startedBy(ctx, conv) && !svc.ac.CanReadAiConversation(ctx, checked) {
		return nil, AiConversationErrNotAllowedToRead(aProps)
	}
	if err != nil {
		return nil, err
	}

	aProps.setAiConversation(conv)
	return conv, nil
}

// onCreate is the custom body for the generated Create. The generated method
// owns the action-log scaffold + the standard CanCreateAiConversation check.
func (svc *aiConversation) onCreate(ctx context.Context, new *types.AiConversation) (err error) {
	new.ID = id.Next()
	new.CreatedAt = *now()
	if new.CreatedBy == 0 {
		new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	}

	// A conversation is always held with an agent, so inherit that agent's owning
	// project; the payload never carries it. A missing agent is not fatal here —
	// the conversation just stays unattributed.
	if new.ProjectID == 0 && new.AgentID != 0 {
		if a, lErr := store.LookupAgentByID(ctx, svc.store, new.AgentID); lErr == nil && a != nil {
			new.ProjectID = a.ProjectID
		}
	}

	if err = store.CreateAiConversation(ctx, svc.store, new); err != nil {
		return err
	}

	return nil
}

func (svc *aiConversation) onUpdate(ctx context.Context, s store.Storer, upd, conv *types.AiConversation, aProps *aiConversationActionProps, _ func() error, _ func() error) error {
	if !startedBy(ctx, conv) && !svc.ac.CanUpdateAiConversation(ctx, upd) {
		return AiConversationErrNotAllowedToUpdate(aProps)
	}

	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	conv.AgentID = upd.AgentID
	conv.Messages = upd.Messages
	conv.TokenCount = upd.TokenCount
	conv.UpdatedBy = upd.UpdatedBy
	conv.UpdatedAt = now()

	if err := store.UpdateAiConversation(ctx, s, conv); err != nil {
		return err
	}

	aProps.setAiConversation(conv)
	return nil
}

func (svc *aiConversation) onDelete(ctx context.Context, s store.Storer, conv *types.AiConversation, aProps *aiConversationActionProps) error {
	if !startedBy(ctx, conv) && !svc.ac.CanDeleteAiConversation(ctx, conv) {
		return AiConversationErrNotAllowedToDelete(aProps)
	}

	conv.DeletedAt = now()
	if err := store.UpdateAiConversation(ctx, s, conv); err != nil {
		return err
	}

	aProps.setAiConversation(conv)
	return nil
}

func (svc *aiConversation) onUndelete(ctx context.Context, s store.Storer, conv *types.AiConversation, aProps *aiConversationActionProps) error {
	if !startedBy(ctx, conv) && !svc.ac.CanDeleteAiConversation(ctx, conv) {
		return AiConversationErrNotAllowedToDelete(aProps)
	}

	conv.DeletedAt = nil
	if err := store.UpdateAiConversation(ctx, s, conv); err != nil {
		return err
	}

	aProps.setAiConversation(conv)
	return nil
}

func (svc *aiConversation) onSearch(ctx context.Context, filter types.AiConversationFilter, aProps *aiConversationActionProps) (set types.AiConversationSet, f types.AiConversationFilter, err error) {
	// Without the permission to search conversations, a person lists the ones
	// they started; with it, also the ones they may read.
	searches := svc.ac.CanSearchAiConversations(ctx)
	me := a.GetIdentityFromContext(ctx).Identity()
	if !searches && me == 0 {
		return nil, filter, AiConversationErrNotAllowedToSearch(aProps)
	}
	check := filter.Check
	filter.Check = func(c *types.AiConversation) (bool, error) {
		if !startedBy(ctx, c) && (!searches || !svc.ac.CanReadAiConversation(ctx, c)) {
			return false, nil
		}
		if check != nil {
			return check(c)
		}
		return true, nil
	}

	set, f, err = store.SearchAiConversations(ctx, svc.store, filter)
	return set, f, err
}

// Starters are the people who started the agent's conversations; without the
// permission to search conversations, the person asking alone, if they did.
func (svc *aiConversation) Starters(ctx context.Context, agentID uint64) ([]uint64, error) {
	ids, err := store.AiConversationStarters(ctx, svc.store, agentID)
	if err != nil {
		return nil, err
	}
	if svc.ac.CanSearchAiConversations(ctx) {
		return ids, nil
	}
	me := a.GetIdentityFromContext(ctx).Identity()
	for _, id := range ids {
		if id == me {
			return []uint64{me}, nil
		}
	}
	return []uint64{}, nil
}

// Links names the @Human links an assistant's reply holds, each as the caller
// may see it: a link to something they may not read, or that is not there,
// carries only its kind. Naming reads only what the caller could open
// themselves, so signing in is the one check.
func (svc *aiConversation) Links(ctx context.Context, links []string) ([]weblink.Preview, error) {
	if i := a.GetIdentityFromContext(ctx); i == nil || !i.Valid() {
		return nil, AiConversationErrNotAllowedToSearch()
	}
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return nil, err
	}
	if len(links) > types.ChatMaxLinks {
		return nil, AiConversationErrTooManyLinks()
	}
	return weblink.ResolveAll(ctx, links), nil
}

// Continuable answers whether the person acting may add a turn to the
// conversation: its starter alone may, whatever their roles say about
// conversations in general. A missing one is refused alike.
func (svc *aiConversation) Continuable(ctx context.Context, ID uint64) error {
	conv, err := store.LookupAiConversationByID(ctx, svc.store, ID)
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	if !startedBy(ctx, conv) {
		return AiConversationErrNotAllowedToUpdate()
	}
	return nil
}

// SetTitle names a conversation that has no title yet. It is the agent
// runtime's, after a run it was already allowed to make, so it checks no
// access of its own.
func (svc *aiConversation) SetTitle(ctx context.Context, ID uint64, title string) error {
	return store.SetAiConversationTitle(ctx, svc.store, ID, title)
}

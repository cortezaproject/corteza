package service

import (
	"context"
	"github.com/crusttech/human/server/pkg/label"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

func KnowledgeBase() *knowledgeBase {
	return &knowledgeBase{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// The CRUD skeleton (FindByID, Search, Create, DeleteByID, loadKnowledgeBase),
// the struct, the access-controller interface and the constructor are generated
// in knowledge_base.gen.go from system/knowledge_base.cue.
//
// This file owns the project guard, the lookup body (onLookup), the
// before-create / before-delete hooks the generated Create / DeleteByID call
// into, and the bespoke Update / Undelete bodies (onUpdate / onUndelete) the
// generated wrappers delegate to.

// guard refuses writes to a knowledge base owned by a non-draft project.
func (svc *knowledgeBase) guard(ctx context.Context, res *types.KnowledgeBase) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// onLookup is the custom body for the generated FindByID: load and read check,
// without the project guard, so a published revision's knowledge bases stay
// readable.
func (svc *knowledgeBase) onLookup(ctx context.Context, ID uint64, aProps *knowledgeBaseActionProps) (res *types.KnowledgeBase, err error) {
	if res, err = loadKnowledgeBase(ctx, svc.store, ID); err != nil {
		return nil, KnowledgeBaseErrInvalidID().Wrap(err)
	}

	aProps.setKnowledgeBase(res)

	if !svc.ac.CanReadKnowledgeBase(ctx, res) {
		return nil, KnowledgeBaseErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, res); err != nil {
		return nil, err
	}

	return res, nil
}

// beforeCreate runs after the access check and before the generated Create
// assigns the ID / timestamps and persists. It refuses a non-draft project or
// a malformed handle, and stamps the creating identity.
func (svc *knowledgeBase) beforeCreate(ctx context.Context, new *types.KnowledgeBase) error {
	if err := svc.guard(ctx, new); err != nil {
		return err
	}

	if new.Handle != "" && !handle.IsValid(new.Handle) {
		return KnowledgeBaseErrInvalidHandle()
	}

	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeDelete runs after the access check and before the generated DeleteByID
// sets DeletedAt and persists. It stamps the deleting identity.
func (svc *knowledgeBase) beforeDelete(ctx context.Context, res *types.KnowledgeBase) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// onUpdate is the bespoke body for the generated Update. Unlike the standard
// scaffold (load existing, copy mutable fields onto it, persist the loaded
// record), the original service checks access on the incoming `upd`, copies the
// existing audit fields ONTO `upd`, and persists `upd` itself.
func (svc *knowledgeBase) onUpdate(ctx context.Context, s store.Storer, upd, res *types.KnowledgeBase, aProps *knowledgeBaseActionProps, _ func() error, _ func() error) error {
	// the owning project is set at create and never moves; access is checked
	// against it
	upd.ProjectID = res.ProjectID

	if !svc.ac.CanUpdateKnowledgeBase(ctx, upd) {
		return KnowledgeBaseErrNotAllowedToUpdate()
	}

	upd.UpdatedAt = now()
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	upd.CreatedAt = res.CreatedAt
	upd.CreatedBy = res.CreatedBy
	upd.DeletedAt = res.DeletedAt

	if err := store.UpdateKnowledgeBase(ctx, s, upd); err != nil {
		return err
	}

	// res keeps the stored labels: the generated Update writes upd's labels
	// when they differ from these.
	labels := res.Labels
	*res = *upd
	res.Labels = labels
	return nil
}

// onUndelete is the bespoke body for the generated UndeleteByID. It clears the
// soft-delete marker while also stamping UpdatedAt / UpdatedBy, and reuses the
// delete access check (there is no dedicated undelete permission/error).
func (svc *knowledgeBase) onUndelete(ctx context.Context, s store.Storer, res *types.KnowledgeBase, aProps *knowledgeBaseActionProps) error {
	if !svc.ac.CanDeleteKnowledgeBase(ctx, res) {
		return KnowledgeBaseErrNotAllowedToDelete()
	}

	res.DeletedAt = nil
	res.UpdatedAt = now()
	res.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return store.UpdateKnowledgeBase(ctx, s, res)
}

package service

import (
	"context"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_knowledge_register.gen.go from system/project_knowledge_register.cue;
// this file holds the constructor, the service contract and the hooks the
// generated CRUD calls.

type (
	ProjectKnowledgeRegisterService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectKnowledgeRegister, error)
		Search(ctx context.Context, f types.ProjectKnowledgeRegisterFilter) (types.ProjectKnowledgeRegisterSet, types.ProjectKnowledgeRegisterFilter, error)
		Create(ctx context.Context, s *types.ProjectKnowledgeRegister) (*types.ProjectKnowledgeRegister, error)
		Update(ctx context.Context, s *types.ProjectKnowledgeRegister) (*types.ProjectKnowledgeRegister, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func ProjectKnowledgeRegister() *projectKnowledgeRegister {
	return &projectKnowledgeRegister{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's knowledge register as it was published.
func (svc *projectKnowledgeRegister) guard(ctx context.Context, res *types.ProjectKnowledgeRegister) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate resolves the owning tenant from the project and checks the
// owner and the bound knowledge base; an entry is filled in over several
// sittings, so nothing else is required.
func (svc *projectKnowledgeRegister) beforeCreate(ctx context.Context, new *types.ProjectKnowledgeRegister) error {
	if new.ProjectID == 0 {
		return ProjectKnowledgeRegisterErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	if err = svc.checkOwner(ctx, p, new.OwnerID); err != nil {
		return err
	}
	if err = svc.checkKnowledgeBase(ctx, p, new.KnowledgeBaseID); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate replaces the meta blob wholesale, so an emptied list clears.
// The generated Update copies the plain columns afterwards.
func (svc *projectKnowledgeRegister) beforeUpdate(ctx context.Context, upd, existing *types.ProjectKnowledgeRegister) error {
	ownerMoves := upd.OwnerID != 0 && upd.OwnerID != existing.OwnerID
	kbMoves := upd.KnowledgeBaseID != 0 && upd.KnowledgeBaseID != existing.KnowledgeBaseID
	if ownerMoves || kbMoves {
		p, err := loadProject(ctx, svc.store, existing.ProjectID)
		if err != nil {
			return err
		}

		if ownerMoves {
			if err = svc.checkOwner(ctx, p, upd.OwnerID); err != nil {
				return err
			}
		}
		if kbMoves {
			if err = svc.checkKnowledgeBase(ctx, p, upd.KnowledgeBaseID); err != nil {
				return err
			}
		}
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectKnowledgeRegister) beforeDelete(ctx context.Context, res *types.ProjectKnowledgeRegister) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// checkOwner requires the owner, when set, to be a member of the project
// chain.
func (svc *projectKnowledgeRegister) checkOwner(ctx context.Context, p *types.Project, ownerID uint64) error {
	if ownerID == 0 {
		return nil
	}
	ok, err := isProjectMember(ctx, svc.store, p, ownerID)
	if err != nil {
		return err
	}
	if !ok {
		return ProjectKnowledgeRegisterErrOwnerNotMember()
	}
	return nil
}

// checkKnowledgeBase requires the bound knowledge base, when set, to be one of
// the project's own and not deleted.
func (svc *projectKnowledgeRegister) checkKnowledgeBase(ctx context.Context, p *types.Project, knowledgeBaseID uint64) error {
	if knowledgeBaseID == 0 {
		return nil
	}
	kb, err := store.LookupKnowledgeBaseByID(ctx, svc.store, knowledgeBaseID)
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	if kb == nil || kb.DeletedAt != nil || kb.ProjectID != p.ID {
		return ProjectKnowledgeRegisterErrKnowledgeBaseNotInProject()
	}
	return nil
}

package service

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The resource kinds an AI system may be built from. An entry names one as
// "<kind>/<id>", the form a revision copy repoints.
var projectAiSystemEntryKinds = map[string]bool{
	resourceref.KindComposeModule:        true,
	resourceref.KindComposePage:          true,
	resourceref.KindComposeChart:         true,
	resourceref.KindNgAutomation:         true,
	resourceref.KindAutomationWorkflow:   true,
	resourceref.KindAgent:                true,
	resourceref.KindChatbot:              true,
	resourceref.KindConfiguredConnection: true,
	resourceref.KindKnowledgeBase:        true,
}

// The CRUD method bodies (FindByID, Search, Create, Update, DeleteByID and
// loadProjectAiSystem) are generated in project_ai_system.gen.go from
// system/project_ai_system.cue.
//
// This file owns the struct, access-controller interface, constructor, the
// public service contract, entry (resource member) management and the
// before-create / before-update hooks the generated Create / Update call into.

type (
	projectAiSystemAccessController interface {
		CanCreateProjectAiSystem(ctx context.Context) bool
		CanEditSectionInProject(ctx context.Context, projectID uint64, areas ...string) bool
		CanSearchProjectAiSystems(ctx context.Context) bool
		CanReadProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool
		CanUpdateProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool
		CanDeleteProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool
		CanManageResourcesOnProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool
	}

	ProjectAiSystemService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectAiSystem, error)
		Search(ctx context.Context, f types.ProjectAiSystemFilter) (types.ProjectAiSystemSet, types.ProjectAiSystemFilter, error)
		Create(ctx context.Context, g *types.ProjectAiSystem) (*types.ProjectAiSystem, error)
		Update(ctx context.Context, g *types.ProjectAiSystem) (*types.ProjectAiSystem, error)
		DeleteByID(ctx context.Context, id uint64) error

		MemberList(ctx context.Context, projectAiSystemID uint64) (types.ProjectAiSystemEntrySet, error)
		MemberAdd(ctx context.Context, projectAiSystemID uint64, resourceRef string) error
		MemberRemove(ctx context.Context, projectAiSystemID uint64, resourceRef string) error
	}
)

func ProjectAiSystem() *projectAiSystem {
	return &projectAiSystem{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// beforeCreate validates the handle, resolves the owning tenant from the
// project and enforces handle uniqueness before the generated Create assigns
// the ID / timestamps and persists.
func (svc *projectAiSystem) beforeCreate(ctx context.Context, new *types.ProjectAiSystem) error {
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	if !handle.IsValid(new.Handle) {
		return ProjectAiSystemErrInvalidHandle()
	}

	if new.Meta.Classification != nil {
		new.RiskClass = new.Meta.Classification.RiskClass()
	}
	if !slices.Contains(types.AiSystemRiskClasses, new.RiskClass) {
		return ProjectAiSystemErrInvalidRiskClass()
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	if err = svc.uniqueCheck(ctx, new); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	return nil
}

// guard keeps a non-draft project's AI systems read-only.
// beforeDelete clears the AI system, and the agent it scoped, from the
// version's runtime enforcements, and unlinks it from its risk scenarios.
func (svc *projectAiSystem) beforeDelete(ctx context.Context, res *types.ProjectAiSystem) error {
	err := detachRuntimeEnforcements(ctx, svc.store, res.ProjectID, func(r *types.ProjectRuntimeEnforcement) bool {
		if r.AiSystemID != res.ID {
			return false
		}
		r.AiSystemID, r.ResourceRef = 0, ""
		return true
	})
	if err != nil {
		return err
	}
	return unlinkAiSystem(ctx, svc.store, res.ProjectID, res.ID)
}

func (svc *projectAiSystem) guard(ctx context.Context, res *types.ProjectAiSystem) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeUpdate validates the handle and risk class and takes the meta as
// sent, so an emptied field is cleared; an empty handle keeps the stored one.
// The generated Update has already loaded `existing`, run the guard, the
// access check and the stale-data guard, and assigns the risk class after.
func (svc *projectAiSystem) beforeUpdate(ctx context.Context, upd, existing *types.ProjectAiSystem) error {
	if upd.Handle != "" && !handle.IsValid(upd.Handle) {
		return ProjectAiSystemErrInvalidHandle()
	}

	if upd.Handle != "" && upd.Handle != existing.Handle {
		if err := svc.uniqueCheck(ctx, &types.ProjectAiSystem{ID: upd.ID, ProjectID: existing.ProjectID, Handle: upd.Handle}); err != nil {
			return err
		}
		existing.Handle = upd.Handle
	}

	// Answers decide the risk class; one sent alongside them is ignored.
	if upd.Meta.Classification != nil {
		upd.RiskClass = upd.Meta.Classification.RiskClass()
	}
	if !slices.Contains(types.AiSystemRiskClasses, upd.RiskClass) {
		return ProjectAiSystemErrInvalidRiskClass()
	}

	existing.Meta = upd.Meta

	return nil
}

// --- entries (resource members) ---

func (svc *projectAiSystem) onMemberList(ctx context.Context, _ *projectAiSystemActionProps, projectAiSystemID uint64) (set types.ProjectAiSystemEntrySet, err error) {
	g, err := loadProjectAiSystem(ctx, svc.store, projectAiSystemID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanReadProjectAiSystem(ctx, g) {
		return nil, ProjectAiSystemErrNotAllowedToRead()
	}

	set, _, err = store.SearchProjectAiSystemEntrys(ctx, svc.store, types.ProjectAiSystemEntryFilter{
		ProjectAiSystemID: projectAiSystemID,
	})
	return set, err
}

func (svc *projectAiSystem) onMemberAdd(ctx context.Context, aProps *projectAiSystemActionProps, projectAiSystemID uint64, resourceRef string) error {
	g, err := loadProjectAiSystem(ctx, svc.store, projectAiSystemID)
	if err != nil {
		return err
	}
	aProps.setProjectAiSystem(g)

	if err = guardProjectWritable(ctx, svc.store, g.ProjectID); err != nil {
		return err
	}

	if !svc.ac.CanManageResourcesOnProjectAiSystem(ctx, g) {
		return ProjectAiSystemErrNotAllowedToManageResources()
	}

	if err = svc.checkEntryRef(ctx, g, resourceRef); err != nil {
		return err
	}

	if existing, e := store.LookupProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx, svc.store, projectAiSystemID, resourceRef); e == nil && existing != nil {
		return nil
	} else if e != nil && !errors.IsNotFound(e) {
		return e
	}

	return store.CreateProjectAiSystemEntry(ctx, svc.store, &types.ProjectAiSystemEntry{
		ProjectAiSystemID: projectAiSystemID,
		ResourceRef:       resourceRef,
		CreatedAt:         *now(),
	})
}

func (svc *projectAiSystem) onMemberRemove(ctx context.Context, aProps *projectAiSystemActionProps, projectAiSystemID uint64, resourceRef string) error {
	g, err := loadProjectAiSystem(ctx, svc.store, projectAiSystemID)
	if err != nil {
		return err
	}
	aProps.setProjectAiSystem(g)

	if err = guardProjectWritable(ctx, svc.store, g.ProjectID); err != nil {
		return err
	}

	if !svc.ac.CanManageResourcesOnProjectAiSystem(ctx, g) {
		return ProjectAiSystemErrNotAllowedToManageResources()
	}

	if err = store.DeleteProjectAiSystemEntryByProjectAiSystemIDResourceRef(ctx, svc.store, projectAiSystemID, resourceRef); err != nil {
		return err
	}

	// An enforcement checking the removed agent or chatbot checks nothing.
	return detachRuntimeEnforcements(ctx, svc.store, g.ProjectID, func(r *types.ProjectRuntimeEnforcement) bool {
		if r.AiSystemID != projectAiSystemID || r.ResourceRef != resourceRef {
			return false
		}
		r.ResourceRef = ""
		return true
	})
}

// --- helpers ---

// checkEntryRef accepts "<kind>/<id>" naming a resource of an allowed kind
// that the system's own project holds.
func (svc *projectAiSystem) checkEntryRef(ctx context.Context, g *types.ProjectAiSystem, ref string) error {
	kind, idStr, ok := strings.Cut(ref, "/")
	if !ok || !projectAiSystemEntryKinds[kind] {
		return ProjectAiSystemErrInvalidResourceRef()
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || id == 0 {
		return ProjectAiSystemErrInvalidResourceRef()
	}

	p, err := loadProject(ctx, svc.store, g.ProjectID)
	if err != nil {
		return err
	}

	ctx = scope.SetScopeToContext(ctx, scope.Scope{TenantID: p.TenantID, ProjectID: g.ProjectID})
	sources, err := ProjectGraph(svc.store).loadSources(ctx, g.ProjectID)
	if err != nil {
		return err
	}

	for _, src := range sources {
		if src.ResourceType == kind && src.ID == id {
			return nil
		}
	}

	return ProjectAiSystemErrInvalidResourceRef()
}

func (svc *projectAiSystem) uniqueCheck(ctx context.Context, g *types.ProjectAiSystem) error {
	if g.Handle == "" {
		return nil
	}
	if e, err := store.LookupProjectAiSystemByProjectIDHandle(ctx, svc.store, g.ProjectID, g.Handle); err == nil && e != nil && e.ID != g.ID {
		return ProjectAiSystemErrHandleNotUnique()
	} else if err != nil && !errors.IsNotFound(err) {
		return err
	}
	return nil
}

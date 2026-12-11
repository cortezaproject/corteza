package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/dml"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
)

type (
	projectNamespaceSvc interface {
		CloneFromStoreWithIDs(ctx context.Context, sourceNsID uint64, dup *composeTypes.Namespace) (*composeTypes.Namespace, composeTypes.NamespaceCloneIDs, error)
	}

	// projectNamespaceSourceCloner clones a namespace read from another store
	projectNamespaceSourceCloner interface {
		CloneFromSourceWithIDs(ctx context.Context, src store.Storer, sourceNsID uint64, dup *composeTypes.Namespace) (*composeTypes.Namespace, composeTypes.NamespaceCloneIDs, error)
	}

	// A publish migrates every mapped module, but the modules are not
	// independent: a record link has to be rewritten to the id its target was
	// given in the new namespace, and that id may not exist until a later
	// module imports. The importer therefore hands out a migration that spans
	// all of them -- Run per mapping, Finalize once.
	projectDALImporter interface {
		NewMigration() *dml.Migration
	}

	projectDALConnSvc interface {
		ReplaceConnection(ctx context.Context, conn *dal.ConnectionWrap, isDefault bool) error
		RemoveConnection(ctx context.Context, ID uint64) error
	}

	projectRecordSvc interface {
		Bulk(ctx context.Context, skipFailed bool, oo ...*composeTypes.RecordBulkOperation) ([]composeTypes.RecordBulkOperationResult, error)
		Search(ctx context.Context, f composeTypes.RecordFilter) (composeTypes.RecordSet, composeTypes.RecordFilter, error)
	}
)

func Project() *project {
	return &project{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
		services: &projectServices{
			users:      DefaultUser,
			roles:      DefaultRole,
			userGroups: DefaultAuthClient,
			groups:     DefaultUserGroup,
		},
	}
}

type (
	projectAccessController interface {
		CanCreateProject(ctx context.Context) bool
		CanImportProjects(ctx context.Context) bool
		CanSearchProjects(ctx context.Context) bool
		CanReadProject(ctx context.Context, p *types.Project) bool
		CanUpdateProject(ctx context.Context, p *types.Project) bool
		CanExportProject(ctx context.Context, p *types.Project) bool
		CanDeleteProject(ctx context.Context, p *types.Project) bool
		CanManageMembersOnProject(ctx context.Context, p *types.Project) bool
		CanReviseProject(ctx context.Context, p *types.Project) bool
		CanPublishProject(ctx context.Context, p *types.Project) bool
		CanManageMembersOnRole(ctx context.Context, r *types.Role) bool
		CanEditChainSection(ctx context.Context, projectID uint64, areas ...string) bool
	}

	ProjectService interface {
		FindByID(ctx context.Context, ID uint64) (*types.Project, error)
		FindByHandle(ctx context.Context, handle string) (*types.Project, error)
		Search(ctx context.Context, filter types.ProjectFilter) (types.ProjectSet, types.ProjectFilter, error)

		Create(ctx context.Context, new *types.Project) (*types.Project, error)
		Update(ctx context.Context, upd *types.Project) (*types.Project, error)
		DeleteByID(ctx context.Context, ID uint64) error
		UndeleteByID(ctx context.Context, ID uint64) error

		SearchMembers(ctx context.Context, filter types.ProjectMemberFilter) (types.ProjectMemberSet, types.ProjectMemberFilter, error)
		AddMember(ctx context.Context, m *types.ProjectMember) (*types.ProjectMember, error)
		RemoveMember(ctx context.Context, projectID, userID uint64, role types.ProjectMemberRole) error

		ListRoles(ctx context.Context, projectID uint64) (types.ProjectRoleSet, error)
		UpdateRole(ctx context.Context, projectID uint64, role types.ProjectMemberRole, matrix types.ProjectRoleMatrix) (*types.ProjectRole, error)
		ResetRole(ctx context.Context, projectID uint64, role types.ProjectMemberRole) (*types.ProjectRole, error)

		CreateRevision(ctx context.Context, projectID uint64) (*types.Project, error)
		DeleteVersion(ctx context.Context, projectID uint64) (*types.Project, error)
		ListRevisions(ctx context.Context, projectID uint64) (types.ProjectSet, error)
		DeploymentPlan(ctx context.Context, projectID uint64) (*types.ProjectDeploymentPlan, error)
		Publish(ctx context.Context, projectID uint64, req types.PublishRequest) (*types.Project, error)
	}
)

// projectServices extends the generated scope/caps struct with project-specific
// dependencies wired at construction time.
type projectServices struct {
	scope     scope.Scope
	caps      scope.Capabilities
	nsSvc     projectNamespaceSvc
	dalSvc    projectDALImporter
	dalConns  projectDALConnSvc
	recordSvc projectRecordSvc

	users      projectUserCreator
	roles      projectRoleMembers
	userGroups projectDefaultUserGroup
	groups     projectGroupMembers

	connectors projectConnectorCatalog
}

func (svc *project) scopeServices(ctx context.Context) *projectServices {
	return &projectServices{
		scope:     scope.GetScopeFromContext(ctx),
		caps:      scope.GetCapabilitiesFromContext(ctx),
		nsSvc:     svc.services.nsSvc,
		dalSvc:    svc.services.dalSvc,
		dalConns:  svc.services.dalConns,
		recordSvc: svc.services.recordSvc,

		users:      svc.services.users,
		roles:      svc.services.roles,
		connectors: svc.services.connectors,
		userGroups: svc.services.userGroups,
		groups:     svc.services.groups,
	}
}

func (svc *project) afterLookup(ctx context.Context, p *types.Project) (*types.Project, error) {
	if err := label.Load(ctx, svc.store, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (svc *project) FindByHandle(ctx context.Context, h string) (p *types.Project, err error) {
	var paProps = &projectActionProps{project: &types.Project{Handle: h}}

	err = func() error {
		if p, err = store.LookupProjectByHandle(ctx, svc.store, h); errors.IsNotFound(err) {
			return ProjectErrNotFound()
		} else if err != nil {
			return err
		}

		paProps.setProject(p)

		if !svc.ac.CanReadProject(ctx, p) {
			return ProjectErrNotAllowedToRead()
		}

		if err = label.Load(ctx, svc.store, p); err != nil {
			return err
		}

		return nil
	}()

	return p, svc.recordAction(ctx, paProps, ProjectActionLookup, err)
}

func (svc *project) onCreate(ctx context.Context, new *types.Project) error {
	if !handle.IsValid(new.Handle) {
		return ProjectErrInvalidHandle()
	}

	// Every project starts as a draft, whatever the client asked for. Create
	// accepted a status, so a project could be born `active` and never touch
	// the publish flow -- no deployment plan, no record migration, and a
	// namespace that was never swapped into place.
	new.Status = types.ProjectStatusDraft
	// A project starts with no sign-offs and the default gate set; both are
	// written by the gate endpoints alone.
	new.Approvals = types.ProjectApprovals{}
	new.Config.Gates = nil
	// cdnjs starts on; the CDN endpoint alone switches it.
	new.Config.CdnjsOff = false
	new.ArchivedAt = nil
	// Never shelved, so there is nothing for an unarchive to restore. Cleared
	// rather than trusted: config arrives from the client wholesale.
	new.Config.RestoreNamespaceOnUnarchive = false
	// Role matrices are written by the role endpoints alone.
	new.Config.Roles = nil
	new.Config.RolesChangedAt = nil
	new.Config.RolesPerVersion = true

	if new.Handle == "" {
		h, err := mintProjectHandle(ctx, svc.store, new.Meta.Short)
		if err != nil {
			return err
		}
		new.Handle = h
	}

	if err := svc.uniqueCheck(ctx, new); err != nil {
		return err
	}

	new.ID = nextID()
	new.CreatedAt = *now()
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()

	if err := stampSummary(&new.Meta, nil, new.CreatedBy); err != nil {
		return err
	}

	// Project-scoped compose resources (modules, pages, charts) live in a
	// namespace created alongside the project, whose slug is the project's
	// handle. The scope refs are stamped explicitly: the request context
	// carries no project scope yet at creation time.
	ns := &composeTypes.Namespace{
		ID:        nextID(),
		TenantID:  new.TenantID,
		ProjectID: new.ID,
		Slug:      new.Handle,
		Name:      new.Meta.Short,
		Enabled:   true,
		CreatedAt: *now(),
	}
	if ns.Name == "" {
		ns.Name = "project-" + strconv.FormatUint(new.ID, 10)
	}
	new.Config.NamespaceID = ns.ID

	var seeded types.RoleSet
	err := store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		// Slug uniqueness only matters when one is actually set; empty
		// slugs are allowed to repeat (partial unique index).
		if ns.Slug != "" {
			if existing, e := store.LookupComposeNamespaceBySlug(ctx, s, ns.Slug); e == nil && existing != nil {
				return ProjectErrHandleNotUnique()
			} else if e != nil && !errors.IsNotFound(e) {
				return e
			}
		}

		if err := store.CreateComposeNamespace(ctx, s, ns); err != nil {
			return err
		}

		if err := store.CreateProject(ctx, s, new); err != nil {
			return err
		}

		var err error
		seeded, err = seedProjectRoles(ctx, s, new)
		return err
	})
	if err != nil {
		return err
	}

	for _, r := range seeded {
		eventbus.Service().Dispatch(ctx, event.RoleAfterCreate(r, r))
	}

	if err := label.Create(ctx, svc.store, new); err != nil {
		return err
	}

	// The creator becomes the project's first owner.
	creator := &types.ProjectMember{
		ID:        nextID(),
		ProjectID: new.ID,
		TenantID:  new.TenantID,
		UserID:    new.CreatedBy,
		Role:      types.ProjectMemberRoleProjectOwner,
		InvitedBy: new.CreatedBy,
		CreatedAt: *now(),
	}
	if creator.UserID != 0 {
		if err := store.CreateProjectMember(ctx, svc.store, creator); err != nil {
			return err
		}
		forgetProjectAccess(new.ID)
	}

	return nil
}

// nameFirstDraft gives a project created without a name the handle, namespace
// slug and namespace name of the name it is first given, while it is still its
// first draft and no revision has borrowed its handle.
func (svc *project) nameFirstDraft(ctx context.Context, upd, res *types.Project) error {
	name := strings.TrimSpace(upd.Meta.Short)
	if strings.TrimSpace(res.Meta.Short) != "" || name == "" ||
		res.Status != types.ProjectStatusDraft || res.ParentRevisionID != 0 || res.Revision > 1 {
		return nil
	}

	h, err := mintProjectHandle(ctx, svc.store, name)
	if err != nil {
		return err
	}
	upd.Handle = h

	if res.Config.NamespaceID == 0 {
		return nil
	}
	ns, err := store.LookupComposeNamespaceByID(ctx, svc.store, res.Config.NamespaceID)
	if errors.IsNotFound(err) {
		return nil
	} else if err != nil {
		return err
	}
	ns.Slug, ns.Name, ns.UpdatedAt = h, name, now()
	return store.UpdateComposeNamespace(ctx, svc.store, ns)
}

// mintProjectHandle derives a handle from a project's name for a project
// created without one: the namespace slug is the project's handle, and a
// namespace with a slug is one an agent or a person can name. It is numbered
// when a project or a namespace already holds it.
func mintProjectHandle(ctx context.Context, s store.Storer, name string) (string, error) {
	base := "project"
	if strings.IndexFunc(strings.ToLower(name), func(c rune) bool { return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') }) >= 0 {
		base = roleHandleSlug(name)
	}
	if base[0] >= '0' && base[0] <= '9' || len(base) < 2 {
		base = "project_" + base
	}

	for n := 1; ; n++ {
		h := base
		if n > 1 {
			h = fmt.Sprintf("%s_%d", base, n)
		}

		if _, err := store.LookupProjectByHandle(ctx, s, h); err == nil {
			continue
		} else if !errors.IsNotFound(err) {
			return "", err
		}

		if _, err := store.LookupComposeNamespaceBySlug(ctx, s, h); err == nil {
			continue
		} else if !errors.IsNotFound(err) {
			return "", err
		}

		return h, nil
	}
}

// defaultProjectRoles are the end-user roles every new project starts with.
// They carry no RBAC rules; a revision gets them by copy, not by seeding.
var defaultProjectRoles = []struct{ suffix, name, description string }{
	{"end_user", "End user", "People who use this project's application."},
}

func seedProjectRoles(ctx context.Context, s store.Storer, p *types.Project) (types.RoleSet, error) {
	out := make(types.RoleSet, 0, len(defaultProjectRoles))
	for _, d := range defaultProjectRoles {
		r := &types.Role{
			ID:        nextID(),
			TenantID:  p.TenantID,
			ProjectID: p.ID,
			Name:      d.name,
			Handle:    projectRoleHandle(p.ID, d.suffix),
			Meta:      &types.RoleMeta{Description: d.description},
			CreatedAt: *now(),
		}
		if err := store.CreateRole(ctx, s, r); err != nil {
			return nil, err
		}
		out = append(out, r)
	}

	return out, nil
}

func (svc *project) beforeUpdate(ctx context.Context, upd, res *types.Project) error {
	// Nothing here needs to defend the status: it is absent from updateFields,
	// so the generated Update copies only Handle/Config/Meta/UpdatedBy from upd
	// onto the STORED record and persists that. Whatever status a client sends
	// is read into upd and then simply never used, which is the point -- a
	// status change means publishing or branching, both of which have their own
	// endpoints and their own permissions.

	// A version's own details change only while it is the draft.
	if res.Status != types.ProjectStatusDraft {
		return ProjectLockedErr(ctx, svc.store, res, "system:project", "system")
	}

	if err := svc.nameFirstDraft(ctx, upd, res); err != nil {
		return err
	}

	if upd.Handle != res.Handle {
		if err := svc.uniqueCheck(ctx, upd); err != nil {
			return err
		}
	}

	// The stored labels, for the update to be compared against: an update that
	// carries labels replaces them, one that carries none leaves them alone.
	if upd.Labels != nil {
		if err := label.Load(ctx, svc.store, res); err != nil {
			return err
		}
	}

	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()

	if err := stampSummary(&upd.Meta, &res.Meta, upd.UpdatedBy); err != nil {
		return err
	}

	// Namespace binding is immutable after creation. The unarchive bookkeeping
	// is the service's own record of what archiving switched off (see
	// setArchived) -- a client that sent one could make an unarchive enable a
	// namespace that was never meant to be on.
	upd.Config.NamespaceID = res.Config.NamespaceID
	upd.Config.RestoreNamespaceOnUnarchive = res.Config.RestoreNamespaceOnUnarchive

	// Role matrices are written by the role endpoints alone.
	upd.Config.Roles = res.Config.Roles
	upd.Config.RolesChangedAt = res.Config.RolesChangedAt
	upd.Config.RolesPerVersion = res.Config.RolesPerVersion

	// The gate set is written by the gates endpoint alone.
	upd.Config.Gates = res.Config.Gates

	// The cdnjs switch is written by the CDN endpoint alone.
	upd.Config.CdnjsOff = res.Config.CdnjsOff

	// Permitted connectors are written by the connector endpoint alone.
	upd.Config.ResourceManagement.Connections = res.Config.ResourceManagement.Connections

	// Permitted AI providers and declared infrastructure are written by their
	// endpoints alone.
	upd.Config.ResourceManagement.AI = res.Config.ResourceManagement.AI
	upd.Config.ResourceManagement.Infra = res.Config.ResourceManagement.Infra

	return nil
}

func (svc *project) onDelete(ctx context.Context, s store.Storer, p *types.Project, _ *projectActionProps) error {
	if !svc.ac.CanDeleteProject(ctx, p) {
		return ProjectErrNotAllowedToDelete()
	}
	if publishRunning(p.RootProjectID()) {
		return ProjectErrPublishRunning()
	}
	defer forgetProjectAccess(p.ID)

	// The whole chain goes, with everything its versions own; the members of
	// its user groups go back to the default group first.
	released, def, err := svc.releaseChainGroups(ctx, s, p.RootProjectID())
	if err != nil {
		return err
	}

	at := now()
	c, err := cascadeChain(ctx, s, p.RootProjectID(), at, nil)
	if err != nil {
		return err
	}
	c.released, c.defaultGroup = released, def

	by := a.GetIdentityFromContext(ctx).Identity()
	for _, v := range c.versions {
		v.DeletedBy = by
		if err = store.UpdateProject(ctx, s, v); err != nil {
			return err
		}
	}

	store.AfterCommit(ctx, func() { afterChainCascade(ctx, c) })
	return nil
}

// DeleteVersion deletes one version of a project: a draft that is not the
// chain's first version, with everything it owns, or the whole project when
// the version is its only one. It returns the version the draft was made
// from, or nil when the project went.
func (svc *project) DeleteVersion(ctx context.Context, projectID uint64) (next *types.Project, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		p, err := loadProject(ctx, s, projectID)
		if err != nil {
			return err
		}
		aProps.setProject(p)

		versions, err := chainVersions(ctx, s, p.RootProjectID())
		if err != nil {
			return err
		}
		if len(versions) <= 1 {
			return svc.onDelete(ctx, s, p, aProps)
		}

		if !svc.ac.CanDeleteProject(ctx, p) {
			return ProjectErrNotAllowedToDelete()
		}
		if p.Status != types.ProjectStatusDraft || p.ID == p.RootProjectID() {
			return ProjectErrVersionNotDeletable()
		}
		if publishRunning(p.RootProjectID()) {
			return ProjectErrPublishRunning()
		}
		defer forgetProjectAccess(p.ID)

		linked, _, err := store.SearchComposeNamespaces(ctx, s, composeTypes.NamespaceFilter{Deleted: filter.StateInclusive})
		if err != nil {
			return err
		}
		var nsIDs []uint64
		for _, ns := range linked {
			if ns.ProjectID == p.ID {
				nsIDs = append(nsIDs, ns.ID)
			}
		}

		var c chainCascade
		at := now()
		if err = cascadeVersion(ctx, s, p, nsIDs, at, nil, &c); err != nil {
			return err
		}
		p.DeletedAt, p.DeletedBy = at, a.GetIdentityFromContext(ctx).Identity()
		if err = store.UpdateProject(ctx, s, p); err != nil {
			return err
		}
		c.versions = types.ProjectSet{p}

		if next, err = store.LookupProjectByID(ctx, s, p.ParentRevisionID); err != nil {
			return err
		}

		store.AfterCommit(ctx, func() { afterChainCascade(ctx, c) })
		return nil
	})

	return next, svc.recordAction(ctx, aProps, ProjectActionDeleteVersion, err)
}

// releaseChainGroups puts the members of the chain's live user groups back in
// the default group, so deleting the groups leaves nobody in a deleted one.
// Restoring the project brings the groups back empty.
func (svc *project) releaseChainGroups(ctx context.Context, s store.Storer, rootID uint64) (moved []uint64, def uint64, err error) {
	gg, _, err := store.SearchUserGroups(ctx, s, types.UserGroupFilter{ProjectID: rootID})
	if err != nil || len(gg) == 0 {
		return nil, 0, err
	}

	if def, err = svc.services.userGroups.DefaultUserGroupID(ctx); err != nil {
		return nil, 0, err
	}

	if def == 0 {
		return nil, 0, ProjectErrNoDefaultUserGroup()
	}

	for _, g := range gg {
		uu, _, err := store.SearchUsers(ctx, s, types.UserFilter{UserGroupID: g.ID})
		if err != nil {
			return nil, 0, err
		}

		for _, u := range uu {
			u.UserGroupID = def
			if err = store.UpdateUser(ctx, s, u); err != nil {
				return nil, 0, err
			}
			moved = append(moved, u.ID)
		}
	}

	return moved, def, nil
}

// setNamespaceDeleted stamps (or clears) DeletedAt on the project's compose
// namespace. A missing namespace is not an error — older projects may predate
// the auto-created namespace.
func (svc *project) setNamespaceDeleted(ctx context.Context, s store.Storer, namespaceID uint64, deletedAt *time.Time) error {
	if namespaceID == 0 {
		return nil
	}

	ns, err := store.LookupComposeNamespaceByID(ctx, s, namespaceID)
	if errors.IsNotFound(err) {
		return nil
	} else if err != nil {
		return err
	}

	ns.DeletedAt = deletedAt
	return store.UpdateComposeNamespace(ctx, s, ns)
}

func (svc *project) onUndelete(ctx context.Context, s store.Storer, p *types.Project, _ *projectActionProps) error {
	if !svc.ac.CanDeleteProject(ctx, p) {
		return ProjectErrNotAllowedToDelete()
	}
	defer forgetProjectAccess(p.ID)

	// The chain comes back with what was deleted with it, and nothing that
	// was deleted before.
	if p.DeletedAt == nil {
		return nil
	}

	c, err := cascadeChain(ctx, s, p.RootProjectID(), nil, p.DeletedAt)
	if err != nil {
		return err
	}

	for _, v := range c.versions {
		v.DeletedBy = 0
		if err = store.UpdateProject(ctx, s, v); err != nil {
			return err
		}
	}

	store.AfterCommit(ctx, func() { afterChainCascade(ctx, c) })
	return nil
}

// Archive takes a project out of service and puts it on the shelf, without
// touching its lifecycle status.
//
// Archiving is deliberately not a status value: a client-writable status is
// what lets a live project be flipped back to "draft" and have its schema
// edited underneath its own records. Keeping the two apart also means status is
// never overwritten, so Unarchive has nothing to guess.
//
// Gated on update rather than delete: shelving is an edit to how the project is
// presented, not a removal, and it is reversible by anyone who could do it.
func (svc *project) Archive(ctx context.Context, projectID uint64) (*types.Project, error) {
	return svc.setArchived(ctx, projectID, now())
}

// Unarchive brings an archived project back into the working set.
func (svc *project) Unarchive(ctx context.Context, projectID uint64) (*types.Project, error) {
	return svc.setArchived(ctx, projectID, nil)
}

func (svc *project) setArchived(ctx context.Context, projectID uint64, at *time.Time) (p *types.Project, err error) {
	var (
		aProps = &projectActionProps{project: &types.Project{ID: projectID}}

		action = ProjectActionArchive
		// Whether the shelf state actually moved. An idempotent no-op below is
		// not an event: logging it would put a second "archived" entry in the
		// audit trail naming a moment when nothing was shelved.
		changed bool
	)

	if at == nil {
		action = ProjectActionUnarchive
	}

	err = func() error {
		if p, err = loadProject(ctx, svc.store, projectID); err != nil {
			return err
		}

		aProps.setProject(p)

		if !svc.ac.CanUpdateProject(ctx, p) {
			return ProjectErrNotAllowedToUpdate()
		}
		if publishRunning(p.RootProjectID()) {
			return ProjectErrPublishRunning()
		}

		// Idempotent on purpose: archiving an archived project is a no-op rather
		// than an error, so a double-click or a retried request cannot fail.
		if (p.ArchivedAt == nil) == (at == nil) {
			return nil
		}
		changed = true

		p.ArchivedAt = at
		p.UpdatedAt = now()
		p.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()

		// A shelved project is out of service, not merely hidden from a listing.
		// Stamping ArchivedAt alone left the compose app enabled and fully
		// reachable, so archiving a live project changed nothing anyone using it
		// could see -- on a compliance product, "we took it down" has to mean the
		// thing is actually down.
		//
		// The two directions are NOT symmetrical, which is what the flag is for:
		// a draft revision's namespace is deliberately disabled from the moment
		// it is branched (see CreateRevision), and a deprecated one is disabled
		// and soft-deleted by the publish that replaced it. Unarchiving may only
		// undo what archiving itself did, or shelving and unshelving a draft
		// would quietly put a half-built revision on the air.
		//
		// Both writes go in one transaction so the flag and the namespace can
		// never disagree about whether there is anything to restore.
		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			if at != nil {
				disabled, e := svc.setNamespaceEnabled(ctx, s, p.Config.NamespaceID, false)
				if e != nil {
					return e
				}
				p.Config.RestoreNamespaceOnUnarchive = disabled
			} else if p.Config.RestoreNamespaceOnUnarchive {
				if _, e := svc.setNamespaceEnabled(ctx, s, p.Config.NamespaceID, true); e != nil {
					return e
				}
				p.Config.RestoreNamespaceOnUnarchive = false
			}

			return store.UpdateProject(ctx, s, p)
		})
	}()

	if err == nil && !changed {
		return p, nil
	}

	if err == nil {
		syncProjectTAQs(ctx, p.ID)
		syncProjectWorkflows(ctx, p.ID)
	}

	return p, svc.recordAction(ctx, aProps, action, err)
}

// setNamespaceEnabled puts the project's compose namespace in or out of
// service, and reports whether it had to change anything — the caller needs to
// know so it can undo exactly this much later.
//
// A missing namespace is not an error, for the same reason setNamespaceDeleted
// tolerates one: older projects predate the auto-created namespace, and a
// project's shelf state must not depend on having one.
func (svc *project) setNamespaceEnabled(ctx context.Context, s store.Storer, namespaceID uint64, enabled bool) (bool, error) {
	if namespaceID == 0 {
		return false, nil
	}

	ns, err := store.LookupComposeNamespaceByID(ctx, s, namespaceID)
	if errors.IsNotFound(err) {
		return false, nil
	} else if err != nil {
		return false, err
	}

	if ns.Enabled == enabled {
		return false, nil
	}

	ns.Enabled = enabled
	ns.UpdatedAt = now()

	return true, store.UpdateComposeNamespace(ctx, s, ns)
}

// --- members ---
//
// Membership is CHAIN-wide, not per revision: every read and write below
// resolves the project it was handed to that project's chain ROOT, so one list
// serves every revision. A member holds one row per role.
//
// The access check still runs against the project as ASKED FOR, not the root:
// permission to read or manage a revision is a question about that revision.

func (svc *project) onSearchMembers(ctx context.Context, aProps *projectActionProps, filter types.ProjectMemberFilter) (set types.ProjectMemberSet, f types.ProjectMemberFilter, err error) {
	var p *types.Project
	if p, err = loadProject(ctx, svc.store, filter.ProjectID); err != nil {
		return
	}

	aProps.setProject(p)

	if !svc.ac.CanReadProject(ctx, p) {
		return set, f, ProjectErrNotAllowedToRead()
	}

	filter.ProjectID = p.RootProjectID()

	return store.SearchProjectMembers(ctx, svc.store, filter)
}

// MembersOf lists the members of each readable project's chain in one query,
// by the chain's root ID.
func (svc *project) MembersOf(ctx context.Context, pp types.ProjectSet) (map[uint64]types.ProjectMemberSet, error) {
	roots := svc.readableRoots(ctx, pp)
	out := make(map[uint64]types.ProjectMemberSet, len(roots))
	if len(roots) == 0 {
		return out, nil
	}

	set, _, err := store.SearchProjectMembers(ctx, svc.store, types.ProjectMemberFilter{ProjectIDs: roots})
	if err != nil {
		return nil, err
	}

	for _, m := range set {
		out[m.ProjectID] = append(out[m.ProjectID], m)
	}

	return out, nil
}

// ChainHeads answers which of the projects head their revision chain: no
// other row names them as its parent.
func (svc *project) ChainHeads(ctx context.Context, pp types.ProjectSet) (map[uint64]bool, error) {
	out := make(map[uint64]bool, len(pp))
	if len(pp) == 0 {
		return out, nil
	}
	ids := make([]string, len(pp))
	for i, p := range pp {
		ids[i] = strconv.FormatUint(p.ID, 10)
	}
	set, _, err := store.SearchProjects(ctx, svc.store, types.ProjectFilter{
		ProjectID: ids,
		HeadsOnly: true,
		Archived:  filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}
	for _, p := range set {
		out[p.ID] = true
	}
	return out, nil
}

// LastActionsOf answers when an action was last logged on each readable
// project's chain, by the chain's root ID.
func (svc *project) LastActionsOf(ctx context.Context, pp types.ProjectSet) (actionlog.LastActions, error) {
	return store.ActionlogLastByResourceProject(ctx, svc.store, svc.readableRoots(ctx, pp))
}

// readableRoots are the distinct chain roots of the projects the caller can read.
func (svc *project) readableRoots(ctx context.Context, pp types.ProjectSet) []uint64 {
	var (
		seen  = make(map[uint64]bool, len(pp))
		roots = make([]uint64, 0, len(pp))
	)

	for _, p := range pp {
		root := p.RootProjectID()
		if seen[root] || !svc.ac.CanReadProject(ctx, p) {
			continue
		}

		seen[root] = true
		roots = append(roots, root)
	}

	return roots
}

// onAddMember gives a user one role on the project; adding a role they
// already hold returns the existing row.
func (svc *project) onAddMember(ctx context.Context, aProps *projectActionProps, m *types.ProjectMember) (res *types.ProjectMember, err error) {
	var p *types.Project
	if p, err = loadProject(ctx, svc.store, m.ProjectID); err != nil {
		return
	}

	aProps.setProject(p)

	if !svc.ac.CanManageMembersOnProject(ctx, p) {
		return nil, ProjectErrNotAllowedToManageMembers()
	}

	if m.UserID == 0 {
		return nil, ProjectErrMemberNotFound()
	}

	if err = assignableRole(m.Role); err != nil {
		return nil, err
	}

	matrix, _ := p.Config.RoleMatrix(m.Role)
	if err = svc.projectRoleCeiling(ctx, p, m.Role, matrix, nil); err != nil {
		return nil, err
	}

	m.ProjectID = p.RootProjectID()

	if existing, e := store.LookupProjectMemberByProjectIDUserIDRole(ctx, svc.store, m.ProjectID, m.UserID, m.Role); e == nil {
		return existing, nil
	} else if !errors.IsNotFound(e) {
		return nil, e
	}

	m.ID = nextID()
	m.TenantID = p.TenantID
	m.CreatedAt = *now()
	m.InvitedBy = a.GetIdentityFromContext(ctx).Identity()

	if err = store.CreateProjectMember(ctx, svc.store, m); err != nil {
		return
	}
	forgetProjectAccess(m.ProjectID)
	aProps.setDiff(memberChange(m.UserID, nil, []any{string(m.Role)}))

	return m, nil
}

// memberChange is the change log's record of a membership change: who, and
// the roles taken away (old) or given (new).
func memberChange(userID uint64, old, new []any) []*revisions.Change {
	return []*revisions.Change{
		{Key: "member", New: []any{strconv.FormatUint(userID, 10)}},
		{Key: "role", Old: old, New: new},
	}
}

// onRemoveMember takes one role from a user, or every role when role is empty.
func (svc *project) onRemoveMember(ctx context.Context, aProps *projectActionProps, projectID, userID uint64, role types.ProjectMemberRole) (err error) {
	var p *types.Project
	if p, err = loadProject(ctx, svc.store, projectID); err != nil {
		return
	}

	aProps.setProject(p)

	if !svc.ac.CanManageMembersOnProject(ctx, p) {
		return ProjectErrNotAllowedToManageMembers()
	}

	var rows types.ProjectMemberSet
	if role != "" {
		if err = assignableRole(role); err != nil {
			return err
		}

		var m *types.ProjectMember
		if m, err = store.LookupProjectMemberByProjectIDUserIDRole(ctx, svc.store, p.RootProjectID(), userID, role); errors.IsNotFound(err) {
			return ProjectErrMemberNotFound()
		} else if err != nil {
			return err
		}
		rows = types.ProjectMemberSet{m}
	} else {
		if rows, err = projectMemberRows(ctx, svc.store, p.RootProjectID(), userID); err != nil {
			return err
		}
		if len(rows) == 0 {
			return ProjectErrMemberNotFound()
		}
	}

	for _, m := range rows {
		matrix, _ := p.Config.RoleMatrix(m.Role)
		if err = svc.projectRoleCeiling(ctx, p, m.Role, matrix, nil); err != nil {
			return err
		}
	}

	taken := make([]any, 0, len(rows))
	for _, m := range rows {
		m.DeletedAt = now()
		if err = store.UpdateProjectMember(ctx, svc.store, m); err != nil {
			return err
		}
		taken = append(taken, string(m.Role))
	}
	forgetProjectAccess(p.RootProjectID())
	aProps.setDiff(memberChange(userID, taken, nil))

	return nil
}

// --- helpers ---

// rootProjectID resolves projectID to the root of its revision chain.
//
// Work items (incidents, tasks, features, privacy items, reviews, backlog
// items) are always WRITTEN against the chain root -- see any of their
// beforeCreate hooks -- so a revision reads like a milestone over one shared
// item pool rather than starting from an empty board. Reads have to normalise
// the same way: rel_project is a real predicate in the store, and the project
// dashboard routes on the chain HEAD, which stops being the root the moment a
// project is revised once. Without this, every panel, report and board on a
// branched project silently returned an empty set while the nav badges (which
// already normalised) showed real counts right next to them.
//
// A zero id stays zero: a filter with no project scope must stay unfiltered.
// An id that fails to load is passed through unchanged, so a filter naming a
// project that does not exist comes back empty rather than erroring -- reads
// are not the place to litigate a bad id.
func rootProjectID(ctx context.Context, s store.Projects, projectID uint64) uint64 {
	if projectID == 0 {
		return 0
	}

	p, err := loadProject(ctx, s, projectID)
	if err != nil || p == nil {
		return projectID
	}

	return p.RootProjectID()
}

func (svc *project) uniqueCheck(ctx context.Context, p *types.Project) error {
	if p.Handle == "" {
		return nil
	}
	if e, err := store.LookupProjectByHandle(ctx, svc.store, p.Handle); err == nil && e != nil && e.ID != p.ID {
		return ProjectErrHandleNotUnique()
	} else if err != nil && !errors.IsNotFound(err) {
		return err
	}
	return nil
}

// validateProjectStatus is gone with the client-supplied status it existed to
// check: create always writes draft, update never writes status at all, and
// every other transition is made by CreateRevision or Publish with a constant.
// Membership in the enum was never the interesting question anyway -- an
// enum-valid "active" on a project that had never been published was exactly
// the bug.

// stampSummary checks the Summary fields of meta and records who changed its
// QMS text and when; `old` is the stored meta, nil on create. The stamp is
// the server's: whatever a client sends for it is replaced.
func stampSummary(meta, old *types.ProjectMeta, by uint64) error {
	if p := meta.Privacy; p != nil && p.GdprRole != "" && !types.IsGdprRole(p.GdprRole) {
		return errors.InvalidData("unknown GDPR role %q", p.GdprRole)
	}

	var was string
	if old != nil {
		was = old.Qms
		meta.QmsUpdatedAt, meta.QmsUpdatedBy = old.QmsUpdatedAt, old.QmsUpdatedBy
	} else {
		meta.QmsUpdatedAt, meta.QmsUpdatedBy = nil, 0
	}

	if meta.Qms != was {
		meta.QmsUpdatedAt, meta.QmsUpdatedBy = now(), by
	}
	return nil
}

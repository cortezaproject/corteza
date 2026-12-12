package service

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/dml"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// SetProjectRevisionDeps wires deps needed for the revision/publish flow.
// Called from app/boot_levels.go after compose services are initialised.
func SetProjectRevisionDeps(
	nsSvc projectNamespaceSvc,
	importer projectDALImporter,
	dalConns projectDALConnSvc,
	recordSvc projectRecordSvc,
) {
	if DefaultProject == nil {
		return
	}
	DefaultProject.services.nsSvc = nsSvc
	DefaultProject.services.dalSvc = importer
	DefaultProject.services.dalConns = dalConns
	DefaultProject.services.recordSvc = recordSvc
}

// CreateRevision clones the project and its namespace into a new draft revision.
//
// ACCESS CONTROL IS EXPLICIT HERE. The whole revision/publish surface is
// hand-written rather than generated CRUD, so it gets none of the generated
// wrapper's checkScope + CanXProject calls (compare project.gen.go) -- until
// 2026-07-30 that meant any authenticated caller could branch or publish any
// project, verified against a user holding no roles at all. Every entry point
// in this file now names the permission it needs.
func (svc *project) CreateRevision(ctx context.Context, projectID uint64) (rev *types.Project, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	if rev, err = svc.createRevision(ctx, projectID); err == nil {
		aProps.setProject(rev)
	}
	return rev, svc.recordAction(ctx, aProps, ProjectActionCreateRevision, err)
}

func (svc *project) createRevision(ctx context.Context, projectID uint64) (rev *types.Project, err error) {
	defer forgetProjectAccess(projectID)

	var parent *types.Project
	if parent, err = loadProject(ctx, svc.store, projectID); err != nil {
		return
	}

	spec, err := svc.nextRevisionSpec(ctx, parent)
	if err != nil {
		return nil, err
	}
	spec.src, spec.parent = svc.store, parent

	return svc.buildDraft(ctx, spec)
}

// nextRevisionSpec is the identity the next draft version of parent's chain
// takes, once parent may be revised and its chain holds no draft.
func (svc *project) nextRevisionSpec(ctx context.Context, parent *types.Project) (spec draftSpec, err error) {
	if !svc.ac.CanReviseProject(ctx, parent) {
		return spec, ProjectErrNotAllowedToRevise()
	}

	if parent.Status != types.ProjectStatusActive {
		return spec, fmt.Errorf("can only revise active projects")
	}

	// One draft per chain at a time.
	//
	// This gate used to match EVERY row in the chain: it passed Status here,
	// but project.cue's filter did not list status in byValue, so the store
	// emitted no predicate for it and silently answered a different question.
	// After the first publish the chain always holds at least the active
	// revision, so every later branch was refused with "a draft revision
	// already exists" -- against a draft that did not exist. Combined with the
	// read-only guard on non-draft projects, that made a published project
	// permanently unchangeable. Deleted rows are excluded by the filter's
	// default, so discarding a draft frees the chain again.
	rootID := parent.RootProjectID()
	existing, _, err := store.SearchProjects(ctx, svc.store, types.ProjectFilter{
		RootProjectID: rootID,
		Status:        types.ProjectStatusDraft,
		// A shelved draft is still a draft. The filter excludes archived rows
		// by default -- that default is for listings -- so without this,
		// archiving a draft would slip it past this gate and leave a chain with
		// two of them.
		Archived: filter.StateInclusive,
	})
	if err != nil {
		return spec, err
	}
	if len(existing) > 0 {
		return spec, errors.DuplicateData("a draft revision already exists for this project")
	}

	// Load the parent's namespace so we can clone it.
	oldNs, err := store.LookupComposeNamespaceByID(ctx, svc.store, parent.Config.NamespaceID)
	if err != nil {
		return spec, fmt.Errorf("load namespace for project: %w", err)
	}

	// Identity is the ROOT's, not the branched-from revision's -- see chainRoot.
	root, err := chainRoot(ctx, svc.store, parent)
	if err != nil {
		return spec, fmt.Errorf("load chain root for revision identity: %w", err)
	}

	newRevision := parent.Revision + 1
	revSuffix := "-rev" + strconv.Itoa(newRevision)
	// Root-derived fallback for an empty prefix. Projects are routinely created
	// without a handle or slug (the create flow only collects name and
	// description), and both of these are unique — so without this, EVERY
	// project's first revision would want the same "-rev1" and only one project
	// in the whole system could ever be revised.
	rootFallback := "rev-" + strconv.FormatUint(rootID, 10) + revSuffix

	// Handle and slug are the same string on a draft: both name the same thing
	// (this revision of this project) and both are unique, so both are derived
	// from the root the same way. The slug the draft's namespace carries here is
	// temporary anyway -- publishing hands it the root's own slug.
	revHandle, revSlug := root.Handle+revSuffix, root.Handle+revSuffix
	// Envoy requires a non-empty slug for clone.
	if root.Handle == "" {
		revHandle, revSlug = rootFallback, rootFallback
	}

	return draftSpec{
		namespaceName:    namespaceBaseName(oldNs.Name) + " (revision " + strconv.Itoa(newRevision) + ")",
		slug:             revSlug,
		handle:           revHandle,
		rootID:           rootID,
		parentRevisionID: parent.ID,
		revision:         newRevision,
	}, nil
}

// draftSpec describes a draft built as a copy of a project version: where
// that version is read from, and the identity the draft takes.
type draftSpec struct {
	// The store holding the copied version, and the version itself
	src    store.Storer
	parent *types.Project

	namespaceName, slug, handle string

	// The draft's place in a chain; all zero for a project of its own
	rootID, parentRevisionID uint64
	revision                 int
}

// buildDraft copies spec.parent, read from spec.src, into a new draft in the
// service's store: its namespace, then everything scoped by project.
func (svc *project) buildDraft(ctx context.Context, spec draftSpec) (rev *types.Project, err error) {
	parent := spec.parent

	if svc.services.nsSvc == nil {
		return nil, fmt.Errorf("project revision deps not initialised (nsSvc)")
	}

	// Allocated up front (rather than inside the *types.Project literal below)
	// so the cloned namespace can be repointed at the new draft revision's own
	// ID right after cloning -- see the comment below.
	revID := nextID()

	dup := &composeTypes.Namespace{
		TenantID: parent.TenantID,
		Name:     spec.namespaceName,
		Slug:     spec.slug,
	}
	copyCtx := actionlog.RequestOriginToContext(ctx, actionlog.RequestOrigin_ProjectCopy)

	var (
		clonedNs  *composeTypes.Namespace
		clonedIDs composeTypes.NamespaceCloneIDs
	)
	if spec.src == svc.store {
		clonedNs, clonedIDs, err = svc.services.nsSvc.CloneFromStoreWithIDs(copyCtx, parent.Config.NamespaceID, dup)
	} else if from, ok := svc.services.nsSvc.(projectNamespaceSourceCloner); ok {
		clonedNs, clonedIDs, err = from.CloneFromSourceWithIDs(copyCtx, spec.src, parent.Config.NamespaceID, dup)
	} else {
		err = fmt.Errorf("namespace service cannot clone from another store")
	}
	if err != nil {
		return nil, fmt.Errorf("clone namespace for revision: %w", err)
	}

	// CloneFromStore's namespace.envoyRun (compose/service/namespace.go) only
	// ever applies dup's Name and Slug to the clone: it decodes the source
	// namespace resource wholesale and overwrites just those two fields, so
	// ProjectID, TenantID and Enabled always come through as the *source's*
	// values, no matter what dup carries -- setting them on dup above (as an
	// earlier version of this fix did) is silently a no-op. Left uncorrected,
	// the draft's namespace would keep the still-Active parent's ProjectID:
	// every compose write is gated by guardNamespaceWritable/
	// guardProjectWritable (compose/service/guard.go), which resolves the
	// *namespace's* ProjectID and rejects writes unless that project is a
	// draft, so every module/page/chart edit against the new revision -- the
	// entire reason a draft revision exists -- would fail with
	// project.errors.locked from the moment it's created. It would also stay
	// Enabled, contrary to the "draft namespaces are inactive" intent. Fix
	// both up explicitly post-clone.
	clonedNs.ProjectID = revID
	clonedNs.Enabled = false
	if err = store.UpdateComposeNamespace(ctx, svc.store, clonedNs); err != nil {
		return nil, fmt.Errorf("repoint cloned namespace to draft revision: %w", err)
	}

	if err = svc.repointClonedResources(ctx, clonedNs.ID, revID); err != nil {
		return nil, fmt.Errorf("repoint cloned resources to draft revision: %w", err)
	}

	rev = &types.Project{
		ID:               revID,
		TenantID:         parent.TenantID,
		ProjectID:        spec.rootID,
		ParentRevisionID: spec.parentRevisionID,
		Revision:         spec.revision,
		Handle:           spec.handle,
		Status:           types.ProjectStatusDraft,
		// A branch inherits the parent's resources and gate set, not its
		// sign-offs: the parent was signed for what IT shipped. Approvals are
		// left at their zero value for that reason.
		Meta:      parent.Meta,
		Config:    parent.Config,
		CreatedAt: *now(),
		CreatedBy: a.GetIdentityFromContext(ctx).Identity(),
	}
	rev.Config.NamespaceID = clonedNs.ID

	if err = store.CreateProject(ctx, svc.store, rev); err != nil {
		return nil, err
	}

	// The namespace clone above carried the compose side (modules, pages,
	// layouts, charts). Everything scoped by project rather than by namespace
	// has to be copied separately -- see project_revision_clone.go for why
	// envoy cannot do it. Runs after CreateProject so the draft row exists to
	// scope the copies to.
	//
	// On failure the draft is torn down again. Without this the half-built
	// revision survives -- the project row, its cloned namespace and whatever
	// resources were copied before the error -- and because the chain allows
	// only ONE draft at a time, every later attempt fails with "a draft
	// revision already exists" against a revision the user never saw created.
	// The compose clone and the copies below do not share a transaction (
	// CloneFromStore opens and commits its own), so this is a compensating
	// delete rather than a rollback.
	if err = svc.cloneProjectResourcesFrom(ctx, spec.src, svc.store, parent, rev, clonedIDs); err != nil {
		svc.discardHalfBuiltRevision(ctx, rev)
		return nil, err
	}

	syncProjectTAQs(ctx, rev.ID)
	syncProjectWorkflows(ctx, rev.ID)
	reloadResourceTranslations(ctx)

	return rev, nil
}

// repointClonedResources moves the compose resources the clone produced onto
// the draft revision.
//
// The envoy clone re-points every child at the NEW namespace but copies
// ProjectID across verbatim -- it only ever rewrites Name and Slug on the
// namespace itself -- so a freshly branched revision held modules, pages and
// charts that still claimed to belong to the parent project. Everything scoped
// by project rather than by namespace then read the draft as empty and the
// parent as doubled: the draft's Build canvas showed nothing, the parent's
// showed every resource twice, and the draft's own deployment plan reported the
// parent's pages and charts as deletions the user had not made. The namespace
// repoint above was written to fix exactly this and reached only one row.
//
// Runs before the project row is even created, so it takes the draft's ID as an
// argument rather than reading it back off a project.
func (svc *project) repointClonedResources(ctx context.Context, namespaceID, projectID uint64) error {
	mm, _, err := store.SearchComposeModules(ctx, svc.store, composeTypes.ModuleFilter{NamespaceID: namespaceID})
	if err != nil {
		return err
	}
	for _, m := range mm {
		m.ProjectID = projectID
		if err = store.UpdateComposeModule(ctx, svc.store, m); err != nil {
			return err
		}
	}

	// Fields carry their own project ref (see createModule), so a module that
	// moved without them would leave its fields pointing at the parent.
	if len(mm) > 0 {
		ff, _, err := store.SearchComposeModuleFields(ctx, svc.store, composeTypes.ModuleFieldFilter{ModuleID: mm.IDs()})
		if err != nil {
			return err
		}
		for _, f := range ff {
			f.ProjectID = projectID
			if err = store.UpdateComposeModuleField(ctx, svc.store, f); err != nil {
				return err
			}
		}
	}

	pp, _, err := store.SearchComposePages(ctx, svc.store, composeTypes.PageFilter{NamespaceID: namespaceID})
	if err != nil {
		return err
	}
	for _, p := range pp {
		p.ProjectID = projectID
		if err = store.UpdateComposePage(ctx, svc.store, p); err != nil {
			return err
		}
	}

	ll, _, err := store.SearchComposePageLayouts(ctx, svc.store, composeTypes.PageLayoutFilter{NamespaceID: namespaceID})
	if err != nil {
		return err
	}
	for _, l := range ll {
		l.ProjectID = projectID
		if err = store.UpdateComposePageLayout(ctx, svc.store, l); err != nil {
			return err
		}
	}

	cc, _, err := store.SearchComposeCharts(ctx, svc.store, composeTypes.ChartFilter{NamespaceID: namespaceID})
	if err != nil {
		return err
	}
	for _, c := range cc {
		c.ProjectID = projectID
		if err = store.UpdateComposeChart(ctx, svc.store, c); err != nil {
			return err
		}
	}

	return nil
}

// discardHalfBuiltRevision removes a draft revision whose creation failed part
// way through, so the chain is left free for another attempt.
//
// Best-effort by design: it runs while another error is already on its way up,
// and that error is the one worth reporting. A failure to clean up is logged
// rather than returned, since replacing the real cause with a cleanup error
// would hide why the revision failed in the first place.
func (svc *project) discardHalfBuiltRevision(ctx context.Context, rev *types.Project) {
	if rev == nil || rev.ID == 0 {
		return
	}

	if err := svc.setNamespaceDeleted(ctx, svc.store, rev.Config.NamespaceID, now()); err != nil && DefaultLogger != nil {
		DefaultLogger.Warn(
			"could not discard the namespace of a half-built revision",
			zap.Uint64("namespaceID", rev.Config.NamespaceID),
			zap.Error(err),
		)
	}

	if err := store.DeleteProjectByID(ctx, svc.store, rev.ID); err != nil && DefaultLogger != nil {
		DefaultLogger.Warn(
			"could not discard a half-built revision",
			zap.Uint64("projectID", rev.ID),
			zap.Error(err),
		)
	}
}

// chainRoot resolves the project that owns a chain's identity.
//
// A revision chain is ONE project as far as names go: the handle a user gave it
// and the slug its deployed app is reachable at belong to the root row, and
// every revision after it is only a version of that. Deriving either from the
// row being branched from (CreateRevision) or published over (Publish) made
// both drift on every publish -- a third revision was handled
// "myproj-rev1-rev2-rev3", growing without bound against a 64-char column, and
// the live namespace slug moved from "myproj" to "myproj-rev1" to
// "myproj-rev1-rev2", so the URL of a published app changed every time it was
// republished and "myproj" kept resolving to the deprecated row.
//
// The root of a root is itself, so this is a free no-op on a first revision.
func chainRoot(ctx context.Context, s store.Projects, p *types.Project) (*types.Project, error) {
	if p.RootProjectID() == p.ID {
		return p, nil
	}

	return loadProject(ctx, s, p.RootProjectID())
}

// chainVersions are the chain's live (not deleted) versions, the root
// included, archived ones too.
func chainVersions(ctx context.Context, s store.Projects, rootID uint64) (types.ProjectSet, error) {
	set, _, err := store.SearchProjects(ctx, s, types.ProjectFilter{
		RootProjectID: rootID,
		Archived:      filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}

	root, err := store.LookupProjectByID(ctx, s, rootID)
	if errors.IsNotFound(err) {
		return set, nil
	}
	if err != nil {
		return nil, err
	}

	if root.DeletedAt == nil && set.FindByID(root.ID) == nil {
		set = append(types.ProjectSet{root}, set...)
	}

	return set, nil
}

// revisionInChain reports whether revisionID (if non-zero) names a project
// row belonging to the same revision chain as rootProjectID — i.e. its own
// chain root matches. Zero revisionID is always valid: work items are
// deliberately allowed to be unassigned. A non-zero revisionID that fails to
// load is surfaced as-is (loadProject's not-found/invalid-ID error); a
// revision that loads fine but belongs to a different chain reports ok=false
// so the caller can reject it with its own resource-specific error.
func revisionInChain(ctx context.Context, s store.Storer, rootProjectID, revisionID uint64) (ok bool, err error) {
	if revisionID == 0 {
		return true, nil
	}

	rev, err := loadProject(ctx, s, revisionID)
	if err != nil {
		return false, err
	}

	return rev.RootProjectID() == rootProjectID, nil
}

// ListRevisions returns all projects in the same revision chain, sorted by revision number.
func (svc *project) ListRevisions(ctx context.Context, projectID uint64) (types.ProjectSet, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	// Read on the project the caller named. The chain is one resource as far
	// as permissions go -- every row in it is a version of the same thing.
	if !svc.ac.CanReadProject(ctx, p) {
		return nil, ProjectErrNotAllowedToRead()
	}

	rootID := p.RootProjectID()
	// Deliberately unsorted at the store: `revision` is not declared sortable
	// in project.cue, so asking the store to order by it fails outright with
	// "invalid column name: revision" — which took the whole endpoint down, and
	// with it the UI's revision switcher. A chain is a handful of rows, so we
	// sort in Go below, after the root has been folded in (it has to be sorted
	// after that anyway: the root is fetched separately and would otherwise
	// just be prepended regardless of its revision number).
	set, _, err := store.SearchProjects(ctx, svc.store, types.ProjectFilter{
		RootProjectID: rootID,
		// The chain is the chain: a shelved revision is still part of the
		// history the switcher shows, and dropping it here would silently
		// renumber what the user sees.
		Archived: filter.StateInclusive,
	})
	if err != nil {
		return nil, err
	}

	// Also include the root project itself (its RootProjectID == 0, not rootID).
	root, rootErr := store.LookupProjectByID(ctx, svc.store, rootID)
	if rootErr == nil && root != nil {
		// Prepend root if not already in set.
		found := false
		for _, s := range set {
			if s.ID == root.ID {
				found = true
				break
			}
		}
		if !found {
			set = append(types.ProjectSet{root}, set...)
		}
	}

	// Oldest revision first — the order the switcher and any chain UI expect.
	sort.SliceStable(set, func(i, j int) bool { return set[i].Revision < set[j].Revision })

	return set, nil
}

// DeploymentPlan diffs the draft project against its parent and returns the
// deployment plan (changes + risk classification + suggested mappings).
func (svc *project) DeploymentPlan(ctx context.Context, projectID uint64) (*types.ProjectDeploymentPlan, error) {
	draft, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	// A plan is a read: it enumerates what the revision holds and what
	// publishing it would change. Gating it on publish rights would keep a
	// reviewer from seeing what they are being asked to approve.
	if !svc.ac.CanReadProject(ctx, draft) {
		return nil, ProjectErrNotAllowedToRead()
	}

	if draft.Status != types.ProjectStatusDraft {
		return nil, fmt.Errorf("deployment plan only available for draft projects")
	}
	// A first revision has nothing to diff against and nothing to migrate. That
	// is an empty plan, not an error — the publish flow asks for the plan before
	// it knows whether a parent exists, and an error would read as a failure.
	if draft.ParentRevisionID == 0 {
		return &types.ProjectDeploymentPlan{Risk: types.ProjectChangeRiskSafe}, nil
	}

	parent, err := loadProject(ctx, svc.store, draft.ParentRevisionID)
	if err != nil {
		return nil, err
	}

	return svc.computeDeploymentPlan(ctx, parent, draft)
}

// Publish migrates records from the parent namespace to the draft, flips statuses,
// and soft-deletes the old namespace. The request must carry confirm=true.
//
// TWO independent checks stand in front of it, and they answer different
// questions: every approval gate on the revision must be SIGNED (see
// project_gate.go) and the caller must hold project.publish (they are allowed
// to ship it). Neither implies the other, which is exactly
// why an executive authority who approves nothing else and a release engineer
// who reviews nothing can both exist.
func (svc *project) Publish(ctx context.Context, projectID uint64, req types.PublishRequest) (p *types.Project, err error) {
	aProps := &projectActionProps{project: &types.Project{ID: projectID}}
	if p, err = svc.publish(ctx, projectID, req); err == nil {
		aProps.setProject(p)
	}
	return p, svc.recordAction(ctx, aProps, ProjectActionPublish, err)
}

func (svc *project) publish(ctx context.Context, projectID uint64, req types.PublishRequest) (*types.Project, error) {
	if !req.Confirm {
		return nil, fmt.Errorf("publish requires confirm=true")
	}
	defer forgetProjectAccess(projectID)

	draft, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanPublishProject(ctx, draft) {
		return nil, ProjectErrNotAllowedToPublish()
	}

	rootID := draft.RootProjectID()
	if !beginPublish(rootID) {
		return nil, ProjectErrPublishRunning()
	}
	defer endPublish(rootID)

	// Read again under the claim: a publish that finished meanwhile changed it.
	if draft, err = loadProject(ctx, svc.store, projectID); err != nil {
		return nil, err
	}

	// loadProject returns deleted rows by design (see project.cue's lookup),
	// and deleting a project soft-deletes its namespace with it. Publishing a
	// discarded draft therefore swapped a deleted namespace into place and
	// soft-deleted the live one: the project vanished from every listing, the
	// app 404'd, and the chain was left showing only a deprecated parent whose
	// namespace was already gone.
	if draft.DeletedAt != nil {
		return nil, fmt.Errorf("cannot publish a deleted revision; restore it first")
	}

	if draft.Status != types.ProjectStatusDraft {
		return nil, fmt.Errorf("only draft projects can be published")
	}

	// The approval gates. A first publish is included on purpose: it puts a
	// brand new AI system in front of real users, so if anything needs
	// sign-off it is that one. Each gate's standing is recomputed against the
	// draft as it is now, so a signature on something that has since changed
	// does not count.
	gates, err := svc.gateView(ctx, draft)
	if err != nil {
		return nil, err
	}
	if !gates.Ready {
		return nil, ProjectErrGatesUnsigned()
	}

	// First publish: a project with no parent revision has no prior namespace to
	// migrate from — its namespace is already the live one. Publishing simply
	// promotes the draft to active; no record migration, no namespace swap.
	if draft.ParentRevisionID == 0 {
		var cleared types.ProjectRequestSet
		err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (e error) {
			if e = requireUnpublishedDraft(ctx, s, draft.ID); e != nil {
				return e
			}
			draft.Status = types.ProjectStatusActive
			draft.UpdatedAt = now()
			draft.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
			if e = store.UpdateProject(ctx, s, draft); e != nil {
				return e
			}
			cleared, e = clearTestProjectRequests(ctx, s, draft.RootProjectID(), draft.ID)
			return e
		})
		if err != nil {
			return nil, err
		}
		logRequestTestClear(ctx, cleared, draft)
		return draft, nil
	}

	parent, err := loadProject(ctx, svc.store, draft.ParentRevisionID)
	if err != nil {
		return nil, err
	}

	// The parent is where the records come from. Publishing against a deleted
	// one would migrate nothing from a namespace that is already gone and call
	// it a success.
	if parent.DeletedAt != nil {
		return nil, fmt.Errorf("cannot publish over a deleted revision; restore %s first", parent.Handle)
	}

	// The slug the app goes live at is the ROOT's, not the outgoing revision's
	// -- see chainRoot. Loaded before the transaction: it is a read, and the
	// transaction below should hold nothing but the swap.
	root, err := chainRoot(ctx, svc.store, draft)
	if err != nil {
		return nil, fmt.Errorf("load chain root for the live slug: %w", err)
	}

	oldNs, err := store.LookupComposeNamespaceByID(ctx, svc.store, parent.Config.NamespaceID)
	if err != nil {
		return nil, fmt.Errorf("load old namespace: %w", err)
	}
	newNs, err := store.LookupComposeNamespaceByID(ctx, svc.store, draft.Config.NamespaceID)
	if err != nil {
		return nil, fmt.Errorf("load new namespace: %w", err)
	}

	mappings, err := svc.resolveMappings(ctx, parent, draft, req)
	if err != nil {
		return nil, err
	}

	// The copied records are logged as a copy, not as activity on the version.
	copyCtx := actionlog.RequestOriginToContext(ctx, actionlog.RequestOrigin_ProjectCopy)
	if err = svc.migrateRecords(copyCtx, oldNs, newNs, mappings); err != nil {
		return nil, err
	}

	// The slug the draft's namespace carries until the swap below.
	draftSlug := newNs.Slug

	// Flip statuses and namespaces in a single transaction.
	var carried, cleared types.ProjectRequestSet
	err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
		if e := requireUnpublishedDraft(ctx, s, draft.ID); e != nil {
			return e
		}

		// Rename old namespace to mark it as a deprecated revision. This is the
		// first half of a two-step that must stay a two-step: the canonical slug
		// is unique, so it has to be vacated here before the incoming namespace
		// can take it below.
		//
		// The timestamp alone is NOT a sufficient disambiguator: a project
		// created without a handle has an empty namespace slug (and newNs.Slug
		// below sets it back to that same empty root handle on every publish),
		// so two such projects publishing within the same second would both want
		// "-deprecated-<ts>" and collide on the slug's unique index. Prefixing
		// the project id makes it unique per project, the same fallback shape
		// CreateRevision uses for an empty handle/slug.
		oldNs.Slug = fmt.Sprintf("%s-deprecated-%d-%d", oldNs.Slug, draft.RootProjectID(), time.Now().Unix())
		oldNs.Enabled = false
		if e := store.UpdateComposeNamespace(ctx, s, oldNs); e != nil {
			return e
		}
		// Soft-delete old namespace (cascades to resources).
		if e := svc.setNamespaceDeleted(ctx, s, oldNs.ID, now()); e != nil {
			return e
		}

		// The incoming namespace takes the canonical slug the outgoing one just
		// vacated: the ROOT's handle, every time, so a published app's URL is
		// fixed for the life of the chain. Taking it from the outgoing revision
		// instead handed each publish the PREVIOUS publish's suffixed slug, and
		// the URL a customer had bookmarked moved on every release.
		newNs.Slug = root.Handle
		newNs.Name = namespaceBaseName(newNs.Name)
		newNs.Enabled = true
		if e := store.UpdateComposeNamespace(ctx, s, newNs); e != nil {
			return e
		}

		if e := clearOptionMoves(ctx, s, newNs.ID); e != nil {
			return e
		}

		// The draft's TAQs and workflow triggers follow their namespace to the
		// live slug.
		if e := retargetTAQNamespaceSlug(ctx, s, draft.ID, draftSlug, newNs.Slug); e != nil {
			return e
		}
		if e := retargetWorkflowNamespaceSlug(ctx, s, draft.ID, draftSlug, newNs.Slug); e != nil {
			return e
		}

		if e := svc.swapApplications(ctx, s, parent, draft, newNs); e != nil {
			return e
		}

		// Hand the public embed ids over to the revision going live -- the same
		// swap the namespace slug just went through, for the same reason.
		if e := svc.swapChatbotWidgetKeys(ctx, s, parent, draft); e != nil {
			return e
		}

		// Deprecate old project, activate new one.
		parent.Status = types.ProjectStatusDeprecated
		parent.UpdatedAt = now()
		parent.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		if e := store.UpdateProject(ctx, s, parent); e != nil {
			return e
		}

		draft.Status = types.ProjectStatusActive
		draft.UpdatedAt = now()
		draft.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		draft.Config.NamespaceID = newNs.ID
		if e := store.UpdateProject(ctx, s, draft); e != nil {
			return e
		}

		// The open Manage requests move on with the live version; completed
		// ones stay on the archived one. The draft's test requests go.
		var e error
		if carried, e = carryOverProjectRequests(ctx, s, root.ID, parent.ID, draft.ID); e != nil {
			return e
		}
		if cleared, e = clearTestProjectRequests(ctx, s, root.ID, draft.ID); e != nil {
			return e
		}

		// The chain's auth clients name the end-user roles of the live version.
		return repointAuthClientRoles(ctx, s, root.ID, parent.ID, draft.ID)
	})
	if err != nil {
		return nil, err
	}
	logRequestCarryOver(ctx, carried, draft)
	logRequestTestClear(ctx, cleared, draft)

	syncProjectTAQs(ctx, parent.ID, draft.ID)
	syncProjectWorkflows(ctx, parent.ID, draft.ID)
	revokeRetiredRoleTokens(ctx, svc.store, parent.ID)

	return draft, nil
}

// publishing is the chains, by root project, that a publish is running on in
// this process.
var publishing = struct {
	sync.Mutex
	roots map[uint64]bool
}{roots: map[uint64]bool{}}

// beginPublish claims the chain for one publish; false while another runs.
func beginPublish(rootID uint64) bool {
	publishing.Lock()
	defer publishing.Unlock()
	if publishing.roots[rootID] {
		return false
	}
	publishing.roots[rootID] = true
	return true
}

func endPublish(rootID uint64) {
	publishing.Lock()
	defer publishing.Unlock()
	delete(publishing.roots, rootID)
}

// publishRunning reports whether a publish of the chain is running.
func publishRunning(rootID uint64) bool {
	publishing.Lock()
	defer publishing.Unlock()
	return publishing.roots[rootID]
}

// requireUnpublishedDraft refuses a version that is no longer a draft or has
// been deleted, as read inside the publish's own transaction.
func requireUnpublishedDraft(ctx context.Context, s store.Storer, id uint64) error {
	cur, err := store.LookupProjectByID(ctx, s, id)
	if err != nil {
		return err
	}
	if cur.DeletedAt != nil {
		return fmt.Errorf("cannot publish a deleted revision; restore it first")
	}
	if cur.Status != types.ProjectStatusDraft {
		return fmt.Errorf("only draft projects can be published")
	}
	return nil
}

// swapChatbotWidgetKeys hands each chatbot's public embed id over to the
// revision going live.
//
// A widget key is what a customer pasted into their own site, and it is unique
// across the whole system on purpose -- one key names one chatbot. That leaves
// the revision copy in an awkward spot: it cannot be created holding the key,
// because the still-live original holds it, so it is created with a fresh
// throwaway one (see cloneProjectChatbots). Publishing is where the handover
// happens, and it is the same two-step the namespace slug just made above: the
// outgoing chatbot's key is suffixed out of the way FIRST, freeing it, and only
// then does the incoming one take it.
//
// Without this, every embed in the wild would break on publish -- pointing at a
// chatbot in a deprecated revision, or at nothing.
//
// Chatbots are matched across revisions by handle, the same identity the publish
// diff uses. A chatbot the revision ADDED has no counterpart and simply keeps
// the key it was created with.
func (svc *project) swapChatbotWidgetKeys(ctx context.Context, s store.Storer, parent, draft *types.Project) error {
	oldCC, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{
		ProjectID: parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return fmt.Errorf("load outgoing revision chatbots: %w", err)
	}
	if len(oldCC) == 0 {
		return nil
	}

	newCC, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{
		ProjectID: draft.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return fmt.Errorf("load incoming revision chatbots: %w", err)
	}

	newByHandle := make(map[string]*types.Chatbot, len(newCC))
	for _, c := range newCC {
		if c.Handle != "" {
			newByHandle[c.Handle] = c
		}
	}

	// One timestamp for the whole swap so the suffixes of a multi-chatbot
	// project read as one event.
	ts := time.Now().Unix()

	for _, old := range oldCC {
		incoming, matched := newByHandle[old.Handle]
		if !matched || old.WidgetKey == "" {
			continue
		}

		key := old.WidgetKey

		// Prefixed with the chain root as well as the timestamp, for the same
		// reason the namespace slug is: two chatbots publishing in the same
		// second would otherwise want the same suffixed key and collide on the
		// unique index.
		old.WidgetKey = fmt.Sprintf("%s-deprecated-%d-%d", key, draft.RootProjectID(), ts)
		old.UpdatedAt = now()
		if err = store.UpdateChatbot(ctx, s, old); err != nil {
			return fmt.Errorf("retire the widget key of chatbot %q: %w", old.Handle, err)
		}

		incoming.WidgetKey = key
		incoming.UpdatedAt = now()
		if err = store.UpdateChatbot(ctx, s, incoming); err != nil {
			return fmt.Errorf("hand the widget key to chatbot %q: %w", incoming.Handle, err)
		}
	}

	return nil
}

// resolveMappings decides what actually gets migrated.
//
// A caller who says nothing gets the server's own plan, not an empty
// migration. Publishing accepted `{"confirm": true}` with no mappings and
// answered 200 while carrying no records at all: the plan had said `risk:
// dangerous, records: 2`, the newly live modules came back empty, and the
// originals survived only inside a renamed, soft-deleted namespace that no
// listing shows. Confirm is an acknowledgement of the plan, so it now means
// the plan.
//
// Per module, the caller wins outright: mapping a module and leaving a field
// out is a decision (the UI offers "starts empty" per field), and second-
// guessing it would quietly re-add data the user chose to drop. Only modules
// the caller never mentioned are filled in.
func (svc *project) resolveMappings(
	ctx context.Context,
	parent, draft *types.Project,
	req types.PublishRequest,
) ([]types.ModuleMapping, error) {
	if req.DiscardRecords {
		return nil, nil
	}

	plan, err := svc.computeDeploymentPlan(ctx, parent, draft)
	if err != nil {
		return nil, fmt.Errorf("compute mappings for publish: %w", err)
	}

	given := make(map[string]bool, len(req.Mappings))
	for _, m := range req.Mappings {
		given[m.Module] = true
	}

	out := append([]types.ModuleMapping(nil), req.Mappings...)
	for _, m := range plan.SuggestedMappings {
		if !given[m.Module] {
			out = append(out, m)
		}
	}

	return out, nil
}

// migrateRecords creates a temporary internal DAL connection backed by the old
// namespace, runs DML imports for each module mapping, then cleans up.
func (svc *project) migrateRecords(
	ctx context.Context,
	oldNs, newNs *composeTypes.Namespace,
	mappings []types.ModuleMapping,
) error {
	if svc.services.dalSvc == nil || svc.services.dalConns == nil || svc.services.recordSvc == nil {
		return fmt.Errorf("project revision deps not initialised (dal)")
	}
	if len(mappings) == 0 {
		return nil
	}

	// Build and register the ephemeral internal DAL connection.
	connID := nextID()
	internalConn := dml.NewInternalConn(oldNs.ID, svc.store, svc.services.recordSvc)
	cw := dal.MakeConnection(connID, internalConn, dal.ConnectionParams{
		Type:   "corteza::dal:connection:internal",
		Params: map[string]any{"namespaceID": oldNs.ID},
	}, dal.ConnectionConfig{})
	if err := svc.services.dalConns.ReplaceConnection(ctx, cw, false); err != nil {
		return fmt.Errorf("register internal dal connection: %w", err)
	}
	defer func() {
		_ = svc.services.dalConns.RemoveConnection(ctx, connID)
	}()

	// Store the ephemeral DmlConnection row so the Importer can find it.
	dbConn := &types.DmlConnection{
		ID:        connID,
		Handle:    "internal-publish-" + strconv.FormatUint(connID, 10),
		Label:     "internal publish",
		CreatedAt: time.Now(),
		Params: types.DmlConnectionParams{
			Type:   dmlInternalConnectionType,
			Params: map[string]any{"namespaceID": oldNs.ID},
		},
	}
	if err := store.CreateDmlConnection(ctx, svc.store, dbConn); err != nil {
		return fmt.Errorf("store ephemeral dml connection: %w", err)
	}
	defer func() {
		_ = store.DeleteDmlConnectionByID(ctx, svc.store, connID)
	}()

	// One migration across every mapping: record links point across modules, so
	// they can only be rewritten once all of them have imported. Finalize is
	// what writes them, together with the provenance the create overwrites.
	mig := svc.services.dalSvc.NewMigration()
	if err := svc.runMigration(ctx, mig, connID, newNs, mappings); err != nil {
		if aerr := mig.Abort(ctx); aerr != nil {
			return fmt.Errorf("%w; removing the records copied so far failed too: %v", err, aerr)
		}
		return err
	}
	return nil
}

// runMigration copies the records of every mapping and writes their links.
func (svc *project) runMigration(
	ctx context.Context,
	mig *dml.Migration,
	connID uint64,
	newNs *composeTypes.Namespace,
	mappings []types.ModuleMapping,
) error {
	for _, m := range mappings {
		// A mapping with nothing to copy from is a module the revision ADDED:
		// diffModules emits one for every new module so the caller sees it in
		// the plan, but there is no source table behind it. Running it anyway
		// failed the whole publish with `source table "x" not found on
		// connection` -- the plan's own suggestions could not be published back.
		if !m.HasSource() {
			continue
		}

		if err := svc.runModuleMapping(ctx, mig, connID, newNs.Slug, m); err != nil {
			return err
		}
	}

	return mig.Finalize(ctx)
}

func (svc *project) runModuleMapping(
	ctx context.Context,
	mig *dml.Migration,
	connID uint64,
	newNsHandle string,
	m types.ModuleMapping,
) error {
	cols := make(types.DmlColumnMapSet, 0, len(m.Fields))
	for _, f := range m.Fields {
		cols = append(cols, &types.DmlColumnMap{
			SourceIdent: f.SourceField,
			FieldName:   f.TargetField,
		})
	}

	mp := &types.DmlMapping{
		ID:              nextID(),
		ConnectionID:    connID,
		NamespaceHandle: newNsHandle,
		SourceIdent:     m.Module,
		ModuleHandle:    m.Module,
		Columns:         cols,
		CreatedAt:       time.Now(),
	}
	if err := store.CreateDmlMapping(ctx, svc.store, mp); err != nil {
		return fmt.Errorf("store dml mapping for module %q: %w", m.Module, err)
	}
	defer func() {
		_ = store.DeleteDmlMappingByID(ctx, svc.store, mp.ID)
	}()

	return mig.Run(ctx, mp.ID)
}

// computeDeploymentPlan diffs a draft revision against its parent: every
// resource kind the project graph enumerates, plus field-level detail and the
// record-migration mapping publish needs for compose modules.
func (svc *project) computeDeploymentPlan(
	ctx context.Context,
	parent, draft *types.Project,
) (*types.ProjectDeploymentPlan, error) {
	plan := &types.ProjectDeploymentPlan{Risk: types.ProjectChangeRiskSafe}

	if err := svc.diffResources(ctx, parent, draft, plan); err != nil {
		return nil, err
	}
	if err := svc.diffModules(ctx, parent, draft, plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// addChange records a change and carries its risk up to the plan.
func addChange(plan *types.ProjectDeploymentPlan, c types.ProjectChange) {
	plan.Changes = append(plan.Changes, c)
	if c.Risk == types.ProjectChangeRiskDangerous {
		plan.Risk = types.ProjectChangeRiskDangerous
	}
}

// resourceDiffSkip lists the kinds diffResources leaves alone: modules are
// diffed field-by-field by diffModules; users are project membership rather
// than something a publish deploys.
var resourceDiffSkip = map[string]bool{
	"module": true,
	"user":   true,
}

// diffResources compares the two revisions across every other kind, reusing the
// enumeration the resource graph is built from so the publish screen and the
// Build canvas can never disagree about what a revision contains.
func (svc *project) diffResources(
	ctx context.Context,
	parent, draft *types.Project,
	plan *types.ProjectDeploymentPlan,
) error {
	g := ProjectGraph(svc.store)

	_, oldSrc, err := g.fetch(ctx, parent.ID)
	if err != nil {
		return fmt.Errorf("load parent revision resources: %w", err)
	}
	_, newSrc, err := g.fetch(ctx, draft.ID)
	if err != nil {
		return fmt.Errorf("load draft revision resources: %w", err)
	}

	for _, c := range diffSources(oldSrc, newSrc) {
		addChange(plan, c)
	}

	return nil
}

// diffSources is the resource diff itself, kept free of the store so it can be
// tested directly.
//
// Identity is kind + handle: IDs are freshly minted by the revision clone, so
// they never match across revisions. A rename therefore reads as a removal plus
// an addition — the honest reading, since the migration cannot tell those apart
// either.
func diffSources(oldSrc, newSrc []*GraphSource) []types.ProjectChange {
	index := func(ss []*GraphSource) map[string]*GraphSource {
		out := make(map[string]*GraphSource, len(ss))
		for _, s := range ss {
			if resourceDiffSkip[s.Kind] {
				continue
			}
			out[diffKey(s)] = s
		}
		return out
	}

	oldByKey, newByKey := index(oldSrc), index(newSrc)

	keys := make([]string, 0, len(oldByKey)+len(newByKey))
	for k := range oldByKey {
		keys = append(keys, k)
	}
	for k := range newByKey {
		if _, both := oldByKey[k]; !both {
			keys = append(keys, k)
		}
	}
	// Map iteration is unordered and a human reads this; fix an order.
	sort.Strings(keys)

	out := make([]types.ProjectChange, 0, len(keys))
	for _, k := range keys {
		o, inOld := oldByKey[k]
		n, inNew := newByKey[k]

		switch {
		case inOld && inNew:
			// On both sides. Whether its innards changed is a question for the
			// resource's own editor, not for a migration plan.
		case inNew:
			out = append(out, types.ProjectChange{
				Op:   types.ProjectChangeOpAdded,
				Kind: n.Kind,
				Name: firstNonEmpty(n.Name, n.Handle),
				Path: k,
				Risk: types.ProjectChangeRiskSafe,
			})
		default:
			// Safe on purpose: dropping a page or an automation costs no
			// records. Only module data is at stake, and diffModules owns that.
			out = append(out, types.ProjectChange{
				Op:   types.ProjectChangeOpRemoved,
				Kind: o.Kind,
				Name: firstNonEmpty(o.Name, o.Handle),
				Path: k,
				Risk: types.ProjectChangeRiskSafe,
			})
		}
	}

	return out
}

// diffKey is the identity one resource is matched on across revisions.
//
// Kind + handle for everything but roles. A project role's handle EMBEDS the
// revision id -- proj_<projectID>_<name>, so a bare handle names one role
// across every project and a copy cannot keep the original (see
// projectRoleHandle) -- which means comparing raw handles would report every
// single role as removed and re-added on a branch that touched none of them.
// The part after the revision id is what actually names the role, so that is
// what is compared.
func diffKey(s *GraphSource) string {
	name := firstNonEmpty(s.Handle, s.Name)

	if s.Kind == "role" {
		if rest, found := strings.CutPrefix(name, "proj_"); found {
			if _, suffix, found := strings.Cut(rest, "_"); found {
				name = suffix
			}
		}
	}

	return s.Kind + "." + name
}

// diffModules compares compose modules between the two namespaces and builds
// the per-module mapping publish migrates records with. Namespace-scoped rather
// than project-scoped because the migration itself runs namespace to namespace.
func (svc *project) diffModules(
	ctx context.Context,
	parent, draft *types.Project,
	plan *types.ProjectDeploymentPlan,
) error {
	oldNsID, newNsID := parent.Config.NamespaceID, draft.Config.NamespaceID

	oldMods, _, err := store.SearchComposeModules(ctx, svc.store, composeTypes.ModuleFilter{NamespaceID: oldNsID})
	if err != nil {
		return fmt.Errorf("load old namespace modules: %w", err)
	}
	newMods, _, err := store.SearchComposeModules(ctx, svc.store, composeTypes.ModuleFilter{NamespaceID: newNsID})
	if err != nil {
		return fmt.Errorf("load new namespace modules: %w", err)
	}

	oldByHandle := make(map[string]*composeTypes.Module, len(oldMods))
	for _, m := range oldMods {
		oldByHandle[m.Handle] = m
	}
	newByHandle := make(map[string]*composeTypes.Module, len(newMods))
	for _, m := range newMods {
		newByHandle[m.Handle] = m
	}

	for _, om := range oldMods {
		if _, kept := newByHandle[om.Handle]; kept {
			continue
		}
		addChange(plan, types.ProjectChange{
			Op:      types.ProjectChangeOpRemoved,
			Kind:    "module",
			Name:    firstNonEmpty(om.Name, om.Handle),
			Path:    "module." + om.Handle,
			Risk:    types.ProjectChangeRiskDangerous,
			Records: svc.moduleRecordCount(ctx, oldNsID, om),
		})
	}

	for _, nm := range newMods {
		om, shared := oldByHandle[nm.Handle]
		if !shared {
			addChange(plan, types.ProjectChange{
				Op:   types.ProjectChangeOpAdded,
				Kind: "module",
				Name: firstNonEmpty(nm.Name, nm.Handle),
				Path: "module." + nm.Handle,
				Risk: types.ProjectChangeRiskSafe,
			})
			// A new module starts empty, so there is nothing to map into it.
			plan.SuggestedMappings = append(plan.SuggestedMappings, types.ModuleMapping{Module: nm.Handle})
			continue
		}

		oldFields, newFields := svc.diffModuleFields(ctx, oldNsID, om, nm, plan)
		plan.SuggestedMappings = append(
			plan.SuggestedMappings,
			buildSuggestedMappingFromFields(nm.Handle, oldFields, newFields),
		)
	}

	return nil
}

// diffModuleFields records what changed between two versions of one module and
// returns both field sets for the mapping builder.
func (svc *project) diffModuleFields(
	ctx context.Context,
	oldNsID uint64,
	om, nm *composeTypes.Module,
	plan *types.ProjectDeploymentPlan,
) (oldFields, newFields composeTypes.ModuleFieldSet) {
	oldFields, _, _ = store.SearchComposeModuleFields(ctx, svc.store, composeTypes.ModuleFieldFilter{ModuleID: []uint64{om.ID}})
	newFields, _, _ = store.SearchComposeModuleFields(ctx, svc.store, composeTypes.ModuleFieldFilter{ModuleID: []uint64{nm.ID}})

	oldByName := make(map[string]*composeTypes.ModuleField, len(oldFields))
	for _, f := range oldFields {
		oldByName[f.Name] = f
	}
	newByName := make(map[string]*composeTypes.ModuleField, len(newFields))
	for _, f := range newFields {
		newByName[f.Name] = f
	}

	// Counted at most once per module, and only if something destructive turns
	// up: the count exists to size a warning, and most revisions never raise one.
	records, counted := uint64(0), false
	atStake := func() uint64 {
		if !counted {
			records, counted = svc.moduleRecordCount(ctx, oldNsID, om), true
		}
		return records
	}

	for _, of := range oldFields {
		if _, kept := newByName[of.Name]; kept {
			continue
		}
		addChange(plan, types.ProjectChange{
			Op:      types.ProjectChangeOpRemoved,
			Kind:    "field",
			Module:  om.Handle,
			Name:    of.Name,
			Path:    "module." + om.Handle + ".field." + of.Name,
			Risk:    types.ProjectChangeRiskDangerous,
			Records: atStake(),
		})
	}

	for _, nf := range newFields {
		of, shared := oldByName[nf.Name]
		if !shared {
			addChange(plan, types.ProjectChange{
				Op:     types.ProjectChangeOpAdded,
				Kind:   "field",
				Module: nm.Handle,
				Name:   nf.Name,
				Path:   "module." + nm.Handle + ".field." + nf.Name,
				Risk:   types.ProjectChangeRiskSafe,
			})
			continue
		}
		if of.Kind != nf.Kind {
			addChange(plan, types.ProjectChange{
				Op:      types.ProjectChangeOpChanged,
				Kind:    "field",
				Module:  nm.Handle,
				Name:    nf.Name,
				Detail:  of.Kind + " → " + nf.Kind,
				Path:    "module." + nm.Handle + ".field." + nf.Name,
				Risk:    types.ProjectChangeRiskDangerous,
				Records: atStake(),
			})
		}
	}

	return
}

// moduleRecordCount is how many records a module holds — what a removed or
// retyped field puts at stake. Best-effort by design: the count only sharpens
// the warning, so a failure returns 0 ("unknown") instead of failing the plan.
func (svc *project) moduleRecordCount(ctx context.Context, nsID uint64, m *composeTypes.Module) uint64 {
	if svc.services.recordSvc == nil || m == nil {
		return 0
	}

	_, f, err := svc.services.recordSvc.Search(ctx, composeTypes.RecordFilter{
		ModuleID:    m.ID,
		NamespaceID: nsID,
		Paging:      filter.Paging{Limit: 1, IncTotal: true},
	})
	if err != nil {
		return 0
	}

	return uint64(f.Total)
}

func buildSuggestedMappingFromFields(
	handle string,
	oldFields, newFields composeTypes.ModuleFieldSet,
) types.ModuleMapping {
	mm := types.ModuleMapping{Module: handle}

	oldByName := make(map[string]*composeTypes.ModuleField)
	for _, f := range oldFields {
		oldByName[f.Name] = f
	}

	for _, nf := range newFields {
		of, exists := oldByName[nf.Name]
		if !exists {
			// New field: default value (empty).
			mm.Fields = append(mm.Fields, types.ModuleFieldMapping{
				TargetField: nf.Name,
				Op:          "default",
				Value:       "",
			})
			continue
		}
		if of.Kind != nf.Kind {
			// Type change: suggest cast.
			mm.Fields = append(mm.Fields, types.ModuleFieldMapping{
				SourceField: of.Name,
				TargetField: nf.Name,
				Op:          "cast",
				OnError:     "null",
			})
		} else {
			// Same type: copy.
			mm.Fields = append(mm.Fields, types.ModuleFieldMapping{
				SourceField: of.Name,
				TargetField: nf.Name,
				Op:          "copy",
			})
		}
	}

	return mm
}

// clearOptionMoves takes the option moves off the namespace's module fields,
// once publish has moved the values they name.
func clearOptionMoves(ctx context.Context, s store.Storer, namespaceID uint64) error {
	mm, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: namespaceID})
	if err != nil || len(mm) == 0 {
		return err
	}

	ids := make([]uint64, len(mm))
	for i, m := range mm {
		ids[i] = m.ID
	}
	ff, _, err := store.SearchComposeModuleFields(ctx, s, composeTypes.ModuleFieldFilter{ModuleID: ids})
	if err != nil {
		return err
	}

	for _, f := range ff {
		if _, has := f.Options[composeTypes.ModuleFieldOptionMoves]; !has {
			continue
		}
		delete(f.Options, composeTypes.ModuleFieldOptionMoves)
		if err = store.UpdateComposeModuleField(ctx, s, f); err != nil {
			return err
		}
	}

	return nil
}

// namespaceBaseName is a namespace's name without the " (revision N)" a branch
// gives its draft: what the project is known by, and what its live version is
// called. Only branching writes that suffix, so cutting at the first one also
// heals a name that compounded.
func namespaceBaseName(name string) string {
	if i := strings.Index(name, " (revision "); i >= 0 {
		return name[:i]
	}
	return name
}

package service

import (
	"context"
	"slices"
	"strings"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	// projectRequest keeps the Manage requests of a revision chain: live ones,
	// raised on its live version, and test ones, raised on its draft. Whoever
	// may edit the section of a request's type, by the matrix of the chain's
	// live version, raises and works it.
	projectRequest struct {
		actionlog     actionlog.Recorder
		store         store.Storer
		ac            projectRequestAccessController
		notifications projectRequestNotifier
		// submissions files the regulatory report a resolved request owes;
		// DefaultProjectSubmission when unset.
		submissions regulatoryReportFiler
		log         *zap.Logger
	}

	regulatoryReportFiler interface {
		FileRegulatoryReport(context.Context, *types.ProjectRequest) (*types.ProjectSubmission, error)
	}

	ProjectRequestService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectRequest, error)
		Search(ctx context.Context, f types.ProjectRequestFilter) (types.ProjectRequestSet, types.ProjectRequestFilter, error)
		Create(ctx context.Context, r *types.ProjectRequest) (*types.ProjectRequest, error)
		Update(ctx context.Context, r *types.ProjectRequest) (*types.ProjectRequest, error)
		DeleteByID(ctx context.Context, id uint64) error
		RootOf(ctx context.Context, projectID uint64) uint64
		Timeline(ctx context.Context, id uint64) (*RequestTimeline, error)
		Assign(ctx context.Context, projectID uint64, ids []uint64, assigneeID uint64, triaged bool) (types.ProjectRequestSet, error)
		People(ctx context.Context, id uint64) (*RequestPeople, error)
		AddPerson(ctx context.Context, id, userID uint64, kind string) (*RequestPeople, error)
		RemovePerson(ctx context.Context, id, userID uint64) (*RequestPeople, error)
		Messages(ctx context.Context, id uint64) (types.ProjectRequestMessageSet, error)
		PostMessage(ctx context.Context, id uint64, body string) (*types.ProjectRequestMessage, error)
		EditMessage(ctx context.Context, id, messageID uint64, body string) (*types.ProjectRequestMessage, error)
	}

	// projectRequestNotifier tells people in-app.
	projectRequestNotifier interface {
		Create(context.Context, *types.Notification) (*types.Notification, error)
	}

	projectRequestAccessController interface {
		CanCreateProjectRequest(context.Context) bool
		CanSearchProjectRequests(context.Context) bool
		CanReadProjectRequest(context.Context, *types.ProjectRequest) bool
		CanUpdateProjectRequest(context.Context, *types.ProjectRequest) bool
		CanDeleteProjectRequest(context.Context, *types.ProjectRequest) bool
		CanEditChainSection(context.Context, uint64, ...string) bool
	}
)

const projectRequestTagsMax = 20

func ProjectRequest() *projectRequest {
	return &projectRequest{
		actionlog:     DefaultActionlog,
		store:         DefaultStore,
		ac:            DefaultAccessControl,
		notifications: DefaultNotification,
		log:           DefaultLogger,
	}
}

func (svc *projectRequest) FindByID(ctx context.Context, ID uint64) (res *types.ProjectRequest, err error) {
	aProps := &projectRequestActionProps{projectRequest: &types.ProjectRequest{ID: ID}}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if res, err = loadProjectRequest(ctx, svc.store, ID); err != nil {
			return err
		}
		aProps.setProjectRequest(res)

		if !svc.ac.CanReadProjectRequest(ctx, res) {
			return ProjectRequestErrNotAllowedToRead()
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectRequestActionLookup, err)
}

// Search lists the requests of the chain f.ProjectID belongs to, whichever of
// its versions it names, or of every project in the caller's tenant when it
// names none. A version is one of a chain's, so it needs the project. Test
// requests are left out unless f.Test asks for them, or f names the chain's
// draft, which holds nothing else.
func (svc *projectRequest) Search(ctx context.Context, f types.ProjectRequestFilter) (set types.ProjectRequestSet, _ types.ProjectRequestFilter, err error) {
	aProps := &projectRequestActionProps{search: &f}

	f.Check = func(res *types.ProjectRequest) (bool, error) {
		res.FillSLA(slaSettings())
		return svc.ac.CanReadProjectRequest(ctx, res), nil
	}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectRequests(ctx) {
			return ProjectRequestErrNotAllowedToSearch()
		}

		if f.VersionID != 0 && f.ProjectID == 0 {
			return ProjectRequestErrMissingProject()
		}
		if t := scope.GetScopeFromContext(ctx).TenantID; t != 0 {
			f.TenantID = t
		}

		f.ProjectID = rootProjectID(ctx, svc.store, f.ProjectID)
		if f.VersionID != 0 || f.RevisionID != 0 {
			vv, err := loadRequestVersions(ctx, svc.store, f.ProjectID)
			if err != nil {
				return err
			}
			// A draft holds test requests only.
			if d := vv.workedOn(true); d != 0 && (f.VersionID == d || f.RevisionID == d) {
				f.Test = filter.StateExclusive
			}
			if f.VersionID != 0 && !vv.filterTagged(&f, f.VersionID) {
				set = types.ProjectRequestSet{}
				return nil
			}
		}
		if none, err := svc.filterByPerson(ctx, &f); err != nil {
			return err
		} else if none {
			set = types.ProjectRequestSet{}
			return nil
		}
		set, f, err = store.SearchProjectRequests(ctx, svc.store, f)
		return err
	}()

	return set, f, svc.recordAction(ctx, aProps, ProjectRequestActionSearch, err)
}

// Create raises a request on the version new.ProjectID names, or on
// new.RevisionID when it is set, and numbers it within its chain, type and
// test flag. Requests are raised on the chain's live version, and as tests on
// its draft.
func (svc *projectRequest) Create(ctx context.Context, new *types.ProjectRequest) (res *types.ProjectRequest, err error) {
	aProps := &projectRequestActionProps{projectRequest: new, new: new}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if new.ProjectID == 0 {
			return ProjectRequestErrMissingProject()
		}
		if _, ok := types.ProjectRequestTypes[new.Type]; !ok {
			return ProjectRequestErrInvalidValue()
		}

		p, err := loadProject(ctx, svc.store, new.ProjectID)
		if err != nil {
			return err
		}
		root := p.RootProjectID()
		if new.RevisionID == 0 {
			new.RevisionID = p.ID
		} else if ok, err := revisionInChain(ctx, svc.store, root, new.RevisionID); err != nil {
			return err
		} else if !ok {
			return ProjectRequestErrRevisionNotInProject()
		}
		new.ProjectID = root

		vv, err := loadRequestVersions(ctx, svc.store, root)
		if err != nil {
			return err
		}
		test, ok := vv.raisesOn(new.RevisionID)
		if !ok {
			return ProjectRequestErrNotCurrentVersion()
		}
		new.Test = test
		if err = svc.checkBacklogParent(ctx, new); err != nil {
			return err
		}

		if !svc.ac.CanCreateProjectRequest(ctx) && !svc.ac.CanEditChainSection(ctx, root, new.Section()) {
			return ProjectRequestErrNotAllowedToCreate()
		}

		normalizeProjectRequest(new)
		new.Classify(nil, slaSettings().Table())
		if new.Status == "" {
			new.Status = types.ProjectRequestStatusNew
		}
		if new.Source == "" {
			new.Source = "portal"
		}
		if err = svc.check(ctx, p, new); err != nil {
			return err
		}
		if new.Resolved() && !regulatoryAnswered(new) {
			return ProjectRequestErrMissingRegulatoryAnswer()
		}
		new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
		if err = svc.insert(ctx, p, new); err != nil {
			return err
		}
		res = new
		return nil
	}()
	if err == nil && res.Resolved() {
		svc.fileRegulatoryReport(ctx, res)
	}
	err = svc.recordAction(ctx, aProps, ProjectRequestActionCreate, err)
	if err == nil {
		svc.adviseFiled(ctx, res)
	}
	return res, err
}

// insert stores a new request of the chain new.ProjectID names, numbered
// within its chain and type, raised by new.CreatedBy.
func (svc *projectRequest) insert(ctx context.Context, p *types.Project, new *types.ProjectRequest) error {
	new.ID = nextID()
	new.TenantID = p.TenantID
	new.LastRevisionID = new.RevisionID
	if new.Queue == "" {
		new.Queue = new.Route()
	}
	new.CreatedAt = *now()
	if new.Resolved() {
		new.ResolvedAt = now()
	}
	new.ApplySLA(nil, new.CreatedAt, slaSettings())

	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if new.RefNo, err = nextProjectRequestRef(ctx, s, new.ProjectID, new.Type, new.Test); err != nil {
			return err
		}
		return store.CreateProjectRequest(ctx, s, new)
	})
}

// Update changes what is worked on a request; its type, version, number and
// the rule that opened it stay as they were raised.
func (svc *projectRequest) Update(ctx context.Context, upd *types.ProjectRequest) (res *types.ProjectRequest, err error) {
	var (
		aProps = &projectRequestActionProps{update: upd}
		old    *types.ProjectRequest
	)

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if res, err = loadProjectRequest(ctx, svc.store, upd.ID); err != nil {
			return err
		}
		old = res.Clone()
		aProps.setProjectRequest(res)

		if !svc.ac.CanUpdateProjectRequest(ctx, res) {
			return ProjectRequestErrNotAllowedToUpdate()
		}
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectRequestErrStaleData()
		}

		vv, err := loadRequestVersions(ctx, svc.store, res.ProjectID)
		if err != nil {
			return err
		}
		if vv.archived(res) {
			return ProjectRequestErrArchived()
		}

		p, err := loadProject(ctx, svc.store, res.RevisionID)
		if err != nil {
			return err
		}

		upd.Type = res.Type
		if upd.Queue == "" {
			upd.Queue = res.Queue
		}
		normalizeProjectRequest(upd)
		upd.Classify(res, slaSettings().Table())
		if err = svc.check(ctx, p, upd); err != nil {
			return err
		}
		if upd.Resolved() && !res.Resolved() && !regulatoryAnswered(upd) {
			return ProjectRequestErrMissingRegulatoryAnswer()
		}
		if upd.Resolved() && !res.Resolved() {
			if blocked, err := svc.blockedByBacklog(ctx, res); err != nil {
				return err
			} else if blocked {
				return ProjectRequestErrOpenBacklogItems()
			}
		}

		switch {
		case upd.Resolved() && !res.Resolved():
			res.ResolvedAt = now()
		case !upd.Resolved():
			res.ResolvedAt = nil
		}

		res.Title = upd.Title
		res.Description = upd.Description
		res.Status = upd.Status
		res.Priority = upd.Priority
		res.Source = upd.Source
		res.Queue = upd.Queue
		res.AssigneeID = upd.AssigneeID
		res.RiskScenarioID = upd.RiskScenarioID
		res.AiSystemID = upd.AiSystemID
		res.DueAt = upd.DueAt
		// A save leaves triage only by saying so; it never returns to it.
		res.Untriaged = res.Untriaged && upd.Untriaged
		// The action that filed it, its repeat firings and whether it blocks
		// its parent are the rule's.
		upd.Meta.ActionID, upd.Meta.Repeats, upd.Meta.LastFiredAt = res.Meta.ActionID, res.Meta.Repeats, res.Meta.LastFiredAt
		upd.Meta.BlocksParent = res.Meta.BlocksParent
		// The advice is the advisor's; a reason sent replaces the one kept.
		upd.Meta.Advice = res.Meta.Advice
		if strings.TrimSpace(upd.Meta.TriageReason) == "" {
			upd.Meta.TriageReason = res.Meta.TriageReason
		}
		upd.Meta.TriageReason = strings.TrimSpace(upd.Meta.TriageReason)
		res.Meta = upd.Meta
		res.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		res.UpdatedAt = now()
		res.ApplySLA(old, *res.UpdatedAt, slaSettings())

		return store.UpdateProjectRequest(ctx, svc.store, res)
	}()
	if err == nil {
		svc.notifyChanged(ctx, old, res)
		svc.takeOffAssignee(ctx, old, res)
		if res.Resolved() && !old.Resolved() {
			svc.fileRegulatoryReport(ctx, res)
		}
	}

	return res, svc.recordAction(ctx, aProps, ProjectRequestActionUpdate, err, old, res)
}

func (svc *projectRequest) DeleteByID(ctx context.Context, ID uint64) (err error) {
	aProps := &projectRequestActionProps{}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		res, err := loadProjectRequest(ctx, svc.store, ID)
		if err != nil {
			return err
		}
		aProps.setProjectRequest(res)

		if !svc.ac.CanDeleteProjectRequest(ctx, res) {
			return ProjectRequestErrNotAllowedToDelete()
		}

		res.DeletedAt = now()
		res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
		return store.UpdateProjectRequest(ctx, svc.store, res)
	}()

	return svc.recordAction(ctx, aProps, ProjectRequestActionDelete, err)
}

// fileRegulatoryReport opens the regulatory report r owes, resolved now. The
// request stays resolved when that fails; the failure is logged.
func (svc *projectRequest) fileRegulatoryReport(ctx context.Context, r *types.ProjectRequest) {
	f := svc.submissions
	if f == nil {
		if DefaultProjectSubmission == nil {
			return
		}
		f = DefaultProjectSubmission
	}
	if _, err := f.FileRegulatoryReport(ctx, r); err != nil && svc.log != nil {
		svc.log.Warn("could not open the regulatory report of a resolved request",
			zap.Uint64("requestID", r.ID), zap.Error(err))
	}
}

// RootOf is the root of the chain projectID belongs to.
func (svc *projectRequest) RootOf(ctx context.Context, projectID uint64) uint64 {
	return rootProjectID(ctx, svc.store, projectID)
}

// check refuses what a request may not hold. p is the version it was raised
// on, which its scenario and AI system must belong to.
func (svc *projectRequest) check(ctx context.Context, p *types.Project, r *types.ProjectRequest) error {
	if r.Title == "" {
		return ProjectRequestErrMissingTitle()
	}
	if !slices.Contains(types.ProjectRequestStatuses, r.Status) ||
		!slices.Contains(types.ProjectRequestPriorities, r.Priority) ||
		!slices.Contains(types.ProjectRequestSources, r.Source) ||
		!types.IsLevel(r.Meta.Impact) || !types.IsLevel(r.Meta.Urgency) {
		return ProjectRequestErrInvalidValue()
	}
	if r.Queue != "" && !slices.Contains(types.ProjectRequestQueues[r.Type], r.Queue) {
		return ProjectRequestErrInvalidQueue()
	}
	if r.Resolved() && r.Meta.Resolution == "" {
		return ProjectRequestErrMissingResolution()
	}

	allowed := types.ProjectRequestFields[r.Type]
	for k, v := range r.Meta.Fields {
		opts, ok := allowed[k]
		if !ok || (opts != nil && !slices.Contains(opts, v)) {
			return ProjectRequestErrInvalidField()
		}
	}

	if r.AssigneeID != 0 {
		ok, err := isProjectMember(ctx, svc.store, p, r.AssigneeID)
		if err != nil {
			return err
		}
		if !ok {
			return ProjectRequestErrAssigneeNotMember()
		}
	}

	if r.RiskScenarioID != 0 {
		scn, err := store.LookupProjectFriaScenarioByID(ctx, svc.store, r.RiskScenarioID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if scn == nil || scn.DeletedAt != nil || scn.ProjectID != p.ID {
			return ProjectRequestErrRiskScenarioNotInProject()
		}
	}

	if r.AiSystemID != 0 {
		sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, r.AiSystemID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if sys == nil || sys.DeletedAt != nil || sys.ProjectID != p.ID {
			return ProjectRequestErrAiSystemNotInProject()
		}
	}

	return nil
}

// checkBacklogParent checks the request a new backlog item is raised under:
// a readable request of the same chain and kind (live or test) that is not a
// backlog item itself.
func (svc *projectRequest) checkBacklogParent(ctx context.Context, new *types.ProjectRequest) error {
	if new.ParentID == 0 {
		return nil
	}
	if new.Type != types.ProjectRequestBacklog {
		return ProjectRequestErrInvalidBacklogParent()
	}
	parent, err := store.LookupProjectRequestByID(ctx, svc.store, new.ParentID)
	if errors.IsNotFound(err) {
		return ProjectRequestErrInvalidBacklogParent()
	}
	if err != nil {
		return err
	}
	if parent.DeletedAt != nil || parent.ProjectID != new.ProjectID || parent.Test != new.Test || parent.Type == types.ProjectRequestBacklog {
		return ProjectRequestErrInvalidBacklogParent()
	}
	if !svc.ac.CanReadProjectRequest(ctx, parent) {
		return ProjectRequestErrNotAllowedToRead()
	}
	return nil
}

// blockedByBacklog reports whether r has a backlog item that blocks it from
// resolving and is still open.
func (svc *projectRequest) blockedByBacklog(ctx context.Context, r *types.ProjectRequest) (bool, error) {
	set, _, err := store.SearchProjectRequests(ctx, svc.store, types.ProjectRequestFilter{
		ProjectID: r.ProjectID,
		ParentID:  r.ID,
		Status:    types.ProjectRequestOpenStatuses,
		Test:      filter.StateInclusive,
		Check: func(c *types.ProjectRequest) (bool, error) {
			return c.Meta.BlocksParent, nil
		},
	})
	return len(set) > 0, err
}

// regulatoryAnswered reports whether the request has answered the
// regulatory question its type asks before it is resolved.
func regulatoryAnswered(r *types.ProjectRequest) bool {
	key := r.RegulatoryCheck()
	return key == "" || r.Meta.Fields[key] != ""
}

// normalizeProjectRequest trims what was typed and drops empty fields and
// repeated tags.
func normalizeProjectRequest(r *types.ProjectRequest) {
	r.Title = strings.TrimSpace(r.Title)
	r.Description = strings.TrimSpace(r.Description)
	r.Meta.Resolution = strings.TrimSpace(r.Meta.Resolution)

	fields := map[string]string{}
	for k, v := range r.Meta.Fields {
		if v = strings.TrimSpace(v); v != "" {
			fields[strings.TrimSpace(k)] = v
		}
	}
	r.Meta.Fields = fields

	var tags []string
	for _, t := range r.Meta.Tags {
		if t = strings.TrimSpace(t); t != "" && !slices.Contains(tags, t) && len(tags) < projectRequestTagsMax {
			tags = append(tags, t)
		}
	}
	r.Meta.Tags = tags
}

// nextProjectRequestRef is the number the next request of a type in the chain
// takes, test ones numbered apart; deleted requests keep theirs.
func nextProjectRequestRef(ctx context.Context, s store.ProjectRequests, root uint64, typ string, test bool) (int, error) {
	f := types.ProjectRequestFilter{ProjectID: root, Type: typ, Deleted: filter.StateInclusive, Test: filter.StateExcluded}
	if test {
		f.Test = filter.StateExclusive
	}
	f.Sort = filter.SortExprSet{{Column: "refNo", Descending: true}}
	f.Limit = 1

	set, _, err := store.SearchProjectRequests(ctx, s, f)
	if err != nil || len(set) == 0 {
		return 1, err
	}
	return set[0].RefNo + 1, nil
}

// slaSettings are the service levels the desk sets, read when a request's
// clocks are set.
func slaSettings() types.DeskSLASettings {
	if CurrentSettings == nil {
		return types.DeskSLASettings{}
	}
	return CurrentSettings.Desk.SLA
}

func loadProjectRequest(ctx context.Context, s store.ProjectRequests, ID uint64) (res *types.ProjectRequest, err error) {
	if ID == 0 {
		return nil, ProjectRequestErrInvalidID()
	}
	if res, err = store.LookupProjectRequestByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectRequestErrNotFound()
	}
	if res != nil {
		res.FillSLA(slaSettings())
	}
	return
}

func (svc *projectRequest) checkScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}

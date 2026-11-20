package service

import (
	"context"
	"fmt"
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
		if err = svc.checkRequester(ctx, root, new); err != nil {
			return err
		}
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
		if new.Resolved() {
			sys, err := svc.systemOf(ctx, new)
			if err != nil {
				return err
			}
			if !new.RegulatoryAnswered(sys) {
				return ProjectRequestErrMissingRegulatoryAnswer()
			}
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
		svc.fileBreachAssessment(ctx, res)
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
	// Logging a request received in person or on the phone is its first response.
	if c, ok := intakeSettings().Channel(new.Channel); ok && new.Channel != "" && c.LiveContact {
		at := new.CreatedAt
		new.RespondedAt = &at
		new.SetSLAWarnAt(slaSettings())
	}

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
		// Its clocks are measured from when it was raised.
		upd.CreatedAt = res.CreatedAt
		if upd.Queue == "" {
			upd.Queue = res.Queue
		}
		// Where it came from, by what channel and from whom stay as raised;
		// a source sent replaces it, except on one logged from a channel.
		if upd.Source == "" || res.Channel != "" {
			upd.Source = res.Source
		}
		normalizeProjectRequest(upd)
		upd.Classify(res, slaSettings().Table())
		if err = svc.check(ctx, p, upd); err != nil {
			return err
		}
		if upd.Resolved() && !res.Resolved() {
			sys, err := svc.systemOf(ctx, upd)
			if err != nil {
				return err
			}
			if !upd.RegulatoryAnswered(sys) {
				return ProjectRequestErrMissingRegulatoryAnswer()
			}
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
			svc.fileBreachAssessment(ctx, res)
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

// systemOf is the AI system r is about, nil when it names none or the one it
// names is gone.
func (svc *projectRequest) systemOf(ctx context.Context, r *types.ProjectRequest) (*types.ProjectAiSystem, error) {
	if r.AiSystemID == 0 {
		return nil, nil
	}
	sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, r.AiSystemID)
	if errors.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if sys.DeletedAt != nil {
		return nil, nil
	}
	return sys, nil
}

// fileBreachAssessment opens the breach assessment an incident owes once it
// is resolved saying personal data was affected, unless it has one: a
// privacy request under it, received when the incident was detected, so GDPR
// Art. 33's 72 hours run from then. It is filed for whoever resolved the
// incident, whatever they may edit in Privacy. The incident stays resolved
// when that fails; the failure is logged.
func (svc *projectRequest) fileBreachAssessment(ctx context.Context, inc *types.ProjectRequest) {
	if inc.Type != types.ProjectRequestIncident || inc.Meta.Fields[types.PersonalDataField] != "yes" {
		return
	}
	if _, err := svc.openBreachAssessment(ctx, inc); err != nil && svc.log != nil {
		svc.log.Warn("could not open the breach assessment of a resolved incident",
			zap.Uint64("requestID", inc.ID), zap.Error(err))
	}
}

func (svc *projectRequest) openBreachAssessment(ctx context.Context, inc *types.ProjectRequest) (res *types.ProjectRequest, err error) {
	set, _, err := store.SearchProjectRequests(ctx, svc.store, types.ProjectRequestFilter{
		ProjectID: inc.ProjectID,
		ParentID:  inc.ID,
		Type:      types.ProjectRequestPrivacy,
		Test:      filter.StateInclusive,
	})
	if err != nil || len(set) > 0 {
		return nil, err
	}
	p, err := loadProject(ctx, svc.store, inc.LastVersion())
	if err != nil {
		return nil, err
	}
	new := &types.ProjectRequest{
		ProjectID:   inc.ProjectID,
		RevisionID:  p.ID,
		Test:        inc.Test,
		ParentID:    inc.ID,
		Type:        types.ProjectRequestPrivacy,
		Title:       "Personal data breach: " + inc.Title,
		Description: fmt.Sprintf("Opened by %s, resolved as having affected personal data. GDPR Art. 33's 72 hours run from when the incident was detected.", inc.Ref()),
		Status:      types.ProjectRequestStatusNew,
		Priority:    inc.Priority,
		Source:      "automation",
		Untriaged:   true,
		CreatedBy:   inc.UpdatedBy,
	}
	new.Meta.Impact, new.Meta.Urgency = inc.Meta.Impact, inc.Meta.Urgency
	new.Meta.Fields = map[string]string{
		"privacy_request_type": "breach_assessment",
		"received_at":          inc.AwareAt().UTC().Format("2006-01-02T15:04"),
	}
	if new.CreatedBy == 0 {
		new.CreatedBy = inc.CreatedBy
	}
	aProps := &projectRequestActionProps{projectRequest: new, new: new}
	err = svc.insert(ctx, p, new)
	return new, svc.recordAction(ctx, aProps, ProjectRequestActionCreate, err)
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
	if r.ExtensionNamed() {
		// Measured from its receipt, or from now for one not yet raised.
		at := *r
		if at.CreatedAt.IsZero() {
			at.CreatedAt = *now()
		}
		switch {
		case !at.ExtensionComplete():
			return ProjectRequestErrExtensionIncomplete()
		case at.ExtensionLate():
			return ProjectRequestErrExtensionLate()
		}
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

// checkBacklogParent checks the request a new one is raised under: a
// readable request of the same chain and kind (live or test), which for a
// backlog item is any request but a backlog item, and for a breach
// assessment an incident.
func (svc *projectRequest) checkBacklogParent(ctx context.Context, new *types.ProjectRequest) error {
	if new.ParentID == 0 {
		return nil
	}
	if new.Type != types.ProjectRequestBacklog && !new.IsBreachAssessment() {
		return ProjectRequestErrInvalidBacklogParent()
	}
	parent, err := store.LookupProjectRequestByID(ctx, svc.store, new.ParentID)
	if errors.IsNotFound(err) {
		return ProjectRequestErrInvalidBacklogParent()
	}
	if err != nil {
		return err
	}
	if parent.DeletedAt != nil || parent.ProjectID != new.ProjectID || parent.Test != new.Test || parent.Type == types.ProjectRequestBacklog ||
		(new.IsBreachAssessment() && parent.Type != types.ProjectRequestIncident) {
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
func intakeSettings() types.DeskIntakeSettings {
	if CurrentSettings == nil {
		return types.DeskIntakeSettings{}
	}
	return CurrentSettings.Desk.Intake
}

// checkRequester holds a request logged from an intake channel to one of the
// desk's enabled channels and to who asked: an end-user of the chain root,
// whose details stay in the end-user register, or a name as typed. Such a
// request came in at the desk.
func (svc *projectRequest) checkRequester(ctx context.Context, root uint64, r *types.ProjectRequest) error {
	r.Channel = strings.TrimSpace(r.Channel)
	r.RequesterName = strings.TrimSpace(r.RequesterName)
	r.RequesterContact = strings.TrimSpace(r.RequesterContact)
	if r.Channel == "" {
		r.RequesterID, r.RequesterName, r.RequesterContact = 0, "", ""
		return nil
	}
	if c, ok := intakeSettings().Channel(r.Channel); !ok || !c.Enabled {
		return ProjectRequestErrUnknownChannel()
	}
	r.Source = "desk"
	if r.RequesterID == 0 {
		if r.RequesterName == "" {
			return ProjectRequestErrMissingRequester()
		}
		return nil
	}
	eu, _, err := store.SearchProjectEndUsers(ctx, svc.store, types.ProjectEndUserFilter{ProjectID: root, UserID: r.RequesterID})
	if err != nil {
		return err
	}
	if len(eu) == 0 {
		return ProjectRequestErrRequesterNotEndUser()
	}
	r.RequesterName, r.RequesterContact = "", ""
	return nil
}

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

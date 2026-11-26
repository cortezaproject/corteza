package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// RequestPeople are a request's collaborators and watchers, and who may be
// added to it: the members of its chain who read its section. Names holds
// the name of each, by ID, for a reader who may not look users up.
type RequestPeople struct {
	People   types.ProjectRequestPersonSet `json:"people"`
	Eligible []string                      `json:"eligible"`
	Names    map[string]string             `json:"names"`
}

// requestStatusLabels name a status in a notice.
var requestStatusLabels = map[string]string{
	"new":                 "New",
	"assigned":            "Assigned",
	"in_progress":         "In progress",
	"waiting_customer":    "Waiting on customer",
	"waiting_third_party": "Waiting on third party",
	"resolved":            "Resolved",
	"closed":              "Closed",
}

// requestReaders are the members of r's chain who read its section, by the
// matrix of the chain's live version.
func requestReaders(r *types.ProjectRequest) []uint64 {
	return projectaccess.Of(r.ProjectID).ChainReaders[r.Section()]
}

// People lists the request's collaborators and watchers to whoever may read
// it.
func (svc *projectRequest) People(ctx context.Context, ID uint64) (*RequestPeople, error) {
	r, err := svc.FindByID(ctx, ID)
	if err != nil {
		return nil, err
	}
	set, _, err := store.SearchProjectRequestPersons(ctx, svc.store, types.ProjectRequestPersonFilter{RequestID: []uint64{r.ID}})
	if err != nil {
		return nil, err
	}

	out := &RequestPeople{People: set, Eligible: []string{}}
	named := map[uint64]bool{}
	for _, id := range requestReaders(r) {
		out.Eligible = append(out.Eligible, strconv.FormatUint(id, 10))
		named[id] = true
	}
	for _, p := range set {
		named[p.UserID] = true
	}
	if out.Names, err = monitoringActorNames(ctx, svc.store, named); err != nil {
		return nil, err
	}
	return out, nil
}

// AddPerson puts userID, the caller when 0, on the request as kind, or
// changes what they are on it. Watching it yourself needs read on it; adding
// anyone else, or yourself as a collaborator, needs edit. Only a member who
// reads its section can be on it, and its assignee is on it already.
func (svc *projectRequest) AddPerson(ctx context.Context, ID, userID uint64, kind string) (*RequestPeople, error) {
	aProps := &projectRequestActionProps{personKind: kind}

	err := func() error {
		if err := svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		r, err := loadProjectRequest(ctx, svc.store, ID)
		if err != nil {
			return err
		}
		aProps.setProjectRequest(r)
		if !svc.ac.CanReadProjectRequest(ctx, r) {
			return ProjectRequestErrNotAllowedToRead()
		}

		caller := a.GetIdentityFromContext(ctx).Identity()
		if userID == 0 {
			userID = caller
		}
		aProps.setPersonID(userID)

		if kind != types.RequestPersonCollaborator && kind != types.RequestPersonWatcher {
			return ProjectRequestErrInvalidPersonKind()
		}
		if (userID != caller || kind != types.RequestPersonWatcher) && !svc.ac.CanUpdateProjectRequest(ctx, r) {
			return ProjectRequestErrNotAllowedToUpdate()
		}
		if err = svc.checkNotArchived(ctx, r); err != nil {
			return err
		}
		if userID == r.AssigneeID {
			return ProjectRequestErrPersonIsAssignee()
		}
		if !slices.Contains(requestReaders(r), userID) {
			return ProjectRequestErrPersonCannotRead()
		}

		on, err := svc.personOn(ctx, r.ID, userID)
		if err != nil || (on != nil && on.Kind == kind) {
			return err
		}
		return store.UpsertProjectRequestPerson(ctx, svc.store, &types.ProjectRequestPerson{
			RequestID: r.ID,
			UserID:    userID,
			TenantID:  r.TenantID,
			ProjectID: r.ProjectID,
			Kind:      kind,
			CreatedAt: *now(),
			CreatedBy: caller,
		})
	}()
	if err = svc.recordAction(ctx, aProps, ProjectRequestActionAddPerson, err); err != nil {
		return nil, err
	}
	return svc.People(ctx, ID)
}

// RemovePerson takes userID off the request. Leaving it yourself needs read
// on it; taking anyone else off needs edit.
func (svc *projectRequest) RemovePerson(ctx context.Context, ID, userID uint64) (*RequestPeople, error) {
	aProps := &projectRequestActionProps{personID: userID}

	err := func() error {
		if err := svc.checkScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		r, err := loadProjectRequest(ctx, svc.store, ID)
		if err != nil {
			return err
		}
		aProps.setProjectRequest(r)
		if !svc.ac.CanReadProjectRequest(ctx, r) {
			return ProjectRequestErrNotAllowedToRead()
		}
		if userID != a.GetIdentityFromContext(ctx).Identity() && !svc.ac.CanUpdateProjectRequest(ctx, r) {
			return ProjectRequestErrNotAllowedToUpdate()
		}
		if err = svc.checkNotArchived(ctx, r); err != nil {
			return err
		}

		on, err := svc.personOn(ctx, r.ID, userID)
		if err != nil || on == nil {
			return err
		}
		aProps.setPersonKind(on.Kind)
		return store.DeleteProjectRequestPersonByRequestIDUserID(ctx, svc.store, r.ID, userID)
	}()
	if err = svc.recordAction(ctx, aProps, ProjectRequestActionRemovePerson, err); err != nil {
		return nil, err
	}
	return svc.People(ctx, ID)
}

func (svc *projectRequest) checkNotArchived(ctx context.Context, r *types.ProjectRequest) error {
	vv, err := loadRequestVersions(ctx, svc.store, r.ProjectID)
	if err != nil {
		return err
	}
	if vv.archived(r) {
		return ProjectRequestErrArchived()
	}
	return nil
}

// personOn is userID's row on the request, nil when they are not on it.
func (svc *projectRequest) personOn(ctx context.Context, requestID, userID uint64) (*types.ProjectRequestPerson, error) {
	set, _, err := store.SearchProjectRequestPersons(ctx, svc.store, types.ProjectRequestPersonFilter{RequestID: []uint64{requestID}, UserID: userID})
	if err != nil || len(set) == 0 {
		return nil, err
	}
	return set[0], nil
}

// filterByPerson narrows f to the requests f.WatcherID watches and those
// f.WorkerID works, as assignee or collaborator; none is set when nothing
// can match.
func (svc *projectRequest) filterByPerson(ctx context.Context, f *types.ProjectRequestFilter) (none bool, err error) {
	if f.WatcherID != 0 {
		ids, err := svc.requestsOf(ctx, f.WatcherID, types.RequestPersonWatcher)
		if err != nil {
			return false, err
		}
		if len(f.ProjectRequestID) > 0 {
			ids = slices.DeleteFunc(ids, func(id uint64) bool { return !slices.Contains(f.ProjectRequestID, id) })
		}
		if len(ids) == 0 {
			return true, nil
		}
		f.ProjectRequestID = ids
	}

	if w := f.WorkerID; w != 0 {
		ids, err := svc.requestsOf(ctx, w, types.RequestPersonCollaborator)
		if err != nil {
			return false, err
		}
		check := f.Check
		f.Check = func(r *types.ProjectRequest) (bool, error) {
			if r.AssigneeID != w && !slices.Contains(ids, r.ID) {
				return false, nil
			}
			if check == nil {
				return true, nil
			}
			return check(r)
		}
	}
	return false, nil
}

// requestsOf are the IDs of the requests userID is on as kind.
func (svc *projectRequest) requestsOf(ctx context.Context, userID uint64, kind string) ([]uint64, error) {
	f := types.ProjectRequestPersonFilter{UserID: userID, Kind: kind}
	if t := scope.GetScopeFromContext(ctx).TenantID; t != 0 {
		f.TenantID = t
	}
	set, _, err := store.SearchProjectRequestPersons(ctx, svc.store, f)
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, len(set))
	for i, p := range set {
		ids[i] = p.RequestID
	}
	return ids, nil
}

// notifyChanged tells everyone on the request, but whoever changed it, that
// its status or assignee changed: its collaborators, watchers and assignee
// who still read it. Other edits tell nobody.
func (svc *projectRequest) notifyChanged(ctx context.Context, old, r *types.ProjectRequest) {
	if svc.notifications == nil || old == nil || r == nil {
		return
	}
	if old.Status == r.Status && old.AssigneeID == r.AssigneeID {
		return
	}

	actor := a.GetIdentityFromContext(ctx).Identity()
	set, _, err := store.SearchProjectRequestPersons(ctx, svc.store, types.ProjectRequestPersonFilter{RequestID: []uint64{r.ID}})
	if err != nil {
		svc.logNotice(r, err)
		return
	}
	recipients := []uint64{r.AssigneeID}
	for _, p := range set {
		recipients = append(recipients, p.UserID)
	}
	readers := requestReaders(r)
	recipients = slices.DeleteFunc(uniqueIDs(recipients), func(id uint64) bool {
		return id == actor || !slices.Contains(readers, id)
	})
	if len(recipients) == 0 {
		return
	}

	names, err := monitoringActorNames(ctx, svc.store, map[uint64]bool{actor: true, r.AssigneeID: r.AssigneeID != 0})
	if err != nil {
		svc.logNotice(r, err)
		return
	}
	name := func(id uint64) string {
		if n := names[strconv.FormatUint(id, 10)]; n != "" {
			return n
		}
		return "someone"
	}

	// An assign that moved the status to Assigned says only that.
	var what []string
	if old.Status != r.Status && (r.Status != types.ProjectRequestStatusAssigned || old.AssigneeID == r.AssigneeID) {
		what = append(what, fmt.Sprintf("%s → %s", requestStatusLabels[old.Status], requestStatusLabels[r.Status]))
	}
	switch {
	case old.AssigneeID == r.AssigneeID:
	case r.AssigneeID == 0:
		what = append(what, "Unassigned")
	default:
		what = append(what, "Assigned to "+name(r.AssigneeID))
	}
	description := fmt.Sprintf("%s, by %s", strings.Join(what, "; "), name(actor))

	// The project tells its own people, on its own authority.
	ctx = asProjectRun(ctx, r)
	for _, id := range recipients {
		_, err = svc.notifications.Create(ctx, &types.Notification{
			ProjectID: r.ProjectID,
			Kind:      types.NotificationKindSimple,
			Source:    types.NotificationSourceRequest,
			Recipient: id,
			CreatedBy: actor,
			Config: types.NotificationConfig{Simple: types.SimpleNotificationConfig{
				Title:       fmt.Sprintf("%s · %s", r.Ref(), r.Title),
				Description: description,
				Link:        r.Link(),
			}},
		})
		if err != nil {
			svc.logNotice(r, err)
		}
	}
}

// takeOffAssignee takes a request's new assignee off its collaborators and
// watchers: the assignee is on it already.
func (svc *projectRequest) takeOffAssignee(ctx context.Context, old, r *types.ProjectRequest) {
	if old == nil || r == nil || r.AssigneeID == 0 || old.AssigneeID == r.AssigneeID {
		return
	}
	if err := store.DeleteProjectRequestPersonByRequestIDUserID(ctx, svc.store, r.ID, r.AssigneeID); err != nil && svc.log != nil {
		svc.log.Error("could not take the assignee off a request's people", zap.Uint64("requestID", r.ID), zap.Error(err))
	}
}

func (svc *projectRequest) logNotice(r *types.ProjectRequest, err error) {
	if svc.log != nil {
		svc.log.Error("could not tell the people on a request it changed", zap.Uint64("requestID", r.ID), zap.Error(err))
	}
}

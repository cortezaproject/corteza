package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// requestNoReadAC lets a caller do everything with a request but read it.
type requestNoReadAC struct{ requestAC }

func (requestNoReadAC) CanReadProjectRequest(context.Context, *types.ProjectRequest) bool {
	return false
}

// A request's timeline is its own logged raise, saves and carry-overs, newest
// first, each save with what it changed, and the people in it named without
// their email; a failed save, a lookup and another request's entries are not
// in it, and it is read only by who may read the request.
func TestProjectRequest_Timeline(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	log := actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeProductionPolicy())
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}, actionlog: log}

	user := func(name, handle string) uint64 {
		u := &types.User{ID: nextID(), Name: name, CreatedAt: time.Now()}
		u.Handle = handle + "-" + strconv.FormatUint(u.ID, 10)
		u.Email = u.Handle + "@example.test"
		require.NoError(t, store.CreateUser(ctx, s, u))
		require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: u.ID, Role: types.ProjectMemberRoleGovernanceOwner, CreatedAt: time.Now()}))
		return u.ID
	}
	ana, ben := user("Ana Novak", "timeline-ana"), user("", "timeline-ben")
	as := func(id uint64) context.Context { return a.SetIdentityToContext(ctx, a.Authenticated(id)) }

	r, err := svc.Create(as(ana), &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Override rate"})
	require.NoError(t, err)
	_, err = svc.Create(as(ana), &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Another"})
	require.NoError(t, err)

	save := func(by uint64, edit func(*types.ProjectRequest)) error {
		cur, err := store.LookupProjectRequestByID(ctx, s, r.ID)
		require.NoError(t, err)
		edit(cur)
		_, err = svc.Update(as(by), cur)
		return err
	}
	require.NoError(t, save(ana, func(r *types.ProjectRequest) { r.AssigneeID, r.Status = ben, "in_progress" }))
	require.NoError(t, save(ben, func(r *types.ProjectRequest) {
		r.Meta.Impact = "high"
		r.Meta.Fields = map[string]string{"severity": "major"}
	}))
	require.Error(t, save(ben, func(r *types.ProjectRequest) { r.Status = "resolved" }), "no resolution note")
	_, err = svc.FindByID(as(ben), r.ID)
	require.NoError(t, err)

	v2 := &types.Project{ID: nextID(), Status: types.ProjectStatusActive, ProjectID: root.ID, Revision: 2}
	v2.Handle = "request-timeline-v2-" + strconv.FormatUint(v2.ID, 10)
	require.NoError(t, svc.recordAction(as(ana), &projectRequestActionProps{projectRequest: r, version: v2}, ProjectRequestActionCarryOver, nil))

	tl, err := svc.Timeline(as(ben), r.ID)
	require.NoError(t, err)
	require.False(t, tl.Truncated)

	events := make([]string, len(tl.Entries))
	for i, e := range tl.Entries {
		events[i] = e.Event
	}
	require.Equal(t, []string{"carriedOver", "updated", "updated", "created"}, events, "newest first")

	id := func(u uint64) string { return strconv.FormatUint(u, 10) }
	carried, edited, taken, raised := tl.Entries[0], tl.Entries[1], tl.Entries[2], tl.Entries[3]
	require.Equal(t, id(v2.ID), carried.VersionID)
	require.Equal(t, id(ana), carried.ActorID)
	require.Equal(t, id(ana), raised.ActorID)
	require.Empty(t, raised.Changes)

	changed := func(e RequestTimelineEntry) map[string][]any {
		out := map[string][]any{}
		for _, c := range e.Changes {
			out[c.Key] = append(append([]any{}, c.Old...), c.New...)
		}
		return out
	}
	require.Equal(t, id(ben), edited.ActorID)
	require.Equal(t, map[string][]any{"priority": {"medium", "high"}, "meta.impact": {"medium", "high"}, "meta.fields.severity": {"major"}}, changed(edited))
	require.Equal(t, id(ana), taken.ActorID)
	tc := changed(taken)
	require.Equal(t, []any{"new", "in_progress"}, tc["status"])
	require.Equal(t, []any{"0", id(ben)}, tc["assigneeID"], "the assignee set, as logged")

	require.Equal(t, map[string]string{id(ana): "Ana Novak", id(ben): "timeline-ben-" + id(ben)}, tl.Users, "named, never by email")

	svc.ac = &requestNoReadAC{}
	_, err = svc.Timeline(as(ben), r.ID)
	require.Error(t, err, "read only by who may read the request")
}

// Adding someone to a request and taking them off are on its timeline, with
// who they are and what they were.
func TestProjectRequest_TimelinePeople(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	_, rev := seedRevisionChain(t, s)
	log := actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeProductionPolicy())
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}, actionlog: log}

	cy := &types.User{ID: nextID(), Name: "Cy Watcher", CreatedAt: time.Now()}
	cy.Handle = "timeline-cy-" + strconv.FormatUint(cy.ID, 10)
	cy.Email = cy.Handle + "@example.test"
	require.NoError(t, store.CreateUser(ctx, s, cy))
	editor := nextID()
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{ChainReaders: map[string][]uint64{"manage.incidents": {editor, cy.ID}}}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })
	as := a.SetIdentityToContext(ctx, a.Authenticated(editor))

	r, err := svc.Create(as, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Override rate"})
	require.NoError(t, err)
	_, err = svc.AddPerson(as, r.ID, cy.ID, types.RequestPersonWatcher)
	require.NoError(t, err)
	_, err = svc.RemovePerson(as, r.ID, cy.ID)
	require.NoError(t, err)

	tl, err := svc.Timeline(as, r.ID)
	require.NoError(t, err)
	require.Len(t, tl.Entries, 3)
	removed, added := tl.Entries[0], tl.Entries[1]
	id := strconv.FormatUint(cy.ID, 10)
	require.Equal(t, []string{"personRemoved", id, "watcher"}, []string{removed.Event, removed.PersonID, removed.PersonKind})
	require.Equal(t, []string{"personAdded", id, "watcher"}, []string{added.Event, added.PersonID, added.PersonKind})
	require.Equal(t, "Cy Watcher", tl.Users[id])
}

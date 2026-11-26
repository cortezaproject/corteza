package service

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
)

// peopleAC lets everybody read a request and only editors change it.
type peopleAC struct {
	requestAC
	editors []uint64
}

func (ac peopleAC) CanUpdateProjectRequest(ctx context.Context, _ *types.ProjectRequest) bool {
	return slices.Contains(ac.editors, a.GetIdentityFromContext(ctx).Identity())
}

// peopleChain is a chain whose incidents are read by `readers`, with one
// incident assigned to `assignee`.
func peopleChain(t *testing.T, readers ...uint64) (*projectRequest, *requestNotes, *types.ProjectRequest, uint64) {
	t.Helper()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)

	editor, assignee := readers[0], readers[1]
	seedProjectMember(t, s, root.ID, assignee, types.ProjectMemberRoleBuilder)
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{
			Members:      readers,
			ChainReaders: map[string][]uint64{"manage.incidents": readers},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	notes := &requestNotes{}
	svc := &projectRequest{store: s, ac: peopleAC{requestAC: requestAC{edit: true}, editors: []uint64{editor}}, notifications: notes}
	r, err := svc.Create(asUser(editor), &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "Bulk deletion", AssigneeID: assignee})
	require.NoError(t, err)
	return svc, notes, r, root.ID
}

func peopleOf(p *RequestPeople) map[uint64]string {
	out := map[uint64]string{}
	for _, x := range p.People {
		out[x.UserID] = x.Kind
	}
	return out
}

// Anyone who reads a request may watch it, and stop; anyone who edits it adds
// and removes collaborators and watchers among those who read it.
func TestProjectRequest_People(t *testing.T) {
	editor, assignee, reader, bob, stranger := nextID(), nextID(), nextID(), nextID(), nextID()
	svc, _, r, _ := peopleChain(t, editor, assignee, reader, bob)
	const watch, collab = types.RequestPersonWatcher, types.RequestPersonCollaborator
	require.NoError(t, store.CreateUser(context.Background(), svc.store, &types.User{ID: reader, Name: "Rea Der", Handle: fmt.Sprintf("reader-%d", reader), Email: fmt.Sprintf("reader-%d@example.test", reader), CreatedAt: *now()}))

	p, err := svc.AddPerson(asUser(reader), r.ID, 0, watch)
	require.NoError(t, err)
	require.Equal(t, map[uint64]string{reader: watch}, peopleOf(p), "a reader watches it")
	same, err := svc.FindByID(asUser(editor), r.ID)
	require.NoError(t, err)
	require.Equal(t, r.UpdatedAt, same.UpdatedAt, "an open ticket still saves: the request is not touched")
	require.ElementsMatch(t, []string{strconv.FormatUint(editor, 10), strconv.FormatUint(assignee, 10), strconv.FormatUint(reader, 10), strconv.FormatUint(bob, 10)}, p.Eligible)
	require.Equal(t, "Rea Der", p.Names[strconv.FormatUint(reader, 10)], "named for a reader who may not look users up")

	_, err = svc.AddPerson(asUser(reader), r.ID, bob, watch)
	requireErrMessage(t, err, "not allowed to update this request")
	_, err = svc.AddPerson(asUser(reader), r.ID, 0, collab)
	requireErrMessage(t, err, "not allowed to update this request")

	p, err = svc.AddPerson(asUser(editor), r.ID, bob, collab)
	require.NoError(t, err)
	require.Equal(t, map[uint64]string{reader: watch, bob: collab}, peopleOf(p))

	_, err = svc.AddPerson(asUser(editor), r.ID, stranger, watch)
	requireErrMessage(t, err, "only someone who can read this request can be added to it")
	_, err = svc.AddPerson(asUser(editor), r.ID, assignee, collab)
	requireErrMessage(t, err, "the request's assignee is already on it")
	_, err = svc.AddPerson(asUser(editor), r.ID, bob, "boss")
	requireErrMessage(t, err, "a person on a request is a collaborator or a watcher")

	p, err = svc.AddPerson(asUser(editor), r.ID, bob, watch)
	require.NoError(t, err)
	require.Equal(t, map[uint64]string{reader: watch, bob: watch}, peopleOf(p), "one row each, its kind changed")

	_, err = svc.RemovePerson(asUser(reader), r.ID, bob)
	requireErrMessage(t, err, "not allowed to update this request")
	p, err = svc.RemovePerson(asUser(reader), r.ID, reader)
	require.NoError(t, err)
	require.Equal(t, map[uint64]string{bob: watch}, peopleOf(p), "a reader stops watching")
	p, err = svc.RemovePerson(asUser(editor), r.ID, bob)
	require.NoError(t, err)
	require.Empty(t, p.People)
}

// My work lists what a person is assigned or collaborates on, Watching what
// they watch.
func TestProjectRequest_PeopleFilters(t *testing.T) {
	editor, assignee, bob := nextID(), nextID(), nextID()
	svc, _, mine, root := peopleChain(t, editor, assignee, bob)
	ctx := asUser(editor)

	other, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: mine.RevisionID, Type: types.ProjectRequestIncident, Title: "other"})
	require.NoError(t, err)
	watched, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: mine.RevisionID, Type: types.ProjectRequestIncident, Title: "watched"})
	require.NoError(t, err)
	_, err = svc.AddPerson(ctx, other.ID, bob, types.RequestPersonCollaborator)
	require.NoError(t, err)
	_, err = svc.AddPerson(ctx, watched.ID, bob, types.RequestPersonWatcher)
	require.NoError(t, err)

	ids := func(f types.ProjectRequestFilter) []uint64 {
		t.Helper()
		f.ProjectID = root
		set, _, err := svc.Search(ctx, f)
		require.NoError(t, err)
		out := []uint64{}
		for _, r := range set {
			out = append(out, r.ID)
		}
		return out
	}

	require.Equal(t, []uint64{other.ID}, ids(types.ProjectRequestFilter{WorkerID: bob}), "collaborating")
	require.Equal(t, []uint64{mine.ID}, ids(types.ProjectRequestFilter{WorkerID: assignee}), "assigned")
	require.Equal(t, []uint64{watched.ID}, ids(types.ProjectRequestFilter{WatcherID: bob}))
	require.Empty(t, ids(types.ProjectRequestFilter{WatcherID: assignee}), "watches nothing")
	require.Empty(t, ids(types.ProjectRequestFilter{WatcherID: bob, ProjectRequestID: []uint64{other.ID}}))
}

// A change of status or assignee tells everyone on the request who still
// reads it, but not whoever made it; other edits tell nobody.
func TestProjectRequest_PeopleNotices(t *testing.T) {
	editor, assignee, bob, carol, gone := nextID(), nextID(), nextID(), nextID(), nextID()
	svc, notes, r, root := peopleChain(t, editor, assignee, bob, carol, gone)
	seedProjectMember(t, svc.store, root, bob, types.ProjectMemberRoleBuilder)
	ctx := asUser(editor)

	// The editor watches it as well.
	for id, kind := range map[uint64]string{bob: types.RequestPersonCollaborator, carol: types.RequestPersonWatcher, gone: types.RequestPersonWatcher, editor: types.RequestPersonWatcher} {
		_, err := svc.AddPerson(ctx, r.ID, id, kind)
		require.NoError(t, err)
	}
	// gone no longer reads incidents.
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{ChainReaders: map[string][]uint64{"manage.incidents": {editor, assignee, bob, carol}}}
	})

	recipients := func() []uint64 {
		out := []uint64{}
		for _, n := range notes.sent {
			out = append(out, n.Recipient)
		}
		notes.sent = nil
		return out
	}

	upd := r.Clone()
	upd.Title = "Bulk deletion of tickets"
	r, err := svc.Update(ctx, upd)
	require.NoError(t, err)
	require.Empty(t, recipients(), "a title edit tells nobody")

	upd = r.Clone()
	upd.Status = "in_progress"
	r, err = svc.Update(ctx, upd)
	require.NoError(t, err)
	require.Len(t, notes.sent, 3)
	n := notes.sent[0]
	require.Equal(t, types.NotificationKindSimple, n.Kind)
	require.Equal(t, types.NotificationSourceRequest, n.Source)
	require.Equal(t, "INC-0001 · Bulk deletion of tickets", n.Config.Simple.Title)
	require.Contains(t, n.Config.Simple.Description, "→ In progress")
	require.Equal(t, r.Link(), n.Config.Simple.Link)
	require.Equal(t, []uint64{root, root, root}, notes.runs, "sent as the project's own run")
	require.ElementsMatch(t, []uint64{assignee, bob, carol}, recipients(), "never the editor, nor who stopped reading it")

	_, err = svc.Assign(ctx, root, []uint64{r.ID}, bob, false)
	require.NoError(t, err)
	require.ElementsMatch(t, []uint64{bob, carol}, recipients(), "the new assignee and who is still on it")

	p, err := svc.People(ctx, r.ID)
	require.NoError(t, err)
	require.NotContains(t, peopleOf(p), bob, "the assignee is no longer a collaborator")

	fresh, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: r.RevisionID, Type: types.ProjectRequestIncident, Title: "fresh"})
	require.NoError(t, err)
	_, err = svc.AddPerson(ctx, fresh.ID, carol, types.RequestPersonWatcher)
	require.NoError(t, err)
	upd = fresh.Clone()
	upd.AssigneeID, upd.Status = bob, types.ProjectRequestStatusAssigned
	_, err = svc.Update(ctx, upd)
	require.NoError(t, err)
	require.Len(t, notes.sent, 2)
	require.Equal(t, "Assigned to someone, by someone", notes.sent[0].Config.Simple.Description, "an assign says only that")
}

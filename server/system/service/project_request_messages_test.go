package service

import (
	"fmt"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func mentionOf(id uint64) string {
	return fmt.Sprintf(`<span data-type="mention" data-id="%d">@someone</span>`, id)
}

// Anyone who reads a request posts to its discussion; only the author edits a
// message, and the body it replaces is kept.
func TestProjectRequest_Messages(t *testing.T) {
	editor, assignee, reader := nextID(), nextID(), nextID()
	svc, _, r, _ := peopleChain(t, editor, assignee, reader)

	none, err := svc.Messages(asUser(reader), r.ID)
	require.NoError(t, err)
	require.NotNil(t, none, "an empty discussion lists as an empty list, not null")

	first, err := svc.PostMessage(asUser(reader), r.ID, "  <p>Seen it twice today</p>  ")
	require.NoError(t, err)
	require.Equal(t, "<p>Seen it twice today</p>", first.Body)
	require.Equal(t, reader, first.CreatedBy)
	second, err := svc.PostMessage(asUser(editor), r.ID, "<p>Looking</p>")
	require.NoError(t, err)

	_, err = svc.PostMessage(asUser(editor), r.ID, "<p> </p><p><br></p>")
	requireErrMessage(t, err, "a message needs some text")

	set, err := svc.Messages(asUser(assignee), r.ID)
	require.NoError(t, err)
	require.Len(t, set, 2)
	require.Equal(t, []uint64{first.ID, second.ID}, []uint64{set[0].ID, set[1].ID}, "oldest first")

	_, err = svc.EditMessage(asUser(editor), r.ID, first.ID, "<p>mine now</p>")
	requireErrMessage(t, err, "only the author of a message can edit it")

	other, err := svc.Create(asUser(editor), &types.ProjectRequest{ProjectID: r.RevisionID, Type: types.ProjectRequestIncident, Title: "other"})
	require.NoError(t, err)
	_, err = svc.EditMessage(asUser(reader), other.ID, first.ID, "<p>moved</p>")
	requireErrMessage(t, err, "message not found")

	edited, err := svc.EditMessage(asUser(reader), r.ID, first.ID, "<p>Seen it three times today</p>")
	require.NoError(t, err)
	require.Equal(t, "<p>Seen it three times today</p>", edited.Body)
	require.NotNil(t, edited.UpdatedAt)
	require.Len(t, edited.Meta.History, 1)
	require.Equal(t, "<p>Seen it twice today</p>", edited.Meta.History[0].Body, "the earlier body is kept")

	set, err = svc.Messages(asUser(assignee), r.ID)
	require.NoError(t, err)
	require.Equal(t, "<p>Seen it three times today</p>", set[0].Body)
	require.Len(t, set[0].Meta.History, 1)
}

// A message tells the readers it mentions they were mentioned, and everyone
// else on the request that it was posted; never its author. An edit tells
// only the people it mentions for the first time.
func TestProjectRequest_MessageNotices(t *testing.T) {
	editor, assignee, bob, carol, dave, stranger := nextID(), nextID(), nextID(), nextID(), nextID(), nextID()
	svc, notes, r, root := peopleChain(t, editor, assignee, bob, carol, dave)
	ctx := asUser(editor)

	for id, kind := range map[uint64]string{bob: types.RequestPersonCollaborator, carol: types.RequestPersonWatcher, editor: types.RequestPersonWatcher} {
		_, err := svc.AddPerson(ctx, r.ID, id, kind)
		require.NoError(t, err)
	}
	notes.sent, notes.runs = nil, nil

	sent := func() (mentioned, wrote []uint64) {
		for _, n := range notes.sent {
			switch {
			case strings.Contains(n.Config.Simple.Title, "mentioned you on"):
				mentioned = append(mentioned, n.Recipient)
			case strings.Contains(n.Config.Simple.Title, "wrote on"):
				wrote = append(wrote, n.Recipient)
			}
		}
		notes.sent = nil
		return
	}

	m, err := svc.PostMessage(ctx, r.ID, "<p>"+mentionOf(carol)+" and "+mentionOf(dave)+" and "+mentionOf(stranger)+" and "+mentionOf(editor)+", the export is back</p>")
	require.NoError(t, err)

	n := notes.sent[0]
	require.Equal(t, types.NotificationKindSimple, n.Kind)
	require.Equal(t, types.NotificationSourceRequest, n.Source)
	require.Equal(t, "Someone mentioned you on INC-0001 · Bulk deletion", n.Config.Simple.Title)
	require.Equal(t, "@someone and @someone and @someone and @someone, the export is back", n.Config.Simple.Description)
	require.Equal(t, fmt.Sprintf("%s&message=%d", r.Link(), m.ID), n.Config.Simple.Link)
	require.NotNil(t, n.EmailDueAt, "a mention is emailed while unread")
	for _, x := range notes.sent {
		require.Equal(t, root, notesRunOf(notes, x), "sent as the project's own run")
	}

	mentioned, wrote := sent()
	require.ElementsMatch(t, []uint64{carol, dave}, mentioned, "readers mentioned, never the author nor a stranger")
	require.ElementsMatch(t, []uint64{assignee, bob}, wrote, "the rest on the request")
	require.ElementsMatch(t, []string{fmt.Sprint(carol), fmt.Sprint(dave)}, m.Meta.Mentioned)

	_, err = svc.EditMessage(ctx, r.ID, m.ID, "<p>"+mentionOf(dave)+" and "+mentionOf(bob)+", the export is back</p>")
	require.NoError(t, err)
	mentioned, wrote = sent()
	require.Equal(t, []uint64{bob}, mentioned, "an edit tells only who is mentioned for the first time")
	require.Empty(t, wrote)

	_, err = svc.EditMessage(ctx, r.ID, m.ID, "<p>"+mentionOf(carol)+", the export is back</p>")
	require.NoError(t, err)
	mentioned, _ = sent()
	require.Empty(t, mentioned, "mentioned again after an edit dropped them: told once")

	plain, err := svc.PostMessage(asUser(bob), r.ID, "<p>on it</p>")
	require.NoError(t, err)
	for _, x := range notes.sent {
		require.Nil(t, x.EmailDueAt, "only mentions are emailed")
	}
	mentioned, wrote = sent()
	require.Empty(t, mentioned)
	require.ElementsMatch(t, []uint64{assignee, carol, editor}, wrote, "never its author")
	require.NotZero(t, plain.ID)

	// carol no longer reads incidents.
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{ChainReaders: map[string][]uint64{"manage.incidents": {editor, assignee, bob, dave}}}
	})
	_, err = svc.PostMessage(ctx, r.ID, "<p>"+mentionOf(carol)+" still there?</p>")
	require.NoError(t, err)
	mentioned, wrote = sent()
	require.Empty(t, mentioned)
	require.ElementsMatch(t, []uint64{assignee, bob}, wrote)
}

func notesRunOf(notes *requestNotes, n *types.Notification) uint64 {
	for i, x := range notes.sent {
		if x == n {
			return notes.runs[i]
		}
	}
	return 0
}

// A backlog item raised under a request belongs to a request of the same
// chain that is not a backlog item itself.
func TestProjectRequest_BacklogParent(t *testing.T) {
	editor, assignee := nextID(), nextID()
	svc, _, r, _ := peopleChain(t, editor, assignee)
	svc.ac = peopleAC{requestAC: requestAC{edit: true, areas: []string{"manage.backlog"}}, editors: []uint64{editor}}
	ctx := asUser(editor)

	item, err := svc.Create(ctx, &types.ProjectRequest{ProjectID: r.RevisionID, Type: types.ProjectRequestBacklog, Title: "Add an export retry", ParentID: r.ID})
	require.NoError(t, err)
	require.Equal(t, r.ID, item.ParentID)
	require.Equal(t, "work_items", item.Queue)

	_, err = svc.Create(ctx, &types.ProjectRequest{ProjectID: r.RevisionID, Type: types.ProjectRequestTask, Title: "a task", ParentID: r.ID})
	requireErrMessage(t, err, "a backlog item can only belong to a request of the same project that is not a backlog item itself")
	_, err = svc.Create(ctx, &types.ProjectRequest{ProjectID: r.RevisionID, Type: types.ProjectRequestBacklog, Title: "nested", ParentID: item.ID})
	requireErrMessage(t, err, "a backlog item can only belong to a request of the same project that is not a backlog item itself")
	_, err = svc.Create(ctx, &types.ProjectRequest{ProjectID: r.RevisionID, Type: types.ProjectRequestBacklog, Title: "lost", ParentID: nextID()})
	requireErrMessage(t, err, "a backlog item can only belong to a request of the same project that is not a backlog item itself")
}

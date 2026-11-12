package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// memoryActionlog keeps actions and answers Find the way the store does for
// the filters the change log uses: one revision, older than an action, newest
// first, up to a limit.
type memoryActionlog struct{ actions []*actionlog.Action }

func (m *memoryActionlog) Record(_ context.Context, a *actionlog.Action) {
	m.actions = append(m.actions, a)
}

func (m *memoryActionlog) Find(_ context.Context, f actionlog.Filter) (actionlog.ActionSet, actionlog.Filter, error) {
	out := actionlog.ActionSet{}
	for i := len(m.actions) - 1; i >= 0; i-- {
		a := m.actions[i]
		if f.ResourceRevisionID != 0 && a.ResourceRevisionID != f.ResourceRevisionID {
			continue
		}
		if f.BeforeActionID != 0 && a.ID >= f.BeforeActionID {
			continue
		}
		if f.TraceID != "" && a.TraceID != f.TraceID {
			continue
		}
		if !searchMatches(a, f) {
			continue
		}
		out = append(out, a)
		if f.Limit > 0 && uint(len(out)) == f.Limit {
			break
		}
	}
	return out, f, nil
}

func (m *memoryActionlog) Report(context.Context, actionlog.ReportRequest) (actionlog.ReportRowSet, error) {
	return nil, nil
}

// TestChangelogListsConfigurationChanges — what went through and changed the
// version's configuration, newest first; reads, record data and failures are
// left out, and pages continue where the last one stopped.
func TestChangelogListsConfigurationChanges(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &memoryActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "changelog")
	other := seedRevisionProject(t, s, "changelog-other")

	reader, hidden, ungated := nextID(), nextID(), nextID()
	projectaccess.SetLookup(func(id uint64) projectaccess.Access {
		return projectaccess.Access{
			Members: []uint64{reader, hidden, ungated},
			SectionReaders: map[string][]uint64{
				"context.policies": {reader, ungated},
				"setup.gates":      {reader, hidden},
				"build.agents":     {reader, ungated},
			},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })
	ctx := asUser(reader)

	add := func(id uint64, rev uint64, resource, action, errText string) {
		log.actions = append(log.actions, &actionlog.Action{
			ID: id, ResourceRevisionID: rev, Resource: resource, Action: action, Error: errText,
			Description: action + " " + resource,
		})
	}
	add(1, p.ID, "corteza::system:project/1", "create", "")
	add(2, p.ID, "corteza::system:project-policy/2", "create", "")
	add(3, p.ID, "corteza::compose:namespace/3", "lookup", "")
	add(4, p.ID, "corteza::compose:record/4/5/6", "update", "")
	add(5, p.ID, "corteza::system:project-policy/2", "update", "not allowed")
	add(6, other.ID, "corteza::system:project/9", "update", "")
	add(7, p.ID, "corteza::compose:module/7", "create", "")
	add(8, p.ID, "corteza::system:project/1", "updateGates", "")
	add(9, p.ID, "corteza::compose:module/7", "create", "")

	ids := func(entries []*ProjectChangelogEntry) []uint64 {
		out := make([]uint64, len(entries))
		for i, e := range entries {
			out[i] = e.ID
		}
		return out
	}

	all, err := svc.Changelog(ctx, p.ID, 0, 0)
	require.NoError(t, err)
	require.Equal(t, []uint64{9, 8, 7, 2, 1}, ids(all), "newest first; no read, record, failure or other version")

	first, err := svc.Changelog(ctx, p.ID, 0, 2)
	require.NoError(t, err)
	require.Equal(t, []uint64{9, 8}, ids(first))
	next, err := svc.Changelog(ctx, p.ID, first[len(first)-1].ID, 2)
	require.NoError(t, err)
	require.Equal(t, []uint64{7, 2}, ids(next), "the next page starts below the last entry")

	// The same create recorded twice in a row is shown once.
	log.actions = append(log.actions, &actionlog.Action{
		ID: 10, ResourceRevisionID: p.ID, Resource: "corteza::compose:module/7", Action: "create",
		Description: "create corteza::compose:module/7",
	})
	twice, err := svc.Changelog(ctx, p.ID, 0, 2)
	require.NoError(t, err)
	require.Equal(t, []uint64{10, 8}, ids(twice), "a repeat right after the same entry is left out")

	// A member whose roles hide Policies and Agents sees none of their changes;
	// the log names a kind with or without "corteza::".
	log.actions = append(log.actions, &actionlog.Action{
		ID: 11, ResourceRevisionID: p.ID, Resource: "system:agent/12", Action: "update",
		Description: "update system:agent/12",
	})
	theirs, err := svc.Changelog(asUser(hidden), p.ID, 0, 0)
	require.NoError(t, err)
	require.Equal(t, []uint64{10, 8, 7, 1}, ids(theirs), "the hidden sections' entries are left out")
	mine, err := svc.Changelog(ctx, p.ID, 0, 0)
	require.NoError(t, err)
	require.Equal(t, []uint64{11, 10, 8, 7, 2, 1}, ids(mine))

	// Without Approval gates the gate change goes, and the module creates on
	// either side of it read as one.
	ungatedLog, err := svc.Changelog(asUser(ungated), p.ID, 0, 0)
	require.NoError(t, err)
	require.Equal(t, []uint64{11, 10, 2, 1}, ids(ungatedLog))

	// Someone reading the project without being a member is not governed by
	// the matrix.
	stranger, err := svc.Changelog(asUser(nextID()), p.ID, 0, 0)
	require.NoError(t, err)
	require.Equal(t, []uint64{11, 10, 8, 7, 2, 1}, ids(stranger))
}

// TestChangelogPlacesEachChange: every entry says where the console shows it,
// as the event log does — a report under its regime, a policy under Policies,
// the gates under Setup.
func TestChangelogPlacesEachChange(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &memoryActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "changelog-areas")

	for i, r := range [][2]string{
		{"corteza::system:project-policy/2", "update"},
		{"corteza::system:project-submission/3", "create"},
		{"corteza::system:project/1", "updateGates"},
	} {
		log.actions = append(log.actions, &actionlog.Action{
			ID: uint64(i + 1), ResourceRevisionID: p.ID, Resource: r[0], Action: r[1],
			Description: r[1] + " " + r[0],
		})
	}

	all, err := svc.Changelog(asUser(nextID()), p.ID, 0, 0)
	require.NoError(t, err)
	areas := map[uint64]string{}
	for _, e := range all {
		areas[e.ID] = e.Area
	}
	require.Equal(t, "context.policies", areas[1])
	require.True(t, strings.HasPrefix(areas[2], "comply."), "a report is under Comply, not %q", areas[2])
	require.Equal(t, "setup.gates", areas[3])
}

// Two members added in a row are two entries, each naming its member, and the
// namespace copied when a draft is branched is not an entry of its own.
func TestChangelogKeepsDistinctMembersAndSkipsBranching(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	log := &memoryActionlog{}
	svc.actionlog = log
	p := seedRevisionProject(t, s, "changelog-members")

	for i, user := range []uint64{nextID(), nextID()} {
		_, err := svc.AddMember(context.Background(), &types.ProjectMember{
			ProjectID: p.ID, UserID: user, Role: types.ProjectMemberRoleBuilder,
		})
		require.NoError(t, err)
		log.actions[i].ID = uint64(i + 1)
		log.actions[i].ResourceRevisionID = p.ID
	}
	log.actions = append(log.actions, &actionlog.Action{
		ID: 3, ResourceRevisionID: p.ID, Resource: "corteza::compose:namespace/3", Action: "clone",
		Description: "cloned {namespace}",
	})

	all, err := svc.Changelog(context.Background(), p.ID, 0, 0)
	require.NoError(t, err)
	require.Len(t, all, 2)
	for _, e := range all {
		require.Equal(t, "addMember", e.Action)
		require.Equal(t, "member", e.Delta[0].Key)
		require.Equal(t, []any{"builder"}, e.Delta[1].New)
	}
	require.NotEqual(t, all[0].Delta[0].New, all[1].Delta[0].New)
}

// A project's own actions are recorded against the version they act on.
func TestProjectActionsAreAttributedToTheirVersion(t *testing.T) {
	var r actionlog.ProjectResourcer = types.Project{ID: 42}
	require.Equal(t, uint64(42), r.ProjectRef())
}

// Branching a draft is logged on the new draft, and publishing on the version
// that went live.
func TestBranchAndPublishAreLoggedOnTheirVersion(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = &countingRecordSvc{}
	log := &recordingActionlog{}
	svc.actionlog = log
	ctx := context.Background()

	root := seedRevisionProject(t, s, "changelog-branch")
	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)
	approveDraft(t, svc, s, draft)
	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	names := log.names()
	require.Equal(t, "createRevision", names[0])
	require.Equal(t, "publish", names[len(names)-1])
	for _, a := range []*actionlog.Action{log.recorded[0], log.recorded[len(log.recorded)-1]} {
		require.Equal(t, draft.ID, a.ResourceRevisionID, a.Action)
	}
}

// TestChangelogProjectSectionsAreConsoleSections holds every section a
// project action is shown in to one the console has, so a reader's section
// rule can reach it, and the privacy notice to its own section.
func TestChangelogProjectSectionsAreConsoleSections(t *testing.T) {
	for action, areas := range changelogProjectSections {
		for _, area := range areas {
			stage, section, _ := strings.Cut(area, ".")
			require.Contains(t, types.ProjectStageSections[stage], section, "%s: %s", action, area)
		}
	}

	notice := []string{"context.privacyNotice", "govern.privacyNotice"}
	require.Equal(t, notice, changelogProjectSections["savePrivacyNotice"])
	require.Equal(t, notice, changelogProjectSections["publishPrivacyNotice"])
	require.Equal(t, []string{"build.users"}, changelogProjectSections["recordPrivacyAcceptance"])
}

// searchMatches is the store's search: the description, action, resource or
// error holding f.Search, ignoring case, or an actor it names.
func searchMatches(a *actionlog.Action, f actionlog.Filter) bool {
	q := strings.ToLower(strings.TrimSpace(f.Search))
	if q == "" {
		return true
	}
	for _, v := range []string{a.Description, a.Action, a.Resource, a.Error} {
		if strings.Contains(strings.ToLower(v), q) {
			return true
		}
	}
	return slices.Contains(f.SearchActorIDs, strconv.FormatUint(a.ActorID, 10))
}

package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/actionlog"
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

	all, err := svc.Changelog(context.Background(), p.ID, 0, 0)
	require.NoError(t, err)
	require.Equal(t, []uint64{9, 8, 7, 2, 1}, ids(all), "newest first; no read, record, failure or other version")

	first, err := svc.Changelog(context.Background(), p.ID, 0, 2)
	require.NoError(t, err)
	require.Equal(t, []uint64{9, 8}, ids(first))
	next, err := svc.Changelog(context.Background(), p.ID, first[len(first)-1].ID, 2)
	require.NoError(t, err)
	require.Equal(t, []uint64{7, 2}, ids(next), "the next page starts below the last entry")

	// The same create recorded twice in a row is shown once.
	log.actions = append(log.actions, &actionlog.Action{
		ID: 10, ResourceRevisionID: p.ID, Resource: "corteza::compose:module/7", Action: "create",
		Description: "create corteza::compose:module/7",
	})
	twice, err := svc.Changelog(context.Background(), p.ID, 0, 2)
	require.NoError(t, err)
	require.Equal(t, []uint64{10, 8}, ids(twice), "a repeat right after the same entry is left out")
}

// A project's own actions are recorded against the version they act on.
func TestProjectActionsAreAttributedToTheirVersion(t *testing.T) {
	var r actionlog.ProjectResourcer = types.Project{ID: 42}
	require.Equal(t, uint64(42), r.ProjectRef())
}

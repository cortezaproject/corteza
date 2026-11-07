package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// requestDenyAC lets a caller edit every request but the ones it names.
type requestDenyAC struct {
	requestAC
	deny map[uint64]bool
}

func (ac requestDenyAC) CanUpdateProjectRequest(_ context.Context, r *types.ProjectRequest) bool {
	return !ac.deny[r.ID]
}

// Assigning several requests gives each the assignee, the caller unless one
// is named, and moves a New one to Assigned; it logs each it changed, and
// changes none when any one of them may not be assigned.
func TestProjectRequest_Assign(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	log := actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeProductionPolicy())
	ac := &requestDenyAC{requestAC: requestAC{edit: true}, deny: map[uint64]bool{}}
	svc := &projectRequest{store: s, ac: ac, actionlog: log}

	user := func(member bool) uint64 {
		u := &types.User{ID: nextID(), CreatedAt: time.Now()}
		u.Handle = "assign-" + strconv.FormatUint(u.ID, 10)
		u.Email = u.Handle + "@example.test"
		require.NoError(t, store.CreateUser(ctx, s, u))
		if member {
			require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: u.ID, Role: types.ProjectMemberRoleBuilder, CreatedAt: time.Now()}))
		}
		return u.ID
	}
	me, ben, stranger := user(true), user(true), user(false)
	as := a.SetIdentityToContext(ctx, a.Authenticated(me))

	raise := func(status, resolution string, assignee uint64) *types.ProjectRequest {
		r, err := svc.Create(as, &types.ProjectRequest{
			ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Status: status, AssigneeID: assignee,
			Meta: types.ProjectRequestMeta{Resolution: resolution},
		})
		require.NoError(t, err)
		return r
	}
	fresh, working, mine := raise("new", "", 0), raise("in_progress", "", ben), raise("in_progress", "", me)

	stored := func(id uint64) *types.ProjectRequest {
		r, err := store.LookupProjectRequestByID(ctx, s, id)
		require.NoError(t, err)
		return r
	}
	updates := func(id uint64) int {
		set, _, err := log.Find(ctx, actionlog.Filter{Resource: types.ProjectRequestRbacResource(id), Action: "update"})
		require.NoError(t, err)
		n := 0
		for _, e := range set {
			if e.Error == "" {
				n++
			}
		}
		return n
	}

	// Each refused set holds one request that may not be assigned; none of
	// them changes.
	archived := &types.ProjectRequest{
		ID: nextID(), ProjectID: root.ID, RevisionID: root.ID, LastRevisionID: root.ID, Type: types.ProjectRequestIncident,
		RefNo: 90, Title: "archived", Status: "resolved", Priority: "medium", Source: "portal", CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateProjectRequest(ctx, s, archived))
	_, otherRev := seedRevisionChain(t, s)
	other, err := svc.Create(as, &types.ProjectRequest{ProjectID: otherRev.ID, Type: types.ProjectRequestIncident, Title: "elsewhere"})
	require.NoError(t, err)
	denied := raise("new", "", 0)
	ac.deny[denied.ID] = true

	for name, c := range map[string]struct {
		ids      []uint64
		assignee uint64
		msg      string
	}{
		"an archived one":       {[]uint64{fresh.ID, archived.ID}, 0, "this request belongs to an archived version and can no longer be changed"},
		"another chain's":       {[]uint64{fresh.ID, other.ID}, 0, "request not found"},
		"one the caller cannot": {[]uint64{fresh.ID, denied.ID}, 0, "not allowed to update this request"},
		"a non-member assignee": {[]uint64{fresh.ID}, stranger, "the assignee must be a member of this project"},
		"none":                  {[]uint64{0}, 0, "pick at least one request"},
	} {
		_, err := svc.Assign(as, rev.ID, c.ids, c.assignee, false)
		requireErrMessage(t, err, c.msg)
		require.Equal(t, "new", stored(fresh.ID).Status, name)
		require.Zero(t, stored(fresh.ID).AssigneeID, name)
	}
	many := make([]uint64, requestAssignMax+1)
	for i := range many {
		many[i] = nextID()
	}
	_, err = svc.Assign(as, rev.ID, many, 0, false)
	requireErrMessage(t, err, "change at most 100 requests at once")

	set, err := svc.Assign(as, root.ID, []uint64{fresh.ID, working.ID, mine.ID, fresh.ID}, 0, false)
	require.NoError(t, err)
	require.Len(t, set, 3, "each once")
	require.Equal(t, []uint64{me, me, me}, []uint64{stored(fresh.ID).AssigneeID, stored(working.ID).AssigneeID, stored(mine.ID).AssigneeID}, "the caller, by any version of the chain")
	require.Equal(t, "assigned", stored(fresh.ID).Status, "a new one is assigned")
	require.Equal(t, "in_progress", stored(working.ID).Status, "one being worked stays so")
	require.Equal(t, []int{1, 1, 0}, []int{updates(fresh.ID), updates(working.ID), updates(mine.ID)}, "logged where it changed")

	_, err = svc.Assign(as, rev.ID, []uint64{working.ID}, ben, false)
	require.NoError(t, err)
	require.Equal(t, ben, stored(working.ID).AssigneeID, "a named member")
}

// A request awaits triage when its caller does not say it classified it, and
// leaves it only on a save that says so, a bulk confirm or an assignment
// that confirms; nothing puts it back. Listing can keep to those awaiting it.
func TestProjectRequest_Triage(t *testing.T) {
	ctx := context.Background()
	s := newTestWorkItemStore(t)
	root, rev := seedRevisionChain(t, s)
	log := actionlog.NewService(s, zap.NewNop(), zap.NewNop(), actionlog.MakeProductionPolicy())
	svc := &projectRequest{store: s, ac: &requestAC{edit: true}, actionlog: log}

	me := &types.User{ID: nextID(), CreatedAt: time.Now(), Handle: "triager", Email: "triager@example.test"}
	require.NoError(t, store.CreateUser(ctx, s, me))
	require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: root.ID, UserID: me.ID, Role: types.ProjectMemberRoleBuilder, CreatedAt: time.Now()}))
	as := a.SetIdentityToContext(ctx, a.Authenticated(me.ID))

	raise := func(untriaged bool) *types.ProjectRequest {
		r, err := svc.Create(as, &types.ProjectRequest{ProjectID: rev.ID, Type: types.ProjectRequestIncident, Title: "x", Untriaged: untriaged})
		require.NoError(t, err)
		return r
	}
	stored := func(id uint64) *types.ProjectRequest {
		r, err := store.LookupProjectRequestByID(ctx, s, id)
		require.NoError(t, err)
		return r
	}
	waiting := func() []uint64 {
		set, _, err := svc.Search(as, types.ProjectRequestFilter{ProjectID: root.ID, Untriaged: true})
		require.NoError(t, err)
		ids := []uint64{}
		for _, r := range set {
			ids = append(ids, r.ID)
		}
		return ids
	}

	byHand, edited, confirmed, bulk, assigned := raise(false), raise(true), raise(true), raise(true), raise(true)
	require.False(t, stored(byHand.ID).Untriaged, "one its caller classified")
	require.ElementsMatch(t, []uint64{edited.ID, confirmed.ID, bulk.ID, assigned.ID}, waiting())

	upd := stored(edited.ID)
	upd.Meta.Impact = "high"
	_, err := svc.Update(as, upd)
	require.NoError(t, err)
	require.True(t, stored(edited.ID).Untriaged, "a save that does not say so leaves it waiting")

	upd = stored(confirmed.ID)
	upd.Untriaged = false
	_, err = svc.Update(as, upd)
	require.NoError(t, err)
	require.False(t, stored(confirmed.ID).Untriaged, "a save that says so confirms it")

	upd = stored(byHand.ID)
	upd.Untriaged = true
	_, err = svc.Update(as, upd)
	require.NoError(t, err)
	require.False(t, stored(byHand.ID).Untriaged, "nothing puts one back")

	_, err = svc.Assign(as, rev.ID, []uint64{assigned.ID}, 0, true)
	require.NoError(t, err)
	require.False(t, stored(assigned.ID).Untriaged, "an assignment that confirms")
	require.Equal(t, me.ID, stored(assigned.ID).AssigneeID)

	set, err := svc.Triage(as, rev.ID, []uint64{bulk.ID, byHand.ID}, false)
	require.NoError(t, err)
	require.Len(t, set, 2)
	require.False(t, stored(bulk.ID).Untriaged, "confirmed in bulk")
	require.Equal(t, []uint64{edited.ID}, waiting())

	_, err = svc.Triage(as, rev.ID, nil, false)
	requireErrMessage(t, err, "pick at least one request")
}

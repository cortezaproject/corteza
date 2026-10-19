package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/store"
	"github.com/stretchr/testify/require"
)

type fakeRunStore struct{ got types.RunFilter }

func (s *fakeRunStore) SearchAutomationRuns(_ context.Context, f types.RunFilter) (types.RunSet, types.RunFilter, error) {
	s.got = f
	if f.RunID == 404 {
		return types.RunSet{}, f, nil
	}
	return types.RunSet{{RunID: f.RunID}}, f, nil
}

type runAccess bool

func (a runAccess) CanSearchSessions(context.Context) bool { return bool(a) }

// TL;DR: the runs log takes the permission to search sessions, rejects a kind or status it does not know, and never pages unbounded.
// Example: an admin filters by "waiting" and gets prompted workflows and paused TAQs; a typo'd "paused" is an error, not an empty page.
func TestRun_Search(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	st := &fakeRunStore{}

	_, _, err := Run(nil, runAccess(false)).Search(ctx, types.RunFilter{})
	req.Error(err, "the runs log needs sessions.search")

	svc := &run{store: st, ac: runAccess(true)}

	_, _, err = svc.Search(ctx, types.RunFilter{Kind: "corredor"})
	req.ErrorContains(err, "unknown run kind")

	_, _, err = svc.Search(ctx, types.RunFilter{Status: []string{"paused"}})
	req.ErrorContains(err, "unknown run status")

	_, _, err = svc.Search(ctx, types.RunFilter{Status: []string{types.RunWaiting}})
	req.NoError(err)
	req.Equal(uint(runDefaultLimit), st.got.Limit)

	f := types.RunFilter{}
	f.Limit = 100000
	_, _, err = svc.Search(ctx, f)
	req.NoError(err)
	req.Equal(uint(runMaxLimit), st.got.Limit)

	r, err := svc.LookupByID(ctx, 7)
	req.NoError(err)
	req.Equal(uint64(7), r.RunID)

	_, err = svc.LookupByID(ctx, 404)
	req.ErrorIs(err, store.ErrNotFound)
}

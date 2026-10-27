package service

import (
	"context"
	"slices"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// requestVersions is a chain's versions, oldest first, its live version
	// and its draft. Live requests are worked on the live version, test ones
	// on the draft.
	requestVersions struct {
		chain types.ProjectSet
		live  *types.Project
		draft *types.Project
	}
)

// loadRequestVersions reads the versions of the chain rootID names.
func loadRequestVersions(ctx context.Context, s store.Projects, rootID uint64) (*requestVersions, error) {
	set, err := chainVersions(ctx, s, rootID)
	if err != nil {
		return nil, err
	}

	chain := slices.Clone(set)
	slices.SortStableFunc(chain, func(a, b *types.Project) int {
		if a.Revision != b.Revision {
			return a.Revision - b.Revision
		}
		return a.CreatedAt.Compare(b.CreatedAt)
	})

	vv := &requestVersions{chain: chain}
	for _, v := range chain {
		switch v.Status {
		case types.ProjectStatusActive:
			vv.live = v
		case types.ProjectStatusDraft:
			vv.draft = v
		}
	}
	return vv, nil
}

func (vv *requestVersions) at(id uint64) int {
	return slices.IndexFunc(vv.chain, func(v *types.Project) bool { return v.ID == id })
}

// raisesOn reports whether requests are raised on the version id names, and
// whether they are tests there: live on the live version, tests on the draft.
func (vv *requestVersions) raisesOn(id uint64) (test, ok bool) {
	switch {
	case vv.live != nil && vv.live.ID == id:
		return false, true
	case vv.draft != nil && vv.draft.ID == id:
		return true, true
	}
	return false, false
}

// workedOn is the version requests of the kind test names are worked on; 0
// when the chain has none.
func (vv *requestVersions) workedOn(test bool) uint64 {
	v := vv.live
	if test {
		v = vv.draft
	}
	if v == nil {
		return 0
	}
	return v.ID
}

// tags are the versions r is tagged with, oldest first: from the one it was
// raised on to the last one it was carried over to.
func (vv *requestVersions) tags(r *types.ProjectRequest) []uint64 {
	from, to := vv.at(r.RevisionID), vv.at(r.LastVersion())
	if from < 0 || to < from {
		return []uint64{r.RevisionID}
	}
	out := make([]uint64, 0, to-from+1)
	for _, v := range vv.chain[from : to+1] {
		out = append(out, v.ID)
	}
	return out
}

// archived reports whether r is no longer tagged with the version its kind is
// worked on.
func (vv *requestVersions) archived(r *types.ProjectRequest) bool {
	id := vv.workedOn(r.Test)
	return id == 0 || r.LastVersion() != id
}

// filterTagged narrows f to the requests tagged with versionID: raised on it
// or before it, and carried over to it or past it. It reports false when the
// version is not one of the chain's, so nothing can match.
func (vv *requestVersions) filterTagged(f *types.ProjectRequestFilter, versionID uint64) bool {
	at := vv.at(versionID)
	if at < 0 {
		return false
	}
	f.RevisionIDs, f.LastRevisionIDs = nil, nil
	for i, v := range vv.chain {
		if i <= at {
			f.RevisionIDs = append(f.RevisionIDs, v.ID)
		}
		if i >= at {
			f.LastRevisionIDs = append(f.LastRevisionIDs, v.ID)
		}
	}
	return true
}

// VersionTagger reads the chain rootID names once and tells, of each of its
// requests, the versions it is tagged with and whether it is archived.
func (svc *projectRequest) VersionTagger(ctx context.Context, rootID uint64) func(*types.ProjectRequest) ([]uint64, bool) {
	vv, err := loadRequestVersions(ctx, svc.store, rootID)
	if err != nil {
		return func(r *types.ProjectRequest) ([]uint64, bool) { return []uint64{r.RevisionID}, false }
	}
	return func(r *types.ProjectRequest) ([]uint64, bool) { return vv.tags(r), vv.archived(r) }
}

// carryOverProjectRequests moves the chain's open requests tagged with the
// outgoing live version from on to the version to going live.
func carryOverProjectRequests(ctx context.Context, s store.Storer, rootID, from, to uint64) (types.ProjectRequestSet, error) {
	set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{
		ProjectID:       rootID,
		LastRevisionIDs: []uint64{from},
		Test:            filter.StateExcluded,
		Status:          types.ProjectRequestOpenStatuses,
		Deleted:         filter.StateExcluded,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range set {
		r.LastRevisionID = to
		if err = store.UpdateProjectRequest(ctx, s, r); err != nil {
			return nil, err
		}
	}
	return set, nil
}

// logRequestCarryOver records each request a publish carried over to v.
var logRequestCarryOver = func(ctx context.Context, set types.ProjectRequestSet, v *types.Project) {
	if DefaultProjectRequest == nil {
		return
	}
	for _, r := range set {
		_ = DefaultProjectRequest.recordAction(ctx, &projectRequestActionProps{projectRequest: r, version: v}, ProjectRequestActionCarryOver, nil)
	}
}

// clearTestProjectRequests deletes the test requests raised on the chain's
// draft draftID as it goes live.
func clearTestProjectRequests(ctx context.Context, s store.Storer, rootID, draftID uint64) (types.ProjectRequestSet, error) {
	set, _, err := store.SearchProjectRequests(ctx, s, types.ProjectRequestFilter{
		ProjectID:  rootID,
		RevisionID: draftID,
		Test:       filter.StateExclusive,
		Deleted:    filter.StateExcluded,
	})
	if err != nil {
		return nil, err
	}
	for _, r := range set {
		r.DeletedAt = now()
		r.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
		if err = store.UpdateProjectRequest(ctx, s, r); err != nil {
			return nil, err
		}
	}
	return set, nil
}

// logRequestTestClear records each test request a publish of v deleted.
var logRequestTestClear = func(ctx context.Context, set types.ProjectRequestSet, v *types.Project) {
	if DefaultProjectRequest == nil {
		return
	}
	for _, r := range set {
		_ = DefaultProjectRequest.recordAction(ctx, &projectRequestActionProps{projectRequest: r, version: v}, ProjectRequestActionClearTest, nil)
	}
}

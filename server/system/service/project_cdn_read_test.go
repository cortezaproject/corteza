package service

import (
	"context"
	"testing"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// cdnReadAC answers only the project read that the CDN settings ask for.
type cdnReadAC struct {
	projectCdnAccessController
	reads bool
}

func (c cdnReadAC) CanReadProject(context.Context, *types.Project) bool { return c.reads }

// TestProjectCdn_SettingsNeedTheProjectsRead — cdnjs and what uses each origin
// are shown only to who reads the project version and, as a member, its
// Content Delivery Networks section.
func TestProjectCdn_SettingsNeedTheProjectsRead(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	rev, _ := seedGovernanceRevision(t, s)

	reader, outsider, noSection := nextID(), nextID(), nextID()
	projectaccess.SetLookup(func(uint64) projectaccess.Access {
		return projectaccess.Access{
			Members:        []uint64{reader, noSection},
			SectionReaders: map[string][]uint64{"setup.cdn": {reader}},
		}
	})
	t.Cleanup(func() { projectaccess.SetLookup(nil) })

	as := func(id uint64) context.Context {
		return a.SetIdentityToContext(context.Background(), a.Authenticated(id))
	}
	reads := func(svc *projectCdn, ctx context.Context) bool {
		_, usesErr := svc.Uses(ctx, rev.ID)
		_, cdnjsErr := svc.CdnjsAllowed(ctx, rev.ID)
		require.Equal(t, usesErr == nil, cdnjsErr == nil, "Uses and CdnjsAllowed answer alike")
		return usesErr == nil
	}

	readsProject := &projectCdn{store: s, ac: cdnReadAC{reads: true}}
	require.True(t, reads(readsProject, as(reader)), "a member reading the section")
	require.True(t, reads(readsProject, as(outsider)), "a non-member whose permissions read the project")
	require.False(t, reads(readsProject, as(noSection)), "a member without the section")

	require.False(t, reads(&projectCdn{store: s, ac: cdnReadAC{}}, as(outsider)), "no read on the project")
	require.False(t, reads(&projectCdn{store: s}, as(reader)), "an access control that cannot answer refuses")
}

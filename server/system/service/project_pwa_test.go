package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestProjectPwa_RefusesWhatIsNotAnApp(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectPwa{store: s}

	signIn := &types.AuthClient{ID: nextID(), ProjectID: rev.ProjectID, Meta: &types.AuthClientMeta{Name: "portal"}, ValidGrant: "authorization_code"}
	machine := &types.AuthClient{ID: nextID(), ProjectID: rev.ProjectID, Meta: &types.AuthClientMeta{Name: "sync"}, ValidGrant: "client_credentials"}
	other := &types.AuthClient{ID: nextID(), ProjectID: nextID(), Meta: &types.AuthClientMeta{Name: "other"}, ValidGrant: "authorization_code"}
	require.NoError(t, store.CreateAuthClient(ctx, s, signIn, machine, other))

	store := func(name, kind, enc string) types.ProjectPwaMeta {
		return types.ProjectPwaMeta{Stores: []types.ProjectPwaStore{{Name: name, Kind: kind, Encryption: enc}}}
	}

	for name, c := range map[string]struct {
		w    *types.ProjectPwa
		want string
	}{
		"no name":                  {&types.ProjectPwa{Name: " "}, "name is required"},
		"a relative URL":           {&types.ProjectPwa{Name: "X", URL: "/app"}, "the start URL must be an absolute http or https address"},
		"an unknown access":        {&types.ProjectPwa{Name: "X", Access: "private"}, "access must be public or signin"},
		"a form's control":         {&types.ProjectPwa{Name: "X", Meta: types.ProjectPwaMeta{Controls: []string{"https", "bot"}}}, "a control is not one of the progressive web app controls"},
		"a store with no name":     {&types.ProjectPwa{Name: "X", Meta: store(" ", "indexeddb", "session")}, "each store needs a name"},
		"a store of no kind":       {&types.ProjectPwa{Name: "X", Meta: store("s", "cookies", "session")}, "each store needs a name"},
		"a store of no encryption": {&types.ProjectPwa{Name: "X", Meta: store("s", "opfs", "rot13")}, "each store needs a name"},
		"a maintainer outside":     {&types.ProjectPwa{Name: "X", Meta: types.ProjectPwaMeta{Maintainer: types.ProjectExternalMaintainer{Type: "person", UserID: nextID()}}}, "a maintaining person must be a member of the project"},
		"another project's client": {&types.ProjectPwa{Name: "X", ClientID: other.ID}, "the auth client must be one of the project's own"},
		"a machine client":         {&types.ProjectPwa{Name: "X", ClientID: machine.ID}, "a progressive web app signs people in"},
	} {
		t.Run(name, func(t *testing.T) {
			c.w.ProjectID = rev.ID
			err := svc.beforeCreate(ctx, c.w)
			require.Error(t, err)
			require.Contains(t, err.Error(), c.want)
		})
	}

	w := &types.ProjectPwa{ProjectID: rev.ID, Name: " Inspections ", ClientID: signIn.ID, Meta: types.ProjectPwaMeta{
		Controls:   []string{"https", "https", "wipe"},
		Stores:     []types.ProjectPwaStore{{Name: " drafts ", Kind: "indexeddb", Encryption: "none"}},
		Maintainer: types.ProjectExternalMaintainer{Type: "person", UserID: member, Name: "ignored"},
	}}
	require.NoError(t, svc.beforeCreate(ctx, w))
	require.Equal(t, "Inspections", w.Name)
	require.Equal(t, types.ExternalAccessSignIn, w.Access, "sign-in when unset")
	require.Equal(t, []string{"https", "wipe"}, w.Meta.Controls)
	require.Equal(t, "drafts", w.Meta.Stores[0].Name)
	require.Empty(t, w.Meta.Maintainer.Name, "a member is named by their account")
}

func TestProjectPwa_RefusesAPublishedVersion(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectPwa{store: s}

	require.Error(t, svc.beforeCreate(ctx, &types.ProjectPwa{ProjectID: rev.ProjectID, Name: "X"}), "the chain's root is the live version")
}

func TestProjectPwa_Requirements(t *testing.T) {
	signIn := &types.AuthClient{ValidGrant: "authorization_code"}
	machine := &types.AuthClient{ValidGrant: "client_credentials"}

	met := func(w types.ProjectPwa, c *types.AuthClient) map[string]types.ProjectExternalRequirement {
		out := map[string]types.ProjectExternalRequirement{}
		for _, r := range w.Requirements(c) {
			out[r.Key] = r
		}
		return out
	}

	ready := types.ProjectPwa{Access: types.ExternalAccessSignIn, Meta: types.ProjectPwaMeta{
		Controls:   []string{"https", "csp", "tokens", "swscope", "cachepd", "wipe", "session"},
		Stores:     []types.ProjectPwaStore{{Name: "inspections", Kind: "indexeddb", Encryption: "session"}, {Name: "photos", Kind: "cache", Encryption: "device"}},
		Maintainer: types.ProjectExternalMaintainer{Type: "org", Name: "Brightline"},
		Source:     types.ProjectExternalSource{Version: "v1", Repo: "https://git.example.com/p", Ref: "abc"},
	}}
	for k, r := range met(ready, signIn) {
		require.True(t, r.Met, "a ready PWA meets %s", k)
	}

	require.Equal(t, "machine", met(ready, machine)["auth"].Reason, "even a public PWA signs people in")
	require.Equal(t, "missing", met(ready, nil)["auth"].Reason)

	plain := ready
	plain.Meta.Stores = append([]types.ProjectPwaStore{}, ready.Meta.Stores...)
	plain.Meta.Stores[1].Encryption = "none"
	got := met(plain, signIn)["sec"]
	require.False(t, got.Met)
	require.Equal(t, []string{"photos"}, got.Plain)

	none := ready
	none.Meta.Stores = nil
	got = met(none, signIn)["sec"]
	require.False(t, got.Met, "no store declared")
	require.True(t, got.NoStores)

	public := ready
	public.Access = types.ExternalAccessPublic
	got = met(public, signIn)["sec"]
	require.Equal(t, []string{"rate", "scope"}, got.Missing, "a public PWA needs the public controls, not the sign-in ones")
}

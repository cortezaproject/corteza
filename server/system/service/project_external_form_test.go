package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestProjectExternalForm_RefusesWhatIsNotAForm(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectExternalForm{store: s}

	own := &types.AuthClient{ID: nextID(), ProjectID: rev.ProjectID, Meta: &types.AuthClientMeta{Name: "own"}, ValidGrant: "authorization_code"}
	other := &types.AuthClient{ID: nextID(), ProjectID: nextID(), Meta: &types.AuthClientMeta{Name: "other"}}
	platform := &types.AuthClient{ID: nextID(), Meta: &types.AuthClientMeta{Name: "platform"}}
	require.NoError(t, store.CreateAuthClient(ctx, s, own, other, platform))

	for name, c := range map[string]struct {
		f    *types.ProjectExternalForm
		want string
	}{
		"no name":                    {&types.ProjectExternalForm{Name: " "}, "name is required"},
		"a relative URL":             {&types.ProjectExternalForm{Name: "X", URL: "/forms/1"}, "the form's URL must be an absolute http or https address"},
		"a non-web URL":              {&types.ProjectExternalForm{Name: "X", URL: "ftp://host/f"}, "the form's URL must be an absolute http or https address"},
		"an unknown access":          {&types.ProjectExternalForm{Name: "X", Access: "private"}, "access must be public or signin"},
		"an unknown control":         {&types.ProjectExternalForm{Name: "X", Meta: types.ProjectExternalFormMeta{Controls: []string{"https", "magic"}}}, "a control is not one of the external form controls"},
		"an unknown maintainer":      {&types.ProjectExternalForm{Name: "X", Meta: types.ProjectExternalFormMeta{Maintainer: types.ProjectExternalFormMaintainer{Type: "robot"}}}, "the maintainer must be an AI, a project member or an organisation, named"},
		"a maintainer outside":       {&types.ProjectExternalForm{Name: "X", Meta: types.ProjectExternalFormMeta{Maintainer: types.ProjectExternalFormMaintainer{Type: "person", UserID: nextID()}}}, "a maintaining person must be a member of the project"},
		"another project's client":   {&types.ProjectExternalForm{Name: "X", ClientID: other.ID}, "the auth client must be one of the project's own"},
		"a platform client":          {&types.ProjectExternalForm{Name: "X", ClientID: platform.ID}, "the auth client must be one of the project's own"},
		"a client that is not there": {&types.ProjectExternalForm{Name: "X", ClientID: nextID()}, "the auth client must be one of the project's own"},
	} {
		t.Run(name, func(t *testing.T) {
			c.f.ProjectID = rev.ID
			requireErrMessage(t, svc.beforeCreate(ctx, c.f), c.want)
		})
	}

	f := &types.ProjectExternalForm{ProjectID: rev.ID, Name: " Intake ", URL: " https://forms.example.com/intake ", ClientID: own.ID, Meta: types.ProjectExternalFormMeta{
		Controls:   []string{"https", "https", "bot"},
		Maintainer: types.ProjectExternalFormMaintainer{Type: "person", UserID: member, Name: "ignored"},
	}}
	require.NoError(t, svc.beforeCreate(ctx, f))
	require.Equal(t, "Intake", f.Name)
	require.Equal(t, "https://forms.example.com/intake", f.URL)
	require.Equal(t, types.ExternalFormAccessPublic, f.Access, "public when unset")
	require.Equal(t, []string{"https", "bot"}, f.Meta.Controls, "a control named twice is kept once")
	require.Empty(t, f.Meta.Maintainer.Name, "a member is named by their account")
}

func TestProjectExternalForm_RefusesAPublishedVersion(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectExternalForm{store: s}

	err := svc.beforeCreate(ctx, &types.ProjectExternalForm{ProjectID: rev.ProjectID, Name: "X"})
	require.Error(t, err, "the chain's root is the live version")
}

func TestProjectExternalForm_Requirements(t *testing.T) {
	signIn := &types.AuthClient{ValidGrant: "authorization_code"}
	machine := &types.AuthClient{ValidGrant: "client_credentials"}
	all := []string{"https", "validate", "nostore", "csp", "bot", "rate", "scope", "session"}

	met := func(f types.ProjectExternalForm, c *types.AuthClient) map[string]types.ProjectExternalFormRequirement {
		out := map[string]types.ProjectExternalFormRequirement{}
		for _, r := range f.Requirements(c) {
			out[r.Key] = r
		}
		return out
	}

	ready := types.ProjectExternalForm{Access: types.ExternalFormAccessPublic, Meta: types.ProjectExternalFormMeta{
		Controls:   all,
		Maintainer: types.ProjectExternalFormMaintainer{Type: "ai", Name: "Claude Code"},
		Source:     types.ProjectExternalFormSource{Version: "v1", Repo: "https://git.example.com/f", Ref: "abc123"},
	}}
	for k, r := range met(ready, machine) {
		require.True(t, r.Met, "a public form on any client meets %s", k)
	}

	got := met(types.ProjectExternalForm{Access: types.ExternalFormAccessPublic}, nil)
	require.Equal(t, "missing", got["auth"].Reason)
	require.Equal(t, []string{"https", "validate", "nostore", "csp", "bot", "rate", "scope"}, got["sec"].Missing,
		"a public form needs the public controls, not the sign-in one")
	require.False(t, got["code"].Met)
	require.False(t, got["maint"].Met)

	signin := ready
	signin.Access = types.ExternalFormAccessSignIn
	signin.Meta.Controls = []string{"https", "validate", "nostore", "csp"}
	got = met(signin, machine)
	require.Equal(t, "machine", got["auth"].Reason, "a sign-in form needs a client people sign in through")
	require.Equal(t, []string{"session"}, got["sec"].Missing)
	require.True(t, met(signin, signIn)["auth"].Met)

	half := ready
	half.Meta.Source.Ref = ""
	half.Meta.Maintainer = types.ProjectExternalFormMaintainer{Type: "person"}
	got = met(half, signIn)
	require.False(t, got["code"].Met, "a source without its pinned ref")
	require.False(t, got["maint"].Met, "a person not picked")
}

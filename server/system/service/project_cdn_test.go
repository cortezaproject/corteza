package service

import (
	"context"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func TestProjectCdn_RefusesWhatIsNotACdn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, member := seedGovernanceRevision(t, s)
	svc := &projectCdn{store: s}

	ours := &types.ProjectAiSystem{ID: nextID(), ProjectID: rev.ID, Handle: "ours", RiskClass: "minimal"}
	theirs := &types.ProjectAiSystem{ID: nextID(), ProjectID: nextID(), Handle: "theirs", RiskClass: "minimal"}
	require.NoError(t, store.CreateProjectAiSystem(ctx, s, ours, theirs))

	taken := &types.ProjectCdn{ID: nextID(), ProjectID: rev.ID, Name: "jsDelivr", Status: types.CdnStatusAwaiting, Meta: types.ProjectCdnMeta{Hosts: []string{"https://cdn.jsdelivr.net"}}}
	require.NoError(t, store.CreateProjectCdn(ctx, s, taken))

	hosts := func(hh ...string) types.ProjectCdnMeta { return types.ProjectCdnMeta{Hosts: hh} }
	approver := func(id uint64) types.ProjectCdnMeta {
		m := hosts("https://unpkg.com")
		if id != 0 {
			m.ApproverID = strconv.FormatUint(id, 10)
		}
		return m
	}

	for name, c := range map[string]struct {
		c    *types.ProjectCdn
		want string
	}{
		"no name":                   {&types.ProjectCdn{Name: " ", Meta: hosts("https://unpkg.com")}, "name is required"},
		"no host":                   {&types.ProjectCdn{Name: "X"}, "at least one host"},
		"a plain-http host":         {&types.ProjectCdn{Name: "X", Meta: hosts("http://unpkg.com")}, "exact https origin"},
		"a host with a path":        {&types.ProjectCdn{Name: "X", Meta: hosts("https://unpkg.com/react")}, "exact https origin"},
		"a wildcard host":           {&types.ProjectCdn{Name: "X", Meta: hosts("https://*.unpkg.com")}, "exact https origin"},
		"cdnjs":                     {&types.ProjectCdn{Name: "X", Meta: hosts("https://cdnjs.cloudflare.com/")}, "switched on or off rather than listed"},
		"a host another CDN lists":  {&types.ProjectCdn{Name: "X", Meta: hosts("https://CDN.jsdelivr.net")}, "already listed"},
		"an unknown status":         {&types.ProjectCdn{Name: "X", Status: "maybe", Meta: hosts("https://unpkg.com")}, "awaiting, approved or declined"},
		"approved by nobody":        {&types.ProjectCdn{Name: "X", Status: types.CdnStatusApproved, Meta: approver(0)}, "names the project member"},
		"approved by an outsider":   {&types.ProjectCdn{Name: "X", Status: types.CdnStatusApproved, Meta: approver(nextID())}, "member of the project"},
		"declined without a reason": {&types.ProjectCdn{Name: "X", Status: types.CdnStatusDeclined, Meta: approver(member)}, "says why"},
		"another project's AI":      {&types.ProjectCdn{Name: "X", AiSystemID: theirs.ID, Meta: types.ProjectCdnMeta{Hosts: []string{"https://unpkg.com"}, AI: true}}, "this project version's own"},
		"an asset with no name":     {&types.ProjectCdn{Name: "X", Meta: types.ProjectCdnMeta{Hosts: []string{"https://unpkg.com"}, Assets: []types.ProjectCdnAsset{{Version: "1"}}}}, "each asset needs a name"},
	} {
		t.Run(name, func(t *testing.T) {
			c.c.ProjectID = rev.ID
			err := svc.beforeCreate(ctx, c.c)
			require.Error(t, err)
			require.Contains(t, err.Error(), c.want)
		})
	}

	t.Run("an awaiting one keeps no decision", func(t *testing.T) {
		c := &types.ProjectCdn{ProjectID: rev.ID, Name: " Hugging Face ", AiSystemID: ours.ID, Meta: types.ProjectCdnMeta{
			Hosts: []string{"https://cdn-lfs.huggingface.co/"}, AI: true, ApproverID: strconv.FormatUint(member, 10), DeclineReason: "x",
		}}
		require.NoError(t, svc.beforeCreate(ctx, c))
		require.Equal(t, "Hugging Face", c.Name)
		require.Equal(t, types.CdnStatusAwaiting, c.Status, "awaiting when unset")
		require.Equal(t, []string{"https://cdn-lfs.huggingface.co"}, c.Meta.Hosts)
		require.Equal(t, ours.ID, c.AiSystemID)
		require.Empty(t, c.Meta.ApproverID)
		require.Empty(t, c.Meta.DeclineReason)
	})

	t.Run("a decision is dated, and an AI link needs the flag", func(t *testing.T) {
		c := &types.ProjectCdn{ProjectID: rev.ID, Name: "Fonts", Status: types.CdnStatusApproved, AiSystemID: ours.ID, Meta: types.ProjectCdnMeta{
			Hosts: []string{"https://fonts.gstatic.com"}, ApproverID: strconv.FormatUint(member, 10),
		}}
		require.NoError(t, svc.beforeCreate(ctx, c))
		require.NotEmpty(t, c.Meta.DecidedAt)
		require.Zero(t, c.AiSystemID, "not an AI system, so no AI system is linked")
	})
}

func TestProjectCdn_RefusesAPublishedVersion(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectCdn{store: s}

	require.Error(t, svc.beforeCreate(ctx, &types.ProjectCdn{ProjectID: rev.ProjectID, Name: "X", Meta: types.ProjectCdnMeta{Hosts: []string{"https://unpkg.com"}}}), "the chain's root is the live version")
}

func TestProjectAllowedOrigins(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)

	cdn := func(status string, hosts ...string) *types.ProjectCdn {
		return &types.ProjectCdn{ID: nextID(), ProjectID: rev.ID, Name: "c", Status: status, Meta: types.ProjectCdnMeta{Hosts: hosts}}
	}
	require.NoError(t, store.CreateProjectCdn(ctx, s,
		cdn(types.CdnStatusApproved, "https://cdn.jsdelivr.net", "https://fastly.jsdelivr.net"),
		cdn(types.CdnStatusAwaiting, "https://fonts.googleapis.com"),
		cdn(types.CdnStatusDeclined, "https://unpkg.com"),
	))

	got, err := ProjectAllowedOrigins(ctx, s, rev.ID)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"https://cdn.jsdelivr.net", "https://fastly.jsdelivr.net", types.CdnjsOrigin}, got, "only approved hosts, and cdnjs while on")

	p, err := store.LookupProjectByID(ctx, s, rev.ID)
	require.NoError(t, err)
	p.Config.CdnjsOff = true
	require.NoError(t, store.UpdateProject(ctx, s, p))

	got, err = ProjectAllowedOrigins(ctx, s, rev.ID)
	require.NoError(t, err)
	require.NotContains(t, got, types.CdnjsOrigin, "switched off")

	err = CheckProjectOrigins([]string{"https://cdn.jsdelivr.net", "https://unpkg.com"}, got)
	require.ErrorContains(t, err, "https://unpkg.com is not an approved content delivery network")
	require.ErrorContains(t, CheckProjectOrigins([]string{types.CdnjsOrigin}, got), "switched off")
}

func TestHTMLOrigins(t *testing.T) {
	src := `<!doctype html>
<html><head>
<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.1"></script>
<link rel="stylesheet" href="//fonts.googleapis.com/css2?family=Inter">
<style>@import "https://styles.example.com/a.css"; body { background: url('https://img.example.com/bg.png') }</style>
</head><body>
<img srcset="https://pics.example.com/a.png 1x, /local.png 2x">
<div style="background-image: url(https://inline.example.com/x.png)"></div>
<video poster="http://plain.example.com/p.jpg"></video>
<a href="https://links.example.com/">a link loads nothing</a>
<iframe src="https://embed.example.com/"></iframe>
<img src="data:image/png;base64,AAAA"><img src="/relative.png"><img src="{{ .BaseURL }}/logo.png">
</body></html>`

	require.ElementsMatch(t, []string{
		"https://cdn.jsdelivr.net",
		"https://fonts.googleapis.com",
		"https://styles.example.com",
		"https://img.example.com",
		"https://pics.example.com",
		"https://inline.example.com",
		"http://plain.example.com",
	}, HTMLOrigins(src))
}

// A project's template may load files only from what its version approves;
// an update, which carries no project, is held to the stored template's.
func TestProjectTemplateLoadsFromApprovedCdnsOnly(t *testing.T) {
	ctx := context.Background()
	s := newGuardStore(t)
	draft := seedGuardedProject(t, s, types.ProjectStatusDraft)
	svc := &template{store: s}

	fonts := `<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Inter"><p>{{ .name }}</p>`
	tpl := &types.Template{ID: nextID(), ProjectID: draft.project.ID, Handle: "letter", Meta: types.TemplateMeta{Short: "Letter"}, Template: fonts}

	require.ErrorContains(t, svc.validate(ctx, tpl), "https://fonts.googleapis.com is not an approved content delivery network")

	tpl.Template = `<p>{{ .name }}</p>`
	require.NoError(t, svc.validate(ctx, tpl))
	require.NoError(t, store.CreateTemplate(ctx, s, tpl))

	upd := &types.Template{ID: tpl.ID, Handle: "letter", Meta: types.TemplateMeta{Short: "Letter"}, Template: fonts}
	require.ErrorContains(t, svc.validate(ctx, upd), "is not an approved", "an update is held to the stored template's project")

	require.NoError(t, store.CreateProjectCdn(ctx, s, &types.ProjectCdn{
		ID: nextID(), ProjectID: draft.project.ID, Name: "Google Fonts", Status: types.CdnStatusApproved,
		Meta: types.ProjectCdnMeta{Hosts: []string{"https://fonts.googleapis.com"}},
	}))
	require.NoError(t, svc.validate(ctx, upd))

	require.NoError(t, svc.validate(ctx, &types.Template{Handle: "loose", Meta: types.TemplateMeta{Short: "Loose"}, Template: fonts}), "outside a project nothing is held to it")
}

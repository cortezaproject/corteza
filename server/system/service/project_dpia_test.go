package service

import (
	"context"
	"testing"

	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// Saved answers decide the result, whatever result is sent with them.
func TestProjectDpia_AnswersDecideTheResult(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectDpia{store: s}

	created := &types.ProjectDpia{ProjectID: rev.ID, Name: "  Claims triage ", Basis: "b", Result: types.DpiaNotRequired, Meta: types.ProjectDpiaMeta{
		Classification: &types.ProjectDpiaClassification{PdCats: []string{"identity"}, Mand: []string{"a"}},
	}}
	require.NoError(t, svc.beforeCreate(ctx, created))
	require.Equal(t, types.DpiaRequired, created.Result)
	require.Equal(t, "Claims triage", created.Name)

	upd := &types.ProjectDpia{Name: "Claims triage", Result: types.DpiaRequired, Meta: types.ProjectDpiaMeta{
		Classification: &types.ProjectDpiaClassification{PdCats: []string{"none"}},
	}}
	existing := &types.ProjectDpia{ProjectID: rev.ID}
	require.NoError(t, svc.beforeUpdate(ctx, upd, existing))
	require.Equal(t, types.DpiaOutOfScope, upd.Result)

	cleared := &types.ProjectDpia{Name: "Claims triage", Result: types.DpiaRequired}
	require.NoError(t, svc.beforeUpdate(ctx, cleared, existing))
	require.Equal(t, "", cleared.Result, "no answers, no result")
}

func TestProjectDpia_RefusesWhatIsNotAProcess(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	rev, _ := seedGovernanceRevision(t, s)
	svc := &projectDpia{store: s}

	module := resourceref.KindComposeModule + "/12"
	for name, c := range map[string]struct {
		d    *types.ProjectDpia
		want string
	}{
		"no name":          {&types.ProjectDpia{Name: "  "}, "name is required"},
		"unknown basis":    {&types.ProjectDpia{Name: "X", Basis: "g"}, "lawful basis must be one of a, b, c, d, e or f"},
		"unknown answer":   {&types.ProjectDpia{Name: "X", Meta: types.ProjectDpiaMeta{Classification: &types.ProjectDpiaClassification{Crit: []string{"10"}}}}, "screening answer is not one of the question's options"},
		"malformed ref":    {&types.ProjectDpia{Name: "X", Meta: types.ProjectDpiaMeta{Resources: []string{"orders"}}}, "resource reference must be <kind>/<id>"},
		"unknown ref kind": {&types.ProjectDpia{Name: "X", Meta: types.ProjectDpiaMeta{Resources: []string{"corteza::system:user/3"}}}, "resource reference must be <kind>/<id>"},
	} {
		t.Run(name, func(t *testing.T) {
			c.d.ProjectID = rev.ID
			requireErrMessage(t, svc.beforeCreate(ctx, c.d), c.want)
		})
	}

	d := &types.ProjectDpia{ProjectID: rev.ID, Name: "X", Meta: types.ProjectDpiaMeta{Resources: []string{module, module}}}
	require.NoError(t, svc.beforeCreate(ctx, d))
	require.Equal(t, []string{module}, d.Meta.Resources, "a resource named twice is kept once")
}

package service

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type noAssign struct{}

func (noAssign) CanAssignNotification(context.Context) bool { return false }

// TL;DR: a project's automation notifies the project's own people whoever set
// it off; nobody else, and nobody outside an automation run.
// Example: a committee member recorded an award and the decision workflow,
// running as them, failed "not allowed to assign notifications to other
// users" — the applicant was never told.
func TestNotification_ProjectAutomationNotifiesItsPeople(t *testing.T) {
	ctx, s := newScenarioTestStore(t)
	svc := &notification{store: s, ac: noAssign{}}

	draft := &types.Project{ID: nextID(), Handle: fmt.Sprintf("grants-%d", nextID()), Status: types.ProjectStatusDraft}
	require.NoError(t, store.CreateProject(ctx, s, draft))
	other := &types.Project{ID: nextID(), Handle: fmt.Sprintf("other-%d", nextID()), Status: types.ProjectStatusDraft}
	require.NoError(t, store.CreateProject(ctx, s, other))

	const officer, applicant, stranger, committee = 201, 202, 203, 204
	require.NoError(t, store.CreateProjectMember(ctx, s, &types.ProjectMember{ID: nextID(), ProjectID: draft.ID, UserID: officer, Role: "builder", CreatedAt: *now()}))

	role := &types.Role{ID: nextID(), ProjectID: draft.ID, Handle: fmt.Sprintf("proj_%d_applicant", draft.ID), Name: "Applicant", CreatedAt: *now()}
	require.NoError(t, store.CreateRole(ctx, s, role))
	require.NoError(t, store.CreateRoleMember(ctx, s, &types.RoleMember{RoleID: role.ID, Resource: fmt.Sprintf("corteza::system:user/%d", applicant)}))

	running := projectrun.With(a.SetIdentityToContext(ctx, a.Authenticated(committee)), draft.ID)
	to := func(id uint64) *types.Notification { return &types.Notification{Recipient: id} }

	require.NoError(t, svc.checkAssignee(running, to(officer)), "a member")
	require.NoError(t, svc.checkAssignee(running, to(applicant)), "an end-user")
	require.Error(t, svc.checkAssignee(running, to(stranger)), "someone outside the project")

	elsewhere := projectrun.With(a.SetIdentityToContext(ctx, a.Authenticated(committee)), other.ID)
	require.Error(t, svc.checkAssignee(elsewhere, to(applicant)), "another project's automation")

	direct := a.SetIdentityToContext(ctx, a.Authenticated(committee))
	require.Error(t, svc.checkAssignee(direct, to(applicant)), "not an automation run")
}

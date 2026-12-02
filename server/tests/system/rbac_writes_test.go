package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

func (h helper) labelCount(name string) int {
	set, _, err := store.SearchLabels(context.Background(), service.DefaultStore, labelTypes.LabelFilter{Name: name})
	h.noError(err)
	return len(set)
}

func (h helper) deleteLabel(t *testing.T, name string) *apitest.Response {
	return h.apiInit().
		Delete("/label/"+name).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK)
}

// Deleting a label name from every resource takes what Admin › Labels takes:
// managing settings for a name no definition describes
func TestLabelDelete_needsSettingsManage(t *testing.T) {
	h := newHelper(t)
	name := "w1_" + rs()
	h.noError(store.CreateLabel(context.Background(), service.DefaultStore,
		&labelTypes.Label{Kind: "user", ResourceID: id.Next(), Name: name, Value: labelTypes.LabelValue{Val: "x"}}))

	h.deleteLabel(t, name).Assert(jsonpath.Contains(`$.error.message`, "not allowed to delete this label")).End()
	h.a.Equal(1, h.labelCount(name), "nothing was deleted")

	helpers.AllowMe(h, types.ComponentRbacResource(), "settings.manage")
	h.deleteLabel(t, name).Assert(helpers.AssertNoErrors).End()
	h.a.Equal(0, h.labelCount(name))
}

// A label a definition describes takes delete on that definition
func TestLabelDelete_needsDeleteOnItsDefinition(t *testing.T) {
	h := newHelper(t)
	helpers.AllowMe(h, types.ComponentRbacResource(), "settings.manage")

	name := "w1_" + rs()
	def := &types.LabelDefinition{ID: id.Next(), Key: name, Name: name, CreatedAt: time.Now()}
	h.noError(store.CreateLabelDefinition(context.Background(), service.DefaultStore, def))
	h.noError(store.CreateLabel(context.Background(), service.DefaultStore,
		&labelTypes.Label{Kind: "user", ResourceID: id.Next(), Name: name, Value: labelTypes.LabelValue{Val: "x"}}))

	helpers.DenyMe(h, def.RbacResource(), "delete")
	h.deleteLabel(t, name).Assert(jsonpath.Contains(`$.error.message`, "not allowed to delete this label")).End()
	h.a.Equal(1, h.labelCount(name))

	helpers.AllowMe(h, def.RbacResource(), "delete")
	h.deleteLabel(t, name).Assert(helpers.AssertNoErrors).End()
	h.a.Equal(0, h.labelCount(name))
}

// A person confirms their own email through the link sent to it; marking it
// confirmed by hand takes update on them, oneself included
func TestUser_selfConfirmEmailNeedsUpdate(t *testing.T) {
	h := newHelper(t)
	u := h.createUserWithEmail(h.randEmail())
	ctx := auth.SetIdentityToContext(context.Background(), auth.Authenticated(u.ID, h.roleID))

	h.a.Error(service.DefaultUser.ToggleEmailConfirmation(ctx, u.ID, true))
	h.noError(service.DefaultUser.ToggleEmailConfirmation(ctx, u.ID, false))

	helpers.AllowMe(h, types.UserRbacResource(0), "update")
	h.noError(service.DefaultUser.ToggleEmailConfirmation(ctx, u.ID, true))
}

// Changing a tenant's status suspends or restores it, which takes suspend
func TestTenant_statusChangeNeedsSuspend(t *testing.T) {
	h := newHelper(t)
	tn := &types.Tenant{ID: id.Next(), Handle: "w5_" + rs(), Status: types.TenantStatusActive, CreatedAt: time.Now()}
	h.noError(store.CreateTenant(context.Background(), service.DefaultStore, tn))
	helpers.AllowMe(h, tn.RbacResource(), "read", "update")
	helpers.DenyMe(h, tn.RbacResource(), "suspend")

	suspend := func() error {
		upd := *tn
		upd.Status = types.TenantStatusSuspended
		_, err := service.DefaultTenant.Update(h.secCtx(), &upd)
		return err
	}

	h.a.Error(suspend())

	helpers.AllowMe(h, tn.RbacResource(), "suspend")
	h.noError(suspend())
}

// Inside a project, a role is widened or given only by someone who holds
// what it grants there; a project owner holds everything
func TestProjectRoleCeiling(t *testing.T) {
	h := newHelper(t)
	sys := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())

	p := &types.Project{ID: id.Next(), Handle: "e6_" + rs(), Status: types.ProjectStatusDraft, CreatedAt: time.Now()}
	h.noError(store.CreateProject(context.Background(), service.DefaultStore, p))
	helpers.AllowMe(h, types.ProjectRbacResource(0), "read", "members.manage")

	give := func(ctx context.Context, role types.ProjectMemberRole) error {
		_, err := service.DefaultProject.AddMember(ctx, &types.ProjectMember{ProjectID: p.ID, UserID: h.cUser.ID, Role: role})
		return err
	}
	h.noError(give(sys, types.ProjectMemberRoleBuilder))

	// a cell the builder does not hold
	builder := types.ProjectMemberRoleBuilder.DefaultMatrix()
	wider := types.ProjectRoleMatrix{}
	for k, v := range builder {
		wider[k] = v
	}
	var area string
	for _, a := range types.ProjectSectionAreas() {
		if !builder.Allows(a, types.ProjectCapabilityGrant) {
			area = a
			break
		}
	}
	h.a.NotEmpty(area)
	wider[area] = []types.ProjectCapability{types.ProjectCapabilityRead, types.ProjectCapabilityGrant}

	_, err := service.DefaultProject.UpdateRole(h.secCtx(), p.ID, types.ProjectMemberRoleBuilder, wider, nil)
	h.a.ErrorContains(err, fmt.Sprintf(`"grant" on %s`, area))
	h.a.ErrorContains(give(h.secCtx(), types.ProjectMemberRoleProjectOwner), "refused:")

	h.noError(give(sys, types.ProjectMemberRoleProjectOwner))
	_, err = service.DefaultProject.UpdateRole(h.secCtx(), p.ID, types.ProjectMemberRoleBuilder, wider, nil)
	h.noError(err)
	h.noError(give(h.secCtx(), types.ProjectMemberRoleDataProtectionOfficer))
}

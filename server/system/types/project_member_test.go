package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProjectRoleMatrixSectionsInheritTheirStage(t *testing.T) {
	m := ProjectRoleMatrix{
		"build":            {ProjectCapabilityRead, ProjectCapabilityEdit},
		"build.dataLayer":  {ProjectCapabilityRead},
		"context.policies": {ProjectCapabilityGrant},
	}

	require.True(t, m.Allows("build.pages", ProjectCapabilityEdit), "a section with no entry answers with its stage")
	require.False(t, m.Allows("build.dataLayer", ProjectCapabilityEdit), "a section entry overrides its stage")
	require.False(t, m.Allows("context", ProjectCapabilityGrant), "a section entry does not lift its stage")
	require.False(t, m.Allows("govern", ProjectCapabilityRead), "a missing stage is no access")
	require.True(t, m.AllowsAnywhere(ProjectCapabilityGrant))
	require.False(t, m.AllowsAnywhere(ProjectCapabilityRequest))
}

func TestProjectAccessIsTheUnionOfRoles(t *testing.T) {
	builder, _ := ProjectConfig{}.RoleMatrix(ProjectMemberRoleBuilder)
	exec, _ := ProjectConfig{}.RoleMatrix(ProjectMemberRoleExecutiveAuthority)

	require.False(t, ProjectAccess{Matrices: []ProjectRoleMatrix{builder}}.Can(ProjectStageComply, ProjectCapabilityGrant))
	require.False(t, ProjectAccess{Matrices: []ProjectRoleMatrix{exec}}.CanAnywhere(ProjectCapabilityRequest))

	both := ProjectAccess{Matrices: []ProjectRoleMatrix{builder, exec}}
	require.True(t, both.Can(ProjectStageComply, ProjectCapabilityGrant))
	require.True(t, both.CanAnywhere(ProjectCapabilityRequest))
	require.True(t, ProjectAccess{Full: true}.Can("manage.incidents", ProjectCapabilityEdit))
}

func TestProjectRoleMatrixOfImplicitRoleIsFixed(t *testing.T) {
	cfg := ProjectConfig{Roles: map[ProjectMemberRole]ProjectRoleMatrix{
		ProjectMemberRoleOrganisationOwner: {},
	}}

	m, customised := cfg.RoleMatrix(ProjectMemberRoleOrganisationOwner)
	require.False(t, customised)
	require.Equal(t, ProjectMemberRoleOrganisationOwner.DefaultMatrix(), m)
}

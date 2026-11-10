package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGateKeysAreStagesOrTheirSections(t *testing.T) {
	norm, ok := ProjectGates{Keys: []string{"build.agents", "govern", "build", "build.dataLayer", "build"}}.Normalize()
	require.True(t, ok)
	require.Equal(t,
		[]string{"build", "build.dataLayer", "build.agents", "govern", "comply"},
		norm.Keys, "each stage, then the sections inside it in console order; comply added")

	_, ok = ProjectGates{Keys: []string{"build.nowhere"}}.Normalize()
	require.False(t, ok, "a section the stage does not have")
	_, ok = ProjectGates{Keys: []string{"publish"}}.Normalize()
	require.False(t, ok, "not a stage")

	norm, ok = ProjectGates{Keys: []string{"build.dataLayer"}}.Normalize()
	require.True(t, ok, "a section is gated without its stage")
	require.Equal(t, []string{"build.dataLayer", "comply"}, norm.Keys)
}

func TestSectionGateSignatories(t *testing.T) {
	g := DefaultProjectGates()
	require.Equal(t, []ProjectMemberRole{ProjectMemberRoleDataProtectionOfficer}, g.Signatories("build.dataLayer"))
	require.Equal(t, []ProjectMemberRole{ProjectMemberRoleGovernanceOwner}, g.Signatories("build.agents"))
	require.Equal(t, []ProjectMemberRole{ProjectMemberRoleExecutiveAuthority}, g.Signatories("context.policies"))
	require.Equal(t, g.Signatories("build"), g.Signatories("build.pages"), "a section without its own signs as its stage")

	g.Signatory = ProjectMemberRoleProjectOwner
	require.Equal(t, []ProjectMemberRole{ProjectMemberRoleProjectOwner}, g.Signatories("build.dataLayer"), "one named role signs every gate")
}

func TestGateCovers(t *testing.T) {
	for _, tc := range []struct {
		key   string
		areas []string
		want  bool
	}{
		{"comply", []string{"build.agents"}, true},
		{"build", nil, true},
		{"build", []string{"build.dataLayer"}, true},
		{"build", []string{"govern.dpia"}, false},
		{"build", []string{"setup.connections", "build.connections"}, true},
		{"build.dataLayer", []string{"build.dataLayer"}, true},
		{"build.dataLayer", []string{"build.agents"}, false},
		{"build.dataLayer", []string{"build"}, true},
		{"build.dataLayer", nil, true},
		{"context.sensitiveData", []string{"context.sensitiveData", "govern.sensitiveData"}, true},
	} {
		require.Equal(t, tc.want, GateCovers(tc.key, tc.areas), "%s over %v", tc.key, tc.areas)
	}
}

// TestEveryGateSignatoryGrantsByDefault — each role the gate catalogue names
// a signatory holds Grant approval on that gate's area in its default
// matrix, so a project on default roles can sign any gate it picks.
func TestEveryGateSignatoryGrantsByDefault(t *testing.T) {
	for key, roles := range gateSignatories {
		for _, role := range roles {
			require.True(t, role.DefaultMatrix().Allows(key, ProjectCapabilityGrant), "%s signs %s", role, key)
		}
	}
}

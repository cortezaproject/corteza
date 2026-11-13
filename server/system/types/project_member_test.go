package types

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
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

func TestProjectRoleMatrixEditAndGrantIncludeRead(t *testing.T) {
	m := ProjectRoleMatrix{
		"context":          {},
		"context.policies": {ProjectCapabilityEdit},
		"govern.dpia":      {ProjectCapabilityGrant},
		"manage":           {ProjectCapabilityRequest},
	}

	require.True(t, m.Allows("context.policies", ProjectCapabilityRead), "edit includes read")
	require.True(t, m.Allows("govern.dpia", ProjectCapabilityRead), "and so does grant")
	require.False(t, m.Allows("manage.tasks", ProjectCapabilityRead), "request does not")
	require.False(t, m.Allows("context.sensitiveData", ProjectCapabilityRead), "a stage with nothing hides its sections")
	require.False(t, m.Allows("context.policies", ProjectCapabilityGrant), "read is the only capability included")
}

func TestProjectSectionAreasNameEverySection(t *testing.T) {
	areas := ProjectSectionAreas()
	n := 0
	for _, stage := range ProjectStages {
		n += len(ProjectStageSections[stage])
	}
	require.Len(t, areas, n)
	for _, area := range areas {
		require.True(t, ValidProjectArea(area), area)
		require.Contains(t, area, ".")
	}
	for kind, sections := range ProjectResourceSections {
		for _, area := range sections {
			require.Contains(t, areas, area, "%s is shown in a section that exists", kind)
		}
	}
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

// TestProjectStageSectionsMatchTheConsole pins ProjectStageSections to the
// console's stage list, which is what writes a role matrix's section areas.
func TestProjectStageSectionsMatchTheConsole(t *testing.T) {
	raw, err := os.ReadFile("../../../client/web/unify/src/sections/project/config/stages.js")
	require.NoError(t, err)
	src := string(raw)

	sectionKeys := func(s string) []string {
		var out []string
		for _, m := range regexp.MustCompile(`\b(?:section|kindSection|category)\('(\w+)'`).FindAllStringSubmatch(s, -1) {
			out = append(out, m[1])
		}
		return out
	}

	start := strings.Index(src, "export const STAGES = [")
	end := strings.Index(src, "export const PUBLISH")
	require.True(t, start >= 0 && end > start, "stages.js no longer declares STAGES before PUBLISH")
	manageStart := strings.Index(src, "const MANAGE_SECTIONS = [")
	require.True(t, manageStart >= 0)
	manage := sectionKeys(src[manageStart : manageStart+strings.Index(src[manageStart:], "]")])

	stages := src[start:end]
	heads := regexp.MustCompile(`key: '(\w+)',\s*labelKey: 'project\.console\.stages\.`).FindAllStringSubmatchIndex(stages, -1)
	got := map[string][]string{}
	for i, h := range heads {
		body := stages[h[1]:]
		if i+1 < len(heads) {
			body = stages[h[1]:heads[i+1][0]]
		}
		key := stages[h[2]:h[3]]
		if strings.Contains(body, "sections: MANAGE_SECTIONS") {
			got[key] = manage
			continue
		}
		got[key] = sectionKeys(body)
	}

	require.Equal(t, ProjectStageSections, got)
	require.True(t, ValidProjectArea("build.dataLayer"))
	require.True(t, ValidProjectArea("manage"))
	require.True(t, ValidProjectArea("manage.eventLog"))
	require.False(t, ValidProjectArea("context.bogusSection"))
	require.False(t, ValidProjectArea("publish"))
}

// TestProjectRoleMatrixReadsRetiredAreas reads a matrix stored before Govern
// was split: Data Governance's capabilities land on Knowledge Bases, joined to
// any it already holds, and Foundation's are dropped, as are those of the
// United Kingdom's Comply section.
func TestProjectRoleMatrixReadsRetiredAreas(t *testing.T) {
	var m ProjectRoleMatrix
	require.NoError(t, json.Unmarshal([]byte(`{
		"govern": ["read"],
		"govern.foundation": ["edit"],
		"govern.dataGovernance": ["read", "edit"],
		"govern.knowledgeBases": ["grant"],
		"comply.uk": ["read", "edit"]
	}`), &m))

	require.NotContains(t, m, "govern.foundation")
	require.NotContains(t, m, "comply.uk")
	require.NotContains(t, m, "govern.dataGovernance")
	norm, err := m.Normalize()
	require.NoError(t, err)
	require.Equal(t, ProjectRoleMatrix{
		"govern":                {ProjectCapabilityRead},
		"govern.knowledgeBases": {ProjectCapabilityRead, ProjectCapabilityEdit, ProjectCapabilityGrant},
	}, norm)

	var cfg ProjectConfig
	require.NoError(t, json.Unmarshal([]byte(`{"roles":{"builder":{"govern.dataGovernance":["edit"]}}}`), &cfg))
	got, _ := cfg.RoleMatrix(ProjectMemberRoleBuilder)
	require.True(t, got.Allows("govern.knowledgeBases", ProjectCapabilityEdit))
}

// TestProjectRoleMatrixDropsBuildOther reads a matrix that still names Build's
// Other section, which is gone, as one without it.
func TestProjectRoleMatrixDropsBuildOther(t *testing.T) {
	var m ProjectRoleMatrix
	require.NoError(t, json.Unmarshal([]byte(`{"build": ["read"], "build.other": ["edit"]}`), &m))
	require.NotContains(t, m, "build.other")
	_, err := m.Normalize()
	require.NoError(t, err)
	require.False(t, ValidProjectArea("build.other"))
}

// TestProjectRoleDataProtectionOfficerWorksPrivacy: a Data Protection Officer
// edits Manage › Privacy by default and only reads the rest of Manage.
func TestProjectRoleDataProtectionOfficerWorksPrivacy(t *testing.T) {
	dpo := ProjectMemberRoleDataProtectionOfficer.DefaultMatrix()
	require.True(t, dpo.Allows("manage.privacy", ProjectCapabilityEdit))
	require.False(t, dpo.Allows("manage.privacy", ProjectCapabilityGrant))
	require.False(t, dpo.Allows("manage.incidents", ProjectCapabilityEdit))
	require.True(t, dpo.Allows("manage.incidents", ProjectCapabilityRead))
	_, err := dpo.Normalize()
	require.NoError(t, err)
}

// TestProjectRoleMatrixFollowsClientsToBuild reads a rule stored for Setup's
// Clients as one for Build's, where the section moved.
func TestProjectRoleMatrixFollowsClientsToBuild(t *testing.T) {
	var m ProjectRoleMatrix
	require.NoError(t, json.Unmarshal([]byte(`{"setup.clients": ["read"]}`), &m))
	require.NotContains(t, m, "setup.clients")
	require.True(t, m.Allows("build.clients", ProjectCapabilityRead))
	require.True(t, ValidProjectArea("build.clients"))
	require.False(t, ValidProjectArea("setup.clients"))
}

package agentic

import (
	"context"
	"errors"
	"strings"
	"testing"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProjectHandlerRegistersTools(t *testing.T) {
	reg := &stubRegistrar{}
	ProjectHandler(reg)

	wantRisk := map[string]hmcp.Risk{
		"system_project_lookup": hmcp.RiskRead,
		"system_project_create": hmcp.RiskWrite,
		"system_project_update": hmcp.RiskWrite,
		"system_project_status": hmcp.RiskRead,

		"system_project_member_lookup":      hmcp.RiskRead,
		"system_project_user_lookup":        hmcp.RiskRead,
		"system_project_member_add":         hmcp.RiskWrite,
		"system_project_member_remove":      hmcp.RiskDestructive,
		"system_project_member_role_lookup": hmcp.RiskRead,
		"system_project_member_role_update": hmcp.RiskDestructive,
		"system_project_member_role_reset":  hmcp.RiskDestructive,

		"system_project_knowledge_base_lookup":    hmcp.RiskRead,
		"system_project_knowledge_base_create":    hmcp.RiskWrite,
		"system_project_knowledge_base_update":    hmcp.RiskWrite,
		"system_project_knowledge_base_delete":    hmcp.RiskDestructive,
		"system_project_knowledge_base_undelete":  hmcp.RiskWrite,
		"system_project_knowledge_base_search":    hmcp.RiskRead,
		"system_project_knowledge_source_lookup":  hmcp.RiskRead,
		"system_project_knowledge_source_create":  hmcp.RiskWrite,
		"system_project_knowledge_source_refresh": hmcp.RiskWrite,
		"system_project_knowledge_source_delete":  hmcp.RiskDestructive,

		"system_project_end_user_lookup": hmcp.RiskRead,
		"system_project_end_user_create": hmcp.RiskWrite,
		"system_project_end_user_add":    hmcp.RiskWrite,
		"system_project_end_user_update": hmcp.RiskWrite,
		"system_project_end_user_remove": hmcp.RiskDestructive,

		"system_project_auth_client_lookup": hmcp.RiskRead,
		"system_project_auth_client_create": hmcp.RiskWrite,
		"system_project_auth_client_update": hmcp.RiskWrite,
		"system_project_auth_client_delete": hmcp.RiskDestructive,

		"system_project_connection_lookup":   hmcp.RiskRead,
		"system_project_connection_permit":   hmcp.RiskWrite,
		"system_project_connection_unpermit": hmcp.RiskDestructive,

		"system_project_external_form_lookup": hmcp.RiskRead,
		"system_project_external_form_create": hmcp.RiskWrite,
		"system_project_external_form_update": hmcp.RiskWrite,
		"system_project_external_form_delete": hmcp.RiskDestructive,

		"system_project_pwa_lookup": hmcp.RiskRead,
		"system_project_pwa_create": hmcp.RiskWrite,
		"system_project_pwa_update": hmcp.RiskWrite,
		"system_project_pwa_delete": hmcp.RiskDestructive,
		"system_project_cdn_lookup": hmcp.RiskRead,
		"system_project_cdn_create": hmcp.RiskWrite,
		"system_project_cdn_update": hmcp.RiskWrite,
		"system_project_cdn_delete": hmcp.RiskDestructive,
		"system_project_cdnjs_set":  hmcp.RiskWrite,

		"system_project_mcp_session_lookup": hmcp.RiskRead,

		"system_project_end_user_notice_lookup":  hmcp.RiskRead,
		"system_project_end_user_notice_update":  hmcp.RiskWrite,
		"system_project_end_user_notice_publish": hmcp.RiskWrite,

		"system_project_permission_lookup": hmcp.RiskRead,
		"system_project_permission_allow":  hmcp.RiskWrite,
		"system_project_permission_revoke": hmcp.RiskDestructive,

		"system_project_governance_lookup": hmcp.RiskRead,
		"system_project_governance_update": hmcp.RiskWrite,

		"system_project_gate_lookup":     hmcp.RiskRead,
		"system_project_approval_lookup": hmcp.RiskRead,
		"system_project_event_lookup":    hmcp.RiskRead,

		"system_project_monitoring_rule_event_lookup": hmcp.RiskRead,

		"system_project_request_lookup": hmcp.RiskRead,
		"system_project_request_create": hmcp.RiskWrite,
		"system_project_request_update": hmcp.RiskWrite,
		"system_project_request_assign": hmcp.RiskWrite,

		"system_project_request_person_add":     hmcp.RiskWrite,
		"system_project_request_person_remove":  hmcp.RiskWrite,
		"system_project_request_message_create": hmcp.RiskWrite,
		"system_project_request_message_update": hmcp.RiskWrite,

		"system_project_submission_lookup": hmcp.RiskRead,
		"system_project_submission_create": hmcp.RiskWrite,
		"system_project_submission_update": hmcp.RiskWrite,

		"system_project_application_link":   hmcp.RiskWrite,
		"system_project_application_unlink": hmcp.RiskDestructive,

		"system_project_publish": hmcp.RiskWrite,
	}
	// the project tools a promotion also needs, which site-promotion lists
	sitePromotion := map[string]bool{"system_project_lookup": true, "system_project_gate_lookup": true, "system_project_publish": true}
	for _, rec := range []string{"policy", "sensitive_data", "knowledge_register", "runtime_enforcement", "monitoring_rule", "risk_scenario", "risk_framework", "dpia", "ai_system"} {
		wantRisk["system_project_"+rec+"_lookup"] = hmcp.RiskRead
		wantRisk["system_project_"+rec+"_create"] = hmcp.RiskWrite
		wantRisk["system_project_"+rec+"_update"] = hmcp.RiskWrite
		wantRisk["system_project_"+rec+"_delete"] = hmcp.RiskDestructive
	}
	require.Len(t, reg.tools, len(wantRisk))
	for _, tool := range reg.tools {
		risk, ok := wantRisk[tool.Name]
		require.True(t, ok, "unexpected tool %q", tool.Name)
		assert.Equal(t, risk, hmcp.RiskOf(tool), tool.Name)
		if sitePromotion[tool.Name] {
			assert.Equal(t, []hmcp.Group{hmcp.GroupProject, hmcp.GroupSitePromotion}, hmcp.GroupsOf(tool), tool.Name)
			continue
		}
		assert.Equal(t, []hmcp.Group{hmcp.GroupProject}, hmcp.GroupsOf(tool), tool.Name)
	}

	// Approving and branching are human actions in the console, and so is
	// signing the gates publishing waits for. Asserted so nobody adds one by
	// pattern-matching the REST surface.
	for _, name := range []string{
		"system_project_delete",
		"system_project_approve",
		"system_project_create_revision",
	} {
		_, ok := reg.byName(name)
		assert.False(t, ok, name)
	}
}

func TestProjectLookupContract(t *testing.T) {
	reg := &stubRegistrar{}
	ProjectHandler(reg)

	lookup, ok := reg.byName("system_project_lookup")
	require.True(t, ok)
	assert.NotContains(t, lookup.InputSchema.Required, "projectID")
	assert.NotContains(t, lookup.InputSchema.Required, "handle")

	for _, p := range []string{"limit", "pageCursor", "query", "status"} {
		assert.Contains(t, lookup.InputSchema.Properties, p)
	}

	create, ok := reg.byName("system_project_create")
	require.True(t, ok)
	assert.Equal(t, []string{"name"}, create.InputSchema.Required)

	update, ok := reg.byName("system_project_update")
	require.True(t, ok)
	assert.Equal(t, []string{"projectID"}, update.InputSchema.Required)
}

// withProjects swaps the project loader for a fixed set.
func withProjects(t *testing.T, pp ...*sysTypes.Project) {
	t.Helper()
	orig, origRecords := fetchProject, fetchRecordsProject
	t.Cleanup(func() { fetchProject, fetchRecordsProject = orig, origRecords })

	fetchProject = func(_ context.Context, id uint64) (*sysTypes.Project, error) {
		for _, p := range pp {
			if p.ID == id {
				return p, nil
			}
		}
		return nil, errors.New("project not found")
	}
	fetchRecordsProject = fetchProject
}

func TestRequireDraftProject(t *testing.T) {
	ctx := context.Background()
	withProjects(t,
		&sysTypes.Project{ID: 1, Status: sysTypes.ProjectStatusDraft, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: 2, Status: sysTypes.ProjectStatusActive, Meta: sysTypes.ProjectMeta{Short: "Claims triage"}},
		&sysTypes.Project{ID: 3, Status: sysTypes.ProjectStatusDeprecated, Handle: "old-claims"},
		&sysTypes.Project{ID: 4, Status: sysTypes.ProjectStatusArchived},
	)

	t.Run("a draft passes and comes back loaded", func(t *testing.T) {
		p, err := requireDraftProject(ctx, 1)
		require.NoError(t, err)
		assert.Equal(t, uint64(1), p.ID)
	})

	t.Run("a published revision is refused with the way forward", func(t *testing.T) {
		p, err := requireDraftProject(ctx, 2)
		require.Error(t, err)
		assert.Nil(t, p)
		assert.Equal(t,
			`project "Claims triage" (active) is not a draft; only a draft can be changed — ask the owner to create a new revision in the console`,
			err.Error())
	})

	t.Run("the name falls back to the handle, then the ID", func(t *testing.T) {
		_, err := requireDraftProject(ctx, 3)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `project "old-claims" (deprecated) is not a draft`)

		_, err = requireDraftProject(ctx, 4)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "project 4 (archived) is not a draft")
	})

	t.Run("a project that cannot be loaded says so", func(t *testing.T) {
		_, err := requireDraftProject(ctx, 99)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "project lookup failed")
	})
}

func TestNewProjectDetail(t *testing.T) {
	d := newProjectDetail(&sysTypes.Project{
		ID:               20,
		ProjectID:        10,
		ParentRevisionID: 15,
		Revision:         3,
		Status:           sysTypes.ProjectStatusDraft,
		Config:           sysTypes.ProjectConfig{NamespaceID: 77},
		Meta:             sysTypes.ProjectMeta{Short: "Claims triage", Description: "Routes claims"},
	})

	assert.Equal(t, "20", d.ProjectID)
	assert.Equal(t, "10", d.RootProjectID)
	assert.Equal(t, "15", d.ParentRevisionID)
	assert.Equal(t, "77", d.NamespaceID)
	assert.Equal(t, "Claims triage", d.Name)

	// An original is its own chain root, and has no parent.
	orig := newProjectDetail(&sysTypes.Project{ID: 10})
	assert.Equal(t, "10", orig.RootProjectID)
	assert.Empty(t, orig.ParentRevisionID)
}

func TestProjectLoadErrNamesTheProjectID(t *testing.T) {
	err := projectLoadErr(123, sysService.ProjectErrInvalidID().Wrap(sysService.ProjectErrNotFound()))
	require.ErrorContains(t, err, "no project with projectID 123")

	other := errors.New("boom")
	require.Equal(t, other, projectLoadErr(123, other))
}

// A new project's next text names every register a project tool creates in,
// by its system_project_<family>_* pattern or among the build kinds.
func TestProjectCreateNextNamesEveryFamily(t *testing.T) {
	next := projectCreateNext(1)
	kinds := next[strings.Index(next, "system_project_<kind>_* ("):]
	kinds = kinds[:strings.Index(kinds, ")")]

	for name := range projectTools(t).tools {
		family, ok := strings.CutSuffix(strings.TrimPrefix(name, "system_project_"), "_create")
		if !ok || family == "" {
			continue
		}
		named := strings.Contains(next, "system_project_"+family+"_*") || strings.Contains(kinds, " "+family+",") || strings.Contains(kinds, " "+family+")")
		assert.True(t, named, "the next text of system_project_create does not name system_project_%s_*", family)
	}
}

// A list of projects says how many it holds, so a reply giving the number
// reads it rather than counts the list.
func TestProjectListCountsItsProjects(t *testing.T) {
	out := projectList(sysTypes.ProjectSet{{ID: 1}, {ID: 2}, {ID: 3}}, nil)
	assert.Equal(t, 3, out["count"])
	assert.Len(t, out["projects"], 3)

	assert.Equal(t, 0, projectList(nil, nil)["count"])
}

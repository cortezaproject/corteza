package service

import (
	"context"
	"os"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	pkgAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gopkg.in/yaml.v3"
)

// The project-member and project-builder roles, as provisioned, let a
// project's members in and keep everybody else out: the expressions and
// resource types are read from provision/000_base/roles.yaml, so the YAML and
// the Dict keys pkg/projectaccess writes cannot drift apart unnoticed.
func TestProjectMemberRolesAsProvisioned(t *testing.T) {
	raw, err := os.ReadFile("../../provision/000_base/roles.yaml")
	require.NoError(t, err)

	var doc struct {
		Roles map[string]struct {
			Meta struct {
				Context struct {
					Expr         string   `yaml:"expr"`
					ResourceType []string `yaml:"resourceType"`
				} `yaml:"context"`
			} `yaml:"meta"`
		} `yaml:"roles"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	const (
		memberRoleID  = 101
		builderRoleID = 102
		contextRoleID = 103
		setupRoleID   = 104
		projectID     = 500
		builder       = 7
		approver      = 8
		stranger      = 9
		hidden        = 10
	)

	ctx := context.Background()
	contextRole := func(id uint64, handle string) *rbac.Role {
		c := doc.Roles[handle].Meta.Context
		require.NotEmpty(t, c.Expr, handle)
		ev, err := expr.NewParser().Parse(c.Expr)
		require.NoError(t, err, handle)
		return rbac.MakeContextRole(id, handle, func(scope map[string]interface{}) bool {
			vars, err := expr.NewVars(scope)
			require.NoError(t, err)
			ok, err := ev.Test(ctx, vars)
			require.NoError(t, err, "a role expression that fails denies; it must evaluate")
			return ok
		}, c.ResourceType...)
	}

	const liveID = projectID + 10
	projectaccess.SetLookup(func(id uint64) projectaccess.Access {
		if id != projectID && id != liveID {
			return projectaccess.Access{}
		}
		return projectaccess.Access{
			Members:        []uint64{builder, approver, hidden},
			Builders:       []uint64{builder},
			SectionEditors: map[string][]uint64{"context.policies": {approver}},
			SetupEditors:   []uint64{approver},
			SectionReaders: map[string][]uint64{
				"context.policies":  {builder, approver},
				"build.agents":      {builder, approver},
				"build.chatbots":    {approver},
				"build.automations": {approver},
			},
			ChainReaders: map[string][]uint64{"manage.incidents": {approver}, "comply.euAiAct": {approver, builder}, "comply.iso42001": {builder}, "comply.gdpr": {approver}},
			ChainEditors: map[string][]uint64{"manage.incidents": {approver}, "comply.euAiAct": {approver}, "comply.iso42001": {builder}},
			Draft:        id == projectID,
		}
	})
	projectaccess.SetAnyMembers(func() []uint64 { return []uint64{builder, approver} })
	t.Cleanup(func() { projectaccess.SetLookup(nil); projectaccess.SetAnyMembers(nil) })

	svc := rbac.NewService(zap.NewNop(), nil)
	svc.UpdateRoles(
		contextRole(memberRoleID, "project-member"),
		contextRole(builderRoleID, "project-builder"),
		contextRole(contextRoleID, "project-context-editor"),
		contextRole(setupRoleID, "project-setup-editor"),
	)
	require.NoError(t, svc.Grant(ctx,
		rbac.AllowRule(memberRoleID, types.ProjectRbacResource(0), "read"),
		rbac.AllowRule(memberRoleID, types.ProjectPolicyRbacResource(0), "read"),
		rbac.AllowRule(memberRoleID, types.ProjectRequestRbacResource(0), "read"),
		rbac.AllowRule(contextRoleID, types.ProjectRequestRbacResource(0), "update"),
		rbac.AllowRule(memberRoleID, types.ProjectSubmissionRbacResource(0), "read"),
		rbac.AllowRule(contextRoleID, types.ProjectSubmissionRbacResource(0), "update"),
		rbac.AllowRule(contextRoleID, types.ProjectSubmissionRbacResource(0), "delete"),
		rbac.AllowRule(memberRoleID, composeTypes.NamespaceRbacResource(0), "read"),
		rbac.AllowRule(builderRoleID, composeTypes.NamespaceRbacResource(0), "module.create"),
		rbac.AllowRule(memberRoleID, types.ApplicationRbacResource(0), "access"),
		rbac.AllowRule(builderRoleID, types.ProjectRbacResource(0), "build"),
		rbac.AllowRule(builderRoleID, types.AgentRbacResource(0), "update"),
		rbac.AllowRule(memberRoleID, types.AgentRbacResource(0), "read"),
		rbac.AllowRule(memberRoleID, types.ChatbotRbacResource(0), "read"),
		rbac.AllowRule(builderRoleID, types.ChatbotRbacResource(0), "update"),
		rbac.AllowRule(memberRoleID, automationTypes.WorkflowRbacResource(0), "read"),
		rbac.AllowRule(builderRoleID, automationTypes.WorkflowRbacResource(0), "update"),
		rbac.AllowRule(memberRoleID, composeTypes.RecordRbacResource(0, 0, 0), "read"),
		rbac.AllowRule(builderRoleID, composeTypes.ModuleRbacResource(0, 0), "record.create"),
		rbac.AllowRule(builderRoleID, composeTypes.RecordRbacResource(0, 0, 0), "update"),
		rbac.AllowRule(contextRoleID, types.ProjectPolicyRbacResource(0), "update"),
		rbac.AllowRule(setupRoleID, types.ProjectRbacResource(0), "members.manage"),
	))

	can := func(user uint64, op string, res rbac.Resource) bool {
		return svc.Can(rbac.ContextToSession(pkgAuth.SetIdentityToContext(ctx, pkgAuth.Authenticated(user))), op, res)
	}

	ours := &types.Project{ID: projectID}
	theirs := &types.Project{ID: projectID + 1}
	policy := &types.ProjectPolicy{ID: 1, ProjectID: projectID}
	ns := &composeTypes.Namespace{ID: 2, ProjectID: projectID}

	for _, u := range []uint64{builder, approver} {
		require.True(t, can(u, "read", ours), "a member reads the project")
		require.True(t, can(u, "read", policy), "and what it holds")
		require.True(t, can(u, "read", ns), "and its namespace")
		require.False(t, can(u, "read", theirs), "but not another project")
	}

	require.True(t, can(builder, "module.create", ns), "a builder builds")
	require.False(t, can(approver, "module.create", ns), "an approver does not")

	require.False(t, can(stranger, "read", ours), "nobody else gets in")

	// What a member reads of a section follows their roles' matrices: a member
	// whose roles hide Policies reads the project, not its policies.
	require.True(t, can(hidden, "read", ours), "a member hidden from a section still reads the project")
	require.False(t, can(hidden, "read", policy), "but not a hidden section's register")
	require.False(t, can(stranger, "read", ns))

	// A request is read by the readers of its type's section and worked by
	// its editors, by the live matrices, on any version, draft or not.
	request := &types.ProjectRequest{ID: 18, ProjectID: projectID, Type: types.ProjectRequestIncident}
	liveRequest := &types.ProjectRequest{ID: 19, ProjectID: liveID, Type: types.ProjectRequestIncident}
	task := &types.ProjectRequest{ID: 20, ProjectID: projectID, Type: types.ProjectRequestTask}
	require.True(t, can(approver, "read", request), "a reader of Manage › Incidents reads its requests")
	require.False(t, can(builder, "read", request), "a member whose roles hide them does not")
	require.True(t, can(approver, "update", request), "an editor of Manage › Incidents works them")
	require.True(t, can(approver, "update", liveRequest), "on a published version too")
	require.False(t, can(builder, "update", request), "a member without that edit does not")
	require.False(t, can(approver, "read", task), "another type's section is another matter")
	require.False(t, can(approver, "update", task))
	as := func(u uint64) context.Context { return pkgAuth.SetIdentityToContext(ctx, pkgAuth.Authenticated(u)) }
	require.True(t, accessControl{}.CanEditChainSection(as(approver), liveID, "manage.incidents"), "and raises them on a published version")
	require.False(t, accessControl{}.CanEditChainSection(as(builder), projectID, "manage.incidents"))
	require.False(t, accessControl{}.CanEditChainSection(as(approver), projectID, "manage.tasks"))

	// A compliance submission belongs to the chain: read by the readers of its
	// regime's section and worked by its editors, by the live matrices, on any
	// version.
	submission := &types.ProjectSubmission{ID: 21, ProjectID: projectID, RevisionID: projectID, Regime: types.ComplyRegimeEuAiAct}
	liveSubmission := &types.ProjectSubmission{ID: 22, ProjectID: projectID, RevisionID: liveID, Regime: types.ComplyRegimeEuAiAct}
	require.True(t, can(builder, "read", submission), "a reader of Comply › EU AI Act reads its submissions")
	require.False(t, can(hidden, "read", submission), "a member whose roles hide it does not")
	require.True(t, can(approver, "update", submission), "an editor of Comply › EU AI Act works them")
	require.True(t, can(approver, "update", liveSubmission), "one reporting on a published version too")
	require.True(t, can(approver, "delete", submission))
	require.False(t, can(builder, "update", submission), "a reader without that edit does not")
	require.False(t, can(builder, "delete", submission))
	require.True(t, accessControl{}.CanEditChainSection(as(approver), liveID, "comply.euAiAct"), "and generates them from a published version")
	require.False(t, accessControl{}.CanEditChainSection(as(builder), projectID, "comply.euAiAct"))

	// Each regime goes by its own section: ISO/IEC 42001's records by
	// Comply › ISO 42001, whatever the EU AI Act's allows.
	record := &types.ProjectSubmission{ID: 23, ProjectID: projectID, RevisionID: projectID, Regime: types.ComplyRegimeIso42001}
	require.True(t, can(builder, "update", record), "an editor of Comply › ISO 42001 works its records")
	require.False(t, can(approver, "read", record), "an editor of the EU AI Act alone does not read them")
	gdpr := &types.ProjectSubmission{ID: 24, ProjectID: projectID, RevisionID: projectID, Regime: types.ComplyRegimeGdpr}
	require.True(t, can(approver, "read", gdpr), "a reader of Comply › GDPR reads its records")
	require.False(t, can(builder, "read", gdpr))

	projectsApp := &types.Application{ID: 3, Unify: &types.ApplicationUnify{Url: types.ProjectsApplicationURL}}
	customApp := &types.Application{ID: 4, ProjectID: projectID, Unify: &types.ApplicationUnify{Kind: "custom"}}
	otherApp := &types.Application{ID: 5, Unify: &types.ApplicationUnify{Url: "agentic/"}}
	require.True(t, can(approver, "access", projectsApp), "the project section opens to a member of some project")
	deskApp := &types.Application{ID: 9, Unify: &types.ApplicationUnify{Url: types.DeskApplicationURL}}
	require.True(t, can(approver, "access", deskApp), "so does the Service Desk")
	require.False(t, can(stranger, "access", deskApp))
	require.True(t, can(approver, "access", customApp), "a project's custom app to its members")
	require.False(t, can(approver, "access", otherApp), "no other application")
	require.False(t, can(stranger, "access", projectsApp), "and the project section not to anybody else")

	for _, url := range []string{"/project", "/project/", "Project"} {
		app := &types.Application{ID: 7, Unify: &types.ApplicationUnify{Url: url}}
		require.True(t, can(approver, "access", app), "the project section by url %q, as the webapp reads it", url)
	}
	require.False(t, can(approver, "access", &types.Application{ID: 8, Unify: &types.ApplicationUnify{Url: "projects/"}}))

	agent := &types.Agent{ID: 6, ProjectID: projectID}
	require.True(t, can(builder, "build", ours), "a builder builds in the draft")
	require.True(t, can(builder, "update", agent), "and changes what it holds")
	require.False(t, can(approver, "build", ours), "an approver does not build")
	require.False(t, can(approver, "update", agent))
	require.False(t, can(builder, "update", &types.Agent{ID: 6}), "an agent read without its project is nobody's to build")
	require.False(t, can(builder, "build", theirs), "nor does a builder in somebody else's project")

	// A Build kind is read by the readers of its sections, and built by the
	// builders among them.
	require.True(t, can(approver, "read", agent), "a reader of Agents reads the agents")
	require.False(t, can(hidden, "read", agent), "a member whose roles hide Agents does not")
	chatbot := &types.Chatbot{ID: 16, ProjectID: projectID}
	require.True(t, can(approver, "read", chatbot))
	require.False(t, can(builder, "read", chatbot), "a builder whose roles hide Chatbots neither reads them")
	require.False(t, can(builder, "update", chatbot), "nor changes them")
	workflow := &automationTypes.Workflow{ID: 17, ProjectID: projectID}
	require.True(t, can(approver, "read", workflow), "workflows follow Automations")
	require.False(t, can(builder, "read", workflow))
	require.False(t, can(builder, "update", workflow))

	// A builder fills the draft with sample data; the live version's records are
	// the end-users'.
	draftMod := &composeTypes.Module{ID: 10, NamespaceID: 2, ProjectID: projectID}
	liveMod := &composeTypes.Module{ID: 11, NamespaceID: 3, ProjectID: liveID}
	draftRec := &composeTypes.Record{ID: 12, ModuleID: 10, NamespaceID: 2, ProjectID: projectID}
	liveRec := &composeTypes.Record{ID: 13, ModuleID: 11, NamespaceID: 3, ProjectID: liveID}
	require.True(t, can(builder, "record.create", draftMod), "a builder adds a draft's sample records")
	require.True(t, can(builder, "update", draftRec), "and edits them")
	require.False(t, can(builder, "record.create", liveMod), "but not the live version's")
	require.False(t, can(builder, "update", liveRec))
	require.True(t, can(builder, "read", liveRec), "which every member still reads")
	require.False(t, can(approver, "update", draftRec), "an approver writes no records")

	// A section's editors, and who manages a project's roles, follow the
	// matrix the same way Build does.
	require.True(t, can(approver, "update", policy), "an editor of Policies edits the draft's policies")
	require.False(t, can(builder, "update", policy), "a builder without that edit does not")
	livePolicy := &types.ProjectPolicy{ID: 14, ProjectID: liveID}
	require.False(t, can(approver, "update", livePolicy), "nor a live version's")
	sdr := &types.ProjectSensitiveData{ID: 15, ProjectID: projectID}
	require.False(t, can(approver, "update", sdr), "nor another section's register")
	require.True(t, can(approver, "members.manage", ours), "a setup editor manages the members")
	require.False(t, can(builder, "members.manage", ours), "a builder does not")
}

// Every resource type the provisioned roles name exposes the member lists; one
// that does not would leave its rules unreachable without a word.
func TestProjectMemberRoleTypesExposeMembers(t *testing.T) {
	raw, err := os.ReadFile("../../provision/000_base/roles.yaml")
	require.NoError(t, err)

	var doc struct {
		Roles map[string]struct {
			Meta struct {
				Context struct {
					ResourceType []string `yaml:"resourceType"`
				} `yaml:"context"`
			} `yaml:"meta"`
		} `yaml:"roles"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	kinds := map[string]rbac.Resource{}
	for _, r := range []rbac.Resource{
		&types.Application{}, &types.User{}, &types.Project{}, &types.ProjectPolicy{}, &types.ProjectSensitiveData{}, &types.ProjectKnowledgeRegister{}, &types.ProjectRuntimeEnforcement{}, &types.ProjectMonitoringRule{}, &types.ProjectRiskFramework{},
		&types.ProjectFriaScenario{}, &types.ProjectAiSystem{}, &types.ProjectDpia{}, &types.ProjectRequest{}, &types.ProjectSubmission{}, &types.AuthClient{}, &types.UserGroup{}, &types.ProjectExternalForm{}, &types.ProjectPwa{}, &types.ProjectCdn{},
		&composeTypes.Namespace{}, &composeTypes.Module{}, &composeTypes.ModuleField{}, &composeTypes.Record{},
		&composeTypes.Chart{}, &composeTypes.Page{}, &composeTypes.PageLayout{},
		&types.Agent{}, &types.Chatbot{}, &types.KnowledgeBase{}, &types.ConfiguredConnection{}, &types.Role{},
		&automationTypes.Workflow{}, &automationTypes.NgAutomation{},
	} {
		kinds[rbac.ResourceType(r.RbacResource())] = r
	}

	for _, handle := range []string{"project-member", "project-builder", "project-context-editor", "project-setup-editor"} {
		listed := doc.Roles[handle].Meta.Context.ResourceType
		require.NotEmpty(t, listed, handle)
		for _, rt := range listed {
			r, ok := kinds[rt]
			require.True(t, ok, "%s names %s, which this test does not know", handle, rt)
			d, ok := r.(interface{ Dict() map[string]interface{} })
			require.True(t, ok, "%s has no Dict(), so %s never applies to it", rt, handle)
			require.Contains(t, d.Dict(), "projectMembers", rt)
			require.Contains(t, d.Dict(), "projectBuilders", rt)
			require.Contains(t, d.Dict(), "projectContextEditors", rt)
			require.Contains(t, d.Dict(), "projectSetupEditors", rt)
		}
	}
}

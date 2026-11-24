package weburl

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TL;DR: every link a builder makes for a linkable resource parses back to
// that resource; links to lists, settings and other sites do not.
func TestParse(t *testing.T) {
	for _, c := range []struct {
		link string
		want Ref
	}{
		{ComposeNamespace("crm"), Ref{Kind: "compose:namespace", Slug: "crm"}},
		{ComposePage("crm", 12), Ref{Kind: "compose:page", Slug: "crm", ID: 12}},
		{ComposePageBuilder("crm", 12), Ref{Kind: "compose:page", Slug: "crm", ID: 12}},
		{ComposeModuleEdit("crm", 12), Ref{Kind: "compose:module", Slug: "crm", ID: 12}},
		{ComposeChartEdit("crm", 12), Ref{Kind: "compose:chart", Slug: "crm", ID: 12}},
		{ComposeRecord("crm", 12, 34), Ref{Kind: "compose:record", Slug: "crm", ModuleID: 12, ID: 34}},
		{ComposeRecord("crm", 12, 34) + "/edit", Ref{Kind: "compose:record", Slug: "crm", ModuleID: 12, ID: 34}},
		{ComposeRecordOnPage("crm", 12, 34), Ref{Kind: "compose:record", Slug: "crm", PageID: 12, ID: 34}},
		{Project(12), Ref{Kind: "system:project", ID: 12}},
		{ProjectStage(12, "build"), Ref{Kind: "system:project", ID: 12, Stage: "build"}},
		{ProjectPolicies(12), Ref{Kind: "system:project", ID: 12, Stage: "context", Section: "policies"}},
		{ProjectRequests(12, "manage.incidents"), Ref{Kind: "system:project", ID: 12, Stage: "manage", Section: "incidents"}},
		{ProjectRequest(12, "manage.incidents", 34), Ref{Kind: "system:project-request", ID: 34, Stage: "manage", Section: "incidents"}},
		{DeskRequest(12, "manage.incidents", 34), Ref{Kind: "system:project-request", ID: 34, Stage: "manage", Section: "incidents"}},
		{User(12), Ref{Kind: "system:user", ID: 12}},
		{Role(12), Ref{Kind: "system:role", ID: 12}},
		{UserGroup(12), Ref{Kind: "system:user-group", ID: 12}},
		{Application(12), Ref{Kind: "system:application", ID: 12}},
		{CustomApplication(12), Ref{Kind: "system:application", ID: 12}},
		{MessagingRoom(12), Ref{Kind: "system:chat-room", ID: 12}},
		{MessagingMessage(12, 34), Ref{Kind: "system:chat-room", ID: 12}},
		{Agent(12), Ref{Kind: "system:agent", ID: 12}},
		{Chatbot(12), Ref{Kind: "system:chatbot", ID: 12}},
		{Workflow(12), Ref{Kind: "automation:workflow", ID: 12}},
		{TAQ(12), Ref{Kind: "automation:ng-automation", ID: 12}},
		{AuthClient(12), Ref{Kind: "system:auth-client", ID: 12}},
		{ProjectPolicy(12, 34), Ref{Kind: "system:project", ID: 12, Stage: "context", Section: "policies", Panel: "34"}},
		{ProjectAiSystem(12, 34), Ref{Kind: "system:project", ID: 12, Stage: "govern", Section: "aiSystems", Panel: "34"}},
		{DeskApproval(12, "a1"), Ref{Kind: "system:project-approval", ID: 12, Panel: "a1"}},
		{"/compose/namespace/crm/pages/12/", Ref{Kind: "compose:page", Slug: "crm", ID: 12}},
	} {
		got, ok := Parse(c.link)
		require.True(t, ok, c.link)
		require.Equal(t, c.want, got, c.link)
	}

	for _, link := range []string{
		"",
		"https://human.example/",
		"/projects",
		"/messaging",
		"/desk/approvals",
		"/desk/approvals?panel=12",
		AdminSettings(),
		"/desk/incidents",
		"/compose/namespace/crm/pages/0",
		"/compose/namespace/crm/pages/12/records/34/extra",
		"mailto:someone@example.com",
		"::not a link",
	} {
		_, ok := Parse(link)
		require.False(t, ok, link)
	}
}

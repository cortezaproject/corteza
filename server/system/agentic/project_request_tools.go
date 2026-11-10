package agentic

import (
	"sort"
	"strings"

	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project request tools: the requests worked in a project's Manage stage —
// incidents, feature requests, privacy requests, tasks, reviews and backlog
// items. A request belongs to the whole revision chain and is tagged with the
// version it was raised on and each one a publish carried it over to. It is
// raised on the live version, or as a test on the draft, and worked while
// still tagged with that version, by whoever may edit its type's Manage
// section. Publishing a draft deletes its test requests.
//
// This file holds declarations only. Implementations are in
// project_request_handler.go, in the same order.

const (
	requestProjectArgDoc = "ID of a version of the project, as a string, as system_project_lookup returns it. Requests belong " +
		"to the whole project; a new one is raised on the version named here, which must be its live version or its draft. " +
		"One raised on the draft is a test (test: true, numbered TEST-INC-0001 and so on), to try the draft's setup out; " +
		"publishing the draft deletes it."

	requestTypeDoc = "incident, feature_request, privacy_request, task, review or issue_backlog; each is numbered on its own " +
		"(INC-0001, FR-0001, PRV-0001, TSK-0001, REV-0001, BLG-0001) and shown in its own Manage section."

	requestStatusDoc = "new, assigned, in_progress, waiting_customer, waiting_third_party, resolved or closed. Resolved and " +
		"closed need a resolution."

	requestQueueDoc = "By type: an incident's are first_line, ai_behaviour and problems; a privacy request's subject_access, " +
		"erasure and breach; a review's oversight_reviews and post_incident_reviews; a backlog item's corrective_actions, " +
		"fixes and work_items; a feature request's feature_requests and a task's operational_tasks."

	requestAssigneeDoc = "User ID of whoever works it, as a string. Must be a member of the project — take it from " +
		"system_project_member_lookup. Empty clears it."

	requestScenarioDoc = "The risk scenario it concerns, as a string; one of the version's own, from " +
		"system_project_risk_scenario_lookup. Empty clears it."

	requestAiSystemDoc = "The AI system it concerns, as a string; one of the version's own, from " +
		"system_project_ai_system_lookup. Empty clears it."

	requestEditNote = " Allowed to whoever may edit the request type's Manage section by the project's live version. Publishing " +
		"a version carries the open live requests of the outgoing live one over to it and deletes its own test requests; a " +
		"live request no longer tagged with the live version is archived and refuses changes."
)

// requestFieldsDoc lists the canonical fields each request type takes, with
// the values a restricted one allows.
// requestMessageBodyDoc says how a discussion message is written.
const requestMessageBodyDoc = "The message: plain text, or HTML (<p>, <strong>, <em>, <ul>/<li>, <a>). Mention someone " +
	"with <span data-type=\"mention\" data-id=\"<userID>\">@Name</span>, using a user ID from the request's " +
	"people.eligible in system_project_request_lookup."

const (
	requestImpactDoc  = "How many it affects: high, medium or low. With urgency it sets the priority, through the Service Desk's impact × urgency table."
	requestUrgencyDoc = "How soon it must be dealt with: high, medium or low. With impact it sets the priority, through the Service Desk's impact × urgency table."
	// requestPriorityDoc says a priority is read from impact and urgency.
	requestPriorityDoc = "critical, high, medium or low. Comes from impact and urgency; send it instead of them and the request is given the impact and urgency that give it. Medium impact and urgency when none is sent."
)

func requestFieldsDoc() string {
	types := make([]string, 0, len(sysTypes.ProjectRequestFields))
	for t := range sysTypes.ProjectRequestFields {
		types = append(types, t)
	}
	sort.Strings(types)

	var b strings.Builder
	b.WriteString("The request type's own fields, as a JSON object of text values, e.g. {\"severity\":\"major\"}.")
	for _, t := range types {
		fields := sysTypes.ProjectRequestFields[t]
		keys := make([]string, 0, len(fields))
		for k := range fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		b.WriteString(" " + t + ": ")
		for i, k := range keys {
			if i > 0 {
				b.WriteString("; ")
			}
			b.WriteString(k)
			if opts := fields[k]; opts != nil {
				b.WriteString(" (" + strings.Join(opts, ", ") + ")")
			} else {
				b.WriteString(" (text)")
			}
		}
		b.WriteString(".")
	}
	if len(types) < len(sysTypes.ProjectRequestTypes) {
		b.WriteString(" Other types take none yet.")
	}
	return b.String()
}

func (h *projectHandler) registerRequestTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_lookup",
			mcp.WithDescription(
				"Look up the requests worked in a project's Manage stage: incidents, feature requests, privacy requests, "+
					"tasks, reviews and backlog items. They belong to the whole project; each names the version it was "+
					"raised on (revisionID) and the last one a publish carried it over to (lastRevisionID). Provide 'requestID' to fetch one in full, with its timeline: "+
					"when it was raised, each save with the fields it changed (old to new), and each carry-over to a new version, "+
					"newest first, with the people named in 'users'; its 'people' (collaborators and watchers, the user IDs "+
					"who may be added under 'eligible', and a name for each under 'names'); and its team 'discussion', "+
					"oldest first, each message with its author (createdBy), the people it mentioned and its earlier versions. "+
					"Omit it to list them in "+
					"a compact form, newest first, narrowed by the filters. Omit 'projectID' to look across every project "+
					"the caller reads: the Service Desk's view. 'mine' and 'slaHot' answer what the person is working and "+
					"what is about to miss its service level; 'ref' finds one by its reference. Each request carries its "+
					"'clock' while a service level runs: the deadlines (respondBy until it is first answered, resolveBy), "+
					"whether it is paused, and 'stages', each clock near its breach (warned) or past it (breached).",
			),
			mcp.WithString("projectID", mcp.Description(requestProjectArgDoc+" Omit to look across every project.")),
			mcp.WithString("requestID", mcp.Description("Request ID as a string. Omit to list instead.")),
			mcp.WithString("ref", mcp.Description("List filter: the request's reference, such as INC-0012, FR-0003 or TEST-INC-0001. References are numbered per project, so without projectID one may match in several.")),
			mcp.WithBoolean("mine", mcp.Description("List filter: only those the caller works, as assignee or collaborator.")),
			mcp.WithBoolean("slaHot", mcp.Description("List filter: only those whose running service level clock is near its breach or past it.")),
			mcp.WithString("type", mcp.Description("List filter: "+requestTypeDoc)),
			mcp.WithString("status", mcp.Description("List filter: open (every status before resolved), or one status: "+requestStatusDoc)),
			mcp.WithString("revisionID", mcp.Description("List filter: only those raised on this version, as a string.")),
			mcp.WithString("versionID", mcp.Description("List filter: only those tagged with this version, raised on it or carried over to it when it was published, as a string. "+
				"Naming the draft lists its test requests; every other list leaves test requests out.")),
			mcp.WithString("queue", mcp.Description("List filter: the Service Desk queue. "+requestQueueDoc)),
			mcp.WithString("assigneeID", mcp.Description("List filter: only those this user works, as a string.")),
			mcp.WithBoolean("untriaged", mcp.Description("List filter: only those awaiting triage (untriaged), the Service Desk's Triage view.")),
			mcp.WithString("query", mcp.Description("List filter: matches the title.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project requests",
		h.requestLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_create",
			mcp.WithDescription(
				"Raise a request in a project's Manage stage, on the version projectID names: an incident, feature "+
					"request, privacy request, task, review or backlog item. It is numbered within the project and its "+
					"type, and starts new unless a status is sent. It waits in the Service Desk's Triage view (untriaged) "+
					"until a person confirms or reclassifies it."+requestEditNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(requestProjectArgDoc)),
			mcp.WithString("type", mcp.Required(), mcp.Description(requestTypeDoc)),
			mcp.WithString("title", mcp.Required(), mcp.Description("What happened or is asked for, in a line.")),
			mcp.WithString("description", mcp.Description("The whole account. Markdown, shown formatted.")),
			mcp.WithString("status", mcp.Description(requestStatusDoc+" Default new.")),
			mcp.WithString("impact", mcp.Description(requestImpactDoc)),
			mcp.WithString("urgency", mcp.Description(requestUrgencyDoc)),
			mcp.WithString("priority", mcp.Description(requestPriorityDoc)),
			mcp.WithString("source", mcp.Description("Where it came from: portal (default), api, email, monitoring, automation, agent or import.")),
			mcp.WithString("queue", mcp.Description("The Service Desk queue it is worked in. "+requestQueueDoc+" Omit to route it: an incident a rule opened to ai_behaviour, any other to first_line; a privacy request, review or backlog item by the kind its fields name.")),
			mcp.WithString("assigneeID", mcp.Description(requestAssigneeDoc)),
			mcp.WithString("riskScenarioID", mcp.Description(requestScenarioDoc)),
			mcp.WithString("aiSystemID", mcp.Description(requestAiSystemDoc)),
			mcp.WithString("dueAt", mcp.Description("When it is due, RFC3339.")),
			mcp.WithString("tags", mcp.Description("Free labels, up to 20."+listArgNote)),
			mcp.WithString("fields", mcp.Description(requestFieldsDoc())),
			mcp.WithString("resolution", mcp.Description("How it was resolved; needed to resolve or close it. Markdown, shown formatted.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project request",
		h.requestCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_update",
			mcp.WithDescription(
				"Work a request of a project's Manage stage: move its status, assign it, reclassify it, fill its fields "+
					"or resolve it with a resolution. Its type, the version it was raised on and its number stay as raised."+
					mergeNote+" A field sent empty in 'fields' is removed; fields not sent keep their value. Resolving an "+
					"incident answered serious_incident_art73 yes opens its draft EU AI Act Art. 73 report in Comply "+
					"(system_project_submission_*) once, due from detected_at by serious_incident_case, which a yes "+
					"must name: widespread (an infringement or critical infrastructure) 2 days, death 10, other 15. Art. 73 is asked only "+
					"when the incident's AI system is high-risk, prohibited or unclassified, or none is linked. A privacy or security "+
					"incident, or one naming affected_data_categories, answers personal_data_affected; yes opens a breach assessment "+
					"under it, received at its detected_at. A data subject's privacy request answers privacy_outcome; partly_fulfilled "+
					"or refused also needs refusal_reasons and rights_told yes (GDPR Art. 12(4)). An extension (Art. 12(3)) sends "+
					"extension_told_at, within a month of received_at, with extension_reasons; statutory_due_at is set from the clock."+requestEditNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(requestProjectArgDoc)),
			mcp.WithString("requestID", mcp.Required(), mcp.Description("Request ID as a string.")),
			mcp.WithString("title", mcp.Description("New title. Cannot be emptied.")),
			mcp.WithString("description", mcp.Description("The whole account. Markdown, shown formatted. Empty clears it.")),
			mcp.WithString("status", mcp.Description(requestStatusDoc+" Moving it back to an open status clears when it was resolved.")),
			mcp.WithString("impact", mcp.Description(requestImpactDoc)),
			mcp.WithString("urgency", mcp.Description(requestUrgencyDoc)),
			mcp.WithString("priority", mcp.Description(requestPriorityDoc)),
			mcp.WithString("source", mcp.Description("portal, api, email, monitoring, automation, agent or import.")),
			mcp.WithString("queue", mcp.Description("Move it to another Service Desk queue of its type. "+requestQueueDoc)),
			mcp.WithString("assigneeID", mcp.Description(requestAssigneeDoc)),
			mcp.WithString("riskScenarioID", mcp.Description(requestScenarioDoc)),
			mcp.WithString("aiSystemID", mcp.Description(requestAiSystemDoc)),
			mcp.WithString("dueAt", mcp.Description("When it is due, RFC3339. Empty clears it.")),
			mcp.WithString("tags", mcp.Description("Free labels, up to 20."+listArgNote)),
			mcp.WithString("fields", mcp.Description(requestFieldsDoc())),
			mcp.WithString("resolution", mcp.Description("How it was resolved. Markdown, shown formatted. Empty clears it.")),
			mcp.WithBoolean("triaged", mcp.Description("true takes it out of Triage, confirming its classification. "+
				"Send it only when the person you work for has confirmed or decided its classification; "+
				"other changes leave it awaiting triage, and nothing puts one back.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project request",
		h.requestUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_assign",
			mcp.WithDescription(
				"Assign several requests of a project's Manage stage to one member at once — the caller unless "+
					"'assigneeID' names another. A new one becomes assigned; any other keeps its status. All or none: "+
					"when any request is another project's, archived, or not yours to change, or the assignee is no "+
					"member, nothing changes. Returns the requests in their compact form.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(requestProjectArgDoc)),
			mcp.WithString("requestIDs", mcp.Required(), mcp.Description("The requests to assign, as ID strings, up to 100. Send a JSON array or the JSON text of one.")),
			mcp.WithString("assigneeID", mcp.Description("User ID of the member to assign, as a string; omit to assign the caller. Take it from system_project_member_lookup.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Assign project requests",
		h.requestAssign,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_person_add",
			mcp.WithDescription(
				"Put someone on a request of a project's Manage stage as a collaborator (works it alongside the assignee) "+
					"or a watcher (follows it). Either is told of each status change, reassignment and resolution, "+
					"except the ones they make. Omit 'userID' to add the caller; watching it yourself needs only read on "+
					"it, anything else needs edit. Only someone who reads the request's section may be added, never its "+
					"assignee; one already on it changes kind. Returns the request's people.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(requestProjectArgDoc)),
			mcp.WithString("requestID", mcp.Required(), mcp.Description("Request ID as a string.")),
			mcp.WithString("kind", mcp.Required(), mcp.Description("collaborator or watcher.")),
			mcp.WithString("userID", mcp.Description("User ID as a string; omit for the caller. Take it from the request's people.eligible in system_project_request_lookup.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Add a person to a project request",
		h.requestPersonAdd,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_person_remove",
			mcp.WithDescription(
				"Take a collaborator or watcher off a request of a project's Manage stage. Omit 'userID' to take the "+
					"caller off, which needs only read on it; taking anyone else off needs edit. Someone not on it is "+
					"left as they are. Returns the request's people.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(requestProjectArgDoc)),
			mcp.WithString("requestID", mcp.Required(), mcp.Description("Request ID as a string.")),
			mcp.WithString("userID", mcp.Description("User ID as a string; omit for the caller.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Remove a person from a project request",
		h.requestPersonRemove,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_message_create",
			mcp.WithDescription(
				"Post to a request's team discussion: staff-only messages under the caller's name, read by whoever "+
					"reads the request. Everyone on the request (assignee, collaborators, watchers) but the caller is "+
					"told of it, and each person it mentions who reads the request is told they were mentioned, by "+
					"email as well when the notice stays unread. To make a backlog item of a message, use "+
					"system_project_request_create with type issue_backlog; to resolve with it, system_project_request_update "+
					"with 'resolution'. Archived requests are read-only.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(requestProjectArgDoc)),
			mcp.WithString("requestID", mcp.Required(), mcp.Description("Request ID as a string.")),
			mcp.WithString("body", mcp.Required(), mcp.Description(requestMessageBodyDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Post to a project request's discussion",
		h.requestMessageCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_request_message_update",
			mcp.WithDescription(
				"Change a message of a request's team discussion; only its author may, and not on an archived request. "+
					"The text it replaces is kept in the message's history, shown with the message in "+
					"system_project_request_lookup, and only people it newly mentions are told; the rest are not told again.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(requestProjectArgDoc)),
			mcp.WithString("requestID", mcp.Required(), mcp.Description("Request ID as a string.")),
			mcp.WithString("messageID", mcp.Required(), mcp.Description("Message ID as a string, from the request's discussion in system_project_request_lookup.")),
			mcp.WithString("body", mcp.Required(), mcp.Description(requestMessageBodyDoc)),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Edit a project request's discussion message",
		h.requestMessageUpdate,
	)
}

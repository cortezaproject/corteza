package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Project submission tools: the reports a project's Comply stage files under a
// regime — the EU AI Act's Annex IV documentation and Art. 73 serious incident
// reports, ISO/IEC 42001's AI management system records, the GDPR's records
// such as the Art. 30 record of processing and Art. 33 breach records, and the
// rest of their obligations. A submission belongs to the whole
// revision chain and reports on one version and, optionally, one of its AI
// systems. Generating one reads every row the project can answer out of its
// own records; the rest are left for a person to write and accept.
//
// This file holds declarations only. Implementations are in
// project_submission_handler.go, in the same order.

const (
	submissionProjectArgDoc = "ID of a version of the project, as a string, as system_project_lookup returns it. " +
		"Submissions belong to the whole project; a new one reports on the version named here unless revisionID names another."

	submissionRegimeDoc = "The regime: eu_ai_act (EU AI Act), iso_42001 (ISO/IEC 42001, numbered AIMS-0001), gdpr " +
		"(GDPR, numbered GDPR-0001) or nist_ai_rmf (NIST AI RMF 1.0, numbered RMF-0001). Default eu_ai_act."

	submissionObligationDoc = "The obligation, by its catalogue key: annex4 (technical documentation), declaration, annex8 " +
		"(EU database registration), art72 (post-market monitoring), art73 (serious incident), art20 (corrective action), " +
		"fria, art26, art5 (prohibited practices), art6 (classification), art4 (AI literacy), art50dep, art25, art95 or art50 " +
		"under eu_ai_act; iso_scope, iso_policy, iso_roles, iso_riskproc, iso_soa (Statement of Applicability), iso_impact, " +
		"iso_objectives, iso_competence, iso_lifecycle, iso_data, iso_info, iso_supplier, iso_monitor, iso_audit, " +
		"iso_mgmtreview or iso_nc under iso_42001; gdpr_ropa (record of processing), gdpr_dpia, gdpr_breach (Art. 33 breach " +
		"record) and the rest of the gdpr_ keys under gdpr; nist_gv_policies, nist_map_context, nist_map_impacts, " +
		"nist_ms_trustworthy, nist_mg_monitor, nist_genai and the rest of the nist_ outcome areas under nist_ai_rmf, each " +
		"filed under its function (Govern, Map, Measure, Manage) or the profiles. " +
		"system_project_submission_lookup with catalogue lists them with what each covers."

	submissionStatusDoc = "auto (auto-drafted), draft, review, submitted (approved under iso_42001, filed under gdpr, " +
		"documented under nist_ai_rmf), ack (acknowledged; audited under iso_42001, closed under gdpr, verified under nist_ai_rmf) or " +
		"overdue (past its due date " +
		"before anyone took it into review)."

	submissionEditNote = " Allowed to whoever may edit the regime's Comply section (comply.euAiAct, comply.iso42001, comply.gdpr, comply.nistAiRmf) by the " +
		"project's live version. A submitted or acknowledged submission is what was filed and refuses every change but advancing it."
)

func (h *projectHandler) registerSubmissionTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_submission_lookup",
			mcp.WithDescription(
				"Look up the submissions of a project's Comply stage: the reports it files under a regime, such as "+
					"the EU AI Act's Annex IV technical documentation or an Art. 73 serious incident report. Provide "+
					"'submissionID' to fetch one in full: its sections and rows, each row's answer read from the project "+
					"(sourced, with the console place it came from) or written by a person (written, and who accepted it), "+
					"and its coverage — how many rows are filled. Send 'catalogue' to list the regime's obligations "+
					"instead, each with how many of its rows a project can answer. Omit both to list submissions in a "+
					"compact form, newest first, narrowed by the filters.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(submissionProjectArgDoc)),
			mcp.WithString("submissionID", mcp.Description("Submission ID as a string. Omit to list instead.")),
			mcp.WithString("catalogue", mcp.Description("Any value: list the regime's obligations instead of submissions.")),
			mcp.WithString("regime", mcp.Description(submissionRegimeDoc)),
			mcp.WithString("obligation", mcp.Description("List filter: "+submissionObligationDoc)),
			mcp.WithString("status", mcp.Description("List filter: "+submissionStatusDoc)),
			mcp.WithString("aiSystemID", mcp.Description("List filter: only those reporting on this AI system, as a string.")),
			mcp.WithString("revisionID", mcp.Description("List filter: only those reporting on this version, as a string.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project submissions",
		h.submissionLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_submission_create",
			mcp.WithDescription(
				"Generate a submission in a project's Comply stage: one obligation of a regime, reported on a "+
					"version and optionally one of its AI systems. Every row the project can answer is read from its "+
					"records — the AI system's classification, oversight and transparency answers, risk scenarios, "+
					"policies, monitoring rules, members, what is built, Manage requests — as far as the caller may read "+
					"them; the rest are left for a person. It is numbered within the project and regime (DRAFT-0001) "+
					"and starts auto-drafted."+submissionEditNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(submissionProjectArgDoc)),
			mcp.WithString("obligation", mcp.Required(), mcp.Description(submissionObligationDoc)),
			mcp.WithString("regime", mcp.Description(submissionRegimeDoc)),
			mcp.WithString("revisionID", mcp.Description("The version it reports on, as a string; one of the project's own. Default: projectID.")),
			mcp.WithString("aiSystemID", mcp.Description("The AI system it reports on, as a string; one of that version's own, from system_project_ai_system_lookup.")),
			mcp.WithString("scope", mcp.Description("What it covers, in a line (\"Whole system\", \"INC-0042\").")),
			mcp.WithString("dueAt", mcp.Description("When it is due, RFC3339.")),
			mcp.WithString("dueNote", mcp.Description("Why it is due then (\"15 days from awareness\").")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Generate project submission",
		h.submissionCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_submission_update",
			mcp.WithDescription(
				"Work a submission of a project's Comply stage, in this order: change its scope and deadline, write "+
					"and accept answers to the rows the project could not answer, read every row from the project again "+
					"(regenerate, which keeps the written answers and sends one in review back to auto-drafted), and "+
					"move it to its next status (advance: to review, submitted, then acknowledged — approved, then audited, under iso_42001; filed, then closed, under gdpr). Only what is sent "+
					"changes."+submissionEditNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(submissionProjectArgDoc)),
			mcp.WithString("submissionID", mcp.Required(), mcp.Description("Submission ID as a string.")),
			mcp.WithString("scope", mcp.Description("What it covers, in a line.")),
			mcp.WithString("dueAt", mcp.Description("When it is due, RFC3339. Empty clears it.")),
			mcp.WithString("dueNote", mcp.Description("Why it is due then. Empty clears it.")),
			mcp.WithString("answers", mcp.Description("Answers to write, as a JSON array of {\"section\", \"requirement\", "+
				"\"written\", \"accept\"}: section and requirement exactly as the lookup shows them; accept true counts it "+
				"as filled, false leaves it written but not accepted. An accepted answer needs text.")),
			mcp.WithBoolean("regenerate", mcp.Description("Read every row from the project again.")),
			mcp.WithBoolean("advance", mcp.Description("Move it to its next status.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update project submission",
		h.submissionUpdate,
	)
}

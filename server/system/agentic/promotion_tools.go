package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// This file holds declarations only. Implementations are in
// promotion_handler.go, in the same order.

const (
	promotionSessionDoc = "The import session's ID, as system_import_fetch returned it. A session belongs to whoever opened it and lasts an hour."

	promotionNameMatchesDoc = `JSON array of answers for what this instance found by its name alone, each "<ref>=update" or "<ref>=skip": the ref of a plan line under nameMatches, or "llmProvider:<ref>" from a refusal about an LLM provider, e.g. ["namespace:51234=update","llmProvider:4965=update"]. update brings the match in line with the release; skip leaves it as it is (for a provider: leaves it to be given a stand-in). Ask the person which, unless they already said.`

	promotionProvidersDoc = `JSON array of stand-ins for LLM providers the release's projects name and this instance lacks, each "<ref>=<handle or ID of a provider here>", e.g. ["llmProvider:4965=house-mistral"]. system_llm_provider_lookup lists the providers here.`

	promotionOnExistingDoc = "What happens to what this instance already holds: update (the default), skip, or copy (workflows and TAQs are imported next to it under a free handle; everything else is updated)."
)

func (h *promotionHandler) register() {
	h.reg.RegisterTool(
		mcp.NewTool("system_export_link",
			mcp.WithDescription(
				"On the SOURCE instance of a promotion (e.g. staging): write an export of this instance as the "+
					"caller and return a link another instance fetches it by, once, within 15 minutes. Without "+
					"'select' it is the whole instance: everything outside projects and every project's live "+
					"version; with 'select' it is the chosen resources and projects, each project as its live version. Hand the 'url' to system_import_fetch on "+
					"the TARGET instance's own connection; never paste it anywhere else, since whoever holds it can "+
					"download the export. A whole instance needs the right to read everything in it, and the "+
					"refusal names what the caller may not read. Read the site_promotion skill first.",
			),
			mcp.WithString("select", mcp.Description(`JSON array of what to export instead of the whole instance, each "kind:handle" for a project, namespace, workflow, taq, role or template, "application:name", or "module|page|chart:namespace/handle", e.g. ["namespace:crm"] or ["project:helpdesk"]. A project's live version travels as its package and arrives on the target as a draft; depth and without do not apply to it.`)),
			mcp.WithString("depth", mcp.Enum("bare", "alone", "related", "everything"), mcp.Description("With 'select': how much goes in. related (the default) adds what the chosen resources refer to; alone takes them only; everything takes a namespace whole; bare a namespace without what it holds.")),
			mcp.WithString("without", mcp.Description(`With 'select': JSON array of what to leave out even when referred to, written as 'select' is.`)),
			hmcp.InGroup(hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
		),
		"Create export link",
		h.exportLink,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_import_fetch",
			mcp.WithDescription(
				"On the TARGET instance of a promotion (e.g. production): fetch an export by the link "+
					"system_export_link gave on the source, and open an import session on it. Writes nothing to "+
					"this instance's resources. Only a host this instance's promotion.fetch-hosts setting names is "+
					"fetched from; a refusal says which host to add, which is a person's call (an administrator "+
					"adds it in Admin › Projects › Import from other instances). A link is good for one fetch: a second fetch of it is refused, so ask the source for "+
					"a new one. Next: system_import_plan.",
			),
			mcp.WithString("url", mcp.Required(), mcp.Description("The export link, exactly as system_export_link returned it.")),
			hmcp.InGroup(hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Fetch export link",
		h.importFetch,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_import_plan",
			mcp.WithDescription(
				"Compare an import session with this instance: what applying it would create, change (each "+
					"field, as it is here and as the release writes it), leave unchanged, and refuse, and what was "+
					"found by its name alone and needs an answer. Writes nothing. 'counts' tallies every line by "+
					"action; 'created', 'changed', 'refused', 'nameMatches' and 'projects' list the lines that "+
					"matter in full, while an update that changes nothing is only counted ('unchanged'). "+
					"'refusals' is everything that stops an apply; 'leftovers' is what the updated namespaces hold "+
					"beyond the release, which an apply keeps and system_import_prune removes; a release of chosen "+
					"resources is compared for them only in the namespaces it carries whole, and 'leftoversNotCompared' then says what was not compared. A release refused "+
					"for references nothing holds still lists every line, beside that refusal. Show the person the "+
					"comparison and the open questions before applying.",
			),
			mcp.WithString("sessionID", mcp.Required(), mcp.Description(promotionSessionDoc)),
			mcp.WithString("nameMatches", mcp.Description(promotionNameMatchesDoc)),
			mcp.WithString("llmProviders", mcp.Description(promotionProvidersDoc)),
			mcp.WithString("onExisting", mcp.Enum("update", "skip", "copy"), mcp.Description(promotionOnExistingDoc)),
			mcp.WithBoolean("allowUnresolved", mcp.Description("Import references that neither the release nor this instance holds as they are, instead of refusing. Only when the person agrees: such a reference points at nothing here.")),
			mcp.WithBoolean("diff", mcp.Description("List each changed field of an update (default true). A database that cannot undo a trial import (SQLite) refuses it; plan with false there.")),
			hmcp.InGroup(hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.NeedsFullDocs(),
		),
		"Compare import session",
		h.importPlan,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_import_apply",
			mcp.WithDescription(
				"Apply an import session to this instance, with the answers the plan asked for. Everything is "+
					"checked first and nothing is written when anything refuses; the error then names what. "+
					"Resources are imported in one transaction and each project is installed as a draft (a new "+
					"project, or the next draft version of the one with its handle) that people publish after "+
					"signing its approval gates. Nothing this instance holds beyond the release is removed. The "+
					"session closes once applied. Confirm with the person before applying to a production instance.",
			),
			mcp.WithString("sessionID", mcp.Required(), mcp.Description(promotionSessionDoc)),
			mcp.WithString("nameMatches", mcp.Description(promotionNameMatchesDoc)),
			mcp.WithString("llmProviders", mcp.Description(promotionProvidersDoc)),
			mcp.WithString("onExisting", mcp.Enum("update", "skip", "copy"), mcp.Description(promotionOnExistingDoc)),
			mcp.WithBoolean("allowUnresolved", mcp.Description("As for system_import_plan.")),
			hmcp.InGroup(hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskWrite),
			hmcp.NeedsFullDocs(),
		),
		"Apply import session",
		h.importApply,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_import_prune",
			mcp.WithDescription(
				"Apply an import session as system_import_apply does, and also remove what the updated "+
					"namespaces hold beyond the release: the plan's 'leftovers'. Modules, pages, layouts and charts "+
					"are marked deleted and can be restored; a module FIELD is deleted for good, with its values in "+
					"every record. Needs the right to delete in each namespace it prunes. A release of chosen "+
					"resources prunes only in the namespaces it carries whole, and one with none is refused. Only when the person asked for this instance to "+
					"match the release exactly, after seeing the leftovers.",
			),
			mcp.WithString("sessionID", mcp.Required(), mcp.Description(promotionSessionDoc)),
			mcp.WithString("nameMatches", mcp.Description(promotionNameMatchesDoc)),
			mcp.WithString("llmProviders", mcp.Description(promotionProvidersDoc)),
			mcp.WithString("onExisting", mcp.Enum("update", "skip", "copy"), mcp.Description(promotionOnExistingDoc)),
			mcp.WithBoolean("allowUnresolved", mcp.Description("As for system_import_plan.")),
			hmcp.InGroup(hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskDestructive),
			hmcp.NeedsFullDocs(),
		),
		"Apply import session and prune",
		h.importPrune,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_import_discard",
			mcp.WithDescription(
				"Close an import session without applying it and delete the export it fetched. Nothing on "+
					"this instance changes. Use it when the person decides against a release after seeing the "+
					"comparison; an unused session also closes by itself after an hour, and an applied one is "+
					"already closed.",
			),
			mcp.WithString("sessionID", mcp.Required(), mcp.Description(promotionSessionDoc)),
			hmcp.InGroup(hmcp.GroupSitePromotion),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Discard import session",
		h.importDiscard,
	)
}

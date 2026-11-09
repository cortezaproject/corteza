package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"github.com/mark3labs/mcp-go/mcp"
)

// --- AI systems ---

const (
	aiSystemClassificationDoc = " The EU AI Act classification is nine answers, and the risk class is worked out from the " +
		"answers given so far, as in the console; it is never sent. The first rule they meet decides it: out-of-scope, " +
		"prohibited, high, not-high or limited, so a transparency situation makes it limited before the Annex questions are " +
		"answered; minimal only once every question that applies is answered, and empty while nothing decides it. The " +
		"result's unanswered lists the questions that still apply and have no answer; while it holds any, the class is " +
		"provisional and can still change. Ask the user each answer rather than inferring it."

	aiSystemEntriesDoc = "The project resources the AI system is built from, as \"<kind>/<id>\" references, e.g. " +
		"[\"corteza::system:agent/<id>\",\"corteza::compose:module/<id>\"]. Kinds: corteza::compose:module, " +
		"corteza::compose:page, corteza::compose:chart, corteza::automation:ng-automation, corteza::automation:workflow, " +
		"corteza::system:agent, corteza::system:chatbot, corteza::system:configured-connection, corteza::system:knowledge-base. " +
		"A runtime enforcement checks one agent or chatbot listed here; removing it leaves that enforcement checking nothing."

	aiSystemAiDoc = "Is it an AI system (Art. 3(1)): a machine-based system that, with some autonomy, infers from its input " +
		"how to generate outputs such as predictions, content, recommendations or decisions. yes or no; no makes it out-of-scope."
	aiSystemExclDoc = "Does a scope exclusion apply (Art. 2): used solely for military, defence or national security; " +
		"developed and put into service solely for scientific research and development; research, testing or development " +
		"before it is placed on the market or put into service, testing in real-world conditions excepted; a deployer's " +
		"purely personal, non-professional use; or release under a free and open-source licence, unless it is high-risk, " +
		"prohibited or under Art. 50. yes or no; yes makes it out-of-scope."
	aiSystemProhibDoc = "The prohibited practices it carries out (Art. 5(1)): a (subliminal, manipulative or deceptive " +
		"techniques that distort behaviour and cause significant harm), b (exploiting vulnerabilities due to age, disability or " +
		"social or economic situation), ba (generating realistic intimate or sexually explicit images, video or audio of an " +
		"identifiable person without consent; from 2 December 2026), bb (generating or manipulating child sexual abuse " +
		"material; from 2 December 2026), c (social scoring leading to detrimental or unfavourable treatment), d (predicting " +
		"criminal offences based solely on profiling or personality traits), e (untargeted scraping of facial images to build " +
		"facial recognition databases), f (emotion recognition in the workplace or in education, except for medical or safety " +
		"reasons), g (biometric categorisation to infer race, political opinions, trade union membership, religious or " +
		"philosophical beliefs, sex life or sexual orientation; not labelling or filtering lawfully acquired datasets), h " +
		"(real-time remote biometric identification in public spaces for law enforcement), or [\"none\"]. Any practice makes " +
		"it prohibited."
	aiSystemAnnex1Doc = "Is it a safety component of, or itself, an Annex I product (Art. 6(1)): products under EU " +
		"harmonisation legislation, such as machinery, toys, lifts, radio equipment or medical devices, that need a " +
		"third-party conformity assessment. yes or no; yes makes it high."
	aiSystemAnnex3Doc = "The Annex III area its intended purpose falls in (Art. 6(2)): 1 (biometrics), 2 (critical " +
		"infrastructure), 3 (education and vocational training), 4 (employment and workers management), 5 (access to essential " +
		"private and public services and benefits), 6 (law enforcement), 7 (migration, asylum and border control), " +
		"8 (administration of justice and democratic processes), or none."
	aiSystemProfilingDoc = "For an Annex III area: does it profile natural persons (Art. 6(3)). yes or no; yes makes it high, " +
		"and the derogation cannot apply."
	aiSystemDerogDoc = "For an Annex III area without profiling, the Art. 6(3) derogation condition that applies: a (it " +
		"performs a narrow procedural task), b (it improves the result of a previously completed human activity), c (it " +
		"detects decision-making patterns without replacing or influencing the human assessment), d (it performs a " +
		"preparatory task to an Annex III assessment), or none, which makes it high. A condition makes it not-high, and the " +
		"assessment must be documented."
	aiSystemTranspDoc = "The Art. 50 transparency situations that apply, alongside any other classification: 1 (interacts " +
		"directly with people), 2 (generates synthetic audio, image, video or text), 3 (performs emotion recognition or " +
		"biometric categorisation), 4 (produces deep fakes, or text published on matters of public interest), or [\"none\"]. " +
		"Any makes an otherwise unclassified system limited."
	aiSystemRoleDoc = "The user's role for this system (Art. 3(3)–(4)): provider (builds it), deployer (uses it) or both."

	aiSystemObjectNote = " Send a JSON object of texts by key, or the JSON text of one. A key sent replaces its text, an " +
		"empty one clears it, and a key not sent keeps its text."
	aiSystemOversightDoc = "What is recorded about the system's human oversight (Art. 14), by key: measures (oversight " +
		"measures built into the system), who (who exercises oversight), competence (competence, training and authority of " +
		"overseers), capacity (capabilities and limitations made known to overseers), interpret (interpretation aids for the " +
		"output), stop (stop, interrupt and safe-state mechanism), override (right to disregard, override or reverse an " +
		"output), bias (automation-bias safeguards), twoperson (separate verification by two people; \"not applicable\" when " +
		"it is not)." + aiSystemObjectNote
	aiSystemTransparencyDoc = "What deployers and the people interacting with the system are told (Art. 13 and 50), by key: " +
		"provider (provider identity and contact), characteristics (characteristics, capabilities and limitations of " +
		"performance), risks (known and foreseeable risks), metrics (accuracy, robustness and cybersecurity metrics), " +
		"inputdata (input data specifications), oversightinfo (human oversight measures communicated to deployers), lifetime " +
		"(expected lifetime and maintenance measures), logs (log access given to the deployer), disclosure (disclosure to " +
		"people interacting with the system), marking (marking of synthetic content), emotion (emotion recognition or " +
		"biometric categorisation notice; \"not applicable\" when it does neither)." + aiSystemObjectNote
)

var aiSystemKeywords = hmcp.WithKeywords("ai", "ai act", "inventory", "classification", "oversight", "transparency")

// aiSystemArgs are the arguments create and update share.
func aiSystemArgs() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithString("handle", mcp.Description("Optional short identifier, unique in the project.")),
		mcp.WithString("description", mcp.Description("What the system does, in a sentence or two.")),
		mcp.WithString("icon", mcp.Description(iconargs.IconDoc)),
		mcp.WithString("color", mcp.Description(iconargs.ColorDoc)),
		mcp.WithString("intendedPurpose", mcp.Description("What the system is for, who uses it, and what decisions it informs or makes. Markdown, shown formatted.")),
		mcp.WithString("expectedEndUsers", mcp.Description("The groups the system acts on or is used by, e.g. \"Patients, clinic staff\". Vulnerable groups named here carry through to the risk scenarios.")),
		mcp.WithString("entries", mcp.Description(aiSystemEntriesDoc+listArgNote)),
		mcp.WithString("ai", mcp.Description(aiSystemAiDoc)),
		mcp.WithString("excl", mcp.Description(aiSystemExclDoc)),
		mcp.WithString("prohib", mcp.Description(aiSystemProhibDoc+listArgNote)),
		mcp.WithString("annex1", mcp.Description(aiSystemAnnex1Doc)),
		mcp.WithString("annex3", mcp.Description(aiSystemAnnex3Doc)),
		mcp.WithString("profiling", mcp.Description(aiSystemProfilingDoc)),
		mcp.WithString("derog", mcp.Description(aiSystemDerogDoc)),
		mcp.WithString("transp", mcp.Description(aiSystemTranspDoc+listArgNote)),
		mcp.WithString("role", mcp.Description(aiSystemRoleDoc)),
		mcp.WithString("oversight", mcp.Description(aiSystemOversightDoc)),
		mcp.WithString("transparency", mcp.Description(aiSystemTransparencyDoc)),
	}
}

func (h *projectHandler) registerAiSystemTools() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_ai_system_lookup",
			mcp.WithDescription(
				"Look up a project's AI systems (Govern › AI Systems). An AI system is the unit the EU AI Act regulates: "+
					"a named set of the project's resources that work together for one intended purpose, with its "+
					"classification answers, the risk class worked out from them, and what is recorded about its human "+
					"oversight and transparency. Provide 'aiSystemID' to fetch one in full, with its entries; omit it to "+
					"list the project's AI systems in a compact form.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("aiSystemID", mcp.Description("AI system ID as a string. Omit to list instead.")),
			mcp.WithString("riskClass", mcp.Description("List filter: out-of-scope, prohibited, high, not-high, limited or minimal.")),
			mcp.WithString("query", mcp.Description("List filter: matches the name.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
			aiSystemKeywords,
		),
		"Lookup project AI systems",
		h.aiSystemLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_ai_system_create", aiSystemToolOptions(
			"Record an AI system in a draft project: its name, intended purpose and expected end users, the "+
				"resources it is built from (entries), and, when the user has them, its classification answers and "+
				"its oversight and transparency records. A runtime enforcement names an AI system and one of its "+
				"agents or chatbots, so record the system with that agent or chatbot among its entries first; "+
				"resolve each entry's ID with its kind's lookup, e.g. system_project_agent_lookup or "+
				"system_project_module_lookup."+
				aiSystemClassificationDoc+draftRuleNote,
			hmcp.RiskWrite,
			mcp.WithString("name", mcp.Required(), mcp.Description("What the system is called, e.g. \"Triage assistant\".")),
		)...),
		"Create project AI system",
		h.aiSystemCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_ai_system_update", aiSystemToolOptions(
			"Change an AI system of a draft project."+mergeNote+" A classification answer not sent keeps its "+
				"value; send an empty one to clear it. The risk class is worked out again from the answers."+
				aiSystemClassificationDoc+draftRuleNote,
			hmcp.RiskWrite,
			mcp.WithString("aiSystemID", mcp.Required(), mcp.Description("AI system ID as a string.")),
			mcp.WithString("name", mcp.Description("What the system is called.")),
			toolkit.WithUpdatedAt(),
		)...),
		"Update project AI system",
		h.aiSystemUpdate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_ai_system_delete",
			mcp.WithDescription(
				"Remove an AI system from a draft project. Its runtime enforcements lose the AI system and the agent "+
					"or chatbot they checked, and check nothing until they name another."+noUndeleteNote+draftRuleNote,
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
			mcp.WithString("aiSystemID", mcp.Required(), mcp.Description("AI system ID as a string.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
			aiSystemKeywords,
		),
		"Delete project AI system",
		h.aiSystemDelete,
	)
}

// aiSystemToolOptions is a create or update tool: its description, the
// project, the arguments only it takes, then the ones both share.
func aiSystemToolOptions(desc string, risk hmcp.Risk, own ...mcp.ToolOption) []mcp.ToolOption {
	opts := []mcp.ToolOption{
		mcp.WithDescription(desc),
		mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDArgDoc)),
	}
	opts = append(opts, own...)
	opts = append(opts, aiSystemArgs()...)
	return append(opts, hmcp.InGroup(hmcp.GroupProject), hmcp.WithRisk(risk), aiSystemKeywords)
}

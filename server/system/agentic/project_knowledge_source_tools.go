package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Knowledge sources: the files and web pages a project knowledge base
// searches, and searching it. A source has no permissions of its own; reading
// or changing one is reading or changing its knowledge base.
//
// This file holds declarations only. Implementations are in
// project_knowledge_source_handler.go, in the same order.

func (h *projectHandler) registerKnowledgeSources() {
	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_source_lookup",
			mcp.WithDescription(
				"List the files and web pages of a project knowledge base: each with its kind (file or url), title, "+
					"status (ready, failed or pending), the reason a failed one failed, and how many passages its "+
					"text was split into. Reads work on any version; each version has its own copies.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("Knowledge base ID as a string, or handle.")),
			mcp.WithString("limit", mcp.Description("Maximum results, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Lookup project knowledge sources",
		h.knowledgeSourceLookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_source_create",
			mcp.WithDescription(
				"Add a web page or a text to a knowledge base of a draft project; its text is split into passages a "+
					"search matches. Send 'url' to fetch a public page (HTML, plain text, Markdown or PDF), or 'text' "+
					"to store the text itself as a file. A source whose text cannot be read is still added, with "+
					"status failed and the reason, so remove it or fix it and refresh. PDF and Word files are uploaded "+
					"in the console. Refused unless the project is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("Knowledge base ID as a string, or handle.")),
			mcp.WithString("url", mcp.Description("Address of a public web page, http or https. Give this or 'text'.")),
			mcp.WithString("text", mcp.Description("Text to store, plain or Markdown; '#' headings name the passages under them. Give this or 'url'. At most 20 MB.")),
			mcp.WithString("name", mcp.Description("File name for 'text', ending .md, .txt, .csv or .html; default the title with .md.")),
			mcp.WithString("title", mcp.Description("Title shown with the passages found in it. Default the page's own title, or the file name.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create project knowledge source",
		h.knowledgeSourceCreate,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_source_refresh",
			mcp.WithDescription(
				"Read a source of a knowledge base again: a web page is fetched anew, a stored file re-read, and its "+
					"passages replaced. Text that has not changed keeps its passages. Use it after a page changed, or "+
					"to retry a source whose status is failed. Refused unless the project is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("Knowledge base ID as a string, or handle.")),
			mcp.WithString("source", mcp.Required(), mcp.Description("Source ID as a string, from system_project_knowledge_source_lookup.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Refresh project knowledge source",
		h.knowledgeSourceRefresh,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_source_delete",
			mcp.WithDescription(
				"Remove a file or web page from a knowledge base of a draft project, with its passages, so agents "+
					"using the knowledge base no longer find it. There is no undelete: add it again to bring it back. "+
					"Other versions of the project keep their own copies. Refused unless the project is a draft.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("Knowledge base ID as a string, or handle.")),
			mcp.WithString("source", mcp.Required(), mcp.Description("Source ID as a string, from system_project_knowledge_source_lookup.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete project knowledge source",
		h.knowledgeSourceDelete,
	)

	h.reg.RegisterTool(
		mcp.NewTool("system_project_knowledge_base_search",
			mcp.WithDescription(
				"Search a project knowledge base the way an agent using it does: its files, web pages and the "+
					"records of its modules, ranked by keyword match (BM25). Each hit carries its kind (file, url or "+
					"record), its title, where it sits (a page, a heading or the module), the passage text and its "+
					"score. Records are searched as you, so it finds only records you may read. Use it to check what "+
					"an agent will find before relying on it.",
			),
			mcp.WithString("projectID", mcp.Required(), mcp.Description(projectIDParam)),
			mcp.WithString("knowledgeBase", mcp.Required(), mcp.Description("Knowledge base ID as a string, or handle.")),
			mcp.WithString("query", mcp.Required(), mcp.Description("Words to search for, as a person would ask them.")),
			mcp.WithString("limit", mcp.Description("Most hits returned, default 5, capped at 20.")),
			hmcp.InGroup(hmcp.GroupProject),
			hmcp.WithRisk(hmcp.RiskRead),
		),
		"Search project knowledge base",
		h.knowledgeBaseSearch,
	)
}

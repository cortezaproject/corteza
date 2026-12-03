package agentic

import (
	hmcp "github.com/crusttech/human/server/pkg/mcpkit"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations only. Implementations are in record_handler.go, in this order.

// The generic words for the thing a module holds.
var recordKeywords = hmcp.WithKeywords("data", "row", "entry", "item")

func (h *recordHandler) register() {
	registerUIResources(h.reg)

	h.reg.RegisterTool(
		mcp.NewTool("compose_record_lookup",
			mcp.WithDescription(
				"Look up a record by ID, or list and filter records in a module. Provide 'recordID' to fetch "+
					"one; omit it and use 'filter' to search by field values. "+
					"Do NOT call this before a create just to check for duplicates: the module's own unique "+
					"constraints decide. "+
					"Records are returned in full, including their values, so use 'limit' and narrow with "+
					"'filter' rather than listing a whole module: a large module will exceed the result size "+
					"limit and the call will fail. "+
					"To count records, set 'total' and read the number from the response: it is counted on "+
					"the server, where counting listed pages yourself is easy to get wrong. To sum or average a "+
					"field, use compose_record_report when you hold it. "+
					"A Record or User value is stored as the bare ID of what it points at. The response carries "+
					"'refs', a dictionary of every such ID to the name a person would see — read the name from "+
					"there rather than looking each reference up one by one. "+
					"Where each record opens is in 'links', record ID to URL ('url' for one fetched by "+
					"'recordID'): link a record with that URL and never build one yourself. A record missing "+
					"from 'links' has no screen the caller can open it on.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module name, handle, or ID (as string to prevent precision loss)")),
			mcp.WithString("recordID", mcp.Description("Record ID (as string to prevent precision loss). Omit to list or filter instead.")),
			mcp.WithString("recordIDs", mcp.Description("Comma-separated record IDs to fetch in one call, e.g. \"101,102,103\" — use this instead of one call per ID. Takes precedence over 'filter'.")),
			mcp.WithString("filter", mcp.Description(
				"Filter expression when no recordID is given, e.g. \"name = 'John'\" or \"status = 'open'\". "+
					"Field names, comparisons, AND/OR, IN lists (\"stage IN ('open', 'won')\") — not SQL: there are no subqueries and no joins. "+
					"A Record field holds the target's ID: filter it by ID (\"card = '510764704641581057'\"), or "+
					"through a path like \"card.name = 'Bolt'\", resolved for you for '=' and LIKE when it matches "+
					"at most 200 targets. A User field (or ownedBy, createdBy, updatedBy) takes \"ownedBy.email = "+
					"'a@b.c'\" or .handle, '=' only. Any other operator on a path is an error. "+
					"A Select field is compared by the value it stores, never by the label shown in its place "+
					"(\"stage = 'offer'\", not \"stage = 'Offer'\") — the wrong one is refused, with the legal "+
					"values listed. "+
					"Escape an apostrophe inside a literal with a BACKSLASH — \"name = 'Urza\\'s Saga'\". Doubling "+
					"it the way SQL does is not an escape here and quietly matches nothing. "+
					"${userID} and ${user.email} stand for the user asking: \"ownedBy = ${userID}\" is their own records, "+
					"and \"employee.user = ${userID}\" reaches them through a Record field.")),
			mcp.WithString("sort", mcp.Description(
				"Order the records, e.g. \"created_at DESC\" or \"stage, amount DESC\". Names a field on this "+
					"module, or one of recordID, createdAt, updatedAt, ownedBy — not a dotted path through a "+
					"Record reference. Ordering happens in the database, so use it with 'limit' to ask for a "+
					"top-N directly instead of paging the whole module and ordering the rows yourself. "+
					"A 'pageCursor' carries the sort that produced it: pass the same expression or none.")),
			mcp.WithString("expand", mcp.Description(
				"Comma-separated reference paths whose values to return alongside the records, e.g. "+
					"\"account.industry,ownedBy.email\". A Record field reaches any field of the module it "+
					"references; a User field (or ownedBy, createdBy, updatedBy) reaches name, email or handle. "+
					"The response carries 'expanded': record ID -> path -> values. One level deep, at most 20 paths.")),
			mcp.WithString("limit", mcp.Description("Maximum records to return, default 50, capped at 200.")),
			mcp.WithString("pageCursor", mcp.Description("Cursor from a previous response, to fetch the next page.")),
			mcp.WithBoolean("total", mcp.Description(
				"Also return 'total': how many records match the filter in all, across every page. "+
					"Use it to answer how many there are; set 'limit' to 1 when the records themselves are not needed.")),
			hmcp.InGroup(hmcp.GroupUsage),
			recordKeywords,
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.WithUI(uiRecordLookup),
		),
		"Lookup record",
		h.lookup,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_record_report",
			mcp.WithDescription(
				"Aggregate records server-side: sums, averages, extremes and counts, optionally grouped by one or more fields. "+
					"Use this for ANY question that is answered by a number over more than a handful of records — "+
					"a total, an average, a count, a breakdown. Reading the records with compose_record_lookup and "+
					"adding them up yourself is a wrong answer waiting to happen, and it silently drops everything "+
					"past the page you were given. "+
					"Returns {\"rows\": [...], \"units\": {...}}: one row per group, each with the metrics you asked "+
					"for plus 'count', the number of records in that group. Each row carries its group as dimension_0, "+
					"dimension_1, … — one key per entry in 'dimensions', in the order given. With no 'dimensions' you "+
					"get a single row for the whole set, where dimension_0 is \"*\". "+
					"A record with no value in a dimension field lands in a group whose dimension_N is null, except "+
					"for a multi-value field: there each value is its own group, a record counts once in each of its "+
					"values' groups, and records holding none get no row — count those with the filter \"<field> IS NULL\". "+
					"'units' gives the prefix or suffix the module puts on each aggregated field — use it when "+
					"stating the figure, and do not supply a currency or unit it does not name. "+
					"Grouping by a Record or User field returns 'refs', one dictionary of each group's ID to its "+
					"name covering every such dimension — read the labels from there rather than looking the groups "+
					"up one by one. "+
					"Do NOT list a dimension field in 'metrics': it comes back as its dimension_N on every row.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module name, handle, or ID (as string to prevent precision loss)")),
			mcp.WithString("metrics", mcp.Description(
				"Comma-separated aggregate expressions over numeric fields, e.g. \"SUM(line_value) AS total, AVG(price) AS avg_price\". "+
					"Functions: SUM, AVG, MIN, MAX, COUNT. The alias after AS is the key in the result; without one the "+
					"expression itself is the key. 'count' is always returned and needs no metric.")),
			mcp.WithString("sort", mcp.Description(
				"Order the groups by one result key, e.g. \"total DESC\" — the alias you gave a metric, or 'count', "+
					"or any 'dimension_N' for a group key. Without it the rows come ordered by every dimension in turn. "+
					"Use it with 'limit' to ask for a top-N directly instead of ranking the groups yourself.")),
			mcp.WithString("limit", mcp.Description("Keep only the first N groups after sorting. Every group is still aggregated; this trims the answer.")),
			mcp.WithString("dimensions", mcp.Description(
				"Comma-separated fields ON THIS MODULE to group by, e.g. \"rarity\" or \"region, stage\" — one "+
					"row per combination, keyed dimension_0, dimension_1, … in this order. Only top-level commas "+
					"separate dimensions: a comma inside parentheses or a quoted literal belongs to its expression, so "+
					"\"region, DATE_FORMAT(created_at, '%Y-%m-01')\" is two. Not a dotted path through a Record "+
					"reference: \"card.rarity\" is not a field and the call fails. To group by something held on a "+
					"referenced record, aggregate that module instead, or denormalise the field. "+
					"Omit for one row covering every record. "+
					"A date field is bucketed the way a chart's modifiers bucket it: DATE(field) gives \"2026-01-07\", "+
					"WEEK(field) the week number, MONTH(field) \"2026-01-01\" (the first of the month), QUARTER(field) "+
					"1 to 4 and YEAR(field) \"2026-01-01\". WEEK and QUARTER carry no year; add YEAR(field) as a "+
					"second dimension when the records span years.")),
			mcp.WithString("dimension", mcp.Description(
				"Alias of 'dimensions', taking the same value. Pass one or the other; both is an error.")),
			mcp.WithString("filter", mcp.Description("Filter expression narrowing which records are aggregated, e.g. \"rarity = 'Mythic'\". Same syntax as compose_record_lookup's filter, ${userID} and ${user.email} included.")),
			mcp.WithString("display", mcp.Enum("chart", "metrics"), mcp.Description(
				"How the person is shown the result: chart (default), or metrics — each metric as a headline "+
					"figure. For metrics grouped by one date bucket (\"MONTH(closed_at)\"), each figure is the latest "+
					"bucket's, with its change against the one before and a sparkline of the rest. "+
					"When the question is about a period or how a figure is moving (this month's sales, new leads "+
					"lately, how revenue is doing), ask for metrics grouped by that bucket of the date field the "+
					"question is about, covering several buckets (the last six months, say) rather than filtering to "+
					"the latest alone, so each figure shows its trend. A figure over every record (all open deals, "+
					"the pipeline's total) leaves 'dimensions' out: a latest bucket's value is not the total.")),
			hmcp.InGroup(hmcp.GroupUsage),
			recordKeywords,
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.WithUI(uiRecordReport),
		),
		"Aggregate records",
		h.report,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_record_draft",
			mcp.WithDescription(
				"Put a proposed record in front of the user as an editable form, without saving anything. "+
					"Use this instead of compose_record_create or compose_record_update when the user should "+
					"review or complete the values first — a new entry they will fill in, or a change they "+
					"want to check. The user saves from the form; the draft itself writes nothing. "+
					"With 'recordID' it proposes changes to that record: the fields named in 'values' replace "+
					"the record's own and the rest are shown as they are. 'values' may be partial or omitted.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module name, handle, or ID (as string to prevent precision loss)")),
			mcp.WithString("recordID", mcp.Description("Record ID to propose changes to (as string to prevent precision loss). Omit to draft a new record.")),
			mcp.WithString("values", mcp.Description(recordValuesDoc)),
			hmcp.InGroup(hmcp.GroupUsage),
			hmcp.WithKeywords("form", "review", "fill", "prefill"),
			hmcp.WithRisk(hmcp.RiskRead),
			hmcp.WithUI(uiRecordForm),
		),
		"Draft record",
		h.draft,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_record_create",
			mcp.WithDescription(
				"Create one record in a module. Call compose_module_lookup first for the field names, "+
					"kinds and which are required or multi-value; a value under a name the module does not "+
					"have is rejected. Values are keyed by field name; a multi-value field takes an array; "+
					"Record and User fields take IDs as strings. Do NOT call compose_record_lookup before "+
					"creating to check for duplicates unless asked — the module's own unique constraints "+
					"decide, and a refused create says which value clashed.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module name, handle, or ID (as string to prevent precision loss)")),
			mcp.WithString("values", mcp.Required(), mcp.Description(recordValuesDoc)),
			mcp.WithString("ownedBy", mcp.Description(recordOwnerDoc+" Omit it and the record is yours.")),
			hmcp.InGroup(hmcp.GroupUsage),
			recordKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Create record",
		h.create,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_record_update",
			mcp.WithDescription(
				"Update an existing record. Requires a record ID — use compose_record_lookup with a filter to "+
					"find it if unknown. Send only the fields you are changing: every other field on the record "+
					"keeps its value. A field you name is replaced entire, so a multi-value field takes the whole "+
					"list it should end up with, and sending a field as an empty string clears it. "+
					"Pass replace=true to write the value set whole instead, clearing every field you leave out.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module name, handle, or ID (as string to prevent precision loss)")),
			mcp.WithString("recordID", mcp.Required(), mcp.Description("Record ID (as string to prevent precision loss)")),
			mcp.WithString("values", mcp.Required(), mcp.Description(recordValuesDoc+" On update only the fields named here change; the rest of the record is left alone. A named field is replaced entire, so adding one value to a multi-value field still means reading the record and writing the full list back.")),
			mcp.WithBoolean("replace", mcp.Description("Write the value set whole, clearing every field not named in 'values'. Off by default — leave it off unless you have read the record and are sending all of it.")),
			mcp.WithString("ownedBy", mcp.Description(recordOwnerDoc+" Omit it and the record keeps its owner.")),
			hmcp.InGroup(hmcp.GroupUsage),
			recordKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
			toolkit.WithUpdatedAt(),
		),
		"Update record",
		h.update,
		hmcp.WithPreview(),
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_record_delete",
			mcp.WithDescription(
				"Delete a record by ID. Requires a record ID — use compose_record_lookup with a filter to find "+
					"it if unknown. The delete is soft: the record stops appearing in lookups but is retained, "+
					"and compose_record_undelete brings it back.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module name, handle, or ID (as string to prevent precision loss)")),
			mcp.WithString("recordID", mcp.Required(), mcp.Description("Record ID (as string to prevent precision loss)")),
			hmcp.InGroup(hmcp.GroupUsage),
			recordKeywords,
			hmcp.WithRisk(hmcp.RiskDestructive),
		),
		"Delete record",
		h.del,
	)

	h.reg.RegisterTool(
		mcp.NewTool("compose_record_undelete",
			mcp.WithDescription(
				"Restore a soft-deleted record, reversing compose_record_delete. Deleting a record in @Human "+
					"only marks it deleted, so nothing was lost and the record comes back with its values "+
					"intact. "+
					"Requires the record ID. A deleted record is left out of every filtered listing and "+
					"compose_record_lookup offers no includeDeleted-style filter — but fetching it directly by "+
					"'recordID' with compose_record_lookup does still return it, with 'deletedAt' set, which is "+
					"how you confirm you have the right record before restoring it. Failing that, use the ID "+
					"compose_record_delete reported. "+
					"This restores one record per call. It writes to the record — the revision counter moves and "+
					"undelete automation runs — so do not call it speculatively on a record that is not deleted.",
			),
			mcp.WithString("namespace", mcp.Required(), mcp.Description("Namespace name, handle, slug, or ID (as string to prevent precision loss)")),
			mcp.WithString("module", mcp.Required(), mcp.Description("Module name, handle, or ID (as string to prevent precision loss). The module itself must not be deleted — restore it first with compose_module_undelete if it is.")),
			mcp.WithString("recordID", mcp.Required(), mcp.Description("Record ID of the deleted record (as string to prevent precision loss)")),
			hmcp.InGroup(hmcp.GroupUsage),
			recordKeywords,
			hmcp.WithRisk(hmcp.RiskWrite),
		),
		"Undelete record",
		h.undelete,
	)
}

const recordValuesDoc = `JSON object of field name to value: {"title":"Kickoff","attendees":42,"done":true}. ` +
	`A MULTI-VALUE field takes an array, and each element becomes one of the record's values in the ` +
	`order given: {"tags":["red","blue"]}. A field whose value is itself structured takes an object, ` +
	`stored as its JSON — a Geometry point is {"geo":{"coordinates":[46.05,14.51]}} (latitude first). ` +
	`The list a record lookup returns, [{"name":"title","value":"Kickoff"}], is accepted as well. ` +
	`Anything else is refused rather than guessed at. ` +
	`A value written as ${userID} or ${user.email} is the user asking, the way a filter reads it: ` +
	`{"reportedBy":"${userID}"} puts them in a User field. ` +
	`A field you leave out is stored as no value at all, which is a different state from a false or ` +
	`an empty one and does not match a query for it: omitting a Bool rather than sending false means ` +
	`"done = false" finds none of those records, and the same goes for a prefilter or a Metric block ` +
	`filter built on that field. Send every field a filter or chart will group on, including the ` +
	`false ones.`

const recordOwnerDoc = `User ID (as a string) of the person the record belongs to: whose record it is wherever ` +
	`access is limited to people's own records, such as an applicant who may see only their own ` +
	`applications. Setting someone else takes the permission to create records owned by others, or ` +
	`to change a record's owner; the save is refused without it.`

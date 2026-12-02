package agentic

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

var requestService = func() sysService.ProjectRequestService {
	return sysService.DefaultProjectRequest
}

// requestStatusAliases are the console's status labels that do not slug to
// their key.
var requestStatusAliases = map[string]string{
	"waiting_on_customer":    "waiting_customer",
	"waiting_on_third_party": "waiting_third_party",
}

type requestDetail struct {
	src            toolkit.Resource
	RequestID      string `json:"requestID"`
	Ref            string `json:"ref"`
	ProjectID      string `json:"projectID"`
	RevisionID     string `json:"revisionID"`
	LastRevisionID string `json:"lastRevisionID"`
	Test           bool   `json:"test,omitempty"`
	Untriaged      bool   `json:"untriaged,omitempty"`
	Type           string `json:"type"`
	Title          string `json:"title"`
	Description    string `json:"description,omitempty"`
	Status         string `json:"status"`
	Impact         string `json:"impact"`
	Urgency        string `json:"urgency"`
	Priority       string `json:"priority"`
	Queue          string `json:"queue"`
	Source         string `json:"source"`
	AssigneeID     string `json:"assigneeID,omitempty"`
	RiskScenarioID string `json:"riskScenarioID,omitempty"`
	AiSystemID     string `json:"aiSystemID,omitempty"`
	RuleID         string `json:"ruleID,omitempty"`
	FiringID       string `json:"firingID,omitempty"`
	// Times the rule fired again while it was open, and when it last did.
	Repeats     int               `json:"repeats,omitempty"`
	LastFiredAt *time.Time        `json:"lastFiredAt,omitempty"`
	DueAt       *time.Time        `json:"dueAt,omitempty"`
	Clock       *requestClock     `json:"clock,omitempty"`
	ResolvedAt  *time.Time        `json:"resolvedAt,omitempty"`
	Tags        []string          `json:"tags"`
	Fields      map[string]string `json:"fields"`
	Resolution  string            `json:"resolution,omitempty"`
	// What the triage advisor recommended, or why it could not, and why a
	// person gave it another priority.
	Advice       *sysTypes.ProjectRequestAdvice `json:"advice,omitempty"`
	TriageReason string                         `json:"triageReason,omitempty"`
	CreatedAt    time.Time                      `json:"createdAt"`
	UpdatedAt    *time.Time                     `json:"updatedAt,omitempty"`

	// Timeline is what was logged about it, newest first.
	Timeline *sysService.RequestTimeline `json:"timeline,omitempty"`
	// People are its collaborators and watchers, and who may be added.
	People *sysService.RequestPeople `json:"people,omitempty"`
	// Discussion is its team discussion, oldest first; set, if empty, on the
	// lookup of one request.
	Discussion *sysTypes.ProjectRequestMessageSet `json:"discussion,omitempty"`
}

type requestItem struct {
	src        toolkit.Resource
	RequestID  string        `json:"requestID"`
	ProjectID  string        `json:"projectID"`
	Ref        string        `json:"ref"`
	Test       bool          `json:"test,omitempty"`
	Untriaged  bool          `json:"untriaged,omitempty"`
	Type       string        `json:"type"`
	Title      string        `json:"title"`
	Status     string        `json:"status"`
	Priority   string        `json:"priority"`
	Queue      string        `json:"queue"`
	AssigneeID string        `json:"assigneeID,omitempty"`
	RevisionID string        `json:"revisionID"`
	CreatedAt  time.Time     `json:"createdAt"`
	Clock      *requestClock `json:"clock,omitempty"`
}

// requestClock is where a request's service level clocks stand: the
// deadlines still running, whether they are stopped, and which clock (respond
// or resolve) is near its breach (warned) or past it (breached).
type requestClock struct {
	RespondBy *time.Time        `json:"respondBy,omitempty"`
	ResolveBy *time.Time        `json:"resolveBy,omitempty"`
	Paused    bool              `json:"paused,omitempty"`
	Stages    map[string]string `json:"stages,omitempty"`
}

// newRequestClock is nil for a request worked to no service level, or
// resolved.
func newRequestClock(r *sysTypes.ProjectRequest, now time.Time) *requestClock {
	if r.Meta.SLAPolicy == "" || r.Resolved() {
		return nil
	}
	var sla sysTypes.DeskSLASettings
	if sysService.CurrentSettings != nil {
		sla = sysService.CurrentSettings.Desk.SLA
	}
	c := &requestClock{ResolveBy: r.ResolveBy, Paused: r.PausedAt != nil}
	if r.RespondedAt == nil {
		c.RespondBy = r.RespondBy
	}
	if s := r.SLAStages(now, sla); len(s) > 0 {
		c.Stages = s
	}
	return c
}

// parseRequestRef reads a reference such as INC-0012 or TEST-INC-0012 into
// the type, number and whether it is a test.
func parseRequestRef(ref string) (typ string, no int, test bool, err error) {
	s := strings.ToUpper(strings.TrimSpace(ref))
	if rest, ok := strings.CutPrefix(s, "TEST-"); ok {
		s, test = rest, true
	}
	prefix, num, ok := strings.Cut(s, "-")
	if ok {
		for t, def := range sysTypes.ProjectRequestTypes {
			if def.Prefix == prefix {
				typ = t
			}
		}
		_, scanErr := fmt.Sscanf(num, "%d", &no)
		ok = typ != "" && scanErr == nil && no > 0
	}
	if !ok {
		return "", 0, false, fmt.Errorf("ref %q is not a request reference such as INC-0012", ref)
	}
	return typ, no, test, nil
}

func newRequestDetail(r *sysTypes.ProjectRequest) requestDetail {
	fields := r.Meta.Fields
	if fields == nil {
		fields = map[string]string{}
	}
	return requestDetail{
		src:            r,
		RequestID:      idStr(r.ID),
		Ref:            r.Ref(),
		ProjectID:      idStr(r.ProjectID),
		RevisionID:     idStr(r.RevisionID),
		LastRevisionID: idStr(r.LastVersion()),
		Test:           r.Test,
		Untriaged:      r.Untriaged,
		Type:           r.Type,
		Title:          r.Title,
		Description:    r.Description,
		Status:         r.Status,
		Impact:         r.Meta.Impact,
		Urgency:        r.Meta.Urgency,
		Priority:       r.Priority,
		Queue:          r.Queue,
		Source:         r.Source,
		AssigneeID:     optIDStr(r.AssigneeID),
		RiskScenarioID: optIDStr(r.RiskScenarioID),
		AiSystemID:     optIDStr(r.AiSystemID),
		RuleID:         optIDStr(r.RuleID),
		FiringID:       optIDStr(r.FiringID),
		Repeats:        r.Meta.Repeats,
		LastFiredAt:    r.Meta.LastFiredAt,
		DueAt:          r.DueAt,
		Clock:          newRequestClock(r, time.Now()),
		ResolvedAt:     r.ResolvedAt,
		Tags:           nonNil(r.Meta.Tags),
		Fields:         fields,
		Resolution:     r.Meta.Resolution,
		Advice:         r.Meta.Advice,
		TriageReason:   r.Meta.TriageReason,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}
}

func newRequestItem(r *sysTypes.ProjectRequest) requestItem {
	return requestItem{
		src:        r,
		RequestID:  idStr(r.ID),
		ProjectID:  idStr(r.ProjectID),
		Ref:        r.Ref(),
		Test:       r.Test,
		Untriaged:  r.Untriaged,
		Type:       r.Type,
		Title:      r.Title,
		Status:     r.Status,
		Priority:   r.Priority,
		Queue:      r.Queue,
		AssigneeID: optIDStr(r.AssigneeID),
		RevisionID: idStr(r.RevisionID),
		CreatedAt:  r.CreatedAt,
		Clock:      newRequestClock(r, time.Now()),
	}
}

// requestLinks opens the request: a live one in the Service Desk, a test one
// in its draft's Manage stage.
func requestLinks(r *sysTypes.ProjectRequest) map[string]string {
	return map[string]string{"url": r.Link()}
}

func (h *projectHandler) requestLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	projectID, err := toolkit.ID(args, "projectID")
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "requestID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		var r *sysTypes.ProjectRequest
		if projectID > 0 {
			r, err = requestInProject(ctx, projectID, id)
		} else if r, err = requestService().FindByID(ctx, id); err != nil {
			err = toolkit.Errf("request lookup", err)
		}
		if err != nil {
			return nil, err
		}
		out := newRequestDetail(r)
		if out.Timeline, err = requestService().Timeline(ctx, r.ID); err != nil {
			return nil, toolkit.Errf("request timeline", err)
		}
		if out.People, err = requestService().People(ctx, r.ID); err != nil {
			return nil, toolkit.Errf("request people", err)
		}
		messages, err := requestService().Messages(ctx, r.ID)
		if err != nil {
			return nil, toolkit.Errf("request discussion", err)
		}
		messages = nonNil(messages)
		out.Discussion = &messages
		return toolkit.JSONResultWith(out, requestLinks(r))
	}

	f := sysTypes.ProjectRequestFilter{ProjectID: projectID, Query: toolkit.Str(args, "query")}
	if err = setRequestEnum(args, "type", slices.Sorted(maps.Keys(sysTypes.ProjectRequestTypes)), &f.Type); err != nil {
		return nil, err
	}
	var status string
	if err = setRequestEnum(args, "status", append([]string{"open"}, sysTypes.ProjectRequestStatuses...), &status); err != nil {
		return nil, err
	}
	switch status {
	case "":
	case "open":
		f.Status = sysTypes.ProjectRequestOpenStatuses
	default:
		f.Status = []string{status}
	}
	if err = setRequestEnum(args, "queue", requestQueues(), &f.Queue); err != nil {
		return nil, err
	}
	if f.RevisionID, err = toolkit.ID(args, "revisionID"); err != nil {
		return nil, err
	}
	if f.VersionID, err = toolkit.ID(args, "versionID"); err != nil {
		return nil, err
	}
	if f.AssigneeID, err = toolkit.ID(args, "assigneeID"); err != nil {
		return nil, err
	}
	f.Untriaged = toolkit.Bool(args, "untriaged")
	f.SLAHot = toolkit.Bool(args, "slaHot")
	if toolkit.Bool(args, "mine") {
		f.WorkerID = a.GetIdentityFromContext(ctx).Identity()
	}
	if ref := toolkit.Str(args, "ref"); ref != "" {
		typ, no, test, err := parseRequestRef(ref)
		if err != nil {
			return nil, err
		}
		if f.Type != "" && f.Type != typ {
			return nil, fmt.Errorf("ref %q is a %s, not a %s", ref, typ, f.Type)
		}
		f.Type, f.RefNo = typ, no
		if test {
			f.Test = filter.StateExclusive
		}
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}
	f.Sort = filter.SortExprSet{{Column: "createdAt", Descending: true}}

	set, out, err := requestService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("request list", err)
	}

	items := make([]requestItem, 0, len(set))
	for _, r := range set {
		items = append(items, newRequestItem(r))
	}
	return toolkit.JSONResult(map[string]any{"requests": items, "nextPageCursor": out.NextPage})
}

func (h *projectHandler) requestCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "title"); err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "type"); err != nil {
		return nil, err
	}

	r := &sysTypes.ProjectRequest{ProjectID: projectID, Untriaged: true}
	if err = setRequestEnum(args, "type", slices.Sorted(maps.Keys(sysTypes.ProjectRequestTypes)), &r.Type); err != nil {
		return nil, err
	}
	if err = applyRequestArgs(r, args); err != nil {
		return nil, err
	}

	if r, err = requestService().Create(ctx, r); err != nil {
		return nil, toolkit.Errf("request creation", err)
	}
	return toolkit.JSONResultWith(newRequestDetail(r), requestLinks(r))
}

func (h *projectHandler) requestUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "requestID")
	if err != nil {
		return nil, err
	}

	r, err := requestInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	r = r.Clone()
	if err = applyRequestArgs(r, args); err != nil {
		return nil, err
	}
	if toolkit.Bool(args, "triaged") {
		r.Untriaged = false
	}

	if r.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if r, err = requestService().Update(ctx, r); err != nil {
		return nil, toolkit.Errf("request update", err)
	}
	return toolkit.JSONResultWith(newRequestDetail(r), requestLinks(r))
}

func (h *projectHandler) requestAssign(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	var raw []string
	if err = setList(args, "requestIDs", &raw); err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(raw))
	for _, s := range raw {
		id, err := toolkit.ID(map[string]any{"requestID": s}, "requestID")
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	assignee, err := toolkit.ID(args, "assigneeID")
	if err != nil {
		return nil, err
	}

	set, err := requestService().Assign(ctx, projectID, ids, assignee, false)
	if err != nil {
		return nil, toolkit.Errf("request assign", err)
	}
	items := make([]requestItem, 0, len(set))
	for _, r := range set {
		items = append(items, newRequestItem(r))
	}
	return toolkit.JSONResult(map[string]any{"requests": items})
}

// requestInProject reads a live request of the chain projectID belongs to.
func requestInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectRequest, error) {
	r, err := requestService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("request", id, projectID, "request lookup", err)
	}
	return r, liveInProject("request", id, r.ProjectID, requestService().RootOf(ctx, projectID), r.DeletedAt)
}

// applyRequestArgs lays the arguments sent over r; fields merge by key, and
// one sent empty is removed.
func applyRequestArgs(r *sysTypes.ProjectRequest, args map[string]any) (err error) {
	if err = setName(args, "title", &r.Title); err != nil {
		return
	}
	setText(args, "description", &r.Description)
	setText(args, "resolution", &r.Meta.Resolution)
	if err = setRequestEnum(args, "status", sysTypes.ProjectRequestStatuses, &r.Status); err != nil {
		return
	}
	if err = setRequestEnum(args, "impact", sysTypes.ProjectRequestLevels, &r.Meta.Impact); err != nil {
		return
	}
	if err = setRequestEnum(args, "urgency", sysTypes.ProjectRequestLevels, &r.Meta.Urgency); err != nil {
		return
	}
	if err = setRequestEnum(args, "priority", sysTypes.ProjectRequestPriorities, &r.Priority); err != nil {
		return
	}
	if err = setRequestEnum(args, "source", sysTypes.ProjectRequestSources, &r.Source); err != nil {
		return
	}
	if err = setRequestEnum(args, "queue", requestQueues(), &r.Queue); err != nil {
		return
	}
	if err = setID(args, "assigneeID", &r.AssigneeID); err != nil {
		return
	}
	if err = setID(args, "riskScenarioID", &r.RiskScenarioID); err != nil {
		return
	}
	if err = setID(args, "aiSystemID", &r.AiSystemID); err != nil {
		return
	}
	if err = setTime(args, "dueAt", &r.DueAt); err != nil {
		return
	}
	if err = setList(args, "tags", &r.Meta.Tags); err != nil {
		return
	}

	var fields map[string]string
	present, err := decodeJSONArg(args, "fields", "a JSON object of text values", &fields)
	if err != nil || !present {
		return err
	}
	allowed := sysTypes.ProjectRequestFields[r.Type]
	merged := maps.Clone(r.Meta.Fields)
	if merged == nil {
		merged = map[string]string{}
	}
	for k, v := range fields {
		opts, ok := allowed[k]
		if !ok {
			keys := slices.Sorted(maps.Keys(allowed))
			if len(keys) == 0 {
				return fmt.Errorf("fields.%s: a %s takes no fields", k, r.Type)
			}
			return fmt.Errorf("fields.%s is not a field of a %s; it takes %s", k, r.Type, strings.Join(keys, ", "))
		}
		if v = strings.TrimSpace(v); v == "" {
			delete(merged, k)
			continue
		}
		if opts != nil {
			key, ok := requestKey(v, opts)
			if !ok {
				return fmt.Errorf("fields.%s must be one of %s; got %q", k, strings.Join(opts, ", "), v)
			}
			v = key
		}
		merged[k] = v
	}
	r.Meta.Fields = merged
	return nil
}

// setRequestEnum is setEnum for the request vocabularies, whose keys join
// words with underscores; empty is refused.
// requestQueues are the queues of every request type.
func requestQueues() []string {
	var out []string
	for _, t := range slices.Sorted(maps.Keys(sysTypes.ProjectRequestQueues)) {
		out = append(out, sysTypes.ProjectRequestQueues[t]...)
	}
	return out
}

func setRequestEnum(args map[string]any, key string, allowed []string, dst *string) error {
	v, ok := toolkit.OptStr(args, key)
	if !ok {
		return nil
	}
	if k, ok := requestKey(v, allowed); ok {
		*dst = k
		return nil
	}
	return fmt.Errorf("%s must be one of %s; got %q", key, strings.Join(allowed, ", "), v)
}

// requestKey reads a request vocabulary value as the key itself or its label
// ("Multiple users", "Critical/Serious"), in any case.
func requestKey(v string, allowed []string) (string, bool) {
	slug := strings.Join(strings.FieldsFunc(strings.ToLower(v), func(r rune) bool {
		return r != '_' && !('a' <= r && r <= 'z') && !('0' <= r && r <= '9')
	}), "_")
	if k, ok := requestStatusAliases[slug]; ok {
		slug = k
	}
	if slices.Contains(allowed, slug) {
		return slug, true
	}
	return "", false
}

func (i requestDetail) ItemSource() toolkit.Resource { return i.src }

func (i requestItem) ItemSource() toolkit.Resource { return i.src }

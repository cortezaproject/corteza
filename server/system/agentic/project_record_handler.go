package agentic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	pkgErrors "github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/pkg/weburl"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_record_tools.go, in the same
// order.
//
// Every update is a merge: the stored record is loaded, the arguments the
// caller sent are laid over it, and the whole record goes to the service,
// which replaces meta wholesale. Absent keeps a field, present-and-empty
// clears it, and a list sent is a list replaced.

// Services the handlers call; variables so tests can stand in for them.
var (
	policyService = func() sysService.ProjectPolicyService {
		return sysService.DefaultProjectPolicy
	}
	sensitiveDataService = func() sysService.ProjectSensitiveDataService {
		return sysService.DefaultProjectSensitiveData
	}
	knowledgeRegisterService = func() sysService.ProjectKnowledgeRegisterService {
		return sysService.DefaultProjectKnowledgeRegister
	}
	runtimeEnforcementService = func() sysService.ProjectRuntimeEnforcementService {
		return sysService.DefaultProjectRuntimeEnforcement
	}
	monitoringRuleService = func() sysService.ProjectMonitoringRuleService {
		return sysService.DefaultProjectMonitoringRule
	}
	dpiaService = func() sysService.ProjectDpiaService {
		return sysService.DefaultProjectDpia
	}
	riskScenarioService = func() sysService.ProjectFriaScenarioService {
		return sysService.DefaultProjectFriaScenario
	}
	riskFrameworkService = func() sysService.ProjectRiskFrameworkService {
		return sysService.DefaultProjectRiskFramework
	}
	searchProjectMembers = func(ctx context.Context, f sysTypes.ProjectMemberFilter) (sysTypes.ProjectMemberSet, sysTypes.ProjectMemberFilter, error) {
		return sysService.DefaultProject.SearchMembers(ctx, f)
	}
	listProjectRoles = func(ctx context.Context, projectID uint64) (sysTypes.ProjectRoleSet, error) {
		return sysService.DefaultProject.ListRoles(ctx, projectID)
	}
	projectGates = func(ctx context.Context, projectID uint64) (*sysTypes.ProjectGateView, error) {
		return sysService.DefaultProject.Gates(ctx, projectID)
	}
	mcpSessions = func(ctx context.Context, projectID, beforeSessionID uint64, limit uint) ([]*sysService.McpSessionSummary, error) {
		return sysService.DefaultProject.McpSessions(ctx, projectID, sysService.McpHistoryFilter{BeforeSessionID: beforeSessionID, Limit: limit})
	}
	mcpSession = func(ctx context.Context, projectID, sessionID uint64) (*sysService.McpSessionDetail, error) {
		return sysService.DefaultProject.McpSession(ctx, projectID, sessionID)
	}
	findUsers = func(ctx context.Context, ids []string) (sysTypes.UserSet, error) {
		uu, _, err := sysService.DefaultUser.Find(ctx, sysTypes.UserFilter{UserID: ids})
		return uu, err
	}
)

var (
	policyCategories            = []string{"use-conduct", "data", "oversight", "assessments", "security", "procurement"}
	policyStatuses              = []string{"draft", "active", "archived"}
	policyKinds                 = []string{"text", "pdf"}
	sensitiveDataCategories     = []string{"personal", "special-category", "financial", "credentials", "derived", "commercial"}
	sensitiveDataLevels         = []string{"public", "internal", "confidential", "restricted"}
	sensitiveDataStatuses       = []string{"draft", "under-review", "active", "retired"}
	knowledgeRegisterStatuses   = []string{"draft", "approved", "archived", "deprecated"}
	knowledgeRegisterUses       = []string{"informational", "decision-support", "automated-decision"}
	knowledgeRegisterAnswers    = []string{"yes", "no"}
	knowledgeRegisterCategories = []string{"high", "limited", "prohibited", "minimal", "not-applicable"}
	runtimeEnforcementStatuses  = []string{"active", "draft", "paused"}
	runtimeEnforcementStages    = []string{"input", "toolCall", "toolResult", "output"}
	runtimeEnforcementKinds     = []string{"terms", "regex", "pii", "classifier"}
	runtimeEnforcementActions   = []string{"block", "rephrase", "redact", "flag"}
	runtimeEnforcementMatchings = []string{"stem", "exact"}
	monitoringRuleStatuses      = []string{"active", "draft", "paused"}
	monitoringRulePatterns      = []string{"single", "single-window", "count", "any-seq", "strict-seq"}
	monitoringRuleUnits         = []string{"minutes", "hours", "days", "weeks"}
	knowledgeReviewTypes        = []string{"content-accuracy", "bias-fairness", "data-protection", "security", "regulatory-conformity", "performance"}
	knowledgeReviewFrequencies  = []string{"monthly", "quarterly", "six-monthly", "annually", "on-change"}
	knowledgeReviewStatuses     = []string{"open", "in-progress", "blocked", "complete"}
	riskSeverities              = []string{"low", "medium", "high", "critical"}
	riskScenarioKinds           = []string{"harm", "benefit"}
	dpiaBases                   = sysTypes.DpiaLawfulBases[1:]
	dpiaResults                 = sysTypes.DpiaResults[1:]
)

// --- policies ---

// policyDetail is one policy as the tools return it, keyed by the same names
// the create and update tools take.
type policyDetail struct {
	src        toolkit.Resource
	PolicyID   string                               `json:"policyID"`
	ProjectID  string                               `json:"projectID"`
	Title      string                               `json:"title"`
	Category   string                               `json:"category,omitempty"`
	Status     string                               `json:"status"`
	Kind       string                               `json:"kind"`
	Version    string                               `json:"version,omitempty"`
	Body       string                               `json:"body,omitempty"`
	OwnerID    string                               `json:"ownerID,omitempty"`
	AppVersion string                               `json:"appVersion,omitempty"`
	Clauses    []string                             `json:"clauses"`
	History    []sysTypes.ProjectPolicyHistoryEntry `json:"history"`
	FileName   string                               `json:"fileName,omitempty"`
	FileSize   string                               `json:"fileSize,omitempty"`
	CreatedAt  time.Time                            `json:"createdAt"`
	UpdatedAt  *time.Time                           `json:"updatedAt,omitempty"`
}

func newPolicyDetail(p *sysTypes.ProjectPolicy) policyDetail {
	return policyDetail{
		src:        p,
		PolicyID:   idStr(p.ID),
		ProjectID:  idStr(p.ProjectID),
		Title:      p.Title,
		Category:   p.Category,
		Status:     p.Status,
		Kind:       p.Kind,
		Version:    p.Version,
		Body:       p.Body,
		OwnerID:    optIDStr(p.OwnerID),
		AppVersion: p.Meta.AppVersion,
		Clauses:    nonNil(p.Meta.Clauses),
		History:    nonNil(p.Meta.History),
		FileName:   p.Meta.FileName,
		FileSize:   p.Meta.FileSize,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}

type policyItem struct {
	src      toolkit.Resource
	PolicyID string `json:"policyID"`
	Title    string `json:"title"`
	Category string `json:"category,omitempty"`
	Status   string `json:"status"`
	Kind     string `json:"kind"`
	Version  string `json:"version,omitempty"`
	OwnerID  string `json:"ownerID,omitempty"`
}

func (h *projectHandler) policyLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "policyID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		p, err := policyInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(newPolicyDetail(p), policyLinks(projectID))
	}

	f := sysTypes.ProjectPolicyFilter{
		ProjectID: projectID,
		Category:  strings.TrimSpace(toolkit.Str(args, "category")),
		Status:    strings.TrimSpace(toolkit.Str(args, "status")),
		Kind:      strings.TrimSpace(toolkit.Str(args, "kind")),
		Query:     toolkit.Str(args, "query"),
	}
	if f.OwnerID, err = toolkit.ID(args, "ownerID"); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := policyService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("policy list", err)
	}

	items := make([]policyItem, 0, len(set))
	for _, p := range set {
		items = append(items, policyItem{
			src:      p,
			PolicyID: idStr(p.ID),
			Title:    p.Title,
			Category: p.Category,
			Status:   p.Status,
			Kind:     p.Kind,
			Version:  p.Version,
			OwnerID:  optIDStr(p.OwnerID),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"policies":       items,
		"nextPageCursor": out.NextPage,
	}, policyLinks(projectID))
}

func (h *projectHandler) policyCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "title"); err != nil {
		return nil, err
	}
	project, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	p := &sysTypes.ProjectPolicy{ProjectID: projectID, Status: "draft", Kind: "text"}
	if err = applyPolicyArgs(p, args); err != nil {
		return nil, err
	}
	if p.Meta.AppVersion == "" {
		// The version the console labels this draft with.
		p.Meta.AppVersion = "v" + strconv.Itoa(int(project.Revision)+1)
	}
	if len(p.Meta.History) == 0 {
		if p.Version == "" {
			p.Version = "0.1"
		}
		recordPolicyRevision(ctx, p, noteArg(args, "Created"))
	}

	if p, err = policyService().Create(ctx, p); err != nil {
		return nil, toolkit.Errf("policy creation", err)
	}
	return toolkit.JSONResultWith(newPolicyDetail(p), policyLinks(projectID))
}

func (h *projectHandler) policyUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "policyID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	p, err := policyInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	before := p
	p = p.Clone()
	if err = applyPolicyArgs(p, args); err != nil {
		return nil, err
	}
	if _, sent := args["history"]; !sent && policyContentChanged(before, p) {
		if _, sent := args["version"]; !sent {
			p.Version = bumpPolicyVersion(p.Version)
		}
		recordPolicyRevision(ctx, p, noteArg(args, "Updated"))
	}

	if p.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if p, err = policyService().Update(ctx, p); err != nil {
		return nil, toolkit.Errf("policy update", err)
	}
	return toolkit.JSONResultWith(newPolicyDetail(p), policyLinks(projectID))
}

func (h *projectHandler) policyDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "policyID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	p, err := policyInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = policyService().DeleteByID(ctx, p.ID); err != nil {
		return nil, toolkit.Errf("policy delete", err)
	}
	return toolkit.Done("policy %d (%q) deleted from project %d", p.ID, p.Title, projectID), nil
}

// recordPolicyRevision puts the policy's current version at the head of its
// history, newest first, the way the console records a save.
func recordPolicyRevision(ctx context.Context, p *sysTypes.ProjectPolicy, note string) {
	at := time.Now().UTC()
	entry := sysTypes.ProjectPolicyHistoryEntry{
		Version:    p.Version,
		AppVersion: p.Meta.AppVersion,
		At:         &at,
		By:         a.GetIdentityFromContext(ctx).Identity(),
		Note:       note,
	}
	p.Meta.History = append([]sysTypes.ProjectPolicyHistoryEntry{entry}, p.Meta.History...)
}

// policyContentChanged reports an edit a reader of the policy would notice.
func policyContentChanged(old, new *sysTypes.ProjectPolicy) bool {
	return old.Title != new.Title || old.Body != new.Body || old.Category != new.Category ||
		old.Status != new.Status || old.Kind != new.Kind || old.OwnerID != new.OwnerID ||
		old.Meta.AppVersion != new.Meta.AppVersion ||
		strings.Join(old.Meta.Clauses, "\x00") != strings.Join(new.Meta.Clauses, "\x00")
}

// bumpPolicyVersion is "0.1" → "0.2", "1.9" → "1.10"; anything else starts at 0.1.
func bumpPolicyVersion(v string) string {
	major, minor, ok := strings.Cut(v, ".")
	n, err := strconv.Atoi(minor)
	if !ok || err != nil {
		return "0.1"
	}
	return major + "." + strconv.Itoa(n+1)
}

func noteArg(args map[string]any, fallback string) string {
	if n := strings.TrimSpace(toolkit.Str(args, "note")); n != "" {
		return n
	}
	return fallback
}

// The console's keys for a register entry's vocabularies. A caller may send the
// label ("Database field"); it is stored as the key ("database-field").
var (
	sdLocationKinds = []string{"database-field", "uploaded-file", "form", "log", "agent-memory",
		"prompt", "output", "external-connection"}
	sdPersistence     = []string{"persistent", "cached", "transient", "archived"}
	sdDeletionMethods = []string{"scheduled-hard-delete", "archive-then-delete", "secure-overwrite",
		"anonymise", "provider-deletion", "manual"}
)

// setOptions replaces a framework's option list, keeping the icon the console
// gave each option that is still there by label: icons are set in the console,
// not over MCP.
func setOptions(args map[string]any, key string, dst *[]sysTypes.ProjectRiskFrameworkOption) error {
	icons := make(map[string]string, len(*dst))
	for _, o := range *dst {
		icons[o.Label] = o.Icon
	}
	if err := setLabelList(args, key, dst); err != nil {
		return err
	}
	for i := range *dst {
		(*dst)[i].Icon = icons[(*dst)[i].Label]
	}
	return nil
}

// vocabKey returns the vocabulary key v names, or v unchanged when it names none.
func vocabKey(v string, keys []string) string {
	k := strings.Trim(strings.Join(strings.FieldsFunc(strings.ToLower(v), func(r rune) bool {
		return r == ' ' || r == '_' || r == '-'
	}), "-"), "-")
	for _, key := range keys {
		if key == k {
			return key
		}
	}
	return v
}

// setLocations reads the locations list, storing kind and persistence as keys
// and refusing a kind the register does not know.
func setLocations(args map[string]any, dst *[]sysTypes.ProjectSensitiveDataLocation) error {
	var out []sysTypes.ProjectSensitiveDataLocation
	present, err := decodeJSONArg(args, "locations", "a JSON array", &out)
	if err != nil || !present {
		return err
	}
	for i := range out {
		out[i].Kind = vocabKey(out[i].Kind, sdLocationKinds)
		if out[i].Kind != "" && !slices.Contains(sdLocationKinds, out[i].Kind) {
			return fmt.Errorf("locations[%d].kind %q is not one of %s", i, out[i].Kind, strings.Join(sdLocationKinds, ", "))
		}
		out[i].Persistence = vocabKey(out[i].Persistence, sdPersistence)
	}
	*dst = out
	return nil
}

func policyInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectPolicy, error) {
	p, err := policyService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("policy", id, projectID, "policy lookup", err)
	}
	return p, liveInProject("policy", id, p.ProjectID, projectID, p.DeletedAt)
}

// applyPolicyArgs lays the arguments the caller sent over p.
func applyPolicyArgs(p *sysTypes.ProjectPolicy, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &p.Meta.Icon, &p.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "title", &p.Title); err != nil {
		return
	}
	if err = setEnum(args, "category", policyCategories, true, &p.Category); err != nil {
		return
	}
	if err = setEnum(args, "status", policyStatuses, false, &p.Status); err != nil {
		return
	}
	if err = setEnum(args, "kind", policyKinds, false, &p.Kind); err != nil {
		return
	}
	setText(args, "version", &p.Version)
	setText(args, "body", &p.Body)
	if err = setID(args, "ownerID", &p.OwnerID); err != nil {
		return
	}
	setText(args, "appVersion", &p.Meta.AppVersion)
	if err = setList(args, "clauses", &p.Meta.Clauses); err != nil {
		return
	}
	if err = setList(args, "history", &p.Meta.History); err != nil {
		return
	}
	setText(args, "fileName", &p.Meta.FileName)
	setText(args, "fileSize", &p.Meta.FileSize)
	return nil
}

func policyLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectPolicies(projectID)}
}

// --- sensitive data register ---

type sensitiveDataDetail struct {
	src             toolkit.Resource
	SensitiveDataID string                                  `json:"sensitiveDataID"`
	ProjectID       string                                  `json:"projectID"`
	Name            string                                  `json:"name"`
	Category        string                                  `json:"category,omitempty"`
	Level           string                                  `json:"level,omitempty"`
	Status          string                                  `json:"status"`
	OwnerID         string                                  `json:"ownerID,omitempty"`
	Subject         string                                  `json:"subject,omitempty"`
	Description     string                                  `json:"description,omitempty"`
	Purpose         string                                  `json:"purpose,omitempty"`
	Source          string                                  `json:"source,omitempty"`
	ReviewedAt      *time.Time                              `json:"reviewedAt,omitempty"`
	Locations       []sysTypes.ProjectSensitiveDataLocation `json:"locations"`
	Roles           []string                                `json:"roles"`
	Retention       string                                  `json:"retention,omitempty"`
	Deletion        string                                  `json:"deletion,omitempty"`
	Controls        []string                                `json:"controls"`
	Recipients      []string                                `json:"recipients"`
	Countries       []string                                `json:"countries"`
	CreatedAt       time.Time                               `json:"createdAt"`
	UpdatedAt       *time.Time                              `json:"updatedAt,omitempty"`
}

func newSensitiveDataDetail(d *sysTypes.ProjectSensitiveData) sensitiveDataDetail {
	return sensitiveDataDetail{
		src:             d,
		SensitiveDataID: idStr(d.ID),
		ProjectID:       idStr(d.ProjectID),
		Name:            d.Name,
		Category:        d.Category,
		Level:           d.Level,
		Status:          d.Status,
		OwnerID:         optIDStr(d.OwnerID),
		Subject:         d.Meta.Subject,
		Description:     d.Meta.Description,
		Purpose:         d.Meta.Purpose,
		Source:          d.Meta.Source,
		ReviewedAt:      d.Meta.ReviewedAt,
		Locations:       nonNil(d.Meta.Locations),
		Roles:           nonNil(d.Meta.Roles),
		Retention:       d.Meta.Retention,
		Deletion:        d.Meta.Deletion,
		Controls:        nonNil(d.Meta.Controls),
		Recipients:      nonNil(d.Meta.Recipients),
		Countries:       nonNil(d.Meta.Countries),
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

type sensitiveDataItem struct {
	src             toolkit.Resource
	SensitiveDataID string `json:"sensitiveDataID"`
	Name            string `json:"name"`
	Category        string `json:"category,omitempty"`
	Level           string `json:"level,omitempty"`
	Status          string `json:"status"`
	OwnerID         string `json:"ownerID,omitempty"`
	Locations       int    `json:"locations"`
}

func (h *projectHandler) sensitiveDataLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "sensitiveDataID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		d, err := sensitiveDataInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(newSensitiveDataDetail(d), sensitiveDataLinks(projectID))
	}

	f := sysTypes.ProjectSensitiveDataFilter{
		ProjectID: projectID,
		Category:  strings.TrimSpace(toolkit.Str(args, "category")),
		Level:     strings.TrimSpace(toolkit.Str(args, "level")),
		Status:    strings.TrimSpace(toolkit.Str(args, "status")),
		Query:     toolkit.Str(args, "query"),
	}
	if f.OwnerID, err = toolkit.ID(args, "ownerID"); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := sensitiveDataService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("sensitive data list", err)
	}

	items := make([]sensitiveDataItem, 0, len(set))
	for _, d := range set {
		items = append(items, sensitiveDataItem{
			src:             d,
			SensitiveDataID: idStr(d.ID),
			Name:            d.Name,
			Category:        d.Category,
			Level:           d.Level,
			Status:          d.Status,
			OwnerID:         optIDStr(d.OwnerID),
			Locations:       len(d.Meta.Locations),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"sensitiveData":  items,
		"nextPageCursor": out.NextPage,
	}, sensitiveDataLinks(projectID))
}

func (h *projectHandler) sensitiveDataCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "name"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	d := &sysTypes.ProjectSensitiveData{ProjectID: projectID, Status: "draft"}
	if err = applySensitiveDataArgs(d, args); err != nil {
		return nil, err
	}

	if d, err = sensitiveDataService().Create(ctx, d); err != nil {
		return nil, toolkit.Errf("sensitive data creation", err)
	}
	return toolkit.JSONResultWith(newSensitiveDataDetail(d), sensitiveDataLinks(projectID))
}

func (h *projectHandler) sensitiveDataUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "sensitiveDataID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	d, err := sensitiveDataInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	d = d.Clone()
	if err = applySensitiveDataArgs(d, args); err != nil {
		return nil, err
	}

	if d.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if d, err = sensitiveDataService().Update(ctx, d); err != nil {
		return nil, toolkit.Errf("sensitive data update", err)
	}
	return toolkit.JSONResultWith(newSensitiveDataDetail(d), sensitiveDataLinks(projectID))
}

func (h *projectHandler) sensitiveDataDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "sensitiveDataID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	d, err := sensitiveDataInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = sensitiveDataService().DeleteByID(ctx, d.ID); err != nil {
		return nil, toolkit.Errf("sensitive data delete", err)
	}
	return toolkit.Done("sensitive data entry %d (%q) deleted from project %d", d.ID, d.Name, projectID), nil
}

func sensitiveDataInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectSensitiveData, error) {
	d, err := sensitiveDataService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("sensitive data entry", id, projectID, "sensitive data lookup", err)
	}
	return d, liveInProject("sensitive data entry", id, d.ProjectID, projectID, d.DeletedAt)
}

func applySensitiveDataArgs(d *sysTypes.ProjectSensitiveData, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &d.Meta.Icon, &d.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "name", &d.Name); err != nil {
		return
	}
	if err = setEnum(args, "category", sensitiveDataCategories, true, &d.Category); err != nil {
		return
	}
	if err = setEnum(args, "level", sensitiveDataLevels, true, &d.Level); err != nil {
		return
	}
	if err = setEnum(args, "status", sensitiveDataStatuses, false, &d.Status); err != nil {
		return
	}
	if err = setID(args, "ownerID", &d.OwnerID); err != nil {
		return
	}
	setText(args, "subject", &d.Meta.Subject)
	setText(args, "description", &d.Meta.Description)
	setText(args, "purpose", &d.Meta.Purpose)
	setText(args, "source", &d.Meta.Source)
	if err = setTime(args, "reviewedAt", &d.Meta.ReviewedAt); err != nil {
		return
	}
	if err = setLocations(args, &d.Meta.Locations); err != nil {
		return
	}
	if err = setList(args, "roles", &d.Meta.Roles); err != nil {
		return
	}
	setText(args, "retention", &d.Meta.Retention)
	setText(args, "deletion", &d.Meta.Deletion)
	d.Meta.Deletion = vocabKey(d.Meta.Deletion, sdDeletionMethods)
	if err = setList(args, "controls", &d.Meta.Controls); err != nil {
		return
	}
	if err = setList(args, "recipients", &d.Meta.Recipients); err != nil {
		return
	}
	return setList(args, "countries", &d.Meta.Countries)
}

func sensitiveDataLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectSensitiveData(projectID)}
}

// --- DPIA processes ---

type dpiaDetail struct {
	src            toolkit.Resource
	DpiaID         string                              `json:"dpiaID"`
	ProjectID      string                              `json:"projectID"`
	Name           string                              `json:"name"`
	Basis          string                              `json:"basis,omitempty"`
	Result         string                              `json:"result"`
	Purpose        string                              `json:"purpose,omitempty"`
	Subjects       string                              `json:"subjects,omitempty"`
	Resources      []string                            `json:"resources"`
	Classification *sysTypes.ProjectDpiaClassification `json:"classification"`
	CreatedAt      time.Time                           `json:"createdAt"`
	UpdatedAt      *time.Time                          `json:"updatedAt,omitempty"`
}

func newDpiaDetail(d *sysTypes.ProjectDpia) dpiaDetail {
	c := d.Meta.Classification
	if c == nil {
		c = &sysTypes.ProjectDpiaClassification{}
	}
	return dpiaDetail{
		src:            d,
		DpiaID:         idStr(d.ID),
		ProjectID:      idStr(d.ProjectID),
		Name:           d.Name,
		Basis:          d.Basis,
		Result:         d.Result,
		Purpose:        d.Meta.Purpose,
		Subjects:       d.Meta.Subjects,
		Resources:      nonNil(d.Meta.Resources),
		Classification: c,
		CreatedAt:      d.CreatedAt,
		UpdatedAt:      d.UpdatedAt,
	}
}

type dpiaItem struct {
	src       toolkit.Resource
	DpiaID    string `json:"dpiaID"`
	Name      string `json:"name"`
	Basis     string `json:"basis,omitempty"`
	Result    string `json:"result"`
	Resources int    `json:"resources"`
}

func (h *projectHandler) dpiaLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "dpiaID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		d, err := dpiaInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(newDpiaDetail(d), dpiaLinks(projectID))
	}

	f := sysTypes.ProjectDpiaFilter{
		ProjectID: projectID,
		Query:     toolkit.Str(args, "query"),
	}
	if err = setEnum(args, "result", dpiaResults, true, &f.Result); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := dpiaService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("DPIA process list", err)
	}

	items := make([]dpiaItem, 0, len(set))
	for _, d := range set {
		items = append(items, dpiaItem{
			src:       d,
			DpiaID:    idStr(d.ID),
			Name:      d.Name,
			Basis:     d.Basis,
			Result:    d.Result,
			Resources: len(d.Meta.Resources),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"dpia":           items,
		"nextPageCursor": out.NextPage,
	}, dpiaLinks(projectID))
}

func (h *projectHandler) dpiaCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "name"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	d := &sysTypes.ProjectDpia{ProjectID: projectID}
	if err = applyDpiaArgs(d, args); err != nil {
		return nil, err
	}

	if d, err = dpiaService().Create(ctx, d); err != nil {
		return nil, toolkit.Errf("DPIA process creation", err)
	}
	return toolkit.JSONResultWith(newDpiaDetail(d), dpiaLinks(projectID))
}

func (h *projectHandler) dpiaUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "dpiaID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	d, err := dpiaInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	d = d.Clone()
	if err = applyDpiaArgs(d, args); err != nil {
		return nil, err
	}

	if d.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if d, err = dpiaService().Update(ctx, d); err != nil {
		return nil, toolkit.Errf("DPIA process update", err)
	}
	return toolkit.JSONResultWith(newDpiaDetail(d), dpiaLinks(projectID))
}

func (h *projectHandler) dpiaDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "dpiaID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	d, err := dpiaInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = dpiaService().DeleteByID(ctx, d.ID); err != nil {
		return nil, toolkit.Errf("DPIA process delete", err)
	}
	return toolkit.Done("DPIA process %d (%q) deleted from project %d", d.ID, d.Name, projectID), nil
}

func dpiaInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectDpia, error) {
	d, err := dpiaService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("DPIA process", id, projectID, "DPIA process lookup", err)
	}
	return d, liveInProject("DPIA process", id, d.ProjectID, projectID, d.DeletedAt)
}

// applyDpiaArgs overlays the arguments sent; the screening answers are laid
// over a copy of the stored ones, so an answer not sent keeps its value.
func applyDpiaArgs(d *sysTypes.ProjectDpia, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &d.Meta.Icon, &d.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "name", &d.Name); err != nil {
		return
	}
	setText(args, "purpose", &d.Meta.Purpose)
	setText(args, "subjects", &d.Meta.Subjects)
	if err = setEnum(args, "basis", dpiaBases, true, &d.Basis); err != nil {
		return
	}
	if err = setList(args, "resources", &d.Meta.Resources); err != nil {
		return
	}

	c := sysTypes.ProjectDpiaClassification{}
	if d.Meta.Classification != nil {
		c = *d.Meta.Classification
	}
	if err = setOptionList(args, "pdCats", sysTypes.DpiaPdCatsOptions, &c.PdCats); err != nil {
		return
	}
	if err = setOptionList(args, "mand", sysTypes.DpiaMandOptions, &c.Mand); err != nil {
		return
	}
	if err = setEnum(args, "list", sysTypes.DpiaListOptions, true, &c.List); err != nil {
		return
	}
	if err = setOptionList(args, "crit", sysTypes.DpiaCritOptions, &c.Crit); err != nil {
		return
	}
	if err = setEnum(args, "exempt", sysTypes.DpiaExemptOptions, true, &c.Exempt); err != nil {
		return
	}
	d.Meta.Classification = &c
	return nil
}

// setOptionList is setList for a multi-choice answer: every value must be one
// of the step's options.
func setOptionList(args map[string]any, key string, allowed []string, dst *[]string) error {
	var vv []string
	present, err := decodeJSONArg(args, key, "a JSON array", &vv)
	if err != nil || !present {
		return err
	}
	out := make([]string, 0, len(vv))
	for _, v := range vv {
		k, ok := enumKey(strings.TrimSpace(v), allowed)
		if !ok {
			return fmt.Errorf("%s must hold only %s; got %q", key, strings.Join(allowed, ", "), v)
		}
		if !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	*dst = out
	return nil
}

func dpiaLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectDpia(projectID)}
}

// --- knowledge register ---

type knowledgeRegisterDetail struct {
	src                 toolkit.Resource
	KnowledgeRegisterID string                                    `json:"knowledgeRegisterID"`
	ProjectID           string                                    `json:"projectID"`
	Name                string                                    `json:"name"`
	Status              string                                    `json:"status"`
	IntendedUse         string                                    `json:"intendedUse,omitempty"`
	KnowledgeBaseID     string                                    `json:"knowledgeBaseID,omitempty"`
	OwnerID             string                                    `json:"ownerID,omitempty"`
	ModuleIDs           []string                                  `json:"moduleIDs"`
	DocTypes            string                                    `json:"docTypes,omitempty"`
	ThirdParty          string                                    `json:"thirdParty,omitempty"`
	ThirdPartyCategory  string                                    `json:"thirdPartyCategory,omitempty"`
	Provenance          string                                    `json:"provenance,omitempty"`
	CreatedOn           *time.Time                                `json:"createdOn,omitempty"`
	UpdatedOn           *time.Time                                `json:"updatedOn,omitempty"`
	ImportDates         []string                                  `json:"importDates"`
	Country             string                                    `json:"country,omitempty"`
	BusinessUnit        string                                    `json:"businessUnit,omitempty"`
	LegalDomain         string                                    `json:"legalDomain,omitempty"`
	Languages           []string                                  `json:"languages"`
	Notes               string                                    `json:"notes,omitempty"`
	Reviews             []sysTypes.ProjectKnowledgeRegisterReview `json:"reviews"`
	CreatedAt           time.Time                                 `json:"createdAt"`
	UpdatedAt           *time.Time                                `json:"updatedAt,omitempty"`
}

func newKnowledgeRegisterDetail(k *sysTypes.ProjectKnowledgeRegister) knowledgeRegisterDetail {
	return knowledgeRegisterDetail{
		src:                 k,
		KnowledgeRegisterID: idStr(k.ID),
		ProjectID:           idStr(k.ProjectID),
		Name:                k.Name,
		Status:              k.Status,
		IntendedUse:         k.IntendedUse,
		KnowledgeBaseID:     optIDStr(k.KnowledgeBaseID),
		OwnerID:             optIDStr(k.OwnerID),
		ModuleIDs:           nonNil(k.Meta.ModuleIDs),
		DocTypes:            k.Meta.DocTypes,
		ThirdParty:          k.Meta.ThirdParty,
		ThirdPartyCategory:  k.Meta.ThirdPartyCategory,
		Provenance:          k.Meta.Provenance,
		CreatedOn:           k.Meta.CreatedOn,
		UpdatedOn:           k.Meta.UpdatedOn,
		ImportDates:         nonNil(k.Meta.ImportDates),
		Country:             k.Meta.Country,
		BusinessUnit:        k.Meta.BusinessUnit,
		LegalDomain:         k.Meta.LegalDomain,
		Languages:           nonNil(k.Meta.Languages),
		Notes:               k.Meta.Notes,
		Reviews:             nonNil(k.Meta.Reviews),
		CreatedAt:           k.CreatedAt,
		UpdatedAt:           k.UpdatedAt,
	}
}

type knowledgeRegisterItem struct {
	src                 toolkit.Resource
	KnowledgeRegisterID string `json:"knowledgeRegisterID"`
	Name                string `json:"name"`
	Status              string `json:"status"`
	IntendedUse         string `json:"intendedUse,omitempty"`
	KnowledgeBaseID     string `json:"knowledgeBaseID,omitempty"`
	OwnerID             string `json:"ownerID,omitempty"`
	Modules             int    `json:"modules"`
	Reviews             int    `json:"reviews"`
}

func (h *projectHandler) knowledgeRegisterLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "knowledgeRegisterID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		k, err := knowledgeRegisterInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(newKnowledgeRegisterDetail(k), knowledgeRegisterLinks(projectID))
	}

	f := sysTypes.ProjectKnowledgeRegisterFilter{
		ProjectID:   projectID,
		Status:      strings.TrimSpace(toolkit.Str(args, "status")),
		IntendedUse: strings.TrimSpace(toolkit.Str(args, "intendedUse")),
		Query:       toolkit.Str(args, "query"),
	}
	if f.OwnerID, err = toolkit.ID(args, "ownerID"); err != nil {
		return nil, err
	}
	if f.KnowledgeBaseID, err = toolkit.ID(args, "knowledgeBaseID"); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := knowledgeRegisterService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("knowledge register list", err)
	}

	items := make([]knowledgeRegisterItem, 0, len(set))
	for _, k := range set {
		items = append(items, knowledgeRegisterItem{
			src:                 k,
			KnowledgeRegisterID: idStr(k.ID),
			Name:                k.Name,
			Status:              k.Status,
			IntendedUse:         k.IntendedUse,
			KnowledgeBaseID:     optIDStr(k.KnowledgeBaseID),
			OwnerID:             optIDStr(k.OwnerID),
			Modules:             len(k.Meta.ModuleIDs),
			Reviews:             len(k.Meta.Reviews),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"knowledgeRegister": items,
		"nextPageCursor":    out.NextPage,
	}, knowledgeRegisterLinks(projectID))
}

func (h *projectHandler) knowledgeRegisterCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "name"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	k := &sysTypes.ProjectKnowledgeRegister{ProjectID: projectID, Status: "draft"}
	if err = applyKnowledgeRegisterArgs(k, args); err != nil {
		return nil, err
	}

	if k, err = knowledgeRegisterService().Create(ctx, k); err != nil {
		return nil, toolkit.Errf("knowledge register creation", err)
	}
	return toolkit.JSONResultWith(newKnowledgeRegisterDetail(k), knowledgeRegisterLinks(projectID))
}

func (h *projectHandler) knowledgeRegisterUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "knowledgeRegisterID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	k, err := knowledgeRegisterInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	k = k.Clone()
	if err = applyKnowledgeRegisterArgs(k, args); err != nil {
		return nil, err
	}

	if k.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if k, err = knowledgeRegisterService().Update(ctx, k); err != nil {
		return nil, toolkit.Errf("knowledge register update", err)
	}
	return toolkit.JSONResultWith(newKnowledgeRegisterDetail(k), knowledgeRegisterLinks(projectID))
}

func (h *projectHandler) knowledgeRegisterDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "knowledgeRegisterID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	k, err := knowledgeRegisterInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = knowledgeRegisterService().DeleteByID(ctx, k.ID); err != nil {
		return nil, toolkit.Errf("knowledge register delete", err)
	}
	return toolkit.Done("knowledge register entry %d (%q) deleted from project %d", k.ID, k.Name, projectID), nil
}

func knowledgeRegisterInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectKnowledgeRegister, error) {
	k, err := knowledgeRegisterService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("knowledge register entry", id, projectID, "knowledge register lookup", err)
	}
	return k, liveInProject("knowledge register entry", id, k.ProjectID, projectID, k.DeletedAt)
}

func applyKnowledgeRegisterArgs(k *sysTypes.ProjectKnowledgeRegister, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &k.Meta.Icon, &k.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "name", &k.Name); err != nil {
		return
	}
	if err = setEnum(args, "status", knowledgeRegisterStatuses, false, &k.Status); err != nil {
		return
	}
	if err = setEnum(args, "intendedUse", knowledgeRegisterUses, true, &k.IntendedUse); err != nil {
		return
	}
	if err = setID(args, "knowledgeBaseID", &k.KnowledgeBaseID); err != nil {
		return
	}
	if err = setID(args, "ownerID", &k.OwnerID); err != nil {
		return
	}
	if err = setList(args, "moduleIDs", &k.Meta.ModuleIDs); err != nil {
		return
	}
	setText(args, "docTypes", &k.Meta.DocTypes)
	if err = setEnum(args, "thirdParty", knowledgeRegisterAnswers, true, &k.Meta.ThirdParty); err != nil {
		return
	}
	if err = setEnum(args, "thirdPartyCategory", knowledgeRegisterCategories, true, &k.Meta.ThirdPartyCategory); err != nil {
		return
	}
	setText(args, "provenance", &k.Meta.Provenance)
	if err = setTime(args, "createdOn", &k.Meta.CreatedOn); err != nil {
		return
	}
	if err = setTime(args, "updatedOn", &k.Meta.UpdatedOn); err != nil {
		return
	}
	if err = setList(args, "importDates", &k.Meta.ImportDates); err != nil {
		return
	}
	setText(args, "country", &k.Meta.Country)
	setText(args, "businessUnit", &k.Meta.BusinessUnit)
	setText(args, "legalDomain", &k.Meta.LegalDomain)
	if err = setList(args, "languages", &k.Meta.Languages); err != nil {
		return
	}
	setText(args, "notes", &k.Meta.Notes)
	return setKnowledgeReviews(args, &k.Meta.Reviews)
}

// setKnowledgeReviews replaces the reviews list, reading each review's type,
// frequency and status by key or label and refusing a value no key names.
func setKnowledgeReviews(args map[string]any, dst *[]sysTypes.ProjectKnowledgeRegisterReview) error {
	var out []sysTypes.ProjectKnowledgeRegisterReview
	present, err := decodeJSONArg(args, "reviews", "a JSON array", &out)
	if err != nil || !present {
		return err
	}
	for i := range out {
		for _, v := range []struct {
			field *string
			keys  []string
			name  string
		}{
			{&out[i].Type, knowledgeReviewTypes, "type"},
			{&out[i].Frequency, knowledgeReviewFrequencies, "frequency"},
			{&out[i].Status, knowledgeReviewStatuses, "status"},
		} {
			if *v.field == "" {
				continue
			}
			k, ok := enumKey(*v.field, v.keys)
			if !ok {
				return fmt.Errorf("reviews[%d].%s %q is not one of %s", i, v.name, *v.field, strings.Join(v.keys, ", "))
			}
			*v.field = k
		}
	}
	*dst = out
	return nil
}

func knowledgeRegisterLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectKnowledgeBases(projectID)}
}

// --- runtime enforcement ---

type runtimeEnforcementDetail struct {
	src                  toolkit.Resource
	RuntimeEnforcementID string     `json:"runtimeEnforcementID"`
	ProjectID            string     `json:"projectID"`
	Title                string     `json:"title"`
	Status               string     `json:"status"`
	Stage                string     `json:"stage"`
	Kind                 string     `json:"kind"`
	Action               string     `json:"action"`
	Matching             string     `json:"matching"`
	AiSystemID           string     `json:"aiSystemID,omitempty"`
	AgentID              string     `json:"agentID,omitempty"`
	ChatbotID            string     `json:"chatbotID,omitempty"`
	RiskScenarioID       string     `json:"riskScenarioID,omitempty"`
	OwnerID              string     `json:"ownerID,omitempty"`
	Terms                []string   `json:"terms"`
	Patterns             []string   `json:"patterns"`
	Detectors            []string   `json:"detectors"`
	ClassifierProviderID string     `json:"classifierProviderID,omitempty"`
	ClassifierCategories []string   `json:"classifierCategories"`
	Message              string     `json:"message,omitempty"`
	RevealTerm           bool       `json:"revealTerm"`
	Notes                string     `json:"notes,omitempty"`
	Fires                int        `json:"fires"`
	Attention            []string   `json:"attention,omitempty"`
	CreatedAt            time.Time  `json:"createdAt"`
	UpdatedAt            *time.Time `json:"updatedAt,omitempty"`
}

type runtimeEnforcementItem struct {
	src                  toolkit.Resource
	RuntimeEnforcementID string `json:"runtimeEnforcementID"`
	Title                string `json:"title"`
	Status               string `json:"status"`
	Stage                string `json:"stage"`
	Kind                 string `json:"kind"`
	Action               string `json:"action"`
	AiSystemID           string `json:"aiSystemID,omitempty"`
	AgentID              string `json:"agentID,omitempty"`
	ChatbotID            string `json:"chatbotID,omitempty"`
	RiskScenarioID       string `json:"riskScenarioID,omitempty"`
	Terms                int    `json:"terms"`
	Fires                int    `json:"fires"`
}

// runtimeEnforcementTarget splits the checked resource into the agent or
// chatbot ID it names.
func runtimeEnforcementTarget(ref string) (agentID, chatbotID string) {
	kind, id, _ := strings.Cut(ref, "/")
	switch kind {
	case resourceref.KindAgent:
		return id, ""
	case resourceref.KindChatbot:
		return "", id
	}
	return "", ""
}

func newRuntimeEnforcementDetail(r *sysTypes.ProjectRuntimeEnforcement, fires int) runtimeEnforcementDetail {
	agentID, chatbotID := runtimeEnforcementTarget(r.ResourceRef)
	return runtimeEnforcementDetail{
		src:                  r,
		RuntimeEnforcementID: idStr(r.ID),
		ProjectID:            idStr(r.ProjectID),
		Title:                r.Title,
		Status:               r.Status,
		Stage:                r.Stage,
		Kind:                 r.Kind,
		Action:               r.Action,
		Matching:             r.Matching,
		AiSystemID:           optIDStr(r.AiSystemID),
		AgentID:              agentID,
		ChatbotID:            chatbotID,
		RiskScenarioID:       optIDStr(r.RiskScenarioID),
		OwnerID:              optIDStr(r.OwnerID),
		Terms:                nonNil(r.Meta.Terms),
		Patterns:             nonNil(r.Meta.Patterns),
		Detectors:            nonNil(r.Meta.Detectors),
		ClassifierProviderID: optIDStr(r.Meta.ClassifierProviderID),
		ClassifierCategories: nonNil(r.Meta.ClassifierCategories),
		Message:              r.Meta.Message,
		RevealTerm:           r.Meta.RevealTerm,
		Notes:                r.Meta.Notes,
		Fires:                fires,
		Attention:            runtimeEnforcementAttention(r),
		CreatedAt:            r.CreatedAt,
		UpdatedAt:            r.UpdatedAt,
	}
}

// runtimeEnforcementAttention is what keeps an enforcement from checking
// anything.
func runtimeEnforcementAttention(r *sysTypes.ProjectRuntimeEnforcement) (out []string) {
	if r.ResourceRef == "" {
		out = append(out, "It names no agent or chatbot, so it checks nothing: send agentID or chatbotID, one of its AI system's entries.")
	}
	switch r.Kind {
	case sysTypes.RuntimeEnforcementKindRegex:
		if len(r.Meta.Patterns) == 0 {
			out = append(out, "Its patterns are empty, so nothing matches: send the regular expressions it checks for.")
		}
	case sysTypes.RuntimeEnforcementKindPII:
		if len(r.Meta.Detectors) == 0 {
			out = append(out, "It runs no detector, so nothing matches: send detectors (email, phone, iban, card).")
		}
	case sysTypes.RuntimeEnforcementKindClassifier:
		if r.Meta.ClassifierProviderID == 0 {
			out = append(out, "It names no classifier: send classifierProviderID, an LLM provider set up as a Llama Guard.")
		}
	default:
		if len(r.Meta.Terms) == 0 {
			out = append(out, "Its terms are empty, so nothing matches: send the keywords or phrases it checks for.")
		}
	}
	if r.Status != sysTypes.RuntimeEnforcementActive {
		out = append(out, fmt.Sprintf("It is %s: it checks only once it is active.", r.Status))
	}
	return
}

func runtimeEnforcementFires(ctx context.Context, projectID uint64) map[uint64]int {
	fires, _ := runtimeEnforcementService().Fires(ctx, projectID)
	return fires
}

func (h *projectHandler) runtimeEnforcementLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "runtimeEnforcementID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		r, err := runtimeEnforcementInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(newRuntimeEnforcementDetail(r, runtimeEnforcementFires(ctx, projectID)[r.ID]), runtimeEnforcementLinks(projectID))
	}

	f := sysTypes.ProjectRuntimeEnforcementFilter{
		ProjectID: projectID,
		Status:    strings.TrimSpace(toolkit.Str(args, "status")),
		Query:     toolkit.Str(args, "query"),
	}
	if f.AiSystemID, err = toolkit.ID(args, "aiSystemID"); err != nil {
		return nil, err
	}
	if f.RiskScenarioID, err = toolkit.ID(args, "riskScenarioID"); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := runtimeEnforcementService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("runtime enforcement list", err)
	}

	fires := runtimeEnforcementFires(ctx, projectID)
	items := make([]runtimeEnforcementItem, 0, len(set))
	for _, r := range set {
		agentID, chatbotID := runtimeEnforcementTarget(r.ResourceRef)
		items = append(items, runtimeEnforcementItem{
			src:                  r,
			RuntimeEnforcementID: idStr(r.ID),
			Title:                r.Title,
			Status:               r.Status,
			Stage:                r.Stage,
			Kind:                 r.Kind,
			Action:               r.Action,
			AiSystemID:           optIDStr(r.AiSystemID),
			AgentID:              agentID,
			ChatbotID:            chatbotID,
			RiskScenarioID:       optIDStr(r.RiskScenarioID),
			Terms:                len(r.Meta.Terms),
			Fires:                fires[r.ID],
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"runtimeEnforcements": items,
		"nextPageCursor":      out.NextPage,
	}, runtimeEnforcementLinks(projectID))
}

func (h *projectHandler) runtimeEnforcementCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "title"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	r := &sysTypes.ProjectRuntimeEnforcement{ProjectID: projectID, Status: "draft", Stage: "output", Kind: "terms", Action: "block", Matching: "stem"}
	if err = applyRuntimeEnforcementArgs(r, args); err != nil {
		return nil, err
	}

	if r, err = runtimeEnforcementService().Create(ctx, r); err != nil {
		return nil, toolkit.Errf("runtime enforcement creation", err)
	}
	return toolkit.JSONResultWith(newRuntimeEnforcementDetail(r, 0), runtimeEnforcementLinks(projectID))
}

func (h *projectHandler) runtimeEnforcementUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "runtimeEnforcementID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	r, err := runtimeEnforcementInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	r = r.Clone()
	if err = applyRuntimeEnforcementArgs(r, args); err != nil {
		return nil, err
	}

	if r.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if r, err = runtimeEnforcementService().Update(ctx, r); err != nil {
		return nil, toolkit.Errf("runtime enforcement update", err)
	}
	return toolkit.JSONResultWith(newRuntimeEnforcementDetail(r, runtimeEnforcementFires(ctx, projectID)[r.ID]), runtimeEnforcementLinks(projectID))
}

func (h *projectHandler) runtimeEnforcementDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "runtimeEnforcementID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	r, err := runtimeEnforcementInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = runtimeEnforcementService().DeleteByID(ctx, r.ID); err != nil {
		return nil, toolkit.Errf("runtime enforcement delete", err)
	}
	return toolkit.Done("runtime enforcement %d (%q) deleted from project %d", r.ID, r.Title, projectID), nil
}

func runtimeEnforcementInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectRuntimeEnforcement, error) {
	r, err := runtimeEnforcementService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("runtime enforcement", id, projectID, "runtime enforcement lookup", err)
	}
	return r, liveInProject("runtime enforcement", id, r.ProjectID, projectID, r.DeletedAt)
}

func applyRuntimeEnforcementArgs(r *sysTypes.ProjectRuntimeEnforcement, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &r.Meta.Icon, &r.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "title", &r.Title); err != nil {
		return
	}
	if err = setEnum(args, "status", runtimeEnforcementStatuses, false, &r.Status); err != nil {
		return
	}
	if err = setEnum(args, "stage", runtimeEnforcementStages, false, &r.Stage); err != nil {
		return
	}
	if err = setEnum(args, "kind", runtimeEnforcementKinds, false, &r.Kind); err != nil {
		return
	}
	if err = setEnum(args, "action", runtimeEnforcementActions, false, &r.Action); err != nil {
		return
	}
	if err = setEnum(args, "matching", runtimeEnforcementMatchings, false, &r.Matching); err != nil {
		return
	}
	if err = setID(args, "aiSystemID", &r.AiSystemID); err != nil {
		return
	}
	if err = setID(args, "riskScenarioID", &r.RiskScenarioID); err != nil {
		return
	}
	if err = setID(args, "ownerID", &r.OwnerID); err != nil {
		return
	}

	for key, kind := range map[string]string{"agentID": resourceref.KindAgent, "chatbotID": resourceref.KindChatbot} {
		v, present := toolkit.OptStr(args, key)
		if !present {
			continue
		}
		if v = strings.TrimSpace(v); v == "" {
			r.ResourceRef = ""
			continue
		}
		id, perr := strconv.ParseUint(v, 10, 64)
		if perr != nil || id == 0 {
			return fmt.Errorf("%s must be an ID as a string, got %q", key, v)
		}
		r.ResourceRef = kind + "/" + v
	}
	if r.AiSystemID == 0 {
		r.ResourceRef = ""
	}

	if err = setNameList(args, "terms", &r.Meta.Terms); err != nil {
		return
	}
	if err = setList(args, "patterns", &r.Meta.Patterns); err != nil {
		return
	}
	if err = setList(args, "detectors", &r.Meta.Detectors); err != nil {
		return
	}
	if err = setID(args, "classifierProviderID", &r.Meta.ClassifierProviderID); err != nil {
		return
	}
	if err = setList(args, "classifierCategories", &r.Meta.ClassifierCategories); err != nil {
		return
	}
	setText(args, "message", &r.Meta.Message)
	if v, present := toolkit.OptBool(args, "revealTerm"); present {
		r.Meta.RevealTerm = v
	}
	setText(args, "notes", &r.Meta.Notes)
	return nil
}

func runtimeEnforcementLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectRuntimeEnforcement(projectID)}
}

// --- risk scenarios ---

type riskScenarioDetail struct {
	src                    toolkit.Resource
	RiskScenarioID         string     `json:"riskScenarioID"`
	ProjectID              string     `json:"projectID"`
	Title                  string     `json:"title"`
	Framework              string     `json:"framework"`
	Kind                   string     `json:"kind"`
	Severity               string     `json:"severity,omitempty"`
	AiSystemIDs            id.Uint64s `json:"aiSystemIDs"`
	Description            string     `json:"description,omitempty"`
	TriggerTypes           []string   `json:"triggerTypes"`
	TriggerDescription     string     `json:"triggerDescription,omitempty"`
	ImpactedParties        []string   `json:"impactedParties"`
	VulnerableGroups       []string   `json:"vulnerableGroups"`
	VulnerableGroupsNotes  string     `json:"vulnerableGroupsNotes,omitempty"`
	Rights                 []string   `json:"rights"`
	HarmVectors            []string   `json:"harmVectors"`
	HarmVectorsDescription string     `json:"harmVectorsDescription,omitempty"`
	CreatedAt              time.Time  `json:"createdAt"`
	UpdatedAt              *time.Time `json:"updatedAt,omitempty"`
}

func newRiskScenarioDetail(s *sysTypes.ProjectFriaScenario) riskScenarioDetail {
	return riskScenarioDetail{
		src:                    s,
		RiskScenarioID:         idStr(s.ID),
		ProjectID:              idStr(s.ProjectID),
		Title:                  s.Title,
		Framework:              scenarioFramework(s),
		Kind:                   scenarioKind(s),
		Severity:               s.Severity,
		AiSystemIDs:            scenarioSystems(s),
		Description:            s.Meta.Description,
		TriggerTypes:           nonNil(s.Meta.TriggerTypes),
		TriggerDescription:     s.Meta.TriggerDescription,
		ImpactedParties:        nonNil(s.Meta.ImpactedParties),
		VulnerableGroups:       nonNil(s.Meta.VulnerableGroups),
		VulnerableGroupsNotes:  s.Meta.VulnerableGroupsNotes,
		Rights:                 nonNil(s.Meta.Rights),
		HarmVectors:            nonNil(s.Meta.HarmVectors),
		HarmVectorsDescription: s.Meta.HarmVectorsDescription,
		CreatedAt:              s.CreatedAt,
		UpdatedAt:              s.UpdatedAt,
	}
}

// scenarioFramework and scenarioKind read the stored value, showing an unset
// one as the default a scenario falls back to.
func scenarioFramework(s *sysTypes.ProjectFriaScenario) string {
	if s.Meta.Framework == "" {
		return sysTypes.ProjectRiskFrameworkRights
	}
	return s.Meta.Framework
}

func scenarioKind(s *sysTypes.ProjectFriaScenario) string {
	if s.Meta.Kind == "" {
		return "harm"
	}
	return s.Meta.Kind
}

type riskScenarioItem struct {
	src            toolkit.Resource
	RiskScenarioID string     `json:"riskScenarioID"`
	Title          string     `json:"title"`
	Framework      string     `json:"framework"`
	Kind           string     `json:"kind"`
	Severity       string     `json:"severity,omitempty"`
	AiSystemIDs    id.Uint64s `json:"aiSystemIDs"`
}

// scenarioSystems are the AI systems a scenario is linked to, [] for none,
// which means every system.
func scenarioSystems(s *sysTypes.ProjectFriaScenario) id.Uint64s {
	if s.Meta.AiSystemIDs == nil {
		return id.Uint64s{}
	}
	return s.Meta.AiSystemIDs
}

func (h *projectHandler) riskScenarioLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "riskScenarioID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		s, err := riskScenarioInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(newRiskScenarioDetail(s), riskLinks(projectID))
	}

	f := sysTypes.ProjectFriaScenarioFilter{
		ProjectID: projectID,
		Severity:  strings.TrimSpace(toolkit.Str(args, "severity")),
		Query:     toolkit.Str(args, "query"),
	}
	if f.AiSystemID, err = toolkit.ID(args, "aiSystemID"); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := riskScenarioService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("risk scenario list", err)
	}

	items := make([]riskScenarioItem, 0, len(set))
	for _, s := range set.LinkedTo(f.AiSystemID) {
		items = append(items, riskScenarioItem{
			src:            s,
			RiskScenarioID: idStr(s.ID),
			Title:          s.Title,
			Framework:      scenarioFramework(s),
			Kind:           scenarioKind(s),
			Severity:       s.Severity,
			AiSystemIDs:    scenarioSystems(s),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"riskScenarios":  items,
		"nextPageCursor": out.NextPage,
	}, riskLinks(projectID))
}

func (h *projectHandler) riskScenarioCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "title"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	s := &sysTypes.ProjectFriaScenario{
		ProjectID: projectID,
		Meta: sysTypes.ProjectFriaScenarioMeta{
			Framework: sysTypes.ProjectRiskFrameworkRights,
			Kind:      "harm",
		},
	}
	if err = applyRiskScenarioArgs(s, args); err != nil {
		return nil, err
	}
	if err = checkScenarioOptions(ctx, projectID, s, args, true); err != nil {
		return nil, err
	}

	if s, err = riskScenarioService().Create(ctx, s); err != nil {
		return nil, toolkit.Errf("risk scenario creation", err)
	}
	return toolkit.JSONResultWith(newRiskScenarioDetail(s), riskLinks(projectID))
}

func (h *projectHandler) riskScenarioUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "riskScenarioID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	s, err := riskScenarioInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	s = s.Clone()
	if err = applyRiskScenarioArgs(s, args); err != nil {
		return nil, err
	}
	if err = checkScenarioOptions(ctx, projectID, s, args, false); err != nil {
		return nil, err
	}

	if s.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if s, err = riskScenarioService().Update(ctx, s); err != nil {
		return nil, toolkit.Errf("risk scenario update", err)
	}
	return toolkit.JSONResultWith(newRiskScenarioDetail(s), riskLinks(projectID))
}

func (h *projectHandler) riskScenarioDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "riskScenarioID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	s, err := riskScenarioInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = riskScenarioService().DeleteByID(ctx, s.ID); err != nil {
		return nil, toolkit.Errf("risk scenario delete", err)
	}
	return toolkit.Done("risk scenario %d (%q) deleted from project %d", s.ID, s.Title, projectID), nil
}

func riskScenarioInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectFriaScenario, error) {
	s, err := riskScenarioService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("risk scenario", id, projectID, "risk scenario lookup", err)
	}
	return s, sameProject("risk scenario", id, s.ProjectID, projectID)
}

func applyRiskScenarioArgs(s *sysTypes.ProjectFriaScenario, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &s.Meta.Icon, &s.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "title", &s.Title); err != nil {
		return
	}
	if v, ok := toolkit.OptStr(args, "framework"); ok {
		if v = strings.TrimSpace(v); v == "" {
			return fmt.Errorf("framework cannot be empty; send \"rights\" for the built-in framework, or omit it to leave it unchanged")
		}
		s.Meta.Framework = v
	}
	if err = setEnum(args, "kind", riskScenarioKinds, false, &s.Meta.Kind); err != nil {
		return
	}
	if err = setEnum(args, "severity", riskSeverities, true, &s.Severity); err != nil {
		return
	}
	if err = setIDList(args, "aiSystemIDs", &s.Meta.AiSystemIDs); err != nil {
		return
	}
	setText(args, "description", &s.Meta.Description)
	if err = setList(args, "triggerTypes", &s.Meta.TriggerTypes); err != nil {
		return
	}
	setText(args, "triggerDescription", &s.Meta.TriggerDescription)
	if err = setList(args, "impactedParties", &s.Meta.ImpactedParties); err != nil {
		return
	}
	if err = setList(args, "vulnerableGroups", &s.Meta.VulnerableGroups); err != nil {
		return
	}
	setText(args, "vulnerableGroupsNotes", &s.Meta.VulnerableGroupsNotes)
	if err = setList(args, "rights", &s.Meta.Rights); err != nil {
		return
	}
	if err = setList(args, "harmVectors", &s.Meta.HarmVectors); err != nil {
		return
	}
	setText(args, "harmVectorsDescription", &s.Meta.HarmVectorsDescription)
	return nil
}

// scenarioOptionFields are the scenario lists that hold framework options,
// each with the framework list it picks from for a harm and for a benefit.
var scenarioOptionFields = []struct{ field, harm, benefit string }{
	{"triggerTypes", "triggersHarm", "triggersBenefit"},
	{"impactedParties", "parties", "parties"},
	{"vulnerableGroups", "groups", "groups"},
	{"rights", "values", "values"},
	{"harmVectors", "vectorsHarm", "vectorsBenefit"},
}

// checkScenarioOptions refuses a scenario list holding a value that is not an
// option key of the scenario's framework. It checks the lists sent, and every
// list a change of framework or kind reinterprets; a stored list the call
// leaves alone is not re-judged.
func checkScenarioOptions(ctx context.Context, projectID uint64, s *sysTypes.ProjectFriaScenario, args map[string]any, all bool) error {
	kindSent := args["kind"] != nil
	all = all || args["framework"] != nil

	var fw *riskFrameworkDetail
	if args["framework"] != nil {
		var err error
		if fw, err = scenarioFrameworkOptions(ctx, projectID, scenarioFramework(s)); err != nil {
			return err
		}
	}
	for _, f := range scenarioOptionFields {
		sent := args[f.field] != nil
		kindBound := f.harm != f.benefit
		values := scenarioOptionList(s, f.field)
		if len(values) == 0 || !(all || sent || (kindSent && kindBound)) {
			continue
		}

		if fw == nil {
			var err error
			if fw, err = scenarioFrameworkOptions(ctx, projectID, scenarioFramework(s)); err != nil {
				return err
			}
		}

		source := f.harm
		if scenarioKind(s) == "benefit" {
			source = f.benefit
		}
		keys := fw.optionKeys(source)

		var unknown []string
		for i, v := range values {
			if k, ok := keys[optionSlug(v)]; ok {
				values[i] = k
				continue
			}
			unknown = append(unknown, strconv.Quote(v))
		}
		if len(unknown) > 0 {
			return fmt.Errorf("%s holds %s, not an option key of the %q framework's %s; call "+
				"system_project_risk_framework_lookup with %s and send each chosen option's key",
				f.field, strings.Join(unknown, ", "), fw.Handle, source, fw.lookupArg())
		}
	}
	return nil
}

func scenarioOptionList(s *sysTypes.ProjectFriaScenario, field string) []string {
	switch field {
	case "triggerTypes":
		return s.Meta.TriggerTypes
	case "impactedParties":
		return s.Meta.ImpactedParties
	case "vulnerableGroups":
		return s.Meta.VulnerableGroups
	case "rights":
		return s.Meta.Rights
	case "harmVectors":
		return s.Meta.HarmVectors
	}
	return nil
}

// scenarioFrameworkOptions resolves the framework a scenario names: the
// built-in one, or the project's custom framework with that handle.
func scenarioFrameworkOptions(ctx context.Context, projectID uint64, handle string) (*riskFrameworkDetail, error) {
	if strings.EqualFold(handle, sysTypes.ProjectRiskFrameworkRights) {
		d := rightsFrameworkDetail()
		return &d, nil
	}

	set, _, err := riskFrameworkService().Search(ctx, sysTypes.ProjectRiskFrameworkFilter{ProjectID: projectID, Handle: handle})
	if err != nil {
		return nil, toolkit.Errf("risk framework lookup", err)
	}
	for _, fw := range set {
		if fw.ProjectID == projectID && strings.EqualFold(fw.Handle, handle) {
			d := newRiskFrameworkDetail(fw)
			return &d, nil
		}
	}
	return nil, fmt.Errorf("framework %q is not a framework of project %d; call system_project_risk_framework_lookup "+
		"for each one's options. framework takes a handle: %s",
		handle, projectID, strings.Join(frameworkHandles(ctx, projectID), ", "))
}

// frameworkHandles lists the handles a scenario's framework may take in the
// project, each with its name.
func frameworkHandles(ctx context.Context, projectID uint64) []string {
	out := []string{`"rights" (the built-in fundamental-rights framework)`}
	set, _, err := riskFrameworkService().Search(ctx, sysTypes.ProjectRiskFrameworkFilter{
		ProjectID: projectID, Paging: filter.Paging{Limit: statusScanLimit},
	})
	if err != nil {
		return append(out, "and the project's own, which system_project_risk_framework_lookup lists")
	}
	for _, fw := range set {
		out = append(out, fmt.Sprintf("%q (%s)", fw.Handle, fw.Name))
	}
	return out
}

// optionKeys is the set of keys a scenario may store from one of the
// framework's option lists, named as the lookup tool names it.
// optionKeys maps each option of a source list to its key, by the key and by
// the label, both slugged, so a caller may name an option either way.
func (d *riskFrameworkDetail) optionKeys(source string) map[string]string {
	keys := map[string]string{}
	put := func(key, label string) {
		keys[optionSlug(key)] = key
		keys[optionSlug(label)] = key
	}
	add := func(oo []riskFrameworkOptionOut) {
		for _, o := range oo {
			put(o.Key, o.Label)
		}
	}
	switch source {
	case "values":
		for _, v := range d.Values {
			put(v.Key, v.Label)
		}
	case "groups":
		for _, g := range d.Groups {
			put(g.Key, g.Label)
		}
	case "parties":
		add(d.Parties)
	case "triggersHarm":
		add(d.TriggersHarm)
	case "vectorsHarm":
		add(d.VectorsHarm)
	case "triggersBenefit":
		add(d.TriggersBenefit)
	case "vectorsBenefit":
		add(d.VectorsBenefit)
	}
	return keys
}

// optionSlug compares option names loosely: case, spacing and punctuation aside.
func optionSlug(v string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(v), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), "")
}

// lookupArg is how system_project_risk_framework_lookup fetches this
// framework in full.
func (d *riskFrameworkDetail) lookupArg() string {
	if d.BuiltIn {
		return fmt.Sprintf("handle %q", d.Handle)
	}
	return fmt.Sprintf("riskFrameworkID %q", d.RiskFrameworkID)
}

func riskLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectRiskScenarios(projectID)}
}

// --- risk frameworks ---

// riskFrameworkDetail is one framework as the tools return it. Every option a
// scenario can pick carries the key the scenario stores: a taxonomy key under
// the built-in framework, the option's label under a custom one.
type riskFrameworkDetail struct {
	src             toolkit.Resource
	RiskFrameworkID string                   `json:"riskFrameworkID,omitempty"`
	ProjectID       string                   `json:"projectID,omitempty"`
	Handle          string                   `json:"handle"`
	Name            string                   `json:"name"`
	BuiltIn         bool                     `json:"builtIn,omitempty"`
	Short           string                   `json:"short,omitempty"`
	Subtitle        string                   `json:"subtitle,omitempty"`
	Chapters        []string                 `json:"chapters"`
	Values          []riskFrameworkValueOut  `json:"values"`
	Parties         []riskFrameworkOptionOut `json:"parties"`
	Groups          []riskFrameworkGroupOut  `json:"groups"`
	TriggersHarm    []riskFrameworkOptionOut `json:"triggersHarm"`
	VectorsHarm     []riskFrameworkOptionOut `json:"vectorsHarm"`
	TriggersBenefit []riskFrameworkOptionOut `json:"triggersBenefit"`
	VectorsBenefit  []riskFrameworkOptionOut `json:"vectorsBenefit"`
	FramingHarm     string                   `json:"framingHarm,omitempty"`
	FramingBenefit  string                   `json:"framingBenefit,omitempty"`
	Labels          map[string]string        `json:"labels,omitempty"`
	CreatedAt       *time.Time               `json:"createdAt,omitempty"`
	UpdatedAt       *time.Time               `json:"updatedAt,omitempty"`
}

type (
	riskFrameworkValueOut struct {
		Key     string `json:"key"`
		Chapter string `json:"chapter,omitempty"`
		Label   string `json:"label"`
		Ref     string `json:"ref,omitempty"`
	}

	riskFrameworkGroupOut struct {
		Key   string `json:"key"`
		Label string `json:"label"`
		Note  string `json:"note,omitempty"`
	}

	riskFrameworkOptionOut struct {
		Key   string `json:"key"`
		Label string `json:"label"`
		Blurb string `json:"blurb,omitempty"`
	}
)

func newRiskFrameworkDetail(fw *sysTypes.ProjectRiskFramework) riskFrameworkDetail {
	d := riskFrameworkDetail{
		src:             fw,
		RiskFrameworkID: idStr(fw.ID),
		ProjectID:       idStr(fw.ProjectID),
		Handle:          fw.Handle,
		Name:            fw.Name,
		Short:           fw.Meta.Short,
		Subtitle:        fw.Meta.Subtitle,
		Chapters:        nonNil(fw.Meta.Chapters),
		Values:          make([]riskFrameworkValueOut, 0, len(fw.Meta.Values)),
		Parties:         make([]riskFrameworkOptionOut, 0, len(fw.Meta.Parties)),
		Groups:          make([]riskFrameworkGroupOut, 0, len(fw.Meta.Groups)),
		TriggersHarm:    customOptions(fw.Meta.TriggersHarm),
		VectorsHarm:     customOptions(fw.Meta.VectorsHarm),
		TriggersBenefit: customOptions(fw.Meta.TriggersBenefit),
		VectorsBenefit:  customOptions(fw.Meta.VectorsBenefit),
		FramingHarm:     fw.Meta.FramingHarm,
		FramingBenefit:  fw.Meta.FramingBenefit,
		Labels:          fw.Meta.Labels,
		CreatedAt:       &fw.CreatedAt,
		UpdatedAt:       fw.UpdatedAt,
	}
	for _, v := range fw.Meta.Values {
		d.Values = append(d.Values, riskFrameworkValueOut{Key: v.Label, Chapter: v.Chapter, Label: v.Label, Ref: v.Ref})
	}
	for _, p := range fw.Meta.Parties {
		d.Parties = append(d.Parties, riskFrameworkOptionOut{Key: p, Label: p})
	}
	for _, g := range fw.Meta.Groups {
		d.Groups = append(d.Groups, riskFrameworkGroupOut{Key: g.Label, Label: g.Label, Note: g.Note})
	}
	return d
}

func customOptions(oo []sysTypes.ProjectRiskFrameworkOption) []riskFrameworkOptionOut {
	out := make([]riskFrameworkOptionOut, 0, len(oo))
	for _, o := range oo {
		out = append(out, riskFrameworkOptionOut{Key: o.Label, Label: o.Label, Blurb: o.Blurb})
	}
	return out
}

// rightsFrameworkDetail is the built-in framework in the shape of a custom
// one.
func rightsFrameworkDetail() riskFrameworkDetail {
	chapter := make(map[string]string, len(rightsChapters))
	d := riskFrameworkDetail{
		Handle:          sysTypes.ProjectRiskFrameworkRights,
		Name:            rightsFrameworkName,
		BuiltIn:         true,
		Chapters:        make([]string, 0, len(rightsChapters)),
		Values:          make([]riskFrameworkValueOut, 0, len(rightsValues)),
		Parties:         rightsOptions(rightsParties),
		Groups:          make([]riskFrameworkGroupOut, 0, len(rightsGroups)),
		TriggersHarm:    rightsOptions(rightsTriggers),
		VectorsHarm:     rightsOptions(rightsVectors),
		TriggersBenefit: rightsOptions(rightsBenefitEnablers),
		VectorsBenefit:  rightsOptions(rightsBenefitVectors),
	}
	for _, c := range rightsChapters {
		chapter[c.Key] = c.Label
		d.Chapters = append(d.Chapters, c.Label)
	}
	for _, v := range rightsValues {
		d.Values = append(d.Values, riskFrameworkValueOut{Key: v.Key, Chapter: chapter[v.Chapter], Label: v.Label, Ref: v.Ref})
	}
	for _, g := range rightsGroups {
		d.Groups = append(d.Groups, riskFrameworkGroupOut{Key: g.Key, Label: g.Label})
	}
	return d
}

func rightsOptions(oo []rightsOption) []riskFrameworkOptionOut {
	out := make([]riskFrameworkOptionOut, 0, len(oo))
	for _, o := range oo {
		out = append(out, riskFrameworkOptionOut{Key: o.Key, Label: o.Label})
	}
	return out
}

type riskFrameworkItem struct {
	src             toolkit.Resource
	RiskFrameworkID string `json:"riskFrameworkID,omitempty"`
	Handle          string `json:"handle"`
	Name            string `json:"name"`
	BuiltIn         bool   `json:"builtIn,omitempty"`
	Short           string `json:"short,omitempty"`
	Values          int    `json:"values"`
}

func (h *projectHandler) riskFrameworkLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}
	// The built-in framework is the same for every project.
	if strings.EqualFold(strings.TrimSpace(toolkit.Str(args, "handle")), sysTypes.ProjectRiskFrameworkRights) {
		if projectID, _ := toolkit.ID(args, "projectID"); projectID > 0 {
			return toolkit.JSONResultWith(rightsFrameworkDetail(), riskLinks(projectID))
		}
		return toolkit.JSONResult(rightsFrameworkDetail())
	}
	projectID, err := toolkit.ReqID(args, "projectID")
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "riskFrameworkID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		fw, err := riskFrameworkInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(newRiskFrameworkDetail(fw), riskLinks(projectID))
	}

	f := sysTypes.ProjectRiskFrameworkFilter{
		ProjectID: projectID,
		Handle:    strings.TrimSpace(toolkit.Str(args, "handle")),
		Query:     toolkit.Str(args, "query"),
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := riskFrameworkService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("risk framework list", err)
	}

	items := make([]riskFrameworkItem, 0, len(set)+1)
	if f.Handle == "" && f.PageCursor == nil && listsRightsFramework(f.Query) {
		items = append(items, riskFrameworkItem{
			Handle:  sysTypes.ProjectRiskFrameworkRights,
			Name:    rightsFrameworkName,
			BuiltIn: true,
			Values:  len(rightsValues),
		})
	}
	for _, fw := range set {
		items = append(items, riskFrameworkItem{
			src:             fw,
			RiskFrameworkID: idStr(fw.ID),
			Handle:          fw.Handle,
			Name:            fw.Name,
			Short:           fw.Meta.Short,
			Values:          len(fw.Meta.Values),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"riskFrameworks": items,
		"nextPageCursor": out.NextPage,
	}, riskLinks(projectID))
}

// listsRightsFramework reports whether a list query matches the built-in
// framework, the way the store matches a custom one's name or handle.
func listsRightsFramework(q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return q == "" ||
		strings.Contains(sysTypes.ProjectRiskFrameworkRights, q) ||
		strings.Contains(strings.ToLower(rightsFrameworkName), q)
}

func (h *projectHandler) riskFrameworkCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "handle"); err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "name"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	fw := &sysTypes.ProjectRiskFramework{ProjectID: projectID}
	if err = applyRiskFrameworkArgs(fw, args); err != nil {
		return nil, err
	}

	if fw, err = riskFrameworkService().Create(ctx, fw); err != nil {
		return nil, toolkit.Errf("risk framework creation", err)
	}
	return toolkit.JSONResultWith(newRiskFrameworkDetail(fw), riskLinks(projectID))
}

func (h *projectHandler) riskFrameworkUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "riskFrameworkID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	fw, err := riskFrameworkInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	old := fw
	fw = fw.Clone()
	if err = applyRiskFrameworkArgs(fw, args); err != nil {
		return nil, err
	}
	if err = frameworkOptionsInUse(ctx, projectID, old, fw); err != nil {
		return nil, err
	}

	if fw.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if fw, err = riskFrameworkService().Update(ctx, fw); err != nil {
		return nil, toolkit.Errf("risk framework update", err)
	}
	return toolkit.JSONResultWith(newRiskFrameworkDetail(fw), riskLinks(projectID))
}

func (h *projectHandler) riskFrameworkDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "riskFrameworkID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	fw, err := riskFrameworkInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = riskFrameworkService().DeleteByID(ctx, fw.ID); err != nil {
		if errors.Is(err, sysService.ProjectRiskFrameworkErrInUse()) {
			return nil, frameworkInUse(ctx, projectID, fw)
		}
		return nil, toolkit.Errf("risk framework delete", err)
	}
	return toolkit.Done("risk framework %d (%q) deleted from project %d", fw.ID, fw.Handle, projectID), nil
}

// frameworkOptionsInUse refuses a framework update that takes away an option a
// scenario holds — a renamed or removed party, value, group, trigger or vector —
// and names each scenario and value. A value that was no option before the
// update is not this update's doing, and does not block it.
func frameworkOptionsInUse(ctx context.Context, projectID uint64, old, fw *sysTypes.ProjectRiskFramework) error {
	set, _, err := riskScenarioService().Search(ctx, sysTypes.ProjectFriaScenarioFilter{
		ProjectID: projectID, Paging: filter.Paging{Limit: statusScanLimit},
	})
	if err != nil {
		return toolkit.Errf("risk scenario search", err)
	}

	before, after := newRiskFrameworkDetail(old), newRiskFrameworkDetail(fw)
	var orphans []string
	for _, sc := range set {
		if !strings.EqualFold(sc.Meta.Framework, old.Handle) {
			continue
		}
		for _, f := range scenarioOptionFields {
			source := f.harm
			if scenarioKind(sc) == "benefit" {
				source = f.benefit
			}
			had, has := before.optionKeys(source), after.optionKeys(source)
			for _, v := range scenarioOptionList(sc, f.field) {
				_, was := had[optionSlug(v)]
				if _, is := has[optionSlug(v)]; was && !is {
					orphans = append(orphans, fmt.Sprintf("%q (%d) %s %q", sc.Title, sc.ID, f.field, v))
				}
			}
		}
	}

	if len(orphans) == 0 {
		return nil
	}
	return toolkit.WithCode(fmt.Errorf(
		"risk framework update failed: it drops options risk scenarios still hold: %s; change those scenarios "+
			"with system_project_risk_scenario_update first, or keep the options",
		strings.Join(orphans, ", "),
	), toolkit.CodeConflict, "update the scenarios to the new options, then retry")
}

// frameworkInUse names the scenarios that keep a framework from being deleted.
func frameworkInUse(ctx context.Context, projectID uint64, fw *sysTypes.ProjectRiskFramework) error {
	set, _, _ := riskScenarioService().Search(ctx, sysTypes.ProjectFriaScenarioFilter{
		ProjectID: projectID, Paging: filter.Paging{Limit: statusScanLimit},
	})
	var using []string
	for _, sc := range set {
		if strings.EqualFold(sc.Meta.Framework, fw.Handle) {
			using = append(using, fmt.Sprintf("%q (%d)", sc.Title, sc.ID))
		}
	}
	return toolkit.WithCode(fmt.Errorf(
		"risk framework delete failed: %d risk scenario(s) use framework %q: %s; move them to another framework "+
			"with system_project_risk_scenario_update or delete them first",
		len(using), fw.Handle, strings.Join(using, ", "),
	), toolkit.CodeConflict, "move the scenarios to another framework or delete them, then retry")
}

func riskFrameworkInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectRiskFramework, error) {
	fw, err := riskFrameworkService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("risk framework", id, projectID, "risk framework lookup", err)
	}
	return fw, liveInProject("risk framework", id, fw.ProjectID, projectID, fw.DeletedAt)
}

func applyRiskFrameworkArgs(fw *sysTypes.ProjectRiskFramework, args map[string]any) (err error) {
	if err = setName(args, "handle", &fw.Handle); err != nil {
		return
	}
	if err = setName(args, "name", &fw.Name); err != nil {
		return
	}
	setText(args, "short", &fw.Meta.Short)
	setText(args, "subtitle", &fw.Meta.Subtitle)
	if err = setList(args, "chapters", &fw.Meta.Chapters); err != nil {
		return
	}
	if err = setList(args, "values", &fw.Meta.Values); err != nil {
		return
	}
	if err = setNameList(args, "parties", &fw.Meta.Parties); err != nil {
		return
	}
	if err = setLabelList(args, "groups", &fw.Meta.Groups); err != nil {
		return
	}
	if err = setOptions(args, "triggersHarm", &fw.Meta.TriggersHarm); err != nil {
		return
	}
	if err = setOptions(args, "vectorsHarm", &fw.Meta.VectorsHarm); err != nil {
		return
	}
	if err = setOptions(args, "triggersBenefit", &fw.Meta.TriggersBenefit); err != nil {
		return
	}
	if err = setOptions(args, "vectorsBenefit", &fw.Meta.VectorsBenefit); err != nil {
		return
	}
	setText(args, "framingHarm", &fw.Meta.FramingHarm)
	setText(args, "framingBenefit", &fw.Meta.FramingBenefit)
	return setJSON(args, "labels", "a JSON object", &fw.Meta.Labels)
}

// --- argument plumbing ---

// recordArgs unwraps the arguments and the projectID every record tool takes.
func recordArgs(req mcp.CallToolRequest) (map[string]any, uint64, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, 0, err
	}
	projectID, err := toolkit.ReqID(args, "projectID")
	if err != nil {
		return nil, 0, err
	}
	return args, projectID, nil
}

// sameProject refuses a record that belongs to a project other than the one
// named, so the draft check always runs against the record's own project.
func sameProject(noun string, id, got, want uint64) error {
	if got == want {
		return nil
	}
	return fmt.Errorf("%s %d belongs to project %d, not project %d", noun, id, got, want)
}

// lookupErr says a register entry that is not there does not exist. The
// generated services wrap the store's not-found as an invalid ID, which reads
// as a malformed argument.
func lookupErr(noun string, id, projectID uint64, action string, err error) error {
	for e := err; e != nil; e = errors.Unwrap(e) {
		if pkgErrors.IsNotFound(e) || isNotFoundType(e) {
			return toolkit.WithCode(
				fmt.Errorf("%s %d does not exist", noun, id),
				toolkit.CodeNotFound,
				fmt.Sprintf("list the project's entries with its lookup tool and projectID %d", projectID),
			)
		}
	}
	return toolkit.Errf(action, err)
}

// isNotFoundType reads the generated services' own not-found error, which
// carries its meaning in its "type" meta rather than its kind.
func isNotFoundType(err error) bool {
	pe, ok := err.(*pkgErrors.Error)
	if !ok {
		return false
	}
	v, _ := pe.MetaValue("type")
	return v == "notFound"
}

// liveInProject is sameProject for a soft-deleted kind: the store still finds a
// deleted row by ID, and a deleted one is gone to every tool.
func liveInProject(noun string, id, got, want uint64, deletedAt *time.Time) error {
	if err := sameProject(noun, id, got, want); err != nil {
		return err
	}
	if deletedAt != nil {
		return fmt.Errorf("%s %d was deleted", noun, id)
	}
	return nil
}

func paging(args map[string]any) (filter.Paging, error) {
	page := toolkit.Page(args)
	p, err := filter.NewPaging(page.Limit, page.Cursor)
	if err != nil {
		return p, fmt.Errorf("invalid pageCursor: %w", err)
	}
	return p, nil
}

// setText overlays a free-text argument; present-and-empty clears it.
func setText(args map[string]any, key string, dst *string) {
	if v, ok := toolkit.OptStr(args, key); ok {
		*dst = strings.TrimSpace(v)
	}
}

// setName overlays a text argument that cannot be emptied.
func setName(args map[string]any, key string, dst *string) error {
	v, ok := toolkit.OptStr(args, key)
	if !ok {
		return nil
	}
	if v = strings.TrimSpace(v); v == "" {
		return fmt.Errorf("%s cannot be empty; omit it to leave it unchanged", key)
	}
	*dst = v
	return nil
}

// setEnum overlays an argument restricted to a vocabulary. allowEmpty lets an
// empty value clear the field; otherwise empty is refused.
func setEnum(args map[string]any, key string, allowed []string, allowEmpty bool, dst *string) error {
	v, ok := toolkit.OptStr(args, key)
	if !ok {
		return nil
	}
	v = strings.TrimSpace(v)
	if v == "" && allowEmpty {
		*dst = ""
		return nil
	}
	if k, ok := enumKey(v, allowed); ok {
		*dst = k
		return nil
	}
	return fmt.Errorf("%s must be one of %s; got %q", key, strings.Join(allowed, ", "), v)
}

// enumLabels are the console's labels for vocabulary keys whose label does not
// slug to the key on its own.
var enumLabels = map[string]string{
	"special-category-data":     "special-category",
	"derived-and-inferred-data": "derived",
	"derived-data":              "derived",
	"credentials-and-secrets":   "credentials",
	"commercially-confidential": "commercial",
	"personal-data":             "personal",
	"financial-data":            "financial",
	"informational-only":        "informational",
	"bias-and-fairness":         "bias-fairness",
	"every-6-months":            "six-monthly",
	"on-material-change":        "on-change",
	"sign-in":                   "signin",
}

// enumKey reads a vocabulary value the way a person writes it: the key itself,
// its label ("Use & conduct", "Special category data"), or either in another
// case; the slug keeps the letters and digits.
func enumKey(v string, allowed []string) (string, bool) {
	slug := strings.Join(strings.FieldsFunc(strings.ToLower(v), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), "-")
	if k, ok := enumLabels[slug]; ok {
		slug = k
	}
	for _, a := range allowed {
		if a == v || a == slug {
			return a, true
		}
	}
	return "", false
}

// setID overlays a string-encoded ID; present-and-empty clears it.
func setID(args map[string]any, key string, dst *uint64) error {
	if v, ok := args[key]; !ok || v == nil {
		return nil
	}
	id, err := toolkit.ID(args, key)
	if err != nil {
		return err
	}
	*dst = id
	return nil
}

// setIDList overlays a list of string-encoded IDs, sent as a JSON array or
// the JSON text of one. The list replaces what was stored; [] or "" clears it.
func setIDList(args map[string]any, key string, dst *id.Uint64s) error {
	var out id.Uint64s
	present, err := decodeJSONArg(args, key, "a JSON array of ID strings", &out)
	if err != nil || !present {
		return err
	}
	*dst = out
	return nil
}

// setTime overlays an RFC3339 argument; present-and-empty clears it.
func setTime(args map[string]any, key string, dst **time.Time) error {
	v, ok := toolkit.OptStr(args, key)
	if !ok {
		return nil
	}
	if v = strings.TrimSpace(v); v == "" {
		*dst = nil
		return nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return fmt.Errorf("invalid %s: expected RFC3339 (e.g. 2026-08-03T09:00:00Z), got %q", key, v)
	}
	*dst = &t
	return nil
}

// setList overlays a list argument, sent as a JSON array or the JSON text of
// one. The list replaces what was stored; [] or "" clears it.
func setList[T any](args map[string]any, key string, dst *[]T) error {
	var out []T
	present, err := decodeJSONArg(args, key, "a JSON array", &out)
	if err != nil || !present {
		return err
	}
	*dst = out
	return nil
}

// setLabelList is setList for a list of labelled objects that also takes a
// plain string as the label alone, the way the name lists do.
func setLabelList[T any](args map[string]any, key string, dst *[]T) error {
	var raw []json.RawMessage
	present, err := decodeJSONArg(args, key, "a JSON array", &raw)
	if err != nil || !present {
		return err
	}

	out := make([]T, 0, len(raw))
	for i, r := range raw {
		var label string
		if json.Unmarshal(r, &label) == nil {
			r, _ = json.Marshal(map[string]string{"label": label})
		}
		var item T
		if err = json.Unmarshal(r, &item); err != nil {
			return fmt.Errorf(`%s[%d] must be a label or a {"label":…} object: %w`, key, i, err)
		}
		out = append(out, item)
	}
	*dst = out
	return nil
}

// setNameList is setList for a list of names that also accepts the
// {key,label} objects the lookup returns, so lookup output round-trips.
func setNameList(args map[string]any, key string, dst *[]string) error {
	var out []nameOrOption
	present, err := decodeJSONArg(args, key, "a JSON array of names", &out)
	if err != nil || !present {
		return err
	}
	names := make([]string, 0, len(out))
	for _, n := range out {
		names = append(names, string(n))
	}
	*dst = names
	return nil
}

// nameOrOption decodes a plain string, or an option object by its label (else key).
type nameOrOption string

func (n *nameOrOption) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*n = nameOrOption(s)
		return nil
	}
	var o struct{ Key, Label string }
	if err := json.Unmarshal(b, &o); err != nil {
		return err
	}
	if o.Label != "" {
		*n = nameOrOption(o.Label)
	} else {
		*n = nameOrOption(o.Key)
	}
	return nil
}

// setJSON is setList for an argument that is an object.
func setJSON[T any](args map[string]any, key, shape string, dst *T) error {
	var out T
	present, err := decodeJSONArg(args, key, shape, &out)
	if err != nil || !present {
		return err
	}
	*dst = out
	return nil
}

// decodeJSONArg reads a structured argument sent either decoded or as JSON
// text. Present-and-empty text decodes to the zero value, which clears.
func decodeJSONArg(args map[string]any, key, shape string, out any) (bool, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return false, nil
	}

	var buf []byte
	switch v := raw.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return true, nil
		}
		buf = []byte(v)
	default:
		var err error
		if buf, err = json.Marshal(v); err != nil {
			return false, fmt.Errorf("cannot encode %s: %w", key, err)
		}
	}

	if err := json.Unmarshal(buf, out); err != nil {
		return false, fmt.Errorf("%s must be %s (or the JSON text of one), with any ID written as a quoted string: %w", key, shape, err)
	}
	return true, nil
}

func idStr(id uint64) string {
	return strconv.FormatUint(id, 10)
}

// optIDStr is idStr with an unset ID rendered as absent.
func optIDStr(id uint64) string {
	if id == 0 {
		return ""
	}
	return idStr(id)
}

// nonNil renders a missing list as [], so a result says "none" rather than
// leaving the caller to guess whether the key was dropped.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// --- monitoring rule ---

type monitoringRuleDetail struct {
	src              toolkit.Resource
	MonitoringRuleID string                                 `json:"monitoringRuleID"`
	ProjectID        string                                 `json:"projectID"`
	Name             string                                 `json:"name"`
	Status           string                                 `json:"status"`
	Pattern          string                                 `json:"pattern"`
	RiskScenarioID   string                                 `json:"riskScenarioID,omitempty"`
	OwnerID          string                                 `json:"ownerID,omitempty"`
	WindowN          int                                    `json:"windowN,omitempty"`
	WindowUnit       string                                 `json:"windowUnit,omitempty"`
	Count            int                                    `json:"count,omitempty"`
	Steps            []sysTypes.ProjectMonitoringRuleStep   `json:"steps"`
	Notes            string                                 `json:"notes,omitempty"`
	Actions          []sysTypes.ProjectMonitoringRuleAction `json:"actions"`
	Fires            int                                    `json:"fires"`
	CreatedAt        time.Time                              `json:"createdAt"`
	UpdatedAt        *time.Time                             `json:"updatedAt,omitempty"`
	Attention        []string                               `json:"attention,omitempty"`
	Firings          []monitoringFiringItem                 `json:"firings,omitempty"`
}

type monitoringFiringItem struct {
	FiringID string    `json:"firingID"`
	FiredAt  time.Time `json:"firedAt"`
	Events   int       `json:"events"`
}

type monitoringRuleItem struct {
	src              toolkit.Resource
	MonitoringRuleID string   `json:"monitoringRuleID"`
	Name             string   `json:"name"`
	Status           string   `json:"status"`
	Pattern          string   `json:"pattern"`
	RiskScenarioID   string   `json:"riskScenarioID,omitempty"`
	Events           []string `json:"events"`
	Fires            int      `json:"fires"`
}

func newMonitoringRuleDetail(r *sysTypes.ProjectMonitoringRule, fires int) monitoringRuleDetail {
	return monitoringRuleDetail{
		src:              r,
		MonitoringRuleID: idStr(r.ID),
		ProjectID:        idStr(r.ProjectID),
		Name:             r.Name,
		Status:           r.Status,
		Pattern:          r.Pattern,
		RiskScenarioID:   optIDStr(r.RiskScenarioID),
		OwnerID:          optIDStr(r.OwnerID),
		WindowN:          r.Meta.WindowN,
		WindowUnit:       r.Meta.WindowUnit,
		Count:            r.Meta.Count,
		Steps:            nonNil(r.Meta.Steps),
		Notes:            r.Meta.Notes,
		Actions:          nonNil(r.Meta.Actions),
		Fires:            fires,
		CreatedAt:        r.CreatedAt,
		UpdatedAt:        r.UpdatedAt,
	}
}

// enforcementTriggerEvent is what a runtime enforcement logs when a reply
// holds one of its terms.
const enforcementTriggerEvent = "system:project-runtime-enforcement.trigger"

// monitoringTargetNouns names the kind of a step's target in a sentence.
var monitoringTargetNouns = map[string]string{
	resourceref.KindComposeNamespace:               "a namespace",
	resourceref.KindComposeModule:                  "a module",
	resourceref.KindComposePage:                    "a page",
	resourceref.KindComposeChart:                   "a chart",
	sysTypes.ProjectRuntimeEnforcementResourceType: "a runtime enforcement",
}

// monitoringRuleOut is a rule's detail with what keeps it from firing under
// attention: a step naming what the project no longer has, whatever the
// rule's state, and for an active rule a step on an enforcement that checks
// no reply.
func monitoringRuleOut(ctx context.Context, r *sysTypes.ProjectMonitoringRule, fires int) monitoringRuleDetail {
	d := newMonitoringRuleDetail(r, fires)
	gone := map[int]bool{}
	if missing, err := monitoringRuleService().MissingTargets(ctx, r.ProjectID, sysTypes.ProjectMonitoringRuleSet{r}); err == nil {
		for _, n := range missing[r.ID] {
			gone[n] = true
			kind, _, _ := strings.Cut(r.Meta.Steps[n-1].Target, "/")
			noun := monitoringTargetNouns[kind]
			if noun == "" {
				noun = "a resource"
			}
			d.Attention = append(d.Attention, fmt.Sprintf("Step %d names %s this project no longer has: it matches nothing until it names another.", n, noun))
		}
	}
	if r.Status != sysTypes.MonitoringRuleActive {
		return d
	}
	enfs, _, err := runtimeEnforcementService().Search(ctx, sysTypes.ProjectRuntimeEnforcementFilter{ProjectID: r.ProjectID, Paging: filter.Paging{Limit: statusScanLimit}})
	if err != nil {
		return d
	}
	byRef := map[string]*sysTypes.ProjectRuntimeEnforcement{}
	anyActive := false
	for _, e := range enfs {
		byRef[e.RbacResource()] = e
		anyActive = anyActive || e.Status == sysTypes.RuntimeEnforcementActive
	}
	for i, st := range r.Meta.Steps {
		if st.Event != enforcementTriggerEvent || gone[i+1] {
			continue
		}
		if st.Target == "" {
			if !anyActive {
				d.Attention = append(d.Attention, fmt.Sprintf("Step %d watches every runtime enforcement, and none in this project is active: no reply is checked, so the step never happens.", i+1))
			}
			continue
		}
		if e := byRef[st.Target]; e != nil && e.Status != sysTypes.RuntimeEnforcementActive {
			d.Attention = append(d.Attention, fmt.Sprintf("Step %d watches the runtime enforcement %q, which is %s: it trips only once it is active.", i+1, e.Title, e.Status))
		}
	}
	return d
}

type (
	uncoveredScenario struct {
		RiskScenarioID string `json:"riskScenarioID"`
		Title          string `json:"title"`
	}
	unwatchedEnforcement struct {
		RuntimeEnforcementID string `json:"runtimeEnforcementID"`
		Title                string `json:"title"`
	}
)

// monitoringCoverage is the project's harm scenarios no monitoring rule
// covers and its runtime enforcements no rule watches: only an active rule
// whose every step names what the project still has counts, and a rule on the
// trigger event watches the enforcement it names, or every one when it names
// none.
func monitoringCoverage(ctx context.Context, projectID uint64) (scenarios []uncoveredScenario, enforcements []unwatchedEnforcement, err error) {
	all := filter.Paging{Limit: statusScanLimit}
	rules, _, err := monitoringRuleService().Search(ctx, sysTypes.ProjectMonitoringRuleFilter{ProjectID: projectID, Paging: all})
	if err != nil {
		return
	}
	missing, err := monitoringRuleService().MissingTargets(ctx, projectID, rules)
	if err != nil {
		return
	}
	attached := map[uint64]bool{}
	watched := map[string]bool{}
	for _, r := range rules {
		if r.Status != sysTypes.MonitoringRuleActive || len(missing[r.ID]) > 0 {
			continue
		}
		attached[r.RiskScenarioID] = true
		for _, st := range r.Meta.Steps {
			if st.Event == enforcementTriggerEvent {
				watched[st.Target] = true
			}
		}
	}

	scs, _, err := riskScenarioService().Search(ctx, sysTypes.ProjectFriaScenarioFilter{ProjectID: projectID, Paging: all})
	if err != nil {
		return
	}
	scenarios = []uncoveredScenario{}
	for _, sc := range scs {
		if scenarioKind(sc) == "harm" && !attached[sc.ID] {
			scenarios = append(scenarios, uncoveredScenario{RiskScenarioID: idStr(sc.ID), Title: sc.Title})
		}
	}

	enfs, _, err := runtimeEnforcementService().Search(ctx, sysTypes.ProjectRuntimeEnforcementFilter{ProjectID: projectID, Paging: all})
	if err != nil {
		return
	}
	enforcements = []unwatchedEnforcement{}
	for _, e := range enfs {
		if !watched[""] && !watched[e.RbacResource()] {
			enforcements = append(enforcements, unwatchedEnforcement{RuntimeEnforcementID: idStr(e.ID), Title: e.Title})
		}
	}
	return
}

func monitoringRuleFires(ctx context.Context, projectID uint64) map[uint64]int {
	fires, _ := monitoringRuleService().Fires(ctx, projectID)
	return fires
}

func (h *projectHandler) monitoringRuleLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ID(args, "monitoringRuleID")
	if err != nil {
		return nil, err
	}
	if id > 0 {
		r, err := monitoringRuleInProject(ctx, projectID, id)
		if err != nil {
			return nil, err
		}
		firingID, err := toolkit.ID(args, "firingID")
		if err != nil {
			return nil, err
		}
		if firingID > 0 {
			return monitoringFiringEvidence(ctx, r, firingID, args)
		}

		d := monitoringRuleOut(ctx, r, monitoringRuleFires(ctx, projectID)[r.ID])
		firings, err := monitoringRuleService().Firings(ctx, r.ID, monitoringFiringsShown)
		if err != nil {
			return nil, toolkit.Errf("monitoring rule firings", err)
		}
		for _, f := range firings {
			d.Firings = append(d.Firings, monitoringFiringItem{FiringID: idStr(f.ID), FiredAt: f.FiredAt, Events: f.Events})
		}
		return toolkit.JSONResultWith(d, monitoringRuleLinks(projectID))
	} else if toolkit.Str(args, "firingID") != "" {
		return nil, fmt.Errorf("firingID needs the monitoringRuleID it belongs to")
	}

	f := sysTypes.ProjectMonitoringRuleFilter{
		ProjectID: projectID,
		Status:    strings.TrimSpace(toolkit.Str(args, "status")),
		Pattern:   strings.TrimSpace(toolkit.Str(args, "pattern")),
		Query:     toolkit.Str(args, "query"),
	}
	if f.RiskScenarioID, err = toolkit.ID(args, "riskScenarioID"); err != nil {
		return nil, err
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := monitoringRuleService().Search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("monitoring rule list", err)
	}

	fires := monitoringRuleFires(ctx, projectID)
	items := make([]monitoringRuleItem, 0, len(set))
	for _, r := range set {
		events := make([]string, 0, len(r.Meta.Steps))
		for _, st := range r.Meta.Steps {
			events = append(events, st.Event)
		}
		items = append(items, monitoringRuleItem{
			src:              r,
			MonitoringRuleID: idStr(r.ID),
			Name:             r.Name,
			Status:           r.Status,
			Pattern:          r.Pattern,
			RiskScenarioID:   optIDStr(r.RiskScenarioID),
			Events:           events,
			Fires:            fires[r.ID],
		})
	}

	uncovered, unwatched, err := monitoringCoverage(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("monitoring rule coverage", err)
	}
	return toolkit.JSONResultWith(map[string]any{
		"monitoringRules":       items,
		"nextPageCursor":        out.NextPage,
		"uncoveredScenarios":    uncovered,
		"unwatchedEnforcements": unwatched,
	}, monitoringRuleLinks(projectID))
}

// monitoringFiringsShown is how many of a rule's latest firings its lookup
// lists.
const monitoringFiringsShown = 10

// monitoringFiringEvidence is one firing of a rule with the events that
// completed it and, for around minutes (1-30), what the project logged around
// it; for related minutes, what the rule's AI system did around it.
func monitoringFiringEvidence(ctx context.Context, r *sysTypes.ProjectMonitoringRule, firingID uint64, args map[string]any) (*mcp.CallToolResult, error) {
	opt := sysService.MonitoringEvidenceOptions{Scope: strings.TrimSpace(toolkit.Str(args, "scope"))}
	for _, w := range []struct {
		key string
		out *uint
	}{{"around", &opt.Around}, {"related", &opt.Related}} {
		v := strings.TrimSpace(toolkit.Str(args, w.key))
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > 30 {
			return nil, fmt.Errorf("%s must be a number of minutes from 0 to 30, got %q", w.key, v)
		}
		*w.out = uint(n)
	}
	switch opt.Scope {
	case "", sysService.MonitoringRelatedBoth, sysService.MonitoringRelatedSystem, sysService.MonitoringRelatedAutomation:
	default:
		return nil, fmt.Errorf("scope must be both, system or automation, got %q", opt.Scope)
	}

	ev, err := monitoringRuleService().Evidence(ctx, r.ID, firingID, opt)
	if err != nil {
		return nil, toolkit.Errf("monitoring rule firing", err)
	}
	return toolkit.JSONResult(ev)
}

func (h *projectHandler) monitoringRuleEventLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, _, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	page := toolkit.Page(args)
	skip := 0
	if page.Cursor != "" {
		if skip, err = strconv.Atoi(page.Cursor); err != nil || skip < 0 {
			return nil, fmt.Errorf("invalid pageCursor %q", page.Cursor)
		}
	}
	words := strings.Fields(strings.ToLower(toolkit.Str(args, "query")))

	var (
		out  = make([]actionlog.CatalogueEntry, 0, page.Limit)
		next string
		seen int
	)
	for _, e := range sysService.MonitoringEvents() {
		hay := strings.ToLower(e.Event + " " + e.Log)
		match := true
		for _, w := range words {
			match = match && strings.Contains(hay, w)
		}
		if !match {
			continue
		}
		if seen++; seen <= skip {
			continue
		}
		if uint(len(out)) == page.Limit {
			next = strconv.Itoa(skip + len(out))
			break
		}
		out = append(out, e)
	}
	return toolkit.JSONResult(map[string]any{"events": out, "nextPageCursor": next})
}

func (h *projectHandler) monitoringRuleCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	if _, err = toolkit.ReqStr(args, "name"); err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	r := &sysTypes.ProjectMonitoringRule{ProjectID: projectID, Status: "draft", Pattern: "single"}
	if err = applyMonitoringRuleArgs(r, args); err != nil {
		return nil, err
	}

	if r, err = monitoringRuleService().Create(ctx, r); err != nil {
		return nil, toolkit.Errf("monitoring rule creation", err)
	}
	return toolkit.JSONResultWith(monitoringRuleOut(ctx, r, 0), monitoringRuleLinks(projectID))
}

func (h *projectHandler) monitoringRuleUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "monitoringRuleID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	r, err := monitoringRuleInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	r = r.Clone()
	if err = applyMonitoringRuleArgs(r, args); err != nil {
		return nil, err
	}

	if r.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	if r, err = monitoringRuleService().Update(ctx, r); err != nil {
		return nil, toolkit.Errf("monitoring rule update", err)
	}
	return toolkit.JSONResultWith(monitoringRuleOut(ctx, r, monitoringRuleFires(ctx, projectID)[r.ID]), monitoringRuleLinks(projectID))
}

func (h *projectHandler) monitoringRuleDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}
	id, err := toolkit.ReqID(args, "monitoringRuleID")
	if err != nil {
		return nil, err
	}
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	r, err := monitoringRuleInProject(ctx, projectID, id)
	if err != nil {
		return nil, err
	}
	if err = monitoringRuleService().DeleteByID(ctx, r.ID); err != nil {
		return nil, toolkit.Errf("monitoring rule delete", err)
	}
	return toolkit.Done("monitoring rule %d (%q) deleted from project %d", r.ID, r.Name, projectID), nil
}

func monitoringRuleInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectMonitoringRule, error) {
	r, err := monitoringRuleService().FindByID(ctx, id)
	if err != nil {
		return nil, lookupErr("monitoring rule", id, projectID, "monitoring rule lookup", err)
	}
	return r, liveInProject("monitoring rule", id, r.ProjectID, projectID, r.DeletedAt)
}

func applyMonitoringRuleArgs(r *sysTypes.ProjectMonitoringRule, args map[string]any) (err error) {
	if err = iconargs.Apply(args, &r.Meta.Icon, &r.Meta.Color); err != nil {
		return err
	}
	if err = setName(args, "name", &r.Name); err != nil {
		return
	}
	if err = setEnum(args, "status", monitoringRuleStatuses, false, &r.Status); err != nil {
		return
	}
	if err = setEnum(args, "pattern", monitoringRulePatterns, false, &r.Pattern); err != nil {
		return
	}
	if err = setEnum(args, "windowUnit", monitoringRuleUnits, true, &r.Meta.WindowUnit); err != nil {
		return
	}
	if err = setID(args, "riskScenarioID", &r.RiskScenarioID); err != nil {
		return
	}
	if err = setID(args, "ownerID", &r.OwnerID); err != nil {
		return
	}
	if err = setCount(args, "windowN", &r.Meta.WindowN); err != nil {
		return
	}
	if err = setCount(args, "count", &r.Meta.Count); err != nil {
		return
	}

	var steps []sysTypes.ProjectMonitoringRuleStep
	present, err := decodeJSONArg(args, "steps", "a JSON array", &steps)
	if err != nil {
		return err
	}
	if present {
		for i, st := range steps {
			if strings.TrimSpace(st.Event) == "" {
				return fmt.Errorf("steps[%d].event is required; find one with system_project_monitoring_rule_event_lookup", i)
			}
		}
		r.Meta.Steps = steps
	}

	setText(args, "notes", &r.Meta.Notes)

	var actions []sysTypes.ProjectMonitoringRuleAction
	present, err = decodeJSONArg(args, "actions", "a JSON array", &actions)
	if err != nil {
		return err
	}
	if present {
		r.Meta.Actions = actions
	}
	return nil
}

// setCount overlays a whole, non-negative number sent as a number or as the
// text of one.
func setCount(args map[string]any, key string, dst *int) error {
	raw, ok := args[key]
	if !ok || raw == nil {
		return nil
	}
	var n float64
	switch v := raw.(type) {
	case float64:
		n = v
	case int:
		n = float64(v)
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return fmt.Errorf("%s must be a whole number, got %q", key, v)
		}
		n = f
	default:
		return fmt.Errorf("%s must be a whole number", key)
	}
	if n < 0 || n != float64(int(n)) {
		return fmt.Errorf("%s must be a whole number of at least 0, got %v", key, raw)
	}
	*dst = int(n)
	return nil
}

func monitoringRuleLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectMonitoringRules(projectID)}
}

func (i dpiaDetail) ItemSource() toolkit.Resource { return i.src }

func (i dpiaItem) ItemSource() toolkit.Resource { return i.src }

func (i knowledgeRegisterDetail) ItemSource() toolkit.Resource { return i.src }

func (i knowledgeRegisterItem) ItemSource() toolkit.Resource { return i.src }

func (i monitoringRuleDetail) ItemSource() toolkit.Resource { return i.src }

func (i monitoringRuleItem) ItemSource() toolkit.Resource { return i.src }

func (i policyDetail) ItemSource() toolkit.Resource { return i.src }

func (i policyItem) ItemSource() toolkit.Resource { return i.src }

func (i riskFrameworkDetail) ItemSource() toolkit.Resource { return i.src }

func (i riskFrameworkItem) ItemSource() toolkit.Resource { return i.src }

func (i riskScenarioDetail) ItemSource() toolkit.Resource { return i.src }

func (i riskScenarioItem) ItemSource() toolkit.Resource { return i.src }

func (i runtimeEnforcementDetail) ItemSource() toolkit.Resource { return i.src }

func (i runtimeEnforcementItem) ItemSource() toolkit.Resource { return i.src }

func (i sensitiveDataDetail) ItemSource() toolkit.Resource { return i.src }

func (i sensitiveDataItem) ItemSource() toolkit.Resource { return i.src }

package agentic

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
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
	riskScenarioService = func() sysService.ProjectFriaScenarioService {
		return sysService.DefaultProjectFriaScenario
	}
	riskFrameworkService = func() sysService.ProjectRiskFrameworkService {
		return sysService.DefaultProjectRiskFramework
	}
	searchProjectMembers = func(ctx context.Context, f sysTypes.ProjectMemberFilter) (sysTypes.ProjectMemberSet, sysTypes.ProjectMemberFilter, error) {
		return sysService.DefaultProject.SearchMembers(ctx, f)
	}
	findUsers = func(ctx context.Context, ids []string) (sysTypes.UserSet, error) {
		uu, _, err := sysService.DefaultUser.Find(ctx, sysTypes.UserFilter{UserID: ids})
		return uu, err
	}
)

var (
	policyCategories        = []string{"use-conduct", "data", "oversight", "assessments", "security", "procurement"}
	policyStatuses          = []string{"draft", "active", "archived"}
	policyKinds             = []string{"text", "pdf"}
	sensitiveDataCategories = []string{"personal", "special-category", "financial", "credentials", "derived", "commercial"}
	sensitiveDataLevels     = []string{"public", "internal", "confidential", "restricted"}
	sensitiveDataStatuses   = []string{"draft", "under-review", "active", "retired"}
	riskSeverities          = []string{"low", "medium", "high", "critical"}
	riskScenarioKinds       = []string{"harm", "benefit"}
)

// --- policies ---

// policyDetail is one policy as the tools return it, keyed by the same names
// the create and update tools take.
type policyDetail struct {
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
	if _, err = requireDraftProject(ctx, projectID); err != nil {
		return nil, err
	}

	p := &sysTypes.ProjectPolicy{ProjectID: projectID, Status: "draft", Kind: "text"}
	if err = applyPolicyArgs(p, args); err != nil {
		return nil, err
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
	p = p.Clone()
	if err = applyPolicyArgs(p, args); err != nil {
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
	return toolkit.TextResult("policy %d (%q) deleted from project %d", p.ID, p.Title, projectID), nil
}

func policyInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectPolicy, error) {
	p, err := policyService().FindByID(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("policy lookup", err)
	}
	return p, sameProject("policy", id, p.ProjectID, projectID)
}

// applyPolicyArgs lays the arguments the caller sent over p.
func applyPolicyArgs(p *sysTypes.ProjectPolicy, args map[string]any) (err error) {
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
	return toolkit.TextResult("sensitive data entry %d (%q) deleted from project %d", d.ID, d.Name, projectID), nil
}

func sensitiveDataInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectSensitiveData, error) {
	d, err := sensitiveDataService().FindByID(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("sensitive data lookup", err)
	}
	return d, sameProject("sensitive data entry", id, d.ProjectID, projectID)
}

func applySensitiveDataArgs(d *sysTypes.ProjectSensitiveData, args map[string]any) (err error) {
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
	if err = setList(args, "locations", &d.Meta.Locations); err != nil {
		return
	}
	if err = setList(args, "roles", &d.Meta.Roles); err != nil {
		return
	}
	setText(args, "retention", &d.Meta.Retention)
	setText(args, "deletion", &d.Meta.Deletion)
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

// --- risk scenarios ---

type riskScenarioDetail struct {
	RiskScenarioID         string     `json:"riskScenarioID"`
	ProjectID              string     `json:"projectID"`
	Title                  string     `json:"title"`
	Framework              string     `json:"framework"`
	Kind                   string     `json:"kind"`
	Severity               string     `json:"severity,omitempty"`
	AiSystemID             string     `json:"aiSystemID,omitempty"`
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
		RiskScenarioID:         idStr(s.ID),
		ProjectID:              idStr(s.ProjectID),
		Title:                  s.Title,
		Framework:              scenarioFramework(s),
		Kind:                   scenarioKind(s),
		Severity:               s.Severity,
		AiSystemID:             optIDStr(s.AiSystemID),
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
	RiskScenarioID string `json:"riskScenarioID"`
	Title          string `json:"title"`
	Framework      string `json:"framework"`
	Kind           string `json:"kind"`
	Severity       string `json:"severity,omitempty"`
	AiSystemID     string `json:"aiSystemID,omitempty"`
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
	for _, s := range set {
		items = append(items, riskScenarioItem{
			RiskScenarioID: idStr(s.ID),
			Title:          s.Title,
			Framework:      scenarioFramework(s),
			Kind:           scenarioKind(s),
			Severity:       s.Severity,
			AiSystemID:     optIDStr(s.AiSystemID),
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
	return toolkit.TextResult("risk scenario %d (%q) deleted from project %d", s.ID, s.Title, projectID), nil
}

func riskScenarioInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectFriaScenario, error) {
	s, err := riskScenarioService().FindByID(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("risk scenario lookup", err)
	}
	return s, sameProject("risk scenario", id, s.ProjectID, projectID)
}

func applyRiskScenarioArgs(s *sysTypes.ProjectFriaScenario, args map[string]any) (err error) {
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
	if err = setID(args, "aiSystemID", &s.AiSystemID); err != nil {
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

func riskLinks(projectID uint64) map[string]string {
	return map[string]string{"url": weburl.ProjectRiskScenarios(projectID)}
}

// --- risk frameworks ---

type riskFrameworkDetail struct {
	RiskFrameworkID string                                `json:"riskFrameworkID"`
	ProjectID       string                                `json:"projectID"`
	Handle          string                                `json:"handle"`
	Name            string                                `json:"name"`
	Short           string                                `json:"short,omitempty"`
	Subtitle        string                                `json:"subtitle,omitempty"`
	Icon            string                                `json:"icon,omitempty"`
	Color           string                                `json:"color,omitempty"`
	Chapters        []string                              `json:"chapters"`
	Values          []sysTypes.ProjectRiskFrameworkValue  `json:"values"`
	Parties         []string                              `json:"parties"`
	Groups          []sysTypes.ProjectRiskFrameworkGroup  `json:"groups"`
	TriggersHarm    []sysTypes.ProjectRiskFrameworkOption `json:"triggersHarm"`
	VectorsHarm     []sysTypes.ProjectRiskFrameworkOption `json:"vectorsHarm"`
	TriggersBenefit []sysTypes.ProjectRiskFrameworkOption `json:"triggersBenefit"`
	VectorsBenefit  []sysTypes.ProjectRiskFrameworkOption `json:"vectorsBenefit"`
	FramingHarm     string                                `json:"framingHarm,omitempty"`
	FramingBenefit  string                                `json:"framingBenefit,omitempty"`
	Labels          map[string]string                     `json:"labels,omitempty"`
	CreatedAt       time.Time                             `json:"createdAt"`
	UpdatedAt       *time.Time                            `json:"updatedAt,omitempty"`
}

func newRiskFrameworkDetail(fw *sysTypes.ProjectRiskFramework) riskFrameworkDetail {
	return riskFrameworkDetail{
		RiskFrameworkID: idStr(fw.ID),
		ProjectID:       idStr(fw.ProjectID),
		Handle:          fw.Handle,
		Name:            fw.Name,
		Short:           fw.Meta.Short,
		Subtitle:        fw.Meta.Subtitle,
		Icon:            fw.Meta.Icon,
		Color:           fw.Meta.Color,
		Chapters:        nonNil(fw.Meta.Chapters),
		Values:          nonNil(fw.Meta.Values),
		Parties:         nonNil(fw.Meta.Parties),
		Groups:          nonNil(fw.Meta.Groups),
		TriggersHarm:    nonNil(fw.Meta.TriggersHarm),
		VectorsHarm:     nonNil(fw.Meta.VectorsHarm),
		TriggersBenefit: nonNil(fw.Meta.TriggersBenefit),
		VectorsBenefit:  nonNil(fw.Meta.VectorsBenefit),
		FramingHarm:     fw.Meta.FramingHarm,
		FramingBenefit:  fw.Meta.FramingBenefit,
		Labels:          fw.Meta.Labels,
		CreatedAt:       fw.CreatedAt,
		UpdatedAt:       fw.UpdatedAt,
	}
}

type riskFrameworkItem struct {
	RiskFrameworkID string `json:"riskFrameworkID"`
	Handle          string `json:"handle"`
	Name            string `json:"name"`
	Short           string `json:"short,omitempty"`
	Values          int    `json:"values"`
}

func (h *projectHandler) riskFrameworkLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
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

	items := make([]riskFrameworkItem, 0, len(set))
	for _, fw := range set {
		items = append(items, riskFrameworkItem{
			RiskFrameworkID: idStr(fw.ID),
			Handle:          fw.Handle,
			Name:            fw.Name,
			Short:           fw.Meta.Short,
			Values:          len(fw.Meta.Values),
		})
	}

	return toolkit.JSONResultWith(map[string]any{
		"riskFrameworks": items,
		"builtIn": []map[string]string{{
			"handle": sysTypes.ProjectRiskFrameworkRights,
			"name":   "Fundamental rights (EU Charter; the FRIA taxonomy)",
		}},
		"nextPageCursor": out.NextPage,
	}, riskLinks(projectID))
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
	fw = fw.Clone()
	if err = applyRiskFrameworkArgs(fw, args); err != nil {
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
		return nil, toolkit.Errf("risk framework delete", err)
	}
	return toolkit.TextResult("risk framework %d (%q) deleted from project %d", fw.ID, fw.Handle, projectID), nil
}

func riskFrameworkInProject(ctx context.Context, projectID, id uint64) (*sysTypes.ProjectRiskFramework, error) {
	fw, err := riskFrameworkService().FindByID(ctx, id)
	if err != nil {
		return nil, toolkit.Errf("risk framework lookup", err)
	}
	return fw, sameProject("risk framework", id, fw.ProjectID, projectID)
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
	setText(args, "icon", &fw.Meta.Icon)
	setText(args, "color", &fw.Meta.Color)
	if err = setList(args, "chapters", &fw.Meta.Chapters); err != nil {
		return
	}
	if err = setList(args, "values", &fw.Meta.Values); err != nil {
		return
	}
	if err = setList(args, "parties", &fw.Meta.Parties); err != nil {
		return
	}
	if err = setList(args, "groups", &fw.Meta.Groups); err != nil {
		return
	}
	if err = setList(args, "triggersHarm", &fw.Meta.TriggersHarm); err != nil {
		return
	}
	if err = setList(args, "vectorsHarm", &fw.Meta.VectorsHarm); err != nil {
		return
	}
	if err = setList(args, "triggersBenefit", &fw.Meta.TriggersBenefit); err != nil {
		return
	}
	if err = setList(args, "vectorsBenefit", &fw.Meta.VectorsBenefit); err != nil {
		return
	}
	setText(args, "framingHarm", &fw.Meta.FramingHarm)
	setText(args, "framingBenefit", &fw.Meta.FramingBenefit)
	return setJSON(args, "labels", "a JSON object", &fw.Meta.Labels)
}

// --- members ---

type projectMemberItem struct {
	UserID     string `json:"userID"`
	Name       string `json:"name,omitempty"`
	Handle     string `json:"handle,omitempty"`
	Email      string `json:"email,omitempty"`
	RolePreset string `json:"rolePreset"`
}

func (h *projectHandler) memberLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	f := sysTypes.ProjectMemberFilter{
		ProjectID:  projectID,
		RolePreset: sysTypes.ProjectMemberRole(strings.TrimSpace(toolkit.Str(args, "rolePreset"))),
	}
	if f.RolePreset != "" && !f.RolePreset.Valid() {
		return nil, fmt.Errorf("unknown rolePreset %q", f.RolePreset)
	}
	if f.Paging, err = paging(args); err != nil {
		return nil, err
	}

	set, out, err := searchProjectMembers(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("project member list", err)
	}

	members := make([]projectMemberItem, 0, len(set))
	ids := make([]string, 0, len(set))
	for _, m := range set {
		members = append(members, projectMemberItem{UserID: idStr(m.UserID), RolePreset: string(m.RolePreset)})
		ids = append(ids, idStr(m.UserID))
	}

	res := map[string]any{
		"projectID":      idStr(projectID),
		"members":        members,
		"nextPageCursor": out.NextPage,
	}

	// A member list without names is still the answer to "who may own this";
	// a user search the caller may not run degrades it rather than failing it.
	if len(ids) > 0 {
		uu, uErr := findUsers(ctx, ids)
		if uErr != nil {
			res["note"] = "names could not be resolved: " + uErr.Error()
		}
		byID := make(map[string]*sysTypes.User, len(uu))
		for _, u := range uu {
			byID[idStr(u.ID)] = u
		}
		for i := range members {
			if u := byID[members[i].UserID]; u != nil {
				members[i].Name = u.Name
				members[i].Handle = u.Handle
				members[i].Email = u.Email
			}
		}
	}

	return toolkit.JSONResult(res)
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
	for _, a := range allowed {
		if v == a {
			*dst = v
			return nil
		}
	}
	return fmt.Errorf("%s must be one of %s; got %q", key, strings.Join(allowed, ", "), v)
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

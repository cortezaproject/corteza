package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"database/sql/driver"
	"encoding/json"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/sql"
	"reflect"
	"strconv"
	"time"
)

type (
	Agent struct {
		ID        uint64                           `json:"agentID,string"`
		TenantID  uint64                           `json:"tenantID,string,omitempty"`
		ProjectID uint64                           `json:"projectID,string,omitempty"`
		Handle    string                           `json:"handle"`
		Status    string                           `json:"status"`
		Revision  int                              `json:"revision"`
		Meta      AgentMeta                        `json:"meta"`
		Behavior  AgentBehavior                    `json:"behavior"`
		Execution AgentExecution                   `json:"execution"`
		Access    AgentAccess                      `json:"access"`
		CreatedAt time.Time                        `json:"createdAt,omitempty"`
		UpdatedAt *time.Time                       `json:"updatedAt,omitempty"`
		DeletedAt *time.Time                       `json:"deletedAt,omitempty"`
		CreatedBy uint64                           `json:"createdBy,string"`
		UpdatedBy uint64                           `json:"updatedBy,string,omitempty"`
		DeletedBy uint64                           `json:"deletedBy,string,omitempty"`
		Labels    map[string]labelTypes.LabelValue `json:"labels,omitempty"`
	}

	AgentMeta struct {
		Short         string     `json:"short"`
		Description   string     `json:"description,omitempty"`
		Offer         AgentOffer `json:"offer"`
		System        string     `json:"system,omitempty"`
		Icon          string     `json:"icon,omitempty"`
		Color         string     `json:"color,omitempty"`
		HideReasoning bool       `json:"hideReasoning,omitempty"`
		HideToolUsage bool       `json:"hideToolUsage,omitempty"`
		HideViews     bool       `json:"hideViews,omitempty"`
		AcceptFiles   *bool      `json:"acceptFiles,omitempty"`
		ReadScans     *bool      `json:"readScans,omitempty"`
	}

	AgentOffer struct {
		Everyone bool     `json:"everyone,omitempty"`
		Roles    []string `json:"roles,omitempty"`
		Users    []string `json:"users,omitempty"`
		NotIn    []string `json:"notIn,omitempty"`
	}

	AgentBehavior struct {
		SystemPrompt   string              `json:"systemPrompt,omitempty"`
		Rules          []string            `json:"rules,omitempty"`
		PlatformRules  AgentPlatformRules  `json:"platformRules,omitempty"`
		KnowledgeBases KnowledgeBaseIDList `json:"knowledgeBases,omitempty"`
	}

	AgentPlatformRules struct {
		Grounding      *bool `json:"grounding,omitempty"`
		Citations      *bool `json:"citations,omitempty"`
		ConfirmDeletes *bool `json:"confirmDeletes,omitempty"`
	}

	AgentExecution struct {
		Model  AgentExecutionModel  `json:"model"`
		Limits AgentExecutionLimits `json:"limits"`
	}

	AgentExecutionModel struct {
		LLMProviderID uint64   `json:"llmProviderID,string,omitempty"`
		Model         string   `json:"model,omitempty"`
		Temperature   *float64 `json:"temperature,omitempty"`
		Effort        string   `json:"effort,omitempty"`
	}

	AgentExecutionLimits struct {
		MaxIterations  int     `json:"maxIterations,omitempty"`
		Timeout        string  `json:"timeout"`
		SoftLimitRatio float64 `json:"softLimitRatio,omitempty"`
		Budget         int     `json:"budget"`
		OutputTokens   int     `json:"outputTokens"`
	}

	AgentAccess struct {
		Tools []AgentAccessTool  `json:"tools,omitempty"`
		Allow []AgentAccessAllow `json:"allow,omitempty"`
	}

	AgentAccessTool struct {
		Name        string                 `json:"name"`
		Group       string                 `json:"group,omitempty"`
		MaxRisk     string                 `json:"maxRisk,omitempty"`
		Permission  string                 `json:"permission,omitempty"`
		Description string                 `json:"description"`
		Allow       []AgentAccessAllow     `json:"allow"`
		Context     AgentAccessToolContext `json:"context,omitempty"`
	}

	AgentAccessToolContext struct {
		Defaults  map[string]any `json:"defaults,omitempty"`
		Overrides map[string]any `json:"overrides,omitempty"`
	}

	AgentAccessAllow struct {
		NamespaceID uint64            `json:"namespaceID,string"`
		ModuleIDs   AgentAccessIDList `json:"moduleIDs"`
	}

	// AgentAccessIDList is a []uint64 that serializes each element as a JSON string.
	AgentAccessIDList []uint64
)

func (r Agent) Clone() *Agent {
	dup := r
	dup.Meta = *r.Meta.Clone()

	dup.Behavior = *r.Behavior.Clone()

	dup.Execution = *r.Execution.Clone()

	dup.Access = *r.Access.Clone()

	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	if r.DeletedAt != nil {
		v := *r.DeletedAt
		dup.DeletedAt = &v
	}

	if r.Labels != nil {
		dup.Labels = make(map[string]labelTypes.LabelValue, len(r.Labels))
		for k, v := range r.Labels {
			dup.Labels[k] = v
		}
	}
	return &dup
}

func (r Agent) Diff(cmp *Agent) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &Agent{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "agentID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.Handle != cmp.Handle {
		out = append(out, &revisions.Change{Key: "handle", Old: []any{cmp.Handle}, New: []any{r.Handle}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Revision != cmp.Revision {
		out = append(out, &revisions.Change{Key: "revision", Old: []any{cmp.Revision}, New: []any{r.Revision}})
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
		out = append(out, c)
	}

	for _, c := range r.Behavior.Diff(&cmp.Behavior) {
		c.Key = "behavior." + c.Key
		out = append(out, c)
	}

	for _, c := range r.Execution.Diff(&cmp.Execution) {
		c.Key = "execution." + c.Key
		out = append(out, c)
	}

	for _, c := range r.Access.Diff(&cmp.Access) {
		c.Key = "access." + c.Key
		out = append(out, c)
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.UpdatedAt, cmp.UpdatedAt) {
		out = append(out, &revisions.Change{Key: "updatedAt", Old: []any{cmp.UpdatedAt}, New: []any{r.UpdatedAt}})
	}

	if !reflect.DeepEqual(r.DeletedAt, cmp.DeletedAt) {
		out = append(out, &revisions.Change{Key: "deletedAt", Old: []any{cmp.DeletedAt}, New: []any{r.DeletedAt}})
	}

	if r.CreatedBy != cmp.CreatedBy {
		out = append(out, &revisions.Change{Key: "createdBy", Old: []any{cmp.CreatedBy}, New: []any{r.CreatedBy}})
	}

	if r.UpdatedBy != cmp.UpdatedBy {
		out = append(out, &revisions.Change{Key: "updatedBy", Old: []any{cmp.UpdatedBy}, New: []any{r.UpdatedBy}})
	}

	if r.DeletedBy != cmp.DeletedBy {
		out = append(out, &revisions.Change{Key: "deletedBy", Old: []any{cmp.DeletedBy}, New: []any{r.DeletedBy}})
	}

	if !reflect.DeepEqual(r.Labels, cmp.Labels) {
		out = append(out, &revisions.Change{Key: "labels", Old: []any{cmp.Labels}, New: []any{r.Labels}})
	}
	return out
}

func (r AgentMeta) Clone() *AgentMeta {
	dup := r
	dup.Offer = *r.Offer.Clone()

	if r.AcceptFiles != nil {
		v := *r.AcceptFiles
		dup.AcceptFiles = &v
	}

	if r.ReadScans != nil {
		v := *r.ReadScans
		dup.ReadScans = &v
	}

	return &dup
}

func (r AgentMeta) Diff(cmp *AgentMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentMeta{}
	}
	if r.Short != cmp.Short {
		out = append(out, &revisions.Change{Key: "short", Old: []any{cmp.Short}, New: []any{r.Short}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	for _, c := range r.Offer.Diff(&cmp.Offer) {
		c.Key = "offer." + c.Key
		out = append(out, c)
	}

	if r.System != cmp.System {
		out = append(out, &revisions.Change{Key: "system", Old: []any{cmp.System}, New: []any{r.System}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	if r.HideReasoning != cmp.HideReasoning {
		out = append(out, &revisions.Change{Key: "hideReasoning", Old: []any{cmp.HideReasoning}, New: []any{r.HideReasoning}})
	}

	if r.HideToolUsage != cmp.HideToolUsage {
		out = append(out, &revisions.Change{Key: "hideToolUsage", Old: []any{cmp.HideToolUsage}, New: []any{r.HideToolUsage}})
	}

	if r.HideViews != cmp.HideViews {
		out = append(out, &revisions.Change{Key: "hideViews", Old: []any{cmp.HideViews}, New: []any{r.HideViews}})
	}

	if !reflect.DeepEqual(r.AcceptFiles, cmp.AcceptFiles) {
		out = append(out, &revisions.Change{Key: "acceptFiles", Old: []any{cmp.AcceptFiles}, New: []any{r.AcceptFiles}})
	}

	if !reflect.DeepEqual(r.ReadScans, cmp.ReadScans) {
		out = append(out, &revisions.Change{Key: "readScans", Old: []any{cmp.ReadScans}, New: []any{r.ReadScans}})
	}

	return out
}

func (r *AgentMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentOffer) Clone() *AgentOffer {
	dup := r
	if r.Roles != nil {
		dup.Roles = make([]string, len(r.Roles))
		copy(dup.Roles, r.Roles)
	}

	if r.Users != nil {
		dup.Users = make([]string, len(r.Users))
		copy(dup.Users, r.Users)
	}

	if r.NotIn != nil {
		dup.NotIn = make([]string, len(r.NotIn))
		copy(dup.NotIn, r.NotIn)
	}

	return &dup
}

func (r AgentOffer) Diff(cmp *AgentOffer) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentOffer{}
	}
	if r.Everyone != cmp.Everyone {
		out = append(out, &revisions.Change{Key: "everyone", Old: []any{cmp.Everyone}, New: []any{r.Everyone}})
	}

	if !reflect.DeepEqual(r.Roles, cmp.Roles) {
		out = append(out, &revisions.Change{Key: "roles", Old: []any{cmp.Roles}, New: []any{r.Roles}})
	}

	if !reflect.DeepEqual(r.Users, cmp.Users) {
		out = append(out, &revisions.Change{Key: "users", Old: []any{cmp.Users}, New: []any{r.Users}})
	}

	if !reflect.DeepEqual(r.NotIn, cmp.NotIn) {
		out = append(out, &revisions.Change{Key: "notIn", Old: []any{cmp.NotIn}, New: []any{r.NotIn}})
	}

	return out
}

func (r *AgentOffer) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentOffer) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentBehavior) Clone() *AgentBehavior {
	dup := r
	if r.Rules != nil {
		dup.Rules = make([]string, len(r.Rules))
		copy(dup.Rules, r.Rules)
	}

	dup.PlatformRules = *r.PlatformRules.Clone()

	return &dup
}

func (r AgentBehavior) Diff(cmp *AgentBehavior) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentBehavior{}
	}
	if r.SystemPrompt != cmp.SystemPrompt {
		out = append(out, &revisions.Change{Key: "systemPrompt", Old: []any{cmp.SystemPrompt}, New: []any{r.SystemPrompt}})
	}

	if !reflect.DeepEqual(r.Rules, cmp.Rules) {
		out = append(out, &revisions.Change{Key: "rules", Old: []any{cmp.Rules}, New: []any{r.Rules}})
	}

	for _, c := range r.PlatformRules.Diff(&cmp.PlatformRules) {
		c.Key = "platformRules." + c.Key
		out = append(out, c)
	}

	if !reflect.DeepEqual(r.KnowledgeBases, cmp.KnowledgeBases) {
		out = append(out, &revisions.Change{Key: "knowledgeBases", Old: []any{cmp.KnowledgeBases}, New: []any{r.KnowledgeBases}})
	}

	return out
}

func (r *AgentBehavior) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentBehavior) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentPlatformRules) Clone() *AgentPlatformRules {
	dup := r
	if r.Grounding != nil {
		v := *r.Grounding
		dup.Grounding = &v
	}

	if r.Citations != nil {
		v := *r.Citations
		dup.Citations = &v
	}

	if r.ConfirmDeletes != nil {
		v := *r.ConfirmDeletes
		dup.ConfirmDeletes = &v
	}

	return &dup
}

func (r AgentPlatformRules) Diff(cmp *AgentPlatformRules) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentPlatformRules{}
	}
	if !reflect.DeepEqual(r.Grounding, cmp.Grounding) {
		out = append(out, &revisions.Change{Key: "grounding", Old: []any{cmp.Grounding}, New: []any{r.Grounding}})
	}

	if !reflect.DeepEqual(r.Citations, cmp.Citations) {
		out = append(out, &revisions.Change{Key: "citations", Old: []any{cmp.Citations}, New: []any{r.Citations}})
	}

	if !reflect.DeepEqual(r.ConfirmDeletes, cmp.ConfirmDeletes) {
		out = append(out, &revisions.Change{Key: "confirmDeletes", Old: []any{cmp.ConfirmDeletes}, New: []any{r.ConfirmDeletes}})
	}

	return out
}

func (r *AgentPlatformRules) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentPlatformRules) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentExecution) Clone() *AgentExecution {
	dup := r
	dup.Model = *r.Model.Clone()

	dup.Limits = *r.Limits.Clone()

	return &dup
}

func (r AgentExecution) Diff(cmp *AgentExecution) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentExecution{}
	}
	for _, c := range r.Model.Diff(&cmp.Model) {
		c.Key = "model." + c.Key
		out = append(out, c)
	}

	for _, c := range r.Limits.Diff(&cmp.Limits) {
		c.Key = "limits." + c.Key
		out = append(out, c)
	}

	return out
}

func (r *AgentExecution) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentExecution) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentExecutionModel) Clone() *AgentExecutionModel {
	dup := r
	if r.Temperature != nil {
		v := *r.Temperature
		dup.Temperature = &v
	}

	return &dup
}

func (r AgentExecutionModel) Diff(cmp *AgentExecutionModel) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentExecutionModel{}
	}
	if r.LLMProviderID != cmp.LLMProviderID {
		out = append(out, &revisions.Change{Key: "llmProviderID", Old: []any{cmp.LLMProviderID}, New: []any{r.LLMProviderID}})
	}

	if r.Model != cmp.Model {
		out = append(out, &revisions.Change{Key: "model", Old: []any{cmp.Model}, New: []any{r.Model}})
	}

	if !reflect.DeepEqual(r.Temperature, cmp.Temperature) {
		out = append(out, &revisions.Change{Key: "temperature", Old: []any{cmp.Temperature}, New: []any{r.Temperature}})
	}

	if r.Effort != cmp.Effort {
		out = append(out, &revisions.Change{Key: "effort", Old: []any{cmp.Effort}, New: []any{r.Effort}})
	}

	return out
}

func (r *AgentExecutionModel) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentExecutionModel) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentExecutionLimits) Clone() *AgentExecutionLimits {
	dup := r
	return &dup
}

func (r AgentExecutionLimits) Diff(cmp *AgentExecutionLimits) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentExecutionLimits{}
	}
	if r.MaxIterations != cmp.MaxIterations {
		out = append(out, &revisions.Change{Key: "maxIterations", Old: []any{cmp.MaxIterations}, New: []any{r.MaxIterations}})
	}

	if r.Timeout != cmp.Timeout {
		out = append(out, &revisions.Change{Key: "timeout", Old: []any{cmp.Timeout}, New: []any{r.Timeout}})
	}

	if r.SoftLimitRatio != cmp.SoftLimitRatio {
		out = append(out, &revisions.Change{Key: "softLimitRatio", Old: []any{cmp.SoftLimitRatio}, New: []any{r.SoftLimitRatio}})
	}

	if r.Budget != cmp.Budget {
		out = append(out, &revisions.Change{Key: "budget", Old: []any{cmp.Budget}, New: []any{r.Budget}})
	}

	if r.OutputTokens != cmp.OutputTokens {
		out = append(out, &revisions.Change{Key: "outputTokens", Old: []any{cmp.OutputTokens}, New: []any{r.OutputTokens}})
	}

	return out
}

func (r *AgentExecutionLimits) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentExecutionLimits) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentAccess) Clone() *AgentAccess {
	dup := r
	if r.Tools != nil {
		dup.Tools = make([]AgentAccessTool, len(r.Tools))
		for i := range r.Tools {
			dup.Tools[i] = *r.Tools[i].Clone()
		}
	}

	if r.Allow != nil {
		dup.Allow = make([]AgentAccessAllow, len(r.Allow))
		for i := range r.Allow {
			dup.Allow[i] = *r.Allow[i].Clone()
		}
	}

	return &dup
}

func (r AgentAccess) Diff(cmp *AgentAccess) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentAccess{}
	}
	if !reflect.DeepEqual(r.Tools, cmp.Tools) {
		out = append(out, &revisions.Change{Key: "tools", Old: []any{cmp.Tools}, New: []any{r.Tools}})
	}

	if !reflect.DeepEqual(r.Allow, cmp.Allow) {
		out = append(out, &revisions.Change{Key: "allow", Old: []any{cmp.Allow}, New: []any{r.Allow}})
	}

	return out
}

func (r *AgentAccess) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentAccess) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentAccessTool) Clone() *AgentAccessTool {
	dup := r
	if r.Allow != nil {
		dup.Allow = make([]AgentAccessAllow, len(r.Allow))
		for i := range r.Allow {
			dup.Allow[i] = *r.Allow[i].Clone()
		}
	}

	dup.Context = *r.Context.Clone()

	return &dup
}

func (r AgentAccessTool) Diff(cmp *AgentAccessTool) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentAccessTool{}
	}
	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Group != cmp.Group {
		out = append(out, &revisions.Change{Key: "group", Old: []any{cmp.Group}, New: []any{r.Group}})
	}

	if r.MaxRisk != cmp.MaxRisk {
		out = append(out, &revisions.Change{Key: "maxRisk", Old: []any{cmp.MaxRisk}, New: []any{r.MaxRisk}})
	}

	if r.Permission != cmp.Permission {
		out = append(out, &revisions.Change{Key: "permission", Old: []any{cmp.Permission}, New: []any{r.Permission}})
	}

	if r.Description != cmp.Description {
		out = append(out, &revisions.Change{Key: "description", Old: []any{cmp.Description}, New: []any{r.Description}})
	}

	if !reflect.DeepEqual(r.Allow, cmp.Allow) {
		out = append(out, &revisions.Change{Key: "allow", Old: []any{cmp.Allow}, New: []any{r.Allow}})
	}

	for _, c := range r.Context.Diff(&cmp.Context) {
		c.Key = "context." + c.Key
		out = append(out, c)
	}

	return out
}

func (r *AgentAccessTool) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentAccessTool) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentAccessToolContext) Clone() *AgentAccessToolContext {
	dup := r
	if r.Defaults != nil {
		dup.Defaults = make(map[string]any, len(r.Defaults))
		for k, v := range r.Defaults {
			dup.Defaults[k] = v
		}
	}

	if r.Overrides != nil {
		dup.Overrides = make(map[string]any, len(r.Overrides))
		for k, v := range r.Overrides {
			dup.Overrides[k] = v
		}
	}

	return &dup
}

func (r AgentAccessToolContext) Diff(cmp *AgentAccessToolContext) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentAccessToolContext{}
	}
	if !reflect.DeepEqual(r.Defaults, cmp.Defaults) {
		out = append(out, &revisions.Change{Key: "defaults", Old: []any{cmp.Defaults}, New: []any{r.Defaults}})
	}

	if !reflect.DeepEqual(r.Overrides, cmp.Overrides) {
		out = append(out, &revisions.Change{Key: "overrides", Old: []any{cmp.Overrides}, New: []any{r.Overrides}})
	}

	return out
}

func (r *AgentAccessToolContext) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentAccessToolContext) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AgentAccessAllow) Clone() *AgentAccessAllow {
	dup := r
	return &dup
}

func (r AgentAccessAllow) Diff(cmp *AgentAccessAllow) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AgentAccessAllow{}
	}
	if r.NamespaceID != cmp.NamespaceID {
		out = append(out, &revisions.Change{Key: "namespaceID", Old: []any{cmp.NamespaceID}, New: []any{r.NamespaceID}})
	}

	if !reflect.DeepEqual(r.ModuleIDs, cmp.ModuleIDs) {
		out = append(out, &revisions.Change{Key: "moduleIDs", Old: []any{cmp.ModuleIDs}, New: []any{r.ModuleIDs}})
	}

	return out
}

func (r *AgentAccessAllow) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AgentAccessAllow) Value() (driver.Value, error) { return json.Marshal(r) }

func (ll AgentAccessIDList) MarshalJSON() ([]byte, error) {
	ss := make([]string, len(ll))
	for i, id := range ll {
		ss[i] = strconv.FormatUint(id, 10)
	}
	return json.Marshal(ss)
}

func (ll *AgentAccessIDList) UnmarshalJSON(data []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*ll = make(AgentAccessIDList, 0, len(raw))
	for _, r := range raw {
		s := string(r)
		if len(s) >= 2 && s[0] == '"' {
			s = s[1 : len(s)-1]
		}
		id, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return err
		}
		*ll = append(*ll, id)
	}
	return nil
}

func ParseAgentMeta(ss []string) (p AgentMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

func ParseAgentBehavior(ss []string) (p AgentBehavior, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

func ParseAgentExecution(ss []string) (p AgentExecution, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

func ParseAgentAccess(ss []string) (p AgentAccess, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

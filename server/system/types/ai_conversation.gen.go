package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"database/sql/driver"
	"encoding/json"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/sql"
	"reflect"
	"time"
)

type (
	AiConversation struct {
		ID           uint64                 `json:"aiConversationID,string"`
		TenantID     uint64                 `json:"tenantID,string,omitempty"`
		ProjectID    uint64                 `json:"projectID,string,omitempty"`
		AgentID      uint64                 `json:"agentID,string"`
		Messages     AiConversationMessages `json:"messages"`
		SystemPrompt string                 `json:"systemPrompt,omitempty"`
		Title        string                 `json:"title,omitempty"`
		TokenCount   int                    `json:"tokenCount"`
		CreatedAt    time.Time              `json:"createdAt,omitempty"`
		UpdatedAt    *time.Time             `json:"updatedAt,omitempty"`
		DeletedAt    *time.Time             `json:"deletedAt,omitempty"`
		CreatedBy    uint64                 `json:"createdBy,string"`
		UpdatedBy    uint64                 `json:"updatedBy,string,omitempty"`
		DeletedBy    uint64                 `json:"deletedBy,string,omitempty"`
	}

	AiConversationMessage struct {
		Role        string                     `json:"role"`
		Content     string                     `json:"content"`
		Operator    string                     `json:"operator,omitempty"`
		ToolCalls   []AiConversationToolCall   `json:"toolCalls,omitempty"`
		ToolResults []AiConversationToolResult `json:"toolResults,omitempty"`
		Native      *AiConversationNative      `json:"native,omitempty"`
		Thinking    string                     `json:"thinking,omitempty"`
		CreatedAt   *time.Time                 `json:"createdAt,omitempty"`
		Code        string                     `json:"code,omitempty"`
		Detail      map[string]string          `json:"detail,omitempty"`
		Sources     []AiConversationSource     `json:"sources,omitempty"`
		Files       []AiConversationFile       `json:"files,omitempty"`
	}

	AiConversationFile struct {
		AttachmentID uint64 `json:"attachmentID,string"`
		Name         string `json:"name"`
		Mimetype     string `json:"mimetype,omitempty"`
		Size         int64  `json:"size,omitempty"`
		Text         string `json:"text"`
		Cut          bool   `json:"cut,omitempty"`
	}

	AiConversationSource struct {
		N               int    `json:"n"`
		Kind            string `json:"kind"`
		Title           string `json:"title"`
		Ref             string `json:"ref,omitempty"`
		Heading         string `json:"heading,omitempty"`
		Text            string `json:"text"`
		URL             string `json:"url,omitempty"`
		KnowledgeBaseID uint64 `json:"knowledgeBaseID,string"`
		SourceID        uint64 `json:"sourceID,string,omitempty"`
		AttachmentID    uint64 `json:"attachmentID,string,omitempty"`
		NamespaceID     uint64 `json:"namespaceID,string,omitempty"`
		ModuleID        uint64 `json:"moduleID,string,omitempty"`
		RecordID        uint64 `json:"recordID,string,omitempty"`
		Cited           bool   `json:"cited,omitempty"`
	}

	AiConversationNative struct {
		API   string `json:"api"`
		Model string `json:"model"`
		Data  string `json:"data"`
	}

	AiConversationToolCall struct {
		CallID string `json:"callID"`
		Name   string `json:"name"`
		Data   string `json:"data"`
	}

	AiConversationToolResult struct {
		CallID string                  `json:"callID"`
		Data   string                  `json:"data"`
		Error  string                  `json:"error,omitempty"`
		View   *AiConversationToolView `json:"view,omitempty"`
	}

	AiConversationToolView struct {
		Resource string `json:"resource"`
		Data     any    `json:"data,omitempty"`
		Shown    string `json:"-"`
	}
)

func (r AiConversation) Clone() *AiConversation {
	dup := r
	if r.UpdatedAt != nil {
		v := *r.UpdatedAt
		dup.UpdatedAt = &v
	}

	if r.DeletedAt != nil {
		v := *r.DeletedAt
		dup.DeletedAt = &v
	}

	return &dup
}

func (r AiConversation) Diff(cmp *AiConversation) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversation{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "aiConversationID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.ProjectID != cmp.ProjectID {
		out = append(out, &revisions.Change{Key: "projectID", Old: []any{cmp.ProjectID}, New: []any{r.ProjectID}})
	}

	if r.AgentID != cmp.AgentID {
		out = append(out, &revisions.Change{Key: "agentID", Old: []any{cmp.AgentID}, New: []any{r.AgentID}})
	}

	if !reflect.DeepEqual(r.Messages, cmp.Messages) {
		out = append(out, &revisions.Change{Key: "messages", Old: []any{cmp.Messages}, New: []any{r.Messages}})
	}

	if r.SystemPrompt != cmp.SystemPrompt {
		out = append(out, &revisions.Change{Key: "systemPrompt", Old: []any{cmp.SystemPrompt}, New: []any{r.SystemPrompt}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.TokenCount != cmp.TokenCount {
		out = append(out, &revisions.Change{Key: "tokenCount", Old: []any{cmp.TokenCount}, New: []any{r.TokenCount}})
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

	return out
}

func (r AiConversationMessage) Clone() *AiConversationMessage {
	dup := r
	if r.ToolCalls != nil {
		dup.ToolCalls = make([]AiConversationToolCall, len(r.ToolCalls))
		for i := range r.ToolCalls {
			dup.ToolCalls[i] = *r.ToolCalls[i].Clone()
		}
	}

	if r.ToolResults != nil {
		dup.ToolResults = make([]AiConversationToolResult, len(r.ToolResults))
		for i := range r.ToolResults {
			dup.ToolResults[i] = *r.ToolResults[i].Clone()
		}
	}

	if r.Native != nil {
		dup.Native = r.Native.Clone()
	}

	if r.CreatedAt != nil {
		v := *r.CreatedAt
		dup.CreatedAt = &v
	}

	if r.Detail != nil {
		dup.Detail = make(map[string]string, len(r.Detail))
		for k, v := range r.Detail {
			dup.Detail[k] = v
		}
	}

	if r.Sources != nil {
		dup.Sources = make([]AiConversationSource, len(r.Sources))
		for i := range r.Sources {
			dup.Sources[i] = *r.Sources[i].Clone()
		}
	}

	if r.Files != nil {
		dup.Files = make([]AiConversationFile, len(r.Files))
		for i := range r.Files {
			dup.Files[i] = *r.Files[i].Clone()
		}
	}

	return &dup
}

func (r AiConversationMessage) Diff(cmp *AiConversationMessage) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversationMessage{}
	}
	if r.Role != cmp.Role {
		out = append(out, &revisions.Change{Key: "role", Old: []any{cmp.Role}, New: []any{r.Role}})
	}

	if r.Content != cmp.Content {
		out = append(out, &revisions.Change{Key: "content", Old: []any{cmp.Content}, New: []any{r.Content}})
	}

	if r.Operator != cmp.Operator {
		out = append(out, &revisions.Change{Key: "operator", Old: []any{cmp.Operator}, New: []any{r.Operator}})
	}

	if !reflect.DeepEqual(r.ToolCalls, cmp.ToolCalls) {
		out = append(out, &revisions.Change{Key: "toolCalls", Old: []any{cmp.ToolCalls}, New: []any{r.ToolCalls}})
	}

	if !reflect.DeepEqual(r.ToolResults, cmp.ToolResults) {
		out = append(out, &revisions.Change{Key: "toolResults", Old: []any{cmp.ToolResults}, New: []any{r.ToolResults}})
	}

	if (r.Native == nil) != (cmp.Native == nil) {
		out = append(out, &revisions.Change{Key: "native", Old: []any{cmp.Native}, New: []any{r.Native}})
	} else if r.Native != nil {
		for _, c := range r.Native.Diff(cmp.Native) {
			c.Key = "native." + c.Key
			out = append(out, c)
		}
	}

	if r.Thinking != cmp.Thinking {
		out = append(out, &revisions.Change{Key: "thinking", Old: []any{cmp.Thinking}, New: []any{r.Thinking}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if r.Code != cmp.Code {
		out = append(out, &revisions.Change{Key: "code", Old: []any{cmp.Code}, New: []any{r.Code}})
	}

	if !reflect.DeepEqual(r.Detail, cmp.Detail) {
		out = append(out, &revisions.Change{Key: "detail", Old: []any{cmp.Detail}, New: []any{r.Detail}})
	}

	if !reflect.DeepEqual(r.Sources, cmp.Sources) {
		out = append(out, &revisions.Change{Key: "sources", Old: []any{cmp.Sources}, New: []any{r.Sources}})
	}

	if !reflect.DeepEqual(r.Files, cmp.Files) {
		out = append(out, &revisions.Change{Key: "files", Old: []any{cmp.Files}, New: []any{r.Files}})
	}

	return out
}

func (r *AiConversationMessage) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AiConversationMessage) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AiConversationFile) Clone() *AiConversationFile {
	dup := r
	return &dup
}

func (r AiConversationFile) Diff(cmp *AiConversationFile) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversationFile{}
	}
	if r.AttachmentID != cmp.AttachmentID {
		out = append(out, &revisions.Change{Key: "attachmentID", Old: []any{cmp.AttachmentID}, New: []any{r.AttachmentID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Mimetype != cmp.Mimetype {
		out = append(out, &revisions.Change{Key: "mimetype", Old: []any{cmp.Mimetype}, New: []any{r.Mimetype}})
	}

	if r.Size != cmp.Size {
		out = append(out, &revisions.Change{Key: "size", Old: []any{cmp.Size}, New: []any{r.Size}})
	}

	if r.Text != cmp.Text {
		out = append(out, &revisions.Change{Key: "text", Old: []any{cmp.Text}, New: []any{r.Text}})
	}

	if r.Cut != cmp.Cut {
		out = append(out, &revisions.Change{Key: "cut", Old: []any{cmp.Cut}, New: []any{r.Cut}})
	}

	return out
}

func (r *AiConversationFile) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AiConversationFile) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AiConversationSource) Clone() *AiConversationSource {
	dup := r
	return &dup
}

func (r AiConversationSource) Diff(cmp *AiConversationSource) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversationSource{}
	}
	if r.N != cmp.N {
		out = append(out, &revisions.Change{Key: "n", Old: []any{cmp.N}, New: []any{r.N}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.Ref != cmp.Ref {
		out = append(out, &revisions.Change{Key: "ref", Old: []any{cmp.Ref}, New: []any{r.Ref}})
	}

	if r.Heading != cmp.Heading {
		out = append(out, &revisions.Change{Key: "heading", Old: []any{cmp.Heading}, New: []any{r.Heading}})
	}

	if r.Text != cmp.Text {
		out = append(out, &revisions.Change{Key: "text", Old: []any{cmp.Text}, New: []any{r.Text}})
	}

	if r.URL != cmp.URL {
		out = append(out, &revisions.Change{Key: "url", Old: []any{cmp.URL}, New: []any{r.URL}})
	}

	if r.KnowledgeBaseID != cmp.KnowledgeBaseID {
		out = append(out, &revisions.Change{Key: "knowledgeBaseID", Old: []any{cmp.KnowledgeBaseID}, New: []any{r.KnowledgeBaseID}})
	}

	if r.SourceID != cmp.SourceID {
		out = append(out, &revisions.Change{Key: "sourceID", Old: []any{cmp.SourceID}, New: []any{r.SourceID}})
	}

	if r.AttachmentID != cmp.AttachmentID {
		out = append(out, &revisions.Change{Key: "attachmentID", Old: []any{cmp.AttachmentID}, New: []any{r.AttachmentID}})
	}

	if r.NamespaceID != cmp.NamespaceID {
		out = append(out, &revisions.Change{Key: "namespaceID", Old: []any{cmp.NamespaceID}, New: []any{r.NamespaceID}})
	}

	if r.ModuleID != cmp.ModuleID {
		out = append(out, &revisions.Change{Key: "moduleID", Old: []any{cmp.ModuleID}, New: []any{r.ModuleID}})
	}

	if r.RecordID != cmp.RecordID {
		out = append(out, &revisions.Change{Key: "recordID", Old: []any{cmp.RecordID}, New: []any{r.RecordID}})
	}

	if r.Cited != cmp.Cited {
		out = append(out, &revisions.Change{Key: "cited", Old: []any{cmp.Cited}, New: []any{r.Cited}})
	}

	return out
}

func (r *AiConversationSource) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AiConversationSource) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AiConversationNative) Clone() *AiConversationNative {
	dup := r
	return &dup
}

func (r AiConversationNative) Diff(cmp *AiConversationNative) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversationNative{}
	}
	if r.API != cmp.API {
		out = append(out, &revisions.Change{Key: "api", Old: []any{cmp.API}, New: []any{r.API}})
	}

	if r.Model != cmp.Model {
		out = append(out, &revisions.Change{Key: "model", Old: []any{cmp.Model}, New: []any{r.Model}})
	}

	if r.Data != cmp.Data {
		out = append(out, &revisions.Change{Key: "data", Old: []any{cmp.Data}, New: []any{r.Data}})
	}

	return out
}

func (r *AiConversationNative) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AiConversationNative) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AiConversationToolCall) Clone() *AiConversationToolCall {
	dup := r
	return &dup
}

func (r AiConversationToolCall) Diff(cmp *AiConversationToolCall) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversationToolCall{}
	}
	if r.CallID != cmp.CallID {
		out = append(out, &revisions.Change{Key: "callID", Old: []any{cmp.CallID}, New: []any{r.CallID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Data != cmp.Data {
		out = append(out, &revisions.Change{Key: "data", Old: []any{cmp.Data}, New: []any{r.Data}})
	}

	return out
}

func (r *AiConversationToolCall) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AiConversationToolCall) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AiConversationToolResult) Clone() *AiConversationToolResult {
	dup := r
	if r.View != nil {
		dup.View = r.View.Clone()
	}

	return &dup
}

func (r AiConversationToolResult) Diff(cmp *AiConversationToolResult) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversationToolResult{}
	}
	if r.CallID != cmp.CallID {
		out = append(out, &revisions.Change{Key: "callID", Old: []any{cmp.CallID}, New: []any{r.CallID}})
	}

	if r.Data != cmp.Data {
		out = append(out, &revisions.Change{Key: "data", Old: []any{cmp.Data}, New: []any{r.Data}})
	}

	if r.Error != cmp.Error {
		out = append(out, &revisions.Change{Key: "error", Old: []any{cmp.Error}, New: []any{r.Error}})
	}

	if (r.View == nil) != (cmp.View == nil) {
		out = append(out, &revisions.Change{Key: "view", Old: []any{cmp.View}, New: []any{r.View}})
	} else if r.View != nil {
		for _, c := range r.View.Diff(cmp.View) {
			c.Key = "view." + c.Key
			out = append(out, c)
		}
	}

	return out
}

func (r *AiConversationToolResult) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AiConversationToolResult) Value() (driver.Value, error) { return json.Marshal(r) }

func (r AiConversationToolView) Clone() *AiConversationToolView {
	dup := r
	return &dup
}

func (r AiConversationToolView) Diff(cmp *AiConversationToolView) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &AiConversationToolView{}
	}
	if r.Resource != cmp.Resource {
		out = append(out, &revisions.Change{Key: "resource", Old: []any{cmp.Resource}, New: []any{r.Resource}})
	}

	if !reflect.DeepEqual(r.Data, cmp.Data) {
		out = append(out, &revisions.Change{Key: "data", Old: []any{cmp.Data}, New: []any{r.Data}})
	}

	return out
}

func (r *AiConversationToolView) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r AiConversationToolView) Value() (driver.Value, error) { return json.Marshal(r) }

func (m *AiConversationMessages) Scan(src any) error          { return sql.ParseJSON(src, m) }
func (m AiConversationMessages) Value() (driver.Value, error) { return json.Marshal(m) }

func ParseAiConversationMessages(ss []string) (p AiConversationMessages, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

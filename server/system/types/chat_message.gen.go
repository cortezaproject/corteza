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
	ChatMessage struct {
		ID        uint64          `json:"messageID,string"`
		TenantID  uint64          `json:"tenantID,string,omitempty"`
		RoomID    uint64          `json:"roomID,string"`
		Seq       int             `json:"seq"`
		Body      string          `json:"body"`
		Meta      ChatMessageMeta `json:"meta"`
		CreatedAt time.Time       `json:"createdAt,omitempty"`
		UpdatedAt *time.Time      `json:"updatedAt,omitempty"`
		DeletedAt *time.Time      `json:"deletedAt,omitempty"`
		CreatedBy uint64          `json:"createdBy,string"`
	}

	ChatMessageMeta struct {
		Mentioned   []string            `json:"mentioned,omitempty"`
		Attachments []ChatAttachment    `json:"attachments,omitempty"`
		Assistant   *ChatAssistantReply `json:"assistant,omitempty"`
		ReplyTo     string              `json:"replyTo,omitempty"`
	}

	ChatAssistantReply struct {
		AgentID    string              `json:"agentID"`
		Name       string              `json:"name"`
		System     string              `json:"system,omitempty"`
		Icon       string              `json:"icon,omitempty"`
		Color      string              `json:"color,omitempty"`
		AskedBy    string              `json:"askedBy"`
		AskedIn    string              `json:"askedIn"`
		Status     string              `json:"status"`
		Reason     string              `json:"reason,omitempty"`
		Steps      []ChatAssistantStep `json:"steps,omitempty"`
		Views      []ChatAssistantView `json:"views,omitempty"`
		DurationMs int                 `json:"durationMs,omitempty"`
	}

	ChatAssistantView struct {
		Resource string `json:"resource"`
		Data     any    `json:"data,omitempty"`
		Result   string `json:"result"`
	}

	ChatAssistantStep struct {
		Tool   string `json:"tool"`
		Title  string `json:"title,omitempty"`
		Status string `json:"status"`
	}

	ChatAttachment struct {
		AttachmentID string `json:"attachmentID"`
		Name         string `json:"name"`
		Size         int64  `json:"size"`
		Mimetype     string `json:"mimetype"`
		Width        int    `json:"width,omitempty"`
		Height       int    `json:"height,omitempty"`
		Preview      bool   `json:"preview,omitempty"`
		Removed      bool   `json:"removed,omitempty"`
	}
)

func (r ChatMessage) Clone() *ChatMessage {
	dup := r
	dup.Meta = *r.Meta.Clone()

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

func (r ChatMessage) Diff(cmp *ChatMessage) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatMessage{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "messageID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.RoomID != cmp.RoomID {
		out = append(out, &revisions.Change{Key: "roomID", Old: []any{cmp.RoomID}, New: []any{r.RoomID}})
	}

	if r.Seq != cmp.Seq {
		out = append(out, &revisions.Change{Key: "seq", Old: []any{cmp.Seq}, New: []any{r.Seq}})
	}

	if r.Body != cmp.Body {
		out = append(out, &revisions.Change{Key: "body", Old: []any{cmp.Body}, New: []any{r.Body}})
	}

	for _, c := range r.Meta.Diff(&cmp.Meta) {
		c.Key = "meta." + c.Key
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

	return out
}

func (r ChatMessageMeta) Clone() *ChatMessageMeta {
	dup := r
	if r.Mentioned != nil {
		dup.Mentioned = make([]string, len(r.Mentioned))
		copy(dup.Mentioned, r.Mentioned)
	}

	if r.Attachments != nil {
		dup.Attachments = make([]ChatAttachment, len(r.Attachments))
		for i := range r.Attachments {
			dup.Attachments[i] = *r.Attachments[i].Clone()
		}
	}

	if r.Assistant != nil {
		dup.Assistant = r.Assistant.Clone()
	}

	return &dup
}

func (r ChatMessageMeta) Diff(cmp *ChatMessageMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatMessageMeta{}
	}
	if !reflect.DeepEqual(r.Mentioned, cmp.Mentioned) {
		out = append(out, &revisions.Change{Key: "mentioned", Old: []any{cmp.Mentioned}, New: []any{r.Mentioned}})
	}

	if !reflect.DeepEqual(r.Attachments, cmp.Attachments) {
		out = append(out, &revisions.Change{Key: "attachments", Old: []any{cmp.Attachments}, New: []any{r.Attachments}})
	}

	if (r.Assistant == nil) != (cmp.Assistant == nil) {
		out = append(out, &revisions.Change{Key: "assistant", Old: []any{cmp.Assistant}, New: []any{r.Assistant}})
	} else if r.Assistant != nil {
		for _, c := range r.Assistant.Diff(cmp.Assistant) {
			c.Key = "assistant." + c.Key
			out = append(out, c)
		}
	}

	if r.ReplyTo != cmp.ReplyTo {
		out = append(out, &revisions.Change{Key: "replyTo", Old: []any{cmp.ReplyTo}, New: []any{r.ReplyTo}})
	}

	return out
}

func (r *ChatMessageMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatMessageMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ChatAssistantReply) Clone() *ChatAssistantReply {
	dup := r
	if r.Steps != nil {
		dup.Steps = make([]ChatAssistantStep, len(r.Steps))
		for i := range r.Steps {
			dup.Steps[i] = *r.Steps[i].Clone()
		}
	}

	if r.Views != nil {
		dup.Views = make([]ChatAssistantView, len(r.Views))
		for i := range r.Views {
			dup.Views[i] = *r.Views[i].Clone()
		}
	}

	return &dup
}

func (r ChatAssistantReply) Diff(cmp *ChatAssistantReply) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatAssistantReply{}
	}
	if r.AgentID != cmp.AgentID {
		out = append(out, &revisions.Change{Key: "agentID", Old: []any{cmp.AgentID}, New: []any{r.AgentID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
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

	if r.AskedBy != cmp.AskedBy {
		out = append(out, &revisions.Change{Key: "askedBy", Old: []any{cmp.AskedBy}, New: []any{r.AskedBy}})
	}

	if r.AskedIn != cmp.AskedIn {
		out = append(out, &revisions.Change{Key: "askedIn", Old: []any{cmp.AskedIn}, New: []any{r.AskedIn}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	if r.Reason != cmp.Reason {
		out = append(out, &revisions.Change{Key: "reason", Old: []any{cmp.Reason}, New: []any{r.Reason}})
	}

	if !reflect.DeepEqual(r.Steps, cmp.Steps) {
		out = append(out, &revisions.Change{Key: "steps", Old: []any{cmp.Steps}, New: []any{r.Steps}})
	}

	if !reflect.DeepEqual(r.Views, cmp.Views) {
		out = append(out, &revisions.Change{Key: "views", Old: []any{cmp.Views}, New: []any{r.Views}})
	}

	if r.DurationMs != cmp.DurationMs {
		out = append(out, &revisions.Change{Key: "durationMs", Old: []any{cmp.DurationMs}, New: []any{r.DurationMs}})
	}

	return out
}

func (r *ChatAssistantReply) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatAssistantReply) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ChatAssistantView) Clone() *ChatAssistantView {
	dup := r
	return &dup
}

func (r ChatAssistantView) Diff(cmp *ChatAssistantView) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatAssistantView{}
	}
	if r.Resource != cmp.Resource {
		out = append(out, &revisions.Change{Key: "resource", Old: []any{cmp.Resource}, New: []any{r.Resource}})
	}

	if !reflect.DeepEqual(r.Data, cmp.Data) {
		out = append(out, &revisions.Change{Key: "data", Old: []any{cmp.Data}, New: []any{r.Data}})
	}

	if r.Result != cmp.Result {
		out = append(out, &revisions.Change{Key: "result", Old: []any{cmp.Result}, New: []any{r.Result}})
	}

	return out
}

func (r *ChatAssistantView) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatAssistantView) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ChatAssistantStep) Clone() *ChatAssistantStep {
	dup := r
	return &dup
}

func (r ChatAssistantStep) Diff(cmp *ChatAssistantStep) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatAssistantStep{}
	}
	if r.Tool != cmp.Tool {
		out = append(out, &revisions.Change{Key: "tool", Old: []any{cmp.Tool}, New: []any{r.Tool}})
	}

	if r.Title != cmp.Title {
		out = append(out, &revisions.Change{Key: "title", Old: []any{cmp.Title}, New: []any{r.Title}})
	}

	if r.Status != cmp.Status {
		out = append(out, &revisions.Change{Key: "status", Old: []any{cmp.Status}, New: []any{r.Status}})
	}

	return out
}

func (r *ChatAssistantStep) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatAssistantStep) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ChatAttachment) Clone() *ChatAttachment {
	dup := r
	return &dup
}

func (r ChatAttachment) Diff(cmp *ChatAttachment) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatAttachment{}
	}
	if r.AttachmentID != cmp.AttachmentID {
		out = append(out, &revisions.Change{Key: "attachmentID", Old: []any{cmp.AttachmentID}, New: []any{r.AttachmentID}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.Size != cmp.Size {
		out = append(out, &revisions.Change{Key: "size", Old: []any{cmp.Size}, New: []any{r.Size}})
	}

	if r.Mimetype != cmp.Mimetype {
		out = append(out, &revisions.Change{Key: "mimetype", Old: []any{cmp.Mimetype}, New: []any{r.Mimetype}})
	}

	if r.Width != cmp.Width {
		out = append(out, &revisions.Change{Key: "width", Old: []any{cmp.Width}, New: []any{r.Width}})
	}

	if r.Height != cmp.Height {
		out = append(out, &revisions.Change{Key: "height", Old: []any{cmp.Height}, New: []any{r.Height}})
	}

	if r.Preview != cmp.Preview {
		out = append(out, &revisions.Change{Key: "preview", Old: []any{cmp.Preview}, New: []any{r.Preview}})
	}

	if r.Removed != cmp.Removed {
		out = append(out, &revisions.Change{Key: "removed", Old: []any{cmp.Removed}, New: []any{r.Removed}})
	}

	return out
}

func (r *ChatAttachment) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatAttachment) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseChatMessageMeta(ss []string) (p ChatMessageMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

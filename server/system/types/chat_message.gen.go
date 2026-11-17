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
		Mentioned   []string         `json:"mentioned,omitempty"`
		Attachments []ChatAttachment `json:"attachments,omitempty"`
	}

	ChatAttachment struct {
		AttachmentID string `json:"attachmentID"`
		Name         string `json:"name"`
		Size         int64  `json:"size"`
		Mimetype     string `json:"mimetype"`
		Width        int    `json:"width,omitempty"`
		Height       int    `json:"height,omitempty"`
		Preview      bool   `json:"preview,omitempty"`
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

	return out
}

func (r *ChatMessageMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatMessageMeta) Value() (driver.Value, error) { return json.Marshal(r) }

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

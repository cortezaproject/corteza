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
	ChatRoom struct {
		ID            uint64       `json:"roomID,string"`
		TenantID      uint64       `json:"tenantID,string,omitempty"`
		Kind          string       `json:"kind"`
		Name          string       `json:"name"`
		DirectKey     string       `json:"directKey,omitempty"`
		LastSeq       int          `json:"lastSeq"`
		LastMessageID uint64       `json:"lastMessageID,string"`
		LastMessageAt *time.Time   `json:"lastMessageAt,omitempty"`
		Meta          ChatRoomMeta `json:"meta"`
		CreatedAt     time.Time    `json:"createdAt,omitempty"`
		UpdatedAt     *time.Time   `json:"updatedAt,omitempty"`
		DeletedAt     *time.Time   `json:"deletedAt,omitempty"`
		CreatedBy     uint64       `json:"createdBy,string"`
	}

	ChatRoomMeta struct {
		Topic     string             `json:"topic,omitempty"`
		Icon      string             `json:"icon,omitempty"`
		Color     string             `json:"color,omitempty"`
		Assistant *ChatRoomAssistant `json:"assistant,omitempty"`
	}

	ChatRoomAssistant struct {
		AgentID         string `json:"agentID,omitempty"`
		OwnContext      bool   `json:"ownContext,omitempty"`
		ContextMessages int    `json:"contextMessages,omitempty"`
	}
)

func (r ChatRoom) Clone() *ChatRoom {
	dup := r
	if r.LastMessageAt != nil {
		v := *r.LastMessageAt
		dup.LastMessageAt = &v
	}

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

func (r ChatRoom) Diff(cmp *ChatRoom) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatRoom{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "roomID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TenantID != cmp.TenantID {
		out = append(out, &revisions.Change{Key: "tenantID", Old: []any{cmp.TenantID}, New: []any{r.TenantID}})
	}

	if r.Kind != cmp.Kind {
		out = append(out, &revisions.Change{Key: "kind", Old: []any{cmp.Kind}, New: []any{r.Kind}})
	}

	if r.Name != cmp.Name {
		out = append(out, &revisions.Change{Key: "name", Old: []any{cmp.Name}, New: []any{r.Name}})
	}

	if r.DirectKey != cmp.DirectKey {
		out = append(out, &revisions.Change{Key: "directKey", Old: []any{cmp.DirectKey}, New: []any{r.DirectKey}})
	}

	if r.LastSeq != cmp.LastSeq {
		out = append(out, &revisions.Change{Key: "lastSeq", Old: []any{cmp.LastSeq}, New: []any{r.LastSeq}})
	}

	if r.LastMessageID != cmp.LastMessageID {
		out = append(out, &revisions.Change{Key: "lastMessageID", Old: []any{cmp.LastMessageID}, New: []any{r.LastMessageID}})
	}

	if !reflect.DeepEqual(r.LastMessageAt, cmp.LastMessageAt) {
		out = append(out, &revisions.Change{Key: "lastMessageAt", Old: []any{cmp.LastMessageAt}, New: []any{r.LastMessageAt}})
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

func (r ChatRoomMeta) Clone() *ChatRoomMeta {
	dup := r
	if r.Assistant != nil {
		dup.Assistant = r.Assistant.Clone()
	}

	return &dup
}

func (r ChatRoomMeta) Diff(cmp *ChatRoomMeta) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatRoomMeta{}
	}
	if r.Topic != cmp.Topic {
		out = append(out, &revisions.Change{Key: "topic", Old: []any{cmp.Topic}, New: []any{r.Topic}})
	}

	if r.Icon != cmp.Icon {
		out = append(out, &revisions.Change{Key: "icon", Old: []any{cmp.Icon}, New: []any{r.Icon}})
	}

	if r.Color != cmp.Color {
		out = append(out, &revisions.Change{Key: "color", Old: []any{cmp.Color}, New: []any{r.Color}})
	}

	if (r.Assistant == nil) != (cmp.Assistant == nil) {
		out = append(out, &revisions.Change{Key: "assistant", Old: []any{cmp.Assistant}, New: []any{r.Assistant}})
	} else if r.Assistant != nil {
		for _, c := range r.Assistant.Diff(cmp.Assistant) {
			c.Key = "assistant." + c.Key
			out = append(out, c)
		}
	}

	return out
}

func (r *ChatRoomMeta) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatRoomMeta) Value() (driver.Value, error) { return json.Marshal(r) }

func (r ChatRoomAssistant) Clone() *ChatRoomAssistant {
	dup := r
	return &dup
}

func (r ChatRoomAssistant) Diff(cmp *ChatRoomAssistant) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &ChatRoomAssistant{}
	}
	if r.AgentID != cmp.AgentID {
		out = append(out, &revisions.Change{Key: "agentID", Old: []any{cmp.AgentID}, New: []any{r.AgentID}})
	}

	if r.OwnContext != cmp.OwnContext {
		out = append(out, &revisions.Change{Key: "ownContext", Old: []any{cmp.OwnContext}, New: []any{r.OwnContext}})
	}

	if r.ContextMessages != cmp.ContextMessages {
		out = append(out, &revisions.Change{Key: "contextMessages", Old: []any{cmp.ContextMessages}, New: []any{r.ContextMessages}})
	}

	return out
}

func (r *ChatRoomAssistant) Scan(src any) error          { return sql.ParseJSON(src, r) }
func (r ChatRoomAssistant) Value() (driver.Value, error) { return json.Marshal(r) }

func ParseChatRoomMeta(ss []string) (p ChatRoomMeta, err error) {
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), &p)
}

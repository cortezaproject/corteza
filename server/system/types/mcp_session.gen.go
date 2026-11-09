package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/revisions"
	"reflect"
	"time"
)

type (
	McpSession struct {
		ID               uint64    `json:"sessionID,string"`
		TransportSession string    `json:"transportSession"`
		UserID           uint64    `json:"userID,string"`
		AuthClientID     uint64    `json:"authClientID,string"`
		ClientName       string    `json:"clientName"`
		ClientVersion    string    `json:"clientVersion"`
		Scopes           string    `json:"scopes"`
		Transport        string    `json:"transport"`
		ServerName       string    `json:"serverName"`
		ServerVersion    string    `json:"serverVersion"`
		TraceID          string    `json:"traceID"`
		CreatedAt        time.Time `json:"createdAt,omitempty"`
		LastCallAt       time.Time `json:"lastCallAt"`
	}
)

func (r McpSession) Clone() *McpSession {
	dup := r
	return &dup
}

func (r McpSession) Diff(cmp *McpSession) []*revisions.Change {
	out := make([]*revisions.Change, 0)
	if cmp == nil {
		cmp = &McpSession{}
	}
	if r.ID != cmp.ID {
		out = append(out, &revisions.Change{Key: "sessionID", Old: []any{cmp.ID}, New: []any{r.ID}})
	}

	if r.TransportSession != cmp.TransportSession {
		out = append(out, &revisions.Change{Key: "transportSession", Old: []any{cmp.TransportSession}, New: []any{r.TransportSession}})
	}

	if r.UserID != cmp.UserID {
		out = append(out, &revisions.Change{Key: "userID", Old: []any{cmp.UserID}, New: []any{r.UserID}})
	}

	if r.AuthClientID != cmp.AuthClientID {
		out = append(out, &revisions.Change{Key: "authClientID", Old: []any{cmp.AuthClientID}, New: []any{r.AuthClientID}})
	}

	if r.ClientName != cmp.ClientName {
		out = append(out, &revisions.Change{Key: "clientName", Old: []any{cmp.ClientName}, New: []any{r.ClientName}})
	}

	if r.ClientVersion != cmp.ClientVersion {
		out = append(out, &revisions.Change{Key: "clientVersion", Old: []any{cmp.ClientVersion}, New: []any{r.ClientVersion}})
	}

	if r.Scopes != cmp.Scopes {
		out = append(out, &revisions.Change{Key: "scopes", Old: []any{cmp.Scopes}, New: []any{r.Scopes}})
	}

	if r.Transport != cmp.Transport {
		out = append(out, &revisions.Change{Key: "transport", Old: []any{cmp.Transport}, New: []any{r.Transport}})
	}

	if r.ServerName != cmp.ServerName {
		out = append(out, &revisions.Change{Key: "serverName", Old: []any{cmp.ServerName}, New: []any{r.ServerName}})
	}

	if r.ServerVersion != cmp.ServerVersion {
		out = append(out, &revisions.Change{Key: "serverVersion", Old: []any{cmp.ServerVersion}, New: []any{r.ServerVersion}})
	}

	if r.TraceID != cmp.TraceID {
		out = append(out, &revisions.Change{Key: "traceID", Old: []any{cmp.TraceID}, New: []any{r.TraceID}})
	}

	if !reflect.DeepEqual(r.CreatedAt, cmp.CreatedAt) {
		out = append(out, &revisions.Change{Key: "createdAt", Old: []any{cmp.CreatedAt}, New: []any{r.CreatedAt}})
	}

	if !reflect.DeepEqual(r.LastCallAt, cmp.LastCallAt) {
		out = append(out, &revisions.Change{Key: "lastCallAt", Old: []any{cmp.LastCallAt}, New: []any{r.LastCallAt}})
	}

	return out
}

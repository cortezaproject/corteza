package agentic

import (
	"context"

	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/weburl"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in email_server_tools.go, in the same
// order.
type emailServerHandler struct {
	reg toolRegistrar
}

func EmailServerHandler(reg toolRegistrar) *emailServerHandler {
	h := &emailServerHandler{reg: reg}
	h.register()
	return h
}

// emailServer is a mail server as a tool shows it: never its password.
type emailServer struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	User          string `json:"user,omitempty"`
	From          string `json:"from,omitempty"`
	PasswordSet   bool   `json:"passwordSet"`
	TlsInsecure   bool   `json:"tlsInsecure,omitempty"`
	TlsServerName string `json:"tlsServerName,omitempty"`
}

func (h *emailServerHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if _, err := readSettings(ctx, "smtp"); err != nil {
		return nil, toolkit.Errf("email server settings", err)
	}

	var servers []sysTypes.SmtpServers
	if s := currentSettings(); s != nil {
		servers = s.SMTP.Servers
	}
	out := make([]emailServer, 0, len(servers))
	for _, s := range servers {
		if s.Host == "" {
			continue
		}
		out = append(out, emailServer{
			Host:          s.Host,
			Port:          s.Port,
			User:          s.User,
			From:          s.From,
			PasswordSet:   s.Pass != "",
			TlsInsecure:   s.TlsInsecure,
			TlsServerName: s.TlsServerName,
		})
	}
	return toolkit.JSONResult(map[string]any{
		"configured": len(out) > 0,
		"servers":    out,
		"url":        weburl.AdminEmail(),
	})
}

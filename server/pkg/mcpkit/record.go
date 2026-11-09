package mcpkit

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// How a recorded call ended.
const (
	CallRead   = "read"
	CallWrite  = "write"
	CallDenied = "denied"
	CallFailed = "failed"
)

// MaxRecordedArgs is how many bytes of a call's arguments a record keeps.
const MaxRecordedArgs = 4096

// maxRecordedResult is how many characters of a result line a record keeps.
const maxRecordedResult = 200

// The transports a session can come in on.
const (
	TransportHTTP  = "Streamable HTTP"
	TransportStdio = "stdio"
)

// CallRecorder keeps the record of the tool calls MCP sessions make. mcpkit
// stores nothing itself; the domain side implements this.
type CallRecorder interface {
	// Begin is called as a call starts. The call runs under the context it
	// returns, and finish is called once with how it ended.
	Begin(ctx context.Context, call RecordedCall) (_ context.Context, finish func(CallOutcome))
}

// RecordedSession is the session a call came in on.
type RecordedSession struct {
	ID            string
	ClientName    string
	ClientVersion string
	Transport     string
	ServerName    string
	ServerVersion string
}

// RecordedCall is one tool call as it starts.
type RecordedCall struct {
	Session RecordedSession
	Tool    string
	Risk    Risk
	// Args are the arguments with secrets masked; ArgsJSON is the same as
	// JSON, capped at MaxRecordedArgs.
	Args     map[string]any
	ArgsJSON string
	Started  time.Time
}

// CallOutcome is how a call ended.
type CallOutcome struct {
	// Kind is CallRead, CallWrite, CallDenied or CallFailed.
	Kind      string
	ErrorCode string
	// Result is one line: what came back, or why nothing did.
	Result   string
	Duration time.Duration
}

// SetRecorder has every tool call recorded through r from now on.
func (m *MCPServer) SetRecorder(r CallRecorder) { m.recorder = r }

type transportKey struct{}

func withTransport(ctx context.Context, transport string) context.Context {
	return context.WithValue(ctx, transportKey{}, transport)
}

func transportOf(ctx context.Context) string {
	if t, _ := ctx.Value(transportKey{}).(string); t != "" {
		return t
	}
	return TransportStdio
}

// unrecorded are the tools that read the catalogue, not @Human's data.
var unrecorded = map[string]bool{toolSearchName: true, toolLoadName: true}

// recordCalls records each call with how it ended. It is outermost, so it
// sees a refusal by the risk ceiling and an error as the result the client
// gets.
func (m *MCPServer) recordCalls() server.ToolHandlerMiddleware {
	return func(next server.ToolHandlerFunc) server.ToolHandlerFunc {
		return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			name := ResolveToolAlias(req.Params.Name)
			if m.recorder == nil || unrecorded[name] {
				return next(ctx, req)
			}

			risk := RiskRead
			if t, ok := m.reg.tools[name]; ok {
				risk = RiskOf(t.Tool)
			}

			args := MaskSecrets(req.GetArguments())
			call := RecordedCall{
				Session:  m.sessionOf(ctx),
				Tool:     name,
				Risk:     risk,
				Args:     args,
				ArgsJSON: capArgs(args),
				Started:  time.Now(),
			}

			ctx, finish := m.recorder.Begin(ctx, call)
			res, err := next(ctx, req)
			out := outcomeOf(risk, res, err)
			out.Duration = time.Since(call.Started)
			finish(out)
			return res, err
		}
	}
}

func (m *MCPServer) sessionOf(ctx context.Context) RecordedSession {
	s := RecordedSession{Transport: transportOf(ctx), ServerName: m.name, ServerVersion: m.version}
	cs := server.ClientSessionFromContext(ctx)
	if cs == nil {
		return s
	}
	s.ID = cs.SessionID()
	if ci, ok := cs.(server.SessionWithClientInfo); ok {
		info := ci.GetClientInfo()
		s.ClientName, s.ClientVersion = info.Name, info.Version
	}
	return s
}

// The codes that mean the call was refused rather than tried.
var deniedCodes = map[string]bool{"forbidden": true, "risk_capped": true, "unauthenticated": true}

// outcomeOf says how a call of risk ended from what its handler returned.
func outcomeOf(risk Risk, res *mcp.CallToolResult, err error) CallOutcome {
	if err != nil {
		return CallOutcome{Kind: CallFailed, ErrorCode: "failed", Result: line(err.Error())}
	}
	text := resultText(res)
	if res != nil && res.IsError {
		code, msg := "failed", text
		var body struct{ Error ToolError }
		if json.Unmarshal([]byte(text), &body) == nil && body.Error.Code != "" {
			code, msg = body.Error.Code, body.Error.Message
		}
		kind := CallFailed
		if deniedCodes[code] {
			kind = CallDenied
		}
		return CallOutcome{Kind: kind, ErrorCode: code, Result: line(msg)}
	}
	if risk == RiskRead {
		return CallOutcome{Kind: CallRead, Result: summarise(text, true)}
	}
	return CallOutcome{Kind: CallWrite, Result: summarise(text, false)}
}

func resultText(res *mcp.CallToolResult) string {
	if res == nil {
		return ""
	}
	for _, c := range res.Content {
		if t, ok := c.(mcp.TextContent); ok {
			return t.Text
		}
	}
	return ""
}

// summarise is a result line for a call that went through: how many came
// back for a list, the name of what a call read or wrote, or a plain-text
// result as it is.
func summarise(text string, read bool) string {
	done := "Done"
	if read {
		done = "Returned"
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return done
	}

	var v any
	if json.Unmarshal([]byte(trimmed), &v) != nil {
		return line(trimmed)
	}

	switch v := v.(type) {
	case []any:
		return returned(len(v))
	case map[string]any:
		if _, list := v["nextPageCursor"]; list {
			most := 0
			for _, x := range v {
				if a, ok := x.([]any); ok && len(a) > most {
					most = len(a)
				}
			}
			return returned(most)
		}
		for _, k := range []string{"name", "title", "handle"} {
			if s, ok := v[k].(string); ok && s != "" {
				return line(done + " · " + strconv.Quote(s))
			}
		}
	}
	return done
}

func returned(n int) string {
	return strconv.Itoa(n) + " returned"
}

// line is s on one line, at most maxRecordedResult characters.
func line(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= maxRecordedResult {
		return s
	}
	r := []rune(s)
	return string(r[:maxRecordedResult-1]) + "…"
}

// secretKeys are the argument names, lower-cased with separators dropped,
// whose string values a record masks.
var secretKeys = []string{"password", "secret", "token", "credential", "apikey", "privatekey"}

const masked = "•••"

// MaskSecrets is args with every string under a secret-looking key masked, at
// any depth.
func MaskSecrets(args map[string]any) map[string]any {
	if args == nil {
		return nil
	}
	out, _ := maskValue(args, false).(map[string]any)
	return out
}

func maskValue(v any, secret bool) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = maskValue(x, secret || isSecretKey(k))
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = maskValue(x, secret)
		}
		return out
	case string:
		if secret && v != "" {
			return masked
		}
	}
	return v
}

func isSecretKey(k string) bool {
	k = strings.NewReplacer("_", "", "-", "", ".", "").Replace(strings.ToLower(k))
	for _, s := range secretKeys {
		if strings.Contains(k, s) {
			return true
		}
	}
	return false
}

// capArgs is args as JSON, cut at MaxRecordedArgs bytes on a character
// boundary with "…" marking the cut.
func capArgs(args map[string]any) string {
	if len(args) == 0 {
		return "{}"
	}
	b, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	if len(b) <= MaxRecordedArgs {
		return string(b)
	}
	cut := MaxRecordedArgs - len("…")
	for cut > 0 && !utf8.RuneStart(b[cut]) {
		cut--
	}
	return string(b[:cut]) + "…"
}

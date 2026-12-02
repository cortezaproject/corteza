// Package toolkit holds the shared plumbing every MCP tool handler repeats:
// argument unwrapping, ID parsing, paging, result marshalling and error
// wrapping.
//
// Beyond removing duplication, the point is to create single choke points. Most
// importantly JSONResult: it is the only path from a Go value to a tool result,
// so a result-size ceiling lives in exactly one place, and if tool output ever
// needs to mark third-party or user-authored content as data rather than
// instruction, that is one function to change instead of ~200 call sites.
package toolkit

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

const (
	// DefaultLimit is applied when a lookup declares paging but the caller
	// omits it. Chosen well below MaxLimit so the common case is cheap.
	DefaultLimit uint = 50

	// MaxLimit caps what a caller may ask for. The REST record search caps at
	// 1000; tool results are read into a model's context, so the ceiling here
	// is deliberately lower.
	MaxLimit uint = 200

	// MaxResultBytes is the backstop on marshalled tool output. Schema-level
	// paging is what a well-behaved tool uses; this catches the ones that do
	// not, including any lookup that reaches a service with unbounded paging.
	MaxResultBytes = 256 * 1024
)

// Args unwraps a tool request's arguments.
func Args(req mcp.CallToolRequest) (map[string]any, error) {
	args, ok := req.Params.Arguments.(map[string]any)
	if !ok {
		return nil, WithCode(fmt.Errorf("invalid request: arguments must be an object"), CodeInvalidArgument, "")
	}
	return args, nil
}

// Str reads an optional string argument.
func Str(args map[string]any, key string) string {
	s, _ := args[key].(string)
	return s
}

// ReqStr reads a required string argument.
//
// A value of nothing but whitespace counts as missing. It satisfies every
// required check that only compares against "", so it reaches the store and
// creates a resource whose name renders as blank — findable by nobody, and
// indistinguishable in a listing from one that failed to load. The value itself
// is returned untouched: rejecting a name is this function's business, tidying
// one is not.
func ReqStr(args map[string]any, key string) (string, error) {
	s, _ := args[key].(string)
	if strings.TrimSpace(s) == "" {
		return "", WithCode(fmt.Errorf("%s is required", key), CodeInvalidArgument, "")
	}
	return s, nil
}

// Bool reads an optional boolean argument.
//
// Tool schemas declare flags with mcp.WithBoolean — the schema should say what
// a param actually is. A string is accepted too, because a model that sends
// "true" against a boolean schema has expressed the intent unambiguously and
// failing it would buy nothing. Anything else is false.
//
// This is the one place the two wire forms are reconciled; handlers must not
// compare against "true" themselves.
func Bool(args map[string]any, key string) bool {
	switch v := args[key].(type) {
	case bool:
		return v
	case string:
		b, err := strconv.ParseBool(v)
		return err == nil && b
	default:
		return false
	}
}

// Ref reads an argument that may be either an ID or a handle.
//
// Neither Str nor ID fits: ID cannot parse a handle, and Str silently returns
// "" for a JSON number, which would quietly drop a lookup into list mode
// instead of erroring. So a numeric argument is rejected here for the same
// reason ID rejects one — a JSON number has already lost precision, and the
// caller meant a specific record.
func Ref(args map[string]any, key string) (string, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return "", nil
	}

	s, ok := raw.(string)
	if !ok {
		return "", WithCode(fmt.Errorf("%s must be a string to avoid precision loss, got %T", key, raw), CodeInvalidArgument, "")
	}
	return s, nil
}

// ReqRef is Ref for a required reference.
func ReqRef(args map[string]any, key string) (string, error) {
	s, err := Ref(args, key)
	if err != nil {
		return "", err
	}
	if s == "" {
		return "", WithCode(fmt.Errorf("%s is required", key), CodeInvalidArgument, "")
	}
	return s, nil
}

// ID parses a string-encoded uint64 identifier.
//
// @Human IDs are uint64 and exceed JavaScript's safe integer range, so every ID
// crosses the tool boundary as a string. Accepting a JSON number here would
// silently truncate, which is close to impossible to diagnose downstream — so
// a numeric argument is rejected rather than coerced.
func ID(args map[string]any, key string) (uint64, error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return 0, nil
	}

	s, ok := raw.(string)
	if !ok {
		return 0, WithCode(fmt.Errorf("%s must be a string to avoid precision loss, got %T", key, raw), CodeInvalidArgument, "")
	}
	if s == "" {
		return 0, nil
	}

	id, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, WithCode(fmt.Errorf(
			"invalid %s %q: an ID is a string of digits, such as \"516399028094631937\" (not a name or handle)", key, s,
		), CodeInvalidArgument, "")
	}
	return id, nil
}

// ReqID is ID for a required identifier.
func ReqID(args map[string]any, key string) (uint64, error) {
	id, err := ID(args, key)
	if err != nil {
		return 0, err
	}
	if id == 0 {
		return 0, WithCode(fmt.Errorf("%s is required", key), CodeInvalidArgument, "")
	}
	return id, nil
}

// JSONArg decodes a structured argument — a graph of steps, a set of paths — into
// a service type.
//
// Both wire forms are accepted, for the same reason Bool takes "true": tool
// schemas declare these as strings, but a client that sent a real JSON array
// meant the same thing unambiguously and failing it would buy nothing.
//
// Decoding straight into the service type, rather than a per-family mirror, is
// what lets a lookup result be handed back as input, and it keeps IDs honest for
// free — the ID fields on those types carry `json:",string"`, so a JSON number is
// rejected rather than truncated, the same rule ID applies.
//
// present distinguishes absent from empty, which every update handler needs:
// absent leaves a collection alone, [] clears it (CONVENTIONS.md §8.2).
//
// subject names the argument in the error the caller reads.
func JSONArg(args map[string]any, key, subject string, out any) (present bool, err error) {
	raw, ok := args[key]
	if !ok || raw == nil {
		return false, nil
	}

	var buf []byte

	switch v := raw.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return false, nil
		}
		buf = []byte(v)
	default:
		if buf, err = json.Marshal(v); err != nil {
			return false, fmt.Errorf("cannot encode %s: %w", subject, err)
		}
	}

	if err = json.Unmarshal(buf, out); err != nil {
		return false, fmt.Errorf(
			"%s must be valid JSON in the documented shape, with any ID written as a quoted string: %w",
			subject, err,
		)
	}

	return true, nil
}

// OptStr and OptBool read an argument that may legitimately be absent.
//
// Presence is what separates a create default from an update's "absent means
// unchanged" (CONVENTIONS.md §8.2), and neither Str nor Bool can express it —
// both answer the zero value for a missing key. The value itself still goes
// through Str/Bool, which is where the wire forms are reconciled.
func OptStr(args map[string]any, key string) (val string, present bool) {
	if v, ok := args[key]; !ok || v == nil {
		return "", false
	}
	return Str(args, key), true
}

// OptBool is OptStr for a flag.
func OptBool(args map[string]any, key string) (val, present bool) {
	if v, ok := args[key]; !ok || v == nil {
		return false, false
	}
	return Bool(args, key), true
}

// Paging carries the normalised paging arguments for a lookup tool.
type Paging struct {
	Limit  uint
	Cursor string
}

// Page reads limit and pageCursor, applying the default and the cap.
//
// A caller asking for more than MaxLimit gets MaxLimit rather than an error:
// the request is reasonable, the number is not, and failing the call would just
// cost a round trip.
func Page(args map[string]any) Paging {
	p := Paging{Limit: DefaultLimit, Cursor: Str(args, "pageCursor")}

	switch v := args["limit"].(type) {
	case string:
		if n, err := strconv.ParseUint(v, 10, 32); err == nil && n > 0 {
			p.Limit = uint(n)
		}
	case float64: // JSON numbers decode as float64
		if v > 0 {
			p.Limit = uint(v)
		}
	}

	if p.Limit > MaxLimit {
		p.Limit = MaxLimit
	}
	return p
}

// JSONResult marshals v as the tool's result.
//
// This is the only sanctioned way to turn a Go value into a tool result. See
// the package comment for why that matters.
func JSONResult(v any) (*mcp.CallToolResult, error) {
	out, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}

	if len(out) > MaxResultBytes {
		return nil, WithCode(fmt.Errorf(
			"result too large: %d bytes exceeds the %d byte limit",
			len(out), MaxResultBytes,
		), CodeTooLarge, "narrow the query, or use limit and pageCursor")
	}

	return withItems(mcp.NewToolResultText(string(out)), Items(v)), nil
}

// JSONResultWith is JSONResult with extra top-level fields — a link to the
// resource in the webapp, typically.
//
// The fields are added beside what v marshals to, never nested under it, so a
// caller reading a field it already knew keeps reading it. An empty value is
// dropped: a key whose value is "" reads as "there is one and it is blank",
// where absence reads as "there is none", and for a link those are different
// answers.
//
// v must marshal to a JSON object. A slice or a scalar has nowhere to put a
// sibling key, and silently returning it unchanged would drop the link without
// saying so.
func JSONResultWith(v any, extra map[string]string) (*mcp.CallToolResult, error) {
	wide := make(map[string]any, len(extra))
	for k, val := range extra {
		if val == "" {
			continue
		}
		wide[k] = val
	}
	return JSONResultWithAny(v, wide)
}

// JSONResultWithAny is JSONResultWith for a sibling field that is not a string
// — a dictionary of resolved references, say. A nil or empty value is dropped
// on the same reasoning: absence says there is none.
func JSONResultWithAny(v any, extra map[string]any) (*mcp.CallToolResult, error) {
	out, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal result: %w", err)
	}

	var obj map[string]json.RawMessage
	if err = json.Unmarshal(out, &obj); err != nil {
		return nil, fmt.Errorf("result must be a JSON object to carry extra fields: %w", err)
	}

	for k, val := range extra {
		if val == nil || val == "" {
			continue
		}
		enc, err := json.Marshal(val)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal %s: %w", k, err)
		}
		obj[k] = enc
	}

	res, err := JSONResult(obj)
	return withItems(res, Items(v)), err
}

// Done is the result of a call that changed something and has nothing to
// return: {"ok": true, "message": "..."}. The message says what happened and,
// where there is one, how to undo it; ok is what a caller checks.
func Done(format string, a ...any) *mcp.CallToolResult {
	out, _ := json.Marshal(struct {
		OK      bool   `json:"ok"`
		Message string `json:"message"`
	}{true, fmt.Sprintf(format, a...)})
	return mcp.NewToolResultText(string(out))
}

// Errf wraps a service error in the house style: lowercase subject and verb,
// wrapped cause, no trailing punctuation.
//
// Tool errors are read by a model deciding what to do next, so they say what
// failed rather than where in the code it failed.
func Errf(subject string, err error) error {
	return fmt.Errorf("%s failed: %w", subject, err)
}

package runtime

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// repairToolArgs coerces a model's tool arguments to the tool's JSON schema,
// for the slips models make most: a number or boolean sent as a string, an
// object or array sent as JSON text, and null for an argument it meant to
// leave out. Anything it cannot coerce is passed on unchanged for the tool to
// refuse.
func repairToolArgs(args map[string]any, schema map[string]any) map[string]any {
	if len(args) == 0 || schema == nil {
		return args
	}
	props, _ := schema["properties"].(map[string]any)
	if props == nil {
		return args
	}
	required := map[string]bool{}
	for _, r := range requiredOf(schema) {
		required[r] = true
	}

	out := make(map[string]any, len(args))
	for k, v := range args {
		ps, _ := props[k].(map[string]any)
		if v == nil && !required[k] {
			continue
		}
		if ps == nil {
			out[k] = v
			continue
		}
		out[k] = repairValue(v, ps)
	}
	return out
}

func repairValue(v any, schema map[string]any) any {
	switch schemaType(schema) {
	case "integer":
		if s, ok := v.(string); ok {
			if i, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64); err == nil {
				return float64(i)
			}
		}
	case "number":
		if s, ok := v.(string); ok {
			if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
				return f
			}
		}
	case "boolean":
		if s, ok := v.(string); ok {
			switch strings.ToLower(strings.TrimSpace(s)) {
			case "true":
				return true
			case "false":
				return false
			}
		}
	case "object":
		if s, ok := v.(string); ok {
			var m map[string]any
			if json.Unmarshal([]byte(s), &m) == nil {
				v = m
			}
		}
		if m, ok := v.(map[string]any); ok {
			return repairToolArgs(m, schema)
		}
	case "array":
		if s, ok := v.(string); ok {
			var a []any
			if json.Unmarshal([]byte(s), &a) == nil {
				v = a
			}
		}
		if a, ok := v.([]any); ok {
			items, _ := schema["items"].(map[string]any)
			if items == nil {
				return a
			}
			out := make([]any, len(a))
			for i, e := range a {
				out[i] = repairValue(e, items)
			}
			return out
		}
	}
	return v
}

// schemaType is a schema's type, taking the first non-null one of a type list.
func schemaType(schema map[string]any) string {
	switch t := schema["type"].(type) {
	case string:
		return t
	case []any:
		for _, e := range t {
			if s, ok := e.(string); ok && s != "null" {
				return s
			}
		}
	}
	return ""
}

// requiredOf lists the arguments a schema requires, whether it was decoded
// from JSON or built in Go.
func requiredOf(schema map[string]any) []string {
	switch req := schema["required"].(type) {
	case []string:
		return req
	case []any:
		out := make([]string, 0, len(req))
		for _, r := range req {
			if s, ok := r.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// missingArgs says which required arguments a call leaves out of what it
// will run with (provided), naming any the model sent that the tool does not
// take and the ones it does; "" when none are missing.
func missingArgs(name string, provided, sent map[string]any, schema map[string]any) string {
	var missing []string
	for _, r := range requiredOf(schema) {
		if v, ok := provided[r]; !ok || v == nil {
			missing = append(missing, fmt.Sprintf("%q", r))
		}
	}
	if len(missing) == 0 {
		return ""
	}
	slices.Sort(missing)

	props, _ := schema["properties"].(map[string]any)
	takes := make([]string, 0, len(props))
	for k := range props {
		takes = append(takes, k)
	}
	slices.Sort(takes)
	var unknown []string
	for k := range sent {
		if _, ok := props[k]; !ok {
			unknown = append(unknown, fmt.Sprintf("%q", k))
		}
	}
	slices.Sort(unknown)

	msg := fmt.Sprintf("Not run: %s requires %s, which the call left out.", name, strings.Join(missing, ", "))
	if len(unknown) > 0 {
		msg += fmt.Sprintf(" It takes no %s.", strings.Join(unknown, ", "))
	}
	return msg + fmt.Sprintf(" Its arguments are %s. Call it again with them.", strings.Join(takes, ", "))
}

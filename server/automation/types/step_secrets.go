package types

import "strings"

// The credentials a workflow or TAQ step holds in its arguments. An export
// leaves them out, and an import that updates a step puts the stored ones
// back where the file has none.

// secretArguments are the step arguments that hold a credential, by function
var secretArguments = map[string]map[string]bool{
	"httpRequestSend":    {"headerAuthBearer": true, "headerAuthPassword": true},
	"jwtGenerate":        {"secret": true},
	"oauth2Authenticate": {"secret": true},
}

// secretHeaderArguments are the step arguments that hold request headers, by
// function; a header carrying a credential is a secret
var secretHeaderArguments = map[string]string{
	"httpRequestSend": "headers",
}

// SecretHeader tells a request header whose value is a credential
func SecretHeader(name string) bool {
	n := strings.ToLower(name)
	switch n {
	case "authorization", "proxy-authorization", "cookie":
		return true
	}
	for _, part := range []string{"token", "secret", "password", "api-key", "apikey", "api_key"} {
		if strings.Contains(n, part) {
			return true
		}
	}
	return false
}

// literalExpr tells an expression that is a string written out
func literalExpr(e string) bool {
	e = strings.TrimSpace(e)
	if len(e) < 2 {
		return false
	}
	q := e[0]
	return (q == '"' || q == '\'' || q == '`') && e[len(e)-1] == q
}

// WithoutStepSecrets leaves out the credentials a step of the function ref
// holds: the value of an argument that is a credential, written out or as a
// string expression, and the request headers that carry one. An expression
// that reads the credential from elsewhere stays.
func WithoutStepSecrets(ref string, args []*Expr) {
	secret := secretArguments[ref]
	headers := secretHeaderArguments[ref]
	for _, arg := range args {
		if arg == nil {
			continue
		}
		switch {
		case secret[arg.ArgKey()]:
			arg.Value = nil
			if literalExpr(arg.Expr) {
				arg.Expr = ""
			}
		case headers != "" && arg.ArgKey() == headers && arg.Value != nil:
			arg.Value = withoutSecretHeaders(arg.Value)
		}
	}
}

func withoutSecretHeaders(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := make(map[string]any, len(m))
	for k, val := range m {
		if !SecretHeader(k) {
			out[k] = val
		}
	}
	return out
}

// KeepStepSecrets gives each credential a step of the function ref leaves
// out the value the stored step of the same function has for it. A
// credential the step carries itself stays as it is.
func KeepStepSecrets(ref string, args, stored []*Expr) {
	secret := secretArguments[ref]
	headers := secretHeaderArguments[ref]
	for _, arg := range args {
		if arg == nil {
			continue
		}
		prev := argOf(stored, arg.ArgKey())
		if prev == nil {
			continue
		}
		switch {
		case secret[arg.ArgKey()]:
			if arg.Value == nil && arg.Expr == "" && arg.Source == "" {
				arg.Value, arg.Expr, arg.Source = prev.Value, prev.Expr, prev.Source
			}
		case headers != "" && arg.ArgKey() == headers:
			arg.Value = withStoredHeaders(arg.Value, prev.Value)
		}
	}
}

func argOf(args []*Expr, key string) *Expr {
	for _, a := range args {
		if a != nil && a.ArgKey() == key {
			return a
		}
	}
	return nil
}

func withStoredHeaders(v, stored any) any {
	prev, ok := stored.(map[string]any)
	if !ok {
		return v
	}
	m, _ := v.(map[string]any)
	if m == nil {
		m = make(map[string]any)
	}
	for k, val := range prev {
		if _, has := m[k]; !has && SecretHeader(k) {
			m[k] = val
		}
	}
	return m
}

// WithoutSecrets leaves out the credentials the workflow's steps hold
func (r *Workflow) WithoutSecrets() {
	for _, st := range r.Steps {
		if st != nil {
			WithoutStepSecrets(st.Ref, st.Arguments)
		}
	}
}

// KeepSecrets gives each credential the workflow's steps leave out the value
// the stored workflow has for it, in the step of the same ID and function
func (r *Workflow) KeepSecrets(stored *Workflow) {
	steps := make(map[uint64]*WorkflowStep, len(stored.Steps))
	for _, st := range stored.Steps {
		if st != nil {
			steps[st.ID] = st
		}
	}
	for _, st := range r.Steps {
		if st == nil {
			continue
		}
		if old := steps[st.ID]; old != nil && old.Ref == st.Ref {
			KeepStepSecrets(st.Ref, st.Arguments, old.Arguments)
		}
	}
}

// WithoutSecrets leaves out the credentials the TAQ's steps hold
func (r *NgAutomation) WithoutSecrets() {
	for _, st := range r.Steps {
		if st != nil {
			WithoutStepSecrets(st.Ref, st.Arguments)
		}
	}
}

// KeepSecrets gives each credential the TAQ's steps leave out the value the
// stored TAQ has for it, in the step of the same ID and function
func (r *NgAutomation) KeepSecrets(stored *NgAutomation) {
	steps := make(map[uint64]*NgAutomationStep, len(stored.Steps))
	for _, st := range stored.Steps {
		if st != nil {
			steps[st.ID] = st
		}
	}
	for _, st := range r.Steps {
		if st == nil {
			continue
		}
		if old := steps[st.ID]; old != nil && old.Ref == st.Ref {
			KeepStepSecrets(st.Ref, st.Arguments, old.Arguments)
		}
	}
}

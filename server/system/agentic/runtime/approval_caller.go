package runtime

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/pkg/auth"
)

// Callers names the user asking, for arguments a person reads.
type Callers interface {
	CallerName(ctx context.Context, userID uint64) (name, email string)
}

// SetCallers lets a pending approval name the user its arguments stand for
func (r *runtime) SetCallers(c Callers) {
	r.callers = c
}

// approvalArgs are a waiting call's arguments as a person reads them:
// ${userID} and ${user.email}, which the tool fills in when it runs, name the
// user asking. The call itself keeps the variables.
func (r *runtime) approvalArgs(ctx context.Context, args map[string]any) map[string]any {
	userID := auth.GetIdentityFromContext(ctx).Identity()
	if r.callers == nil || userID == 0 || !mentionsCaller(args) {
		return args
	}

	name, email := r.callers.CallerName(ctx, userID)
	if name == "" {
		name = email
	}
	if name == "" {
		return args
	}
	if email == "" {
		email = name
	}

	named, _ := namedCaller(args, strings.NewReplacer("${userID}", name, "${user.email}", email)).(map[string]any)
	return named
}

func mentionsCaller(v any) bool {
	switch v := v.(type) {
	case string:
		return strings.Contains(v, "${userID}") || strings.Contains(v, "${user.email}")
	case map[string]any:
		for _, e := range v {
			if mentionsCaller(e) {
				return true
			}
		}
	case []any:
		for _, e := range v {
			if mentionsCaller(e) {
				return true
			}
		}
	}
	return false
}

func namedCaller(v any, r *strings.Replacer) any {
	switch v := v.(type) {
	case string:
		return r.Replace(v)
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = namedCaller(e, r)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, e := range v {
			out[i] = namedCaller(e, r)
		}
		return out
	}
	return v
}

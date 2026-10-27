package actionlog

import (
	"context"
	"net/http"
	"strconv"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/go-chi/jwtauth"
)

// Key to use when setting the request ID.
type ctxKey int

const (
	RequestOrigin_APP_Init      = "app/init"
	RequestOrigin_APP_Upgrade   = "app/upgrade"
	RequestOrigin_APP_Activate  = "app/activate"
	RequestOrigin_APP_Provision = "app/provision"
	RequestOrigin_APP_Run       = "app/run"
	RequestOrigin_API_REST      = "api/rest"
	RequestOrigin_API_GRPC      = "api/grpc"
	RequestOrigin_Auth          = "auth"
	RequestOrigin_Automation    = "automation"
	// A project version's data copied by a publish or a branch.
	RequestOrigin_ProjectCopy = "project/copy"
	// What a fired monitoring rule files, and everything filing it logs.
	RequestOrigin_Monitoring = "project/monitoring"
)

// RequestOriginKey is the key that holds th unique request ID in a request context.
const requestOriginKey ctxKey = 0

// RequestOriginToContext stores request origin to context
func RequestOriginToContext(ctx context.Context, origin string) context.Context {
	return context.WithValue(ctx, requestOriginKey, origin)
}

// RequestOriginFromContext returns remote IP address from context
func RequestOriginFromContext(ctx context.Context) string {
	v := ctx.Value(requestOriginKey)
	if str, ok := v.(string); ok {
		return str
	}

	return ""
}

type (
	traceKey  struct{}
	parentKey struct{}
)

// WithTrace marks ctx as part of the trace traceID; "" leaves it unmarked.
func WithTrace(ctx context.Context, traceID string) context.Context {
	if traceID == "" {
		return ctx
	}
	return context.WithValue(ctx, traceKey{}, traceID)
}

// TraceFromContext is the trace ctx belongs to, or "".
func TraceFromContext(ctx context.Context) string {
	v, _ := ctx.Value(traceKey{}).(string)
	return v
}

// NewTrace is the ID of a trace that starts with no action of its own.
func NewTrace() string {
	return strconv.FormatUint(id.Next(), 10)
}

// TraceRequests starts a trace for each HTTP request. The ID is the
// server's own: a request ID can come from the client.
func TraceRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(WithTrace(r.Context(), NewTrace())))
	})
}

// AdoptTokenTrace puts a request made with a token that names a trace into that
// trace instead of the one TraceRequests started. The server writes the claim
// only into the token of a Corredor script run, so what the script does through
// the API is recorded as part of the run. Mount it after the token verifier.
func AdoptTokenTrace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, _, _ := jwtauth.FromContext(r.Context())
		if traceID := auth.TraceFromToken(token); traceID != "" {
			r = r.WithContext(WithTrace(r.Context(), traceID))
		}

		next.ServeHTTP(w, r)
	})
}

// WithParent marks ctx as running the consequences of action actionID.
func WithParent(ctx context.Context, actionID uint64) context.Context {
	if actionID == 0 {
		return ctx
	}
	return context.WithValue(ctx, parentKey{}, actionID)
}

// ParentFromContext is the action whose consequences ctx runs, or 0.
func ParentFromContext(ctx context.Context) uint64 {
	v, _ := ctx.Value(parentKey{}).(uint64)
	return v
}

// Begin reserves the ID of an action that has its own consequences, before
// they run. The returned context runs them: same trace, the reserved action
// as their parent. The action itself is recorded later, with the reserved ID.
func Begin(ctx context.Context) (context.Context, uint64) {
	actionID := id.Next()

	traceID := TraceFromContext(ctx)
	if traceID == "" {
		traceID = strconv.FormatUint(actionID, 10)
	}

	return WithParent(WithTrace(ctx, traceID), actionID), actionID
}

type projectKey struct{}

// WithProject attributes the actions recorded with ctx to projectID, where
// they name no project of their own; 0 leaves ctx unmarked. Unlike the
// request scope it grants and restricts nothing.
func WithProject(ctx context.Context, projectID uint64) context.Context {
	if projectID == 0 {
		return ctx
	}
	return context.WithValue(ctx, projectKey{}, projectID)
}

// ProjectFromContext is the project set with WithProject, else the project
// whose automation ctx runs, else 0.
func ProjectFromContext(ctx context.Context) uint64 {
	if v, ok := ctx.Value(projectKey{}).(uint64); ok {
		return v
	}
	return projectrun.From(ctx)
}

var projectRoot func(context.Context, uint64) uint64

// SetProjectRootResolver sets how the root of a project's version chain is
// found, for actions attributed to a project with no root of their own.
func SetProjectRootResolver(fn func(ctx context.Context, projectID uint64) uint64) {
	projectRoot = fn
}

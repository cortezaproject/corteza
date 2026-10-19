package auth

import (
	"context"
)

type (
	identityCtxKey struct{}
	invokerCtxKey  struct{}
)

func SetIdentityToContext(ctx context.Context, identity Identifiable) context.Context {
	return context.WithValue(ctx, identityCtxKey{}, identity)
}

// GetIdentityFromContext always returns identity, either valid or anonymous
//
// For anonymous user, it auto appends all anonymous defined on the system
func GetIdentityFromContext(ctx context.Context) Identifiable {
	if i := GetIdentityFromContextWithKey(ctx, identityCtxKey{}); i != nil && i.Valid() {
		return i
	} else {
		return Anonymous()
	}
}

func GetIdentityFromContextWithKey(ctx context.Context, key interface{}) Identifiable {
	if i, ok := ctx.Value(key).(Identifiable); ok {
		return i
	} else {
		return nil
	}
}

// GetAgentIDFromContext returns the agent ID when the context identity was
// established for an agent invocation, or 0 otherwise.
func GetAgentIDFromContext(ctx context.Context) uint64 {
	if ai, ok := GetIdentityFromContext(ctx).(AgentIdentifiable); ok {
		return ai.AgentID()
	}

	return 0
}

// GetImpersonatorIDFromContext returns the user really acting when the context
// identity is impersonating another user, or 0 otherwise.
func GetImpersonatorIDFromContext(ctx context.Context) uint64 {
	if ii, ok := GetIdentityFromContext(ctx).(ImpersonatorIdentifiable); ok {
		return ii.ImpersonatorID()
	}

	return 0
}

// GetClientIDFromContext returns the auth client the context identity's token
// was issued to, or 0 when the identity did not come from a token.
func GetClientIDFromContext(ctx context.Context) uint64 {
	if ci, ok := GetIdentityFromContext(ctx).(ClientIdentifiable); ok {
		return ci.ClientID()
	}

	return 0
}

// SetInvokerToContext records who started the work ctx runs, when it runs
// under another identity (an automation's run-as user).
func SetInvokerToContext(ctx context.Context, invoker Identifiable) context.Context {
	if invoker == nil {
		return ctx
	}
	return context.WithValue(ctx, invokerCtxKey{}, invoker)
}

// GetInvokerIDFromContext returns who started the work ctx runs, or 0 when
// no invoker was set.
func GetInvokerIDFromContext(ctx context.Context) uint64 {
	if i := GetIdentityFromContextWithKey(ctx, invokerCtxKey{}); i != nil {
		return i.Identity()
	}

	return 0
}

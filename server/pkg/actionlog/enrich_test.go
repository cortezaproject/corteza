package actionlog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/projectrun"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lestrrat-go/jwx/jwt"
	"github.com/stretchr/testify/require"
)

func TestEnrichImpersonator(t *testing.T) {
	req := require.New(t)

	tm, err := auth.NewTokenIssuer(auth.WithSecretSigner("test"))
	req.NoError(err)

	signed, err := tm.Sign(auth.WithIdentity(auth.Authenticated(2)), auth.WithImpersonator(7))
	req.NoError(err)
	token, err := jwt.Parse(signed)
	req.NoError(err)

	ctx := auth.SetIdentityToContext(context.Background(), auth.IdentityFromToken(token))
	a := enrich(ctx, &Action{})
	req.Equal(uint64(2), a.ActorID)
	req.Equal("7", a.Meta[MetaImpersonatorID])

	a = enrich(auth.SetIdentityToContext(context.Background(), auth.Authenticated(2)), &Action{})
	req.NotContains(a.Meta, MetaImpersonatorID)
}

func TestActorIPAddr(t *testing.T) {
	for in, want := range map[string]string{
		"":                                   "",
		"10.0.0.1":                           "10.0.0.1",
		"10.0.0.1:52344":                     "10.0.0.1",
		"[::1]:52344":                        "::1",
		"2001:db8:85a3::8a2e:370:7334":       "2001:db8:85a3::8a2e:370:7334",
		"[2001:db8:85a3::8a2e:370:7334]:443": "2001:db8:85a3::8a2e:370:7334",
		"203.0.113.195, 70.41.3.18":          "203.0.113.195",
		"203.0.113.195 70.41.3.18":           "203.0.113.195",
	} {
		require.Equal(t, want, actorIPAddr(in), in)
	}
}

func TestEnrichTrail(t *testing.T) {
	req := require.New(t)

	root := enrich(context.Background(), &Action{})
	req.NotZero(root.ID)
	req.Equal(strconv.FormatUint(root.ID, 10), root.TraceID, "an action outside any trace starts its own")
	req.Zero(root.ParentActionID)

	req.Equal(strconv.FormatUint(root.ID, 10), enrich(context.WithValue(context.Background(), middleware.RequestIDKey, "req-1"), &Action{ID: root.ID}).TraceID, "a client's request ID is no trace")
	req.Equal("t-1", enrich(WithTrace(context.Background(), "t-1"), &Action{}).TraceID)

	ctx, causeID := Begin(context.Background())
	cause := enrich(context.Background(), &Action{ID: causeID})
	req.Equal(causeID, cause.ID, "a reserved ID is kept")

	effect := enrich(ctx, &Action{})
	req.Equal(cause.TraceID, effect.TraceID)
	req.Equal(causeID, effect.ParentActionID)

	req.Zero(enrich(ctx, &Action{ID: causeID}).ParentActionID, "an action is never its own parent")
}

func TestEnrichActingIdentities(t *testing.T) {
	req := require.New(t)

	tm, err := auth.NewTokenIssuer(auth.WithSecretSigner("test"))
	req.NoError(err)
	signed, err := tm.Sign(auth.WithIdentity(auth.Authenticated(2, 5)), auth.WithClientID(42))
	req.NoError(err)
	token, err := jwt.Parse(signed)
	req.NoError(err)

	ctx := auth.SetIdentityToContext(context.Background(), auth.IdentityWithAgent(auth.IdentityFromToken(token), 9))
	ctx = auth.SetInvokerToContext(ctx, auth.Authenticated(3))

	a := enrich(ctx, &Action{})
	req.Equal(uint64(2), a.ActorID)
	req.Equal(uint64(9), a.AgentID)
	req.Equal(uint64(42), a.AuthClientID)
	req.Equal(uint64(3), a.InvokerID)
	req.Contains(a.Meta[MetaActorRoleIDs], "5")

	self := auth.SetInvokerToContext(auth.SetIdentityToContext(context.Background(), auth.Authenticated(2)), auth.Authenticated(2))
	req.Zero(enrich(self, &Action{}).InvokerID, "an actor is not its own invoker")
}

func TestEnrichProject(t *testing.T) {
	req := require.New(t)

	SetProjectRootResolver(func(_ context.Context, projectID uint64) uint64 { return projectID * 10 })
	defer SetProjectRootResolver(nil)

	a := enrich(WithProject(context.Background(), 4), &Action{})
	req.Equal(uint64(4), a.ProjectID)
	req.Equal(uint64(40), a.RootProjectID)

	a = enrich(projectrun.With(context.Background(), 5), &Action{})
	req.Equal(uint64(5), a.ProjectID, "an automation run is attributed to its project")

	a = enrich(WithProject(context.Background(), 4), &Action{ProjectID: 6})
	req.Equal(uint64(6), a.ProjectID, "an action's own project wins")
}

func TestTraceRequests(t *testing.T) {
	var got string
	h := TraceRequests(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = TraceFromContext(r.Context())
	}))

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set(middleware.RequestIDHeader, "forged")
	middleware.RequestID(h).ServeHTTP(httptest.NewRecorder(), r)

	require.NotEmpty(t, got)
	require.NotEqual(t, "forged", got, "the client cannot name the trace")
}

func TestEnrichProjectPrefersTheResources(t *testing.T) {
	a := enrich(WithProject(context.Background(), 4), &Action{ResourceProjectID: 8})
	require.Equal(t, uint64(8), a.ProjectID)
}

func TestEnrichKeepsAWorkItemsOwnRevision(t *testing.T) {
	unassigned := enrich(context.Background(), &Action{
		Resource:          "corteza::system:project-incident/12",
		ResourceProjectID: 8,
	})
	require.Zero(t, unassigned.ResourceRevisionID)

	other := enrich(context.Background(), &Action{
		Resource:          "corteza::system:project-policy/12",
		ResourceProjectID: 8,
	})
	require.Equal(t, uint64(8), other.ResourceRevisionID)
}

func TestResourceType(t *testing.T) {
	require.Equal(t, "system:project-incident", ResourceType("corteza::system:project-incident/12"))
	require.Equal(t, "compose:record", ResourceType("corteza::compose:record/1/2/3"))
	require.Equal(t, "system:settings", ResourceType("system:settings"))
}

package actionlog

import (
	"context"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/scope"
)

type (
	service struct {
		// where the audit log records are kept
		store actionlogStore

		// Also write audit events here
		tee *zap.Logger

		// logger for repository errors
		logger *zap.Logger

		policy policyMatcher

		listeners []func(*Action)
	}

	Recorder interface {
		Record(context.Context, *Action)
		Find(context.Context, Filter) (ActionSet, Filter, error)
		Report(context.Context, ReportRequest) (ReportRowSet, error)
	}

	actionlogStore interface {
		SearchActionlogs(ctx context.Context, f Filter) (ActionSet, Filter, error)
		CreateActionlog(ctx context.Context, rr ...*Action) error
		ActionlogReport(ctx context.Context, rr ReportRequest) (ReportRowSet, error)
	}
)

// NewService initializes action log service
func NewService(s actionlogStore, logger, tee *zap.Logger, policy policyMatcher) (svc *service) {
	if tee == nil {
		tee = zap.NewNop()
	}

	svc = &service{
		tee:    tee.Named("actionlog"),
		logger: logger.Named("actionlog"),
		store:  s,
		policy: policy,
	}

	svc.RegisterListener(func(a *Action) {
		svc.logger.Info(a.Description,
			zap.Time("timestamp", a.Timestamp),
			zap.String("requestOrigin", a.RequestOrigin),
			zap.String("requestID", a.RequestID),
			zap.String("traceID", a.TraceID),
			zap.Uint64("parentActionID", a.ParentActionID),
			zap.String("actorIPAddr", a.ActorIPAddr),
			zap.Uint64("actorID", a.ActorID),
			zap.String("resource", a.Resource),
			zap.String("action", a.Action),
			zap.Uint8("severity", uint8(a.Severity)),
			zap.String("error", a.Error),
			zap.Any("meta", a.Meta),
		)
	})

	return
}

func (svc *service) RegisterListener(fn func(*Action)) {
	svc.listeners = append(svc.listeners, fn)
}

// Listen registers fn with a Recorder that accepts listeners and reports
// whether it did; a recorder that only stores (a test double) is left alone.
func Listen(r Recorder, fn func(*Action)) bool {
	l, ok := r.(interface{ RegisterListener(func(*Action)) })
	if !ok {
		return false
	}
	l.RegisterListener(fn)
	return true
}

func (svc *service) Record(ctx context.Context, a *Action) {
	if a == nil {
		// nothing to record
		return
	}

	a = enrich(ctx, a)

	for _, fn := range svc.listeners {
		fn(a)
	}

	svc.log(a)
	if !svc.policy.Match(a) {
		// policy does not allow us to record this
		return
	}

	// We want to prevent any abrupt cancelation
	// (eg canceled request) that would cause
	// auditlog to fail...
	ctx = context.Background()

	if err := svc.store.CreateActionlog(ctx, a); err != nil {
		svc.logger.With(zap.Error(err)).Error("could not record audit event")
	}
}

func (svc *service) log(a *Action) {
	zlf := []zap.Field{
		zap.Time("timestamp", a.Timestamp),
		zap.String("requestOrigin", a.RequestOrigin),
		zap.String("requestID", a.RequestID),
		zap.String("traceID", a.TraceID),
		logger.Uint64("parentActionID", a.ParentActionID),
		zap.String("actorIPAddr", a.ActorIPAddr),
		logger.Uint64("actorID", a.ActorID),
		zap.String("resource", a.Resource),
		zap.String("action", a.Action),
		zap.Uint8("severity", uint8(a.Severity)),
		zap.String("error", a.Error),
		zap.String("description", a.Description),
		zap.Bool("policy-match", svc.policy.Match(a)),
		zap.Any("meta", a.Meta),
	}

	svc.tee.
		With(zlf...).
		// Skipping 3 callers (the most common stack)
		//   actionlog.service.log()
		//   actionlog.service.Record()
		//   (generated service function)
		//
		// One exception, access control, that calls Record fn directly,
		// without going through generated actionlog helpers
		WithOptions(zap.AddCallerSkip(3)).
		// This is debug logger and we log all recordings as debug
		Debug(a.Description)
}

func (svc *service) Find(ctx context.Context, flt Filter) (ActionSet, Filter, error) {
	return svc.store.SearchActionlogs(ctx, flt)
}

func (svc *service) Report(ctx context.Context, rr ReportRequest) (ReportRowSet, error) {
	if err := rr.Normalize(); err != nil {
		return nil, err
	}

	return svc.store.ActionlogReport(ctx, rr)
}

// History returns all actions for a resource, ordered oldest-first.
// resourceID filtering takes effect once the store supports Filter.ResourceID (Gap 1).
func (svc *service) History(ctx context.Context, resource string) (ActionSet, error) {
	flt := Filter{
		Resource: resource,
	}

	var err error
	if flt.Sorting, err = filter.NewSorting("timestamp ASC"); err != nil {
		return nil, err
	}

	set, _, err := svc.store.SearchActionlogs(ctx, flt)
	return set, err
}

// Enriches action with additional info (ip, actor id, request id...)
func enrich(ctx context.Context, a *Action) *Action {
	if a.Timestamp.IsZero() {
		a.Timestamp = time.Now()
	}

	if a.RequestOrigin == "" {
		a.RequestOrigin = RequestOriginFromContext(ctx)
	}

	// Relies on chi's middleware to get to the request ID
	// This does not hurt us for now.
	a.RequestID = middleware.GetReqID(ctx)

	if a.ID == 0 {
		a.ID = id.Next()
	}

	// an action outside any trace starts its own
	if a.TraceID = TraceFromContext(ctx); a.TraceID == "" {
		a.TraceID = strconv.FormatUint(a.ID, 10)
	}
	if a.ParentActionID = ParentFromContext(ctx); a.ParentActionID == a.ID {
		a.ParentActionID = 0
	}

	// uses pkg/auth to extract stored identity from context
	actor := auth.GetIdentityFromContext(ctx)
	a.ActorID = actor.Identity()
	a.AgentID = auth.GetAgentIDFromContext(ctx)
	a.AuthClientID = auth.GetClientIDFromContext(ctx)

	if invokerID := auth.GetInvokerIDFromContext(ctx); invokerID != a.ActorID {
		a.InvokerID = invokerID
	}

	if roles := actor.Roles(); a.ActorID != 0 && len(roles) > 0 {
		if a.Meta == nil {
			a.Meta = Meta{}
		}

		ids := make([]string, len(roles))
		for i, r := range roles {
			ids[i] = strconv.FormatUint(r, 10)
		}
		a.Meta[MetaActorRoleIDs] = ids
	}

	// the user really acting when the actor is being impersonated
	if impersonatorID := auth.GetImpersonatorIDFromContext(ctx); impersonatorID != 0 {
		if a.Meta == nil {
			a.Meta = Meta{}
		}

		a.Meta[MetaImpersonatorID] = strconv.FormatUint(impersonatorID, 10)
	}

	a.ActorIPAddr = actorIPAddr(api.RemoteAddrFromContext(ctx))

	// Attribute the event to the active scope (tenant, project, root-project).
	// 0 means a tenant-level operation with no project context.
	sc := scope.GetScopeFromContext(ctx)
	if a.TenantID == 0 {
		a.TenantID = sc.TenantID
	}
	if a.ProjectID == 0 {
		a.ProjectID = sc.ProjectID
	}
	if a.RootProjectID == 0 {
		a.RootProjectID = sc.RootProjectID
	}

	// the project of the affected resource, else of the route or automation
	// run the action came through
	if a.ProjectID == 0 {
		a.ProjectID = a.ResourceProjectID
	}
	if a.ProjectID == 0 {
		a.ProjectID = ProjectFromContext(ctx)
	}
	if a.RootProjectID == 0 && a.ProjectID != 0 && projectRoot != nil {
		a.RootProjectID = projectRoot(context.WithoutCancel(ctx), a.ProjectID)
	}

	// Default ResourceRevisionID to ResourceProjectID: every projects row is
	// itself a revision (a fresh project is revision 1 of its own chain), so
	// whatever revision project row a ProjectResourcer-implementing resource
	// lives under already denotes its revision. This covers build artifacts
	// (compose namespaces, workflows, agents, ...) without each of their
	// ToAction() implementations needing to know about revisions.
	//
	// Work items are the deliberate exception: their ProjectRef() (and so
	// ResourceProjectID) points at the chain ROOT, not a revision, and they
	// populate ResourceRevisionID themselves from their own nullable
	// revision_id (via RevisionResourcer, see the actions template) — which
	// may legitimately be 0 (unassigned). Applying the default to them would
	// silently mis-attribute unassigned/assigned work items to the chain
	// root, so they're excluded here by resource identifier.
	if a.ResourceRevisionID == 0 && a.ResourceProjectID != 0 && !workItemResources[ResourceType(a.Resource)] {
		a.ResourceRevisionID = a.ResourceProjectID
	}

	return a
}

// actorIPAddrMaxLen is the width of the actionlog.actor_ip_addr column
const actorIPAddrMaxLen = 64

// actorIPAddr is the client address of a request's remote address: the first
// of a proxy list, without its port, IPv4 or IPv6.
func actorIPAddr(remoteAddr string) string {
	addr, _, _ := strings.Cut(strings.TrimSpace(remoteAddr), " ")
	addr = strings.TrimSuffix(addr, ",")

	if host, _, err := net.SplitHostPort(addr); err == nil {
		addr = host
	}

	addr = strings.TrimSuffix(strings.TrimPrefix(addr, "["), "]")
	if len(addr) > actorIPAddrMaxLen {
		addr = addr[:actorIPAddrMaxLen]
	}

	return addr
}

// ResourceType is the type of a logged resource, "system:project-incident"
// of "corteza::system:project-incident/12".
func ResourceType(resource string) string {
	resource = strings.TrimPrefix(resource, "corteza::")
	if i := strings.IndexByte(resource, '/'); i >= 0 {
		return resource[:i]
	}
	return resource
}

// workItemResources are the resource identifiers of the project work item
// types (see server/system/service/project_*_actions.yaml `resource:`).
// They're the sole RevisionResourcer implementers today, so enrich() must
// not apply the generic ResourceRevisionID default to them (see above).
var workItemResources = map[string]bool{
	"system:project-request":      true,
	"system:project-incident":     true,
	"system:project-feature":      true,
	"system:project-privacy":      true,
	"system:project-task":         true,
	"system:project-review":       true,
	"system:project-backlog-item": true,
}

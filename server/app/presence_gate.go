package app

import (
	"context"
	"sync"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	cmpService "github.com/crusttech/human/server/compose/service"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/websocket"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

type (
	// rbacPath is a resource as RBAC knows it, by its path alone: right for
	// a kind whose rules do not read the resource's own fields.
	rbacPath string

	// presenceLoader loads one kind of resource by the IDs in its path, with
	// the fields its contextual roles read (an owner, a project, a section).
	presenceLoader func(ctx context.Context, ids []uint64) (rbac.Resource, error)

	// presenceResources answers the resource behind an RBAC path, loading the
	// kinds that need it and keeping each for a short while: presence asks
	// about the same few resources on every move.
	presenceResources struct {
		ctx     context.Context
		loaders map[string]presenceLoader
		ttl     time.Duration

		// who loads them: the service user, known only once the system
		// users are set up, after the services
		as func() auth.Identifiable

		l    sync.Mutex
		kept map[string]keptResource
	}

	keptResource struct {
		res rbac.Resource
		at  time.Time
	}
)

const presenceResourcesMax = 5000

func (r rbacPath) RbacResource() string { return string(r) }

// presenceLoaders are the kinds a screen declares whose permissions depend on
// the resource's own fields. Any other kind is checked by its path.
func presenceLoaders(s store.Storer) map[string]presenceLoader {
	last := func(ids []uint64) uint64 {
		if len(ids) == 0 {
			return 0
		}
		return ids[len(ids)-1]
	}
	one := func(f func(ctx context.Context, id uint64) (rbac.Resource, error)) presenceLoader {
		return func(ctx context.Context, ids []uint64) (rbac.Resource, error) { return f(ctx, last(ids)) }
	}

	return map[string]presenceLoader{
		composeTypes.RecordResourceType: func(ctx context.Context, ids []uint64) (rbac.Resource, error) {
			if len(ids) != 3 || cmpService.DefaultRecord == nil {
				return nil, nil
			}
			rec, _, err := cmpService.DefaultRecord.FindByID(ctx, ids[0], ids[1], ids[2])
			return rec, err
		},
		types.ProjectResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectByID(ctx, s, id)
		}),
		types.ProjectPolicyResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectPolicyByID(ctx, s, id)
		}),
		types.ProjectSensitiveDataResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectSensitiveDataByID(ctx, s, id)
		}),
		types.ProjectDpiaResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectDpiaByID(ctx, s, id)
		}),
		types.ProjectFriaScenarioResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectFriaScenarioByID(ctx, s, id)
		}),
		types.ProjectRiskFrameworkResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectRiskFrameworkByID(ctx, s, id)
		}),
		types.ProjectAiSystemResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectAiSystemByID(ctx, s, id)
		}),
		types.ProjectKnowledgeRegisterResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectKnowledgeRegisterByID(ctx, s, id)
		}),
		types.ProjectRuntimeEnforcementResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectRuntimeEnforcementByID(ctx, s, id)
		}),
		types.ProjectMonitoringRuleResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupProjectMonitoringRuleByID(ctx, s, id)
		}),
		types.RoleResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupRoleByID(ctx, s, id)
		}),
		types.AuthClientResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupAuthClientByID(ctx, s, id)
		}),
		types.AgentResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupAgentByID(ctx, s, id)
		}),
		types.ChatbotResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupChatbotByID(ctx, s, id)
		}),
		automationTypes.WorkflowResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupAutomationWorkflowByID(ctx, s, id)
		}),
		automationTypes.NgAutomationResourceType: one(func(ctx context.Context, id uint64) (rbac.Resource, error) {
			return store.LookupAutomationNgAutomationByID(ctx, s, id)
		}),
	}
}

func newPresenceResources(ctx context.Context, loaders map[string]presenceLoader) *presenceResources {
	return &presenceResources{
		ctx:     ctx,
		loaders: loaders,
		as:      func() auth.Identifiable { return auth.ServiceUser() },
		ttl:     30 * time.Second,
		kept:    make(map[string]keptResource),
	}
}

// get is the resource behind a path, nil when a kind that needs loading
// could not be loaded.
func (p *presenceResources) get(path string) rbac.Resource {
	kind, ids := rbac.ParseResourceID(path)
	load := p.loaders[kind]
	if load == nil {
		return rbacPath(path)
	}

	now := time.Now()
	p.l.Lock()
	if k, ok := p.kept[path]; ok && now.Sub(k.at) < p.ttl {
		p.l.Unlock()
		return k.res
	}
	p.l.Unlock()

	res, err := load(auth.SetIdentityToContext(p.ctx, p.as()), ids)
	if err != nil {
		res = nil
	}

	p.l.Lock()
	if len(p.kept) >= presenceResourcesMax {
		for k, v := range p.kept {
			if now.Sub(v.at) >= p.ttl {
				delete(p.kept, k)
			}
		}
	}
	p.kept[path] = keptResource{res: res, at: now}
	p.l.Unlock()
	return res
}

// threadOps is the operation that reads a thread's messages, by the kind of
// the thread's path: a module's comments are its records.
var threadOps = map[string]string{
	composeTypes.ModuleResourceType: "records.search",
}

// threadGate answers whether a viewer may read a thread's messages, as the
// viewer; a kind with no reading operation here is refused.
func threadGate(ctx context.Context, can func(rbac.Session, string, rbac.Resource) bool, resolve func(string) rbac.Resource) websocket.ThreadGate {
	return func(viewer auth.Identifiable, path string) bool {
		kind, _ := rbac.ParseResourceID(path)
		op := threadOps[kind]
		if op == "" {
			return false
		}
		res := resolve(path)
		if res == nil {
			return false
		}
		return can(rbac.NewSession(ctx, viewer), op, res)
	}
}

// presenceGate answers whether a viewer may read a resource, as the viewer,
// with the resource's own fields where its rules read them.
func presenceGate(ctx context.Context, can func(rbac.Session, string, rbac.Resource) bool, resolve func(string) rbac.Resource) websocket.PresenceGate {
	return func(viewer auth.Identifiable, path string) bool {
		res := resolve(path)
		if res == nil {
			return false
		}
		return can(rbac.NewSession(ctx, viewer), "read", res)
	}
}

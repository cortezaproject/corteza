package service

import (
	"context"
	"strings"
	"sync"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/system/types"
)

type (
	search struct {
		ac searchAccessControl
	}

	searchAccessControl interface {
		can(ctx context.Context, op string, res rbac.Resource) bool
	}

	// SearchKindFn finds up to limit things of one kind whose name matches
	// query, through that kind's own access-checked search
	SearchKindFn func(ctx context.Context, query string, limit uint) ([]*types.SearchHit, error)

	searchKind struct {
		name string
		// the operation that lets a caller search this kind at all
		op  string
		res rbac.Resource
		fn  SearchKindFn
	}
)

const (
	searchDefaultLimit = 8
	searchMaxLimit     = 50
)

// searchKinds is every kind the search covers, in the order results come back
var searchKinds []searchKind

// RegisterSearchKind adds a kind to the search; a caller without op on res
// never has fn run for them
func RegisterSearchKind(name, op string, res rbac.Resource, fn SearchKindFn) {
	searchKinds = append(searchKinds, searchKind{name: name, op: op, res: res, fn: fn})
}

// SearchLink turns a weburl link into the path the webapp's router takes
func SearchLink(link string) string {
	return strings.TrimPrefix(link, strings.TrimRight(weburl.Base(), "/"))
}

func Search() *search {
	return &search{ac: DefaultAccessControl}
}

// Find answers the spotlight: named things matching query, kind by kind. An
// empty kinds searches every kind; a kind the caller may not search, or whose
// search fails, is left out.
func (svc search) Find(ctx context.Context, query string, kinds []string, limit uint) (*types.SearchResult, error) {
	out := &types.SearchResult{Set: []*types.SearchHit{}}

	query = strings.TrimSpace(query)
	if query == "" {
		return out, nil
	}

	if limit == 0 {
		limit = searchDefaultLimit
	}
	if limit > searchMaxLimit {
		limit = searchMaxLimit
	}

	wanted := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		for _, k := range strings.Split(k, ",") {
			if k = strings.TrimSpace(k); k != "" {
				wanted[k] = true
			}
		}
	}

	var run []searchKind
	for _, kind := range searchKinds {
		if len(wanted) > 0 && !wanted[kind.name] {
			continue
		}
		if !svc.ac.can(ctx, kind.op, kind.res) {
			continue
		}
		run = append(run, kind)
	}

	// Kinds are searched at once; the hits keep the registration order.
	found := make([][]*types.SearchHit, len(run))
	var wg sync.WaitGroup
	for i, kind := range run {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if hits, err := kind.fn(ctx, query, limit); err == nil {
				found[i] = hits
			}
		}()
	}
	wg.Wait()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	for i, kind := range run {
		for _, h := range found[i] {
			if h.Name == "" || h.Link == "" {
				continue
			}
			h.Kind = kind.name
			h.Link = SearchLink(h.Link)
			out.Set = append(out.Set, h)
		}
	}

	return out, nil
}

// searchName is the first of the candidates that says anything
func searchName(candidates ...string) string {
	for _, c := range candidates {
		if c = strings.TrimSpace(c); c != "" {
			return c
		}
	}
	return ""
}

func init() {
	paging := func(limit uint) filter.Paging { return filter.Paging{Limit: limit} }

	RegisterSearchKind("application", "applications.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultApplication.Search(ctx, types.ApplicationFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			if !r.Enabled {
				continue
			}
			link := weburl.CustomApplication(r.ID)
			if section := r.SectionURL(); section != "" {
				link = strings.TrimRight(weburl.Base(), "/") + "/" + section
			}
			hits = append(hits, &types.SearchHit{Name: r.Name, Link: link})
		}
		return hits, err
	})

	RegisterSearchKind("project", "projects.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultProject.Search(ctx, types.ProjectFilter{Query: q, LiveOrHead: true, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: searchName(r.Meta.Short, r.Handle), Link: weburl.Project(r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("workflow", "workflows.search", automationComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := automationService.DefaultWorkflow.Search(ctx, automationTypes.WorkflowFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			name := r.Handle
			if r.Meta != nil {
				name = searchName(r.Meta.Name, r.Handle)
			}
			hits = append(hits, &types.SearchHit{Name: name, Link: weburl.Workflow(r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("taq", "ng-automations.search", automationComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := automationService.DefaultNgAutomation.Search(ctx, automationTypes.NgAutomationFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			name := r.Handle
			if r.Meta != nil {
				name = searchName(r.Meta.Short, r.Handle)
			}
			hits = append(hits, &types.SearchHit{Name: name, Link: weburl.TAQ(r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("agent", "agents.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultAgent.Search(ctx, types.AgentFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: searchName(r.Meta.Short, r.Handle), Link: weburl.Agent(r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("chatbot", "chatbots.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultChatbot.Search(ctx, types.ChatbotFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: searchName(r.Name, r.Handle), Link: weburl.Chatbot(r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("user", "users.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultUser.Find(ctx, types.UserFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: searchName(r.Name, r.Handle, r.Email), Link: weburl.User(r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("role", "roles.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultRole.Find(ctx, types.RoleFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: searchName(r.Name, r.Handle), Link: weburl.Role(r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("policy", "project-policys.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultProjectPolicy.Search(ctx, types.ProjectPolicyFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: r.Title, Link: weburl.ProjectPolicy(r.ProjectID, r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("request", "project-requests.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultProjectRequest.Search(ctx, types.ProjectRequestFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: r.Title, Link: weburl.DeskRequest(r.ProjectID, r.Section(), r.ID)})
		}
		return hits, err
	})

	RegisterSearchKind("aiSystem", "project-ai-systems.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultProjectAiSystem.Search(ctx, types.ProjectAiSystemFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: searchName(r.Meta.Short, r.Handle), Link: weburl.ProjectAiSystem(r.ProjectID, r.ID)})
		}
		return hits, err
	})
}

package service

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/pkg/weburl"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

type (
	search struct {
		ac searchAccessControl
		// the version of every revision chain a search shows: its live one,
		// or its head while none is live; nil shows every version
		shown func(context.Context) (types.ProjectSet, error)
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

	// how many times limit a kind is asked for, so that leaving out the
	// copies in other project versions still leaves limit
	searchVersionsOver = 3

	// a query shorter or longer than this, counted in characters, finds nothing
	searchMinQuery = 2
	searchMaxQuery = 100
)

// searchKinds is every kind the search covers, in the order results come back
var searchKinds []searchKind

// RegisterSearchKind adds a kind to the search; a caller without op on res
// never has fn run for them
func RegisterSearchKind(name, op string, res rbac.Resource, fn SearchKindFn) {
	searchKinds = append(searchKinds, searchKind{name: name, op: op, res: res, fn: fn})
}

var searchPresetIcon = regexp.MustCompile(`^pi pi-[a-z0-9-]+$`)

// SearchTile sets a hit's own tile: a preset icon with its colour, else the
// first image given. Anything else leaves the hit without one.
func SearchTile(h *types.SearchHit, icon, color string, images ...string) *types.SearchHit {
	if searchPresetIcon.MatchString(icon) {
		h.Icon, h.Color = icon, color
		return h
	}
	for _, img := range images {
		if img != "" {
			h.Image = img
			break
		}
	}
	return h
}

// how many characters of a longer text a hit shows around its match
const searchSnippetLength = 120

// SearchSnippet is the part of text that holds query, for a hit whose name
// does not: the text itself when short, else the words around the match.
// Empty when text does not hold query.
func SearchSnippet(text, query string) string {
	text = strings.Join(strings.Fields(text), " ")
	rr, qq := []rune(strings.ToLower(text)), []rune(strings.ToLower(query))
	if len(qq) == 0 || len(rr) != utf8.RuneCountInString(text) {
		return ""
	}
	at := -1
	for i := 0; i+len(qq) <= len(rr); i++ {
		if string(rr[i:i+len(qq)]) == string(qq) {
			at = i
			break
		}
	}
	if at < 0 {
		return ""
	}

	orig := []rune(text)
	if len(orig) <= searchSnippetLength {
		return text
	}
	from := at - (searchSnippetLength-len(qq))/2
	if from < 0 {
		from = 0
	}
	to := from + searchSnippetLength
	if to > len(orig) {
		to = len(orig)
		from = to - searchSnippetLength
	}
	out := strings.TrimSpace(string(orig[from:to]))
	if from > 0 {
		out = "…" + out
	}
	if to < len(orig) {
		out += "…"
	}
	return out
}

// SearchSub is the second line of a hit its name does not answer for: the
// first of others that holds query, cut to the words around the match. Empty
// when the name holds query, or nothing does.
func SearchSub(name, query string, others ...string) string {
	if SearchSnippet(name, query) != "" {
		return ""
	}
	for _, text := range others {
		if sub := SearchSnippet(text, query); sub != "" {
			return sub
		}
	}
	return ""
}

// searchApplicationLink is where an application opens: at its section, or at
// its own page when it is a custom one; empty when it has nowhere to open
func searchApplicationLink(r *types.Application) string {
	if section := r.SectionURL(); section != "" {
		return strings.TrimRight(weburl.Base(), "/") + "/" + section
	}
	if r.Unify != nil && r.Unify.Kind == "custom" {
		return weburl.CustomApplication(r.ID)
	}
	return ""
}

// SearchLink turns a weburl link into the path the webapp's router takes
func SearchLink(link string) string {
	return strings.TrimPrefix(link, strings.TrimRight(weburl.Base(), "/"))
}

func Search() *search {
	return &search{ac: DefaultAccessControl, shown: searchShownVersions}
}

// searchShownVersions is every revision chain's live version, or its head
// while none is live, archived chains included
func searchShownVersions(ctx context.Context) (types.ProjectSet, error) {
	set, _, err := store.SearchProjects(ctx, DefaultStore, types.ProjectFilter{LiveOrHead: true, Archived: filter.StateInclusive})
	return set, err
}

// searchVersions is the version a search shows of each revision chain, by
// its own ID and by its chain's root
type searchVersions struct {
	byID   map[uint64]*types.Project
	byRoot map[uint64]*types.Project
}

// project is the shown version a hit belongs to; nil for a hit of no project
// and for a copy in a version that is not shown
func (vv *searchVersions) project(h *types.SearchHit) *types.Project {
	if h.ProjectID != 0 {
		return vv.byID[h.ProjectID]
	}
	if h.ChainID != 0 {
		return vv.byRoot[h.ChainID]
	}
	return nil
}

// Find answers the spotlight: named things matching query, kind by kind. An
// empty kinds searches every kind; a kind the caller may not search is left
// out, and one whose search breaks down is logged and named in Failed.
func (svc search) Find(ctx context.Context, query string, kinds []string, limit uint) (*types.SearchResult, error) {
	out := &types.SearchResult{Set: []*types.SearchHit{}}

	query = strings.Join(strings.Fields(query), " ")
	if n := utf8.RuneCountInString(query); n < searchMinQuery || n > searchMaxQuery {
		return out, nil
	}

	if limit == 0 {
		limit = searchDefaultLimit
	}
	if limit > searchMaxLimit {
		limit = searchMaxLimit
	}

	known := make(map[string]bool, len(searchKinds))
	for _, kind := range searchKinds {
		known[strings.ToLower(kind.name)] = true
	}

	// kinds are named in any case; one the search does not have is refused
	wanted := make(map[string]bool, len(kinds))
	for _, k := range kinds {
		for _, k := range strings.Split(k, ",") {
			if k = strings.ToLower(strings.TrimSpace(k)); k == "" {
				continue
			}
			if !known[k] {
				return nil, errors.InvalidData("unknown search kind %q", k)
			}
			wanted[k] = true
		}
	}

	var run []searchKind
	for _, kind := range searchKinds {
		if len(wanted) > 0 && !wanted[strings.ToLower(kind.name)] {
			continue
		}
		if !svc.ac.can(ctx, kind.op, kind.res) {
			continue
		}
		run = append(run, kind)
	}

	// Kinds are searched at once; the hits keep the registration order.
	found := make([][]*types.SearchHit, len(run))
	failed := make([]error, len(run))
	var wg sync.WaitGroup
	for i, kind := range run {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// more than limit, so the versions left out below still leave
			// limit of a kind that has that many
			hits, err := kind.fn(ctx, query, limit*searchVersionsOver)
			if err == nil {
				found[i] = hits
			} else if !searchRefused(err) {
				failed[i] = err
			}
		}()
	}
	wg.Wait()

	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	versions := svc.shownVersions(ctx, found)
	// whether the caller reads a project, asked once per project
	reads := map[uint64]bool{}
	readsProject := func(p *types.Project) bool {
		if ok, asked := reads[p.ID]; asked {
			return ok
		}
		reads[p.ID] = svc.ac.can(ctx, "read", p)
		return reads[p.ID]
	}

	for i, kind := range run {
		if failed[i] != nil {
			out.Failed = append(out.Failed, kind.name)
			if DefaultLogger != nil {
				DefaultLogger.Named("search").Warn("kind could not be searched", zap.String("kind", kind.name), zap.Error(failed[i]))
			}
			continue
		}
		kept := uint(0)
		for _, h := range found[i] {
			if h.Name == "" || h.Link == "" {
				continue
			}
			var project *types.Project
			if versions != nil {
				project = versions.project(h)
				// a copy in a version of its project other than the one shown
				if h.ProjectID != 0 && project == nil {
					continue
				}
			}
			if kept == limit {
				break
			}
			kept++
			// the project it belongs to, for a caller who reads that project,
			// unless the hit is already called so
			if project != nil && readsProject(project) {
				if name := searchName(project.Meta.Short, project.Handle); name != "" && name != h.Name {
					h.Project = name
				}
			}
			h.Kind = kind.name
			h.Link = SearchLink(h.Link)
			out.Set = append(out.Set, h)
		}
	}

	return out, nil
}

// shownVersions is the version shown of each revision chain, when a hit
// belongs to a project; nil when none does or they cannot be read, which
// shows every version and names no project
func (svc search) shownVersions(ctx context.Context, found [][]*types.SearchHit) *searchVersions {
	if svc.shown == nil {
		return nil
	}
	for _, hits := range found {
		for _, h := range hits {
			if h.ProjectID == 0 && h.ChainID == 0 {
				continue
			}
			set, err := svc.shown(ctx)
			if err != nil {
				if DefaultLogger != nil {
					DefaultLogger.Named("search").Warn("project versions could not be read", zap.Error(err))
				}
				return nil
			}
			vv := &searchVersions{byID: map[uint64]*types.Project{}, byRoot: map[uint64]*types.Project{}}
			for _, p := range set {
				vv.byID[p.ID] = p
				vv.byRoot[p.RootProjectID()] = p
			}
			return vv
		}
	}
	return nil
}

// searchRefused tells a kind's own access check saying no from its search
// breaking down
func searchRefused(err error) bool {
	if errors.IsUnauthorized(err) {
		return true
	}
	var e *errors.Error
	if errors.As(err, &e) {
		return strings.HasPrefix(e.Meta().AsString("type"), "notAllowed")
	}
	return false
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

// searchPerson is the name a person's hit shows, and their email as the
// caller sees it: a name or email masked from the caller names nobody, so the
// handle stands in, and the placeholder only when there is nothing else
func searchPerson(u *types.User) (name, email string) {
	shownName, email := u.Name, u.Email
	if shownName == MaskedName {
		shownName = ""
	}
	if email == MaskedEmail {
		email = ""
	}
	return searchName(shownName, u.Handle, email, u.Name), email
}

func init() {
	paging := func(limit uint) filter.Paging { return filter.Paging{Limit: limit} }

	RegisterSearchKind("application", "applications.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		// one that is switched off or has nowhere to open is left out before
		// the limit is counted
		set, _, err := DefaultApplication.Search(ctx, types.ApplicationFilter{
			Query:  q,
			Paging: paging(limit),
			Check: func(r *types.Application) (bool, error) {
				return r.Enabled && searchApplicationLink(r) != "", nil
			},
		})
		for _, r := range set {
			var icon, color, image, logo string
			if r.Meta != nil {
				icon, color = r.Meta.Icon, r.Meta.Color
			}
			if r.Unify != nil {
				image, logo = r.Unify.Icon, r.Unify.Logo
			}
			hits = append(hits, SearchTile(&types.SearchHit{Name: r.Name, Link: searchApplicationLink(r), ProjectID: r.ProjectID}, icon, color, image, logo))
		}
		return hits, err
	})

	RegisterSearchKind("project", "projects.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultProject.Search(ctx, types.ProjectFilter{Query: q, LiveOrHead: true, Paging: paging(limit)})
		for _, r := range set {
			name := searchName(r.Meta.Short, r.Handle)
			hits = append(hits, SearchTile(&types.SearchHit{Name: name, Link: weburl.Project(r.ID), Sub: SearchSub(name, q, r.Handle)}, r.Meta.Icon, r.Meta.Color))
		}
		return hits, err
	})

	RegisterSearchKind("workflow", "workflows.search", automationComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := automationService.DefaultWorkflow.Search(ctx, automationTypes.WorkflowFilter{Query: q, Disabled: filter.StateInclusive, Paging: paging(limit)})
		for _, r := range set {
			name := r.Handle
			if r.Meta != nil {
				name = searchName(r.Meta.Name, r.Handle)
			}
			var icon, color string
			if r.Meta != nil {
				icon, color = r.Meta.Icon, r.Meta.Color
			}
			hits = append(hits, SearchTile(&types.SearchHit{Name: name, Link: weburl.Workflow(r.ID), Disabled: !r.Enabled, Sub: SearchSub(name, q, r.Handle), ProjectID: r.ProjectID}, icon, color))
		}
		return hits, err
	})

	RegisterSearchKind("taq", "ng-automations.search", automationComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := automationService.DefaultNgAutomation.Search(ctx, automationTypes.NgAutomationFilter{Query: q, Disabled: filter.StateInclusive, Paging: paging(limit)})
		for _, r := range set {
			name := r.Handle
			if r.Meta != nil {
				name = searchName(r.Meta.Short, r.Handle)
			}
			var icon, color string
			if r.Meta != nil {
				if r.Meta.Icon != nil && r.Meta.Icon.Type == "name" {
					icon = r.Meta.Icon.Value
				}
				color = r.Meta.Color
			}
			hits = append(hits, SearchTile(&types.SearchHit{Name: name, Link: weburl.TAQ(r.ID), Disabled: !r.Enabled, Sub: SearchSub(name, q, r.Handle), ProjectID: r.ProjectID}, icon, color))
		}
		return hits, err
	})

	RegisterSearchKind("agent", "agents.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultAgent.Search(ctx, types.AgentFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			name := searchName(r.Meta.Short, r.Handle)
			hits = append(hits, SearchTile(&types.SearchHit{Name: name, Link: weburl.Agent(r.ID), Sub: SearchSub(name, q, r.Handle), ProjectID: r.ProjectID}, r.Meta.Icon, r.Meta.Color))
		}
		return hits, err
	})

	RegisterSearchKind("chatbot", "chatbots.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultChatbot.Search(ctx, types.ChatbotFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			name := searchName(r.Name, r.Handle)
			hits = append(hits, SearchTile(&types.SearchHit{Name: name, Link: weburl.Chatbot(r.ID), Disabled: !r.Enabled, Sub: SearchSub(name, q, r.Handle), ProjectID: r.ProjectID}, r.Icon, r.Color))
		}
		return hits, err
	})

	RegisterSearchKind("user", "users.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultUser.Find(ctx, types.UserFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			name, email := searchPerson(r)
			hits = append(hits, &types.SearchHit{Name: name, Link: weburl.User(r.ID), Sub: SearchSub(name, q, r.Handle, email, r.Username)})
		}
		return hits, err
	})

	RegisterSearchKind("role", "roles.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		set, _, err := DefaultRole.Find(ctx, types.RoleFilter{Query: q, Paging: paging(limit)})
		for _, r := range set {
			var icon, color string
			if r.Meta != nil {
				icon, color = r.Meta.Icon, r.Meta.Color
			}
			name := searchName(r.Name, r.Handle)
			hits = append(hits, SearchTile(&types.SearchHit{Name: name, Link: weburl.Role(r.ID), Sub: SearchSub(name, q, r.Handle), ProjectID: r.ProjectID}, icon, color))
		}
		return hits, err
	})

	RegisterSearchKind("policy", "project-policys.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		projects, narrowed := defaultSearchScope.scope(ctx, &types.ProjectPolicy{ID: searchProbeID})
		if narrowed && len(projects) == 0 {
			return nil, nil
		}
		set, _, err := DefaultProjectPolicy.Search(ctx, types.ProjectPolicyFilter{Query: q, ProjectIDs: projects, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, SearchTile(&types.SearchHit{Name: r.Title, Link: weburl.ProjectPolicy(r.ProjectID, r.ID), ProjectID: r.ProjectID}, r.Meta.Icon, r.Meta.Color))
		}
		return hits, err
	})

	RegisterSearchKind("request", "project-requests.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		projects, narrowed := defaultSearchScope.scope(ctx, &types.ProjectRequest{ID: searchProbeID})
		if narrowed && len(projects) == 0 {
			return nil, nil
		}
		set, _, err := DefaultProjectRequest.Search(ctx, types.ProjectRequestFilter{Query: q, ProjectIDs: projects, Paging: paging(limit)})
		for _, r := range set {
			hits = append(hits, &types.SearchHit{Name: r.Title, Link: weburl.DeskRequest(r.ProjectID, r.Section(), r.ID), ChainID: r.ProjectID})
		}
		return hits, err
	})

	RegisterSearchKind("aiSystem", "project-ai-systems.search", systemComponent, func(ctx context.Context, q string, limit uint) (hits []*types.SearchHit, err error) {
		projects, narrowed := defaultSearchScope.scope(ctx, &types.ProjectAiSystem{ID: searchProbeID})
		if narrowed && len(projects) == 0 {
			return nil, nil
		}
		set, _, err := DefaultProjectAiSystem.Search(ctx, types.ProjectAiSystemFilter{Query: q, ProjectIDs: projects, Paging: paging(limit)})
		for _, r := range set {
			name := searchName(r.Meta.Short, r.Handle)
			hits = append(hits, SearchTile(&types.SearchHit{Name: name, Link: weburl.ProjectAiSystem(r.ProjectID, r.ID), Sub: SearchSub(name, q, r.Handle), ProjectID: r.ProjectID}, r.Meta.Icon, r.Meta.Color))
		}
		return hits, err
	})
}

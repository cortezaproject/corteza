package service

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

type searchAllowAll struct{}

func (searchAllowAll) can(context.Context, string, rbac.Resource) bool { return true }

func TestSearch_FindNamesKindThatBrokeDown(t *testing.T) {
	req := require.New(t)

	kept := searchKinds
	defer func() { searchKinds = kept }()

	hit := func(context.Context, string, uint) ([]*types.SearchHit, error) {
		return []*types.SearchHit{{Name: "Found", Link: "/found"}}, nil
	}

	searchKinds = nil
	RegisterSearchKind("sound", "search", nil, hit)
	RegisterSearchKind("broken", "search", nil, func(context.Context, string, uint) ([]*types.SearchHit, error) {
		return nil, fmt.Errorf("connection lost")
	})
	RegisterSearchKind("refused", "search", nil, func(context.Context, string, uint) ([]*types.SearchHit, error) {
		return nil, ApplicationErrNotAllowedToSearch()
	})

	core, logged := observer.New(zap.WarnLevel)
	keptLogger := DefaultLogger
	DefaultLogger = zap.New(core)
	defer func() { DefaultLogger = keptLogger }()

	out, err := search{ac: searchAllowAll{}}.Find(context.Background(), "found secret", nil, 0)
	req.NoError(err)
	req.Len(out.Set, 1)
	req.Equal("sound", out.Set[0].Kind)
	req.Equal([]string{"broken"}, out.Failed)

	// the breakdown is logged by kind, and what was typed is not
	req.Equal(1, logged.Len())
	entry := logged.All()[0]
	req.Equal("broken", entry.ContextMap()["kind"])
	req.Contains(fmt.Sprint(entry.ContextMap()["error"]), "connection lost")
	req.NotContains(fmt.Sprint(entry.Message, entry.ContextMap()), "found secret")

	out, err = search{ac: searchAllowAll{}}.Find(context.Background(), "found", []string{"sound"}, 0)
	req.NoError(err)
	req.Empty(out.Failed)
}

func TestSearch_FindLeavesTooShortAndTooLongQueriesUnsearched(t *testing.T) {
	req := require.New(t)

	kept := searchKinds
	defer func() { searchKinds = kept }()

	var asked []string
	searchKinds = nil
	RegisterSearchKind("any", "search", nil, func(_ context.Context, q string, _ uint) ([]*types.SearchHit, error) {
		asked = append(asked, q)
		return []*types.SearchHit{{Name: "Found", Link: "/found"}}, nil
	})

	find := func(q string) int {
		out, err := search{ac: searchAllowAll{}}.Find(context.Background(), q, nil, 0)
		req.NoError(err)
		return len(out.Set)
	}

	req.Equal(0, find(""))
	req.Equal(0, find(" a "))
	req.Equal(0, find(strings.Repeat("a", 101)))
	req.Empty(asked)

	// length is counted in characters, not bytes
	req.Equal(1, find("šč"))
	req.Equal(1, find(strings.Repeat("š", 100)))
	req.Equal(0, find(strings.Repeat("š", 101)))
	req.Len(asked, 2)
}

func TestSearch_FindShowsOneVersionOfEachChain(t *testing.T) {
	req := require.New(t)

	kept := searchKinds
	defer func() { searchKinds = kept }()

	var asked uint
	searchKinds = nil
	RegisterSearchKind("policy", "search", nil, func(_ context.Context, _ string, limit uint) ([]*types.SearchHit, error) {
		asked = limit
		return []*types.SearchHit{
			{Name: "Draft copy", Link: "/p/draft", ProjectID: 11},
			{Name: "Live", Link: "/p/live", ProjectID: 10},
			{Name: "Other chain", Link: "/p/other", ProjectID: 20},
			{Name: "No project", Link: "/p/none"},
		}, nil
	})
	RegisterSearchKind("request", "search", nil, func(context.Context, string, uint) ([]*types.SearchHit, error) {
		return []*types.SearchHit{{Name: "On the chain's root", Link: "/r/1"}}, nil
	})

	shown := func(context.Context) (types.ProjectSet, error) {
		return types.ProjectSet{{ID: 10, ProjectID: 1}, {ID: 20}}, nil
	}
	out, err := search{ac: searchAllowAll{}, shown: shown}.Find(context.Background(), "any", nil, 2)
	req.NoError(err)

	var links []string
	for _, h := range out.Set {
		links = append(links, h.Link)
	}
	// the draft copy is left out; the limit counts what is kept
	req.Equal([]string{"/p/live", "/p/other", "/r/1"}, links)
	req.Equal(uint(2*searchVersionsOver), asked)

	// versions that cannot be read leave every version in
	broken := func(context.Context) (types.ProjectSet, error) { return nil, fmt.Errorf("down") }
	out, err = search{ac: searchAllowAll{}, shown: broken}.Find(context.Background(), "any", []string{"policy"}, 8)
	req.NoError(err)
	req.Len(out.Set, 4)
}

func TestSearchPerson(t *testing.T) {
	req := require.New(t)

	name, email := searchPerson(&types.User{Name: MaskedName, Email: MaskedEmail, Handle: "ana"})
	req.Equal("ana", name)
	req.Equal("", email)

	name, _ = searchPerson(&types.User{Name: MaskedName, Email: MaskedEmail})
	req.Equal(MaskedName, name)

	name, email = searchPerson(&types.User{Name: "Ana Novak", Email: "ana@example.org", Handle: "ana"})
	req.Equal("Ana Novak", name)
	req.Equal("ana@example.org", email)

	name, _ = searchPerson(&types.User{Name: MaskedName, Email: "ana@example.org"})
	req.Equal("ana@example.org", name)
}

// searchDeny refuses read on the projects it names and allows everything else
type searchDeny map[uint64]bool

func (d searchDeny) can(_ context.Context, op string, res rbac.Resource) bool {
	if p, ok := res.(*types.Project); ok && op == "read" {
		return !d[p.ID]
	}
	return true
}

func TestSearch_FindNamesTheProjectTheCallerReads(t *testing.T) {
	req := require.New(t)

	kept := searchKinds
	defer func() { searchKinds = kept }()

	searchKinds = nil
	RegisterSearchKind("agent", "search", nil, func(context.Context, string, uint) ([]*types.SearchHit, error) {
		return []*types.SearchHit{
			{Name: "Intake triage", Link: "/a/1", ProjectID: 10},
			{Name: "Hidden project's agent", Link: "/a/2", ProjectID: 20},
			{Name: "Clinic Intake Desk", Link: "/a/3", ProjectID: 10},
			{Name: "Global agent", Link: "/a/4"},
		}, nil
	})
	RegisterSearchKind("request", "search", nil, func(context.Context, string, uint) ([]*types.SearchHit, error) {
		return []*types.SearchHit{{Name: "Chest pain", Link: "/r/1", ChainID: 1}}, nil
	})

	// version 10 is the shown one of the chain rooted at 1, renamed since
	shown := func(context.Context) (types.ProjectSet, error) {
		return types.ProjectSet{
			{ID: 10, ProjectID: 1, Meta: types.ProjectMeta{Short: "Clinic Intake Desk"}},
			{ID: 20, Meta: types.ProjectMeta{Short: "Secret project"}},
		}, nil
	}
	out, err := search{ac: searchDeny{20: true}, shown: shown}.Find(context.Background(), "any", nil, 8)
	req.NoError(err)

	got := map[string]string{}
	for _, h := range out.Set {
		got[h.Name] = h.Project
	}
	req.Equal(map[string]string{
		"Intake triage":          "Clinic Intake Desk",
		"Hidden project's agent": "",
		"Clinic Intake Desk":     "",
		"Global agent":           "",
		"Chest pain":             "Clinic Intake Desk",
	}, got)
}

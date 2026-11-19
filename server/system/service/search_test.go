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

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	"github.com/stretchr/testify/require"
)

// moduleStoreStub knows modules of namespace 1 by handle.
type moduleStoreStub struct {
	store.ComposeModules
	ids map[string]uint64
}

func (s moduleStoreStub) LookupComposeModuleByNamespaceIDHandle(_ context.Context, namespaceID uint64, handle string) (*types.Module, error) {
	if id, ok := s.ids[handle]; ok && namespaceID == 1 {
		return &types.Module{ID: id, NamespaceID: 1, Handle: handle}, nil
	}
	return nil, store.ErrNotFound
}

func TestCheckCustomBlocks(t *testing.T) {
	var (
		ctx     = context.Background()
		modules = moduleStoreStub{ids: map[string]uint64{"task": 42}}
		check   = func(bb types.PageBlocks) error { return checkCustomBlocks(ctx, modules, 1, bb, nil) }
		custom  = func(opts map[string]any) types.PageBlocks {
			return types.PageBlocks{{Kind: "Content"}, {Kind: "Custom", Options: opts}}
		}
	)

	require.NoError(t, check(custom(map[string]any{"applicationID": "123"})))
	require.NoError(t, check(custom(map[string]any{"source": "<p>hi</p>"})))

	require.ErrorContains(t, check(custom(map[string]any{})), "block 2 (Custom): the source is empty")

	// held to a custom application's default cap
	page := func(size int) string { return "<p>" + strings.Repeat("x", size-len("<p></p>")) + "</p>" }
	require.NoError(t, check(custom(map[string]any{"source": page(300 * 1024)})))
	require.NoError(t, check(custom(map[string]any{"source": page(systemService.ApplicationSourceMaxSize)})))
	require.ErrorContains(t, check(custom(map[string]any{"source": page(systemService.ApplicationSourceMaxSize + 1)})), "the limit is")
	require.ErrorContains(t, check(custom(map[string]any{"source": "<script>fetch('/x')</script>"})), "connect-src 'none'")

	// HTML of its own is checked even beside an application.
	require.ErrorContains(t, check(custom(map[string]any{"applicationID": "123", "source": "<script>alert(1)</script>"})), "alert()")

	// A script from an origin the block lists is admitted, and the list is
	// stored as bare origins.
	blocks := custom(map[string]any{
		"source":  `<script src="https://cdn.jsdelivr.net/npm/chart.js@4.4.0"></script>`,
		"origins": []any{"https://CDN.jsdelivr.net/", "https://cdn.jsdelivr.net"},
	})
	require.NoError(t, check(blocks))
	require.Equal(t, []string{"https://cdn.jsdelivr.net"}, blocks[1].Options["origins"])

	require.ErrorContains(t, check(custom(map[string]any{"source": `<script src="https://cdn.jsdelivr.net/npm/x.js"></script>`})), "allowed origins")
	require.ErrorContains(t, check(custom(map[string]any{"source": "<p>hi</p>", "origins": []any{"http://evil.test"}})), "not https")

	// When the viewer is asked takes the three modes, or nothing.
	require.NoError(t, check(custom(map[string]any{"source": "<p>hi</p>", "askWrites": "never", "askDeletes": "always", "askAutomations": ""})))
	require.ErrorContains(t, check(custom(map[string]any{"source": "<p>hi</p>", "askDeletes": "rarely"})), "askDeletes must be once, always or never")

	// Whether a link warns first is always or never, or nothing.
	require.NoError(t, check(custom(map[string]any{"source": "<p>hi</p>", "askLinks": "never"})))
	require.ErrorContains(t, check(custom(map[string]any{"source": "<p>hi</p>", "askLinks": "once"})), "askLinks must be always or never")

	// A link that leaves the page is refused unless the block allows links.
	link := `<a href="https://example.com">x</a>`
	require.ErrorContains(t, check(custom(map[string]any{"source": link})), "Allow clickable links")
	require.NoError(t, check(custom(map[string]any{"source": link, "links": true})))
}

func TestCheckCustomBlocksResolvesWhatItDeclares(t *testing.T) {
	ctx := context.Background()
	modules := moduleStoreStub{ids: map[string]uint64{"task": 42}}
	block := func(opts map[string]any) types.PageBlocks {
		opts["source"] = "<p>hi</p>"
		return types.PageBlocks{{Kind: "Custom", Options: opts}}
	}

	// Each module is stored beside its ID, whatever the caller sent there.
	bb := block(map[string]any{"modules": []any{"task"}, "moduleIDs": map[string]any{"task": "999"}})
	require.NoError(t, checkCustomBlocks(ctx, modules, 1, bb, nil))
	require.Equal(t, map[string]string{"task": "42"}, bb[0].Options["moduleIDs"])

	err := checkCustomBlocks(ctx, modules, 1, block(map[string]any{"modules": []any{"lead"}}), nil)
	require.ErrorContains(t, err, `there is no module "lead" in this page's namespace`)

	// A module of another namespace is no module of this page's.
	err = checkCustomBlocks(ctx, modules, 2, block(map[string]any{"modules": []any{"task"}}), nil)
	require.ErrorContains(t, err, `no module "task"`)

	err = checkCustomBlocks(ctx, modules, 1, block(map[string]any{"modules": []any{"task"}, "writes": []any{"lead"}}), nil)
	require.ErrorContains(t, err, `may change module "lead" but does not read it`)

	err = checkCustomBlocks(ctx, modules, 1, block(map[string]any{"modules": []any{"task"}, "deletes": []any{"lead"}}), nil)
	require.ErrorContains(t, err, `may delete from module "lead" but does not read it`)
}

// On a project's page, a Custom block may declare and load, and a Content
// block load, files only from what its version approves.
func TestCheckCustomBlocks_ProjectHosts(t *testing.T) {
	var (
		ctx     = context.Background()
		modules = moduleStoreStub{ids: map[string]uint64{}}
		allowed = []string{"https://cdn.jsdelivr.net", "https://cdnjs.cloudflare.com"}
		check   = func(allowed []string, bb ...types.PageBlock) error {
			return checkCustomBlocks(ctx, modules, 1, types.PageBlocks(bb), allowed)
		}
		custom = func(opts map[string]any) types.PageBlock { return types.PageBlock{Kind: "Custom", Options: opts} }
		body   = func(html string) types.PageBlock {
			return types.PageBlock{Kind: "Content", Options: map[string]any{"body": html}}
		}
	)

	require.NoError(t, check(allowed, custom(map[string]any{"source": "<p>hi</p>", "origins": []any{"https://cdn.jsdelivr.net"}})))
	require.NoError(t, check(allowed, body(`<img src="https://cdn.jsdelivr.net/x.png">`)))

	require.ErrorContains(t,
		check(allowed, custom(map[string]any{"source": "<p>hi</p>", "origins": []any{"https://unpkg.com"}})),
		"block 1 (Custom): https://unpkg.com is not an approved content delivery network")
	require.ErrorContains(t,
		check([]string{"https://cdn.jsdelivr.net"}, custom(map[string]any{"source": `<script src="https://cdnjs.cloudflare.com/ajax/libs/x.js"></script>`})),
		"block 1 (Custom): https://cdnjs.cloudflare.com is switched off")
	require.ErrorContains(t,
		check(allowed, body(`<p>hi</p>`), body(`<link rel="stylesheet" href="https://fonts.googleapis.com/css">`)),
		"block 2 (Content): https://fonts.googleapis.com is not an approved")

	iframe := func(opts map[string]any) types.PageBlock { return types.PageBlock{Kind: "IFrame", Options: opts} }
	require.NoError(t, check(allowed, iframe(map[string]any{"src": "https://cdn.jsdelivr.net/embed/${record.values.place}"})))
	require.ErrorContains(t,
		check(allowed, body(`<p>hi</p>`), iframe(map[string]any{"src": "https://maps.example.com/embed?q=1"})),
		"block 2 (IFrame): https://maps.example.com is not an approved")
	require.NoError(t, check(allowed, iframe(map[string]any{"srcField": "url"})), "an address read from a record field is not checked here")
	require.NoError(t, check(nil, iframe(map[string]any{"src": "https://maps.example.com/embed"})), "outside a project nothing is held to it")

	require.NoError(t, check(nil, body(`<img src="https://anywhere.example.com/x.png">`)), "outside a project nothing is held to it")
}

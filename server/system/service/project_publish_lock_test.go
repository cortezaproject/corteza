package service

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/dml"
	"github.com/crusttech/human/server/system/types"
)

// heldPublishDeps stands in for the record copy of a publish. Its first copy
// signals entered and waits for release; every copy is counted.
type heldPublishDeps struct {
	fakeProjectPublishDeps

	copies  atomic.Int32
	entered chan struct{}
	release chan struct{}
	hold    time.Duration
}

func (d *heldPublishDeps) NewMigration() *dml.Migration { return &dml.Migration{} }

func (d *heldPublishDeps) ReplaceConnection(context.Context, *dal.ConnectionWrap, bool) error {
	if d.copies.Add(1) == 1 && d.entered != nil {
		close(d.entered)
		<-d.release
	}
	time.Sleep(d.hold)
	return nil
}

// seedPublishChain is a live project with a chatbot holding an embed key, and
// its draft with every gate signed.
func seedPublishChain(t *testing.T) (*project, store.Storer, *types.Project, *types.Project) {
	t.Helper()
	ctx := context.Background()
	svc, s := newTestProjectRevisionService(t)

	root := seedRevisionProject(t, s, "publish-lock-"+strconv.FormatUint(nextID(), 10))
	rootNs, err := store.LookupComposeNamespaceByID(ctx, s, root.Config.NamespaceID)
	require.NoError(t, err)
	rootNs.Slug, rootNs.Enabled = root.Handle, true
	require.NoError(t, store.UpdateComposeNamespace(ctx, s, rootNs))

	require.NoError(t, store.CreateChatbot(ctx, s, &types.Chatbot{
		ID:        nextID(),
		ProjectID: root.ID,
		Handle:    "support",
		WidgetKey: root.Handle + "-embed",
		CreatedAt: time.Now(),
	}))

	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)
	approveDraft(t, svc, s, draft)
	return svc, s, root, draft
}

func useDeps(svc *project, d *heldPublishDeps) {
	svc.services.dalSvc = d
	svc.services.dalConns = d
	svc.services.recordSvc = d
}

// A request that reaches the record copy: one mapping, nothing to read from.
var copyingPublish = types.PublishRequest{Confirm: true, Mappings: []types.ModuleMapping{{Module: "nothing"}}}

// requireOnePublish holds the chain to one publish: the parent retired, the
// draft live, and the embed key on the live chatbot.
func requireOnePublish(t *testing.T, s store.Storer, root, draft *types.Project, key string) {
	t.Helper()
	ctx := context.Background()

	r, err := store.LookupProjectByID(ctx, s, root.ID)
	require.NoError(t, err)
	require.Equal(t, types.ProjectStatusDeprecated, r.Status)
	d, err := store.LookupProjectByID(ctx, s, draft.ID)
	require.NoError(t, err)
	require.Equal(t, types.ProjectStatusActive, d.Status)

	bot, err := store.LookupChatbotByWidgetKey(ctx, s, key)
	require.NoError(t, err, "the published embed key names a chatbot")
	require.Equal(t, draft.ID, bot.ProjectID, "the published embed key is on the live version's chatbot")

	live, _, err := store.SearchChatbots(ctx, s, types.ChatbotFilter{ProjectID: draft.ID})
	require.NoError(t, err)
	require.Len(t, live, 1)
	require.Equal(t, key, live[0].WidgetKey)
}

func requirePublishRunning(t *testing.T, err error, what string) {
	t.Helper()
	require.Error(t, err, what)
	var e *errors.Error
	require.True(t, errors.As(err, &e), what)
	typ, _ := e.MetaValue("type")
	require.Equal(t, "publishRunning", typ, what)
}

func TestPublishRefusesASecondPublishOfTheChainWhileOneRuns(t *testing.T) {
	ctx := context.Background()
	svc, s, root, draft := seedPublishChain(t)
	deps := &heldPublishDeps{entered: make(chan struct{}), release: make(chan struct{})}
	useDeps(svc, deps)
	var released sync.Once
	release := func() { released.Do(func() { close(deps.release) }) }
	t.Cleanup(release)

	first := make(chan error, 1)
	go func() {
		_, err := svc.Publish(ctx, draft.ID, copyingPublish)
		first <- err
	}()

	select {
	case <-deps.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the first publish never reached the record copy")
	}

	_, err := svc.Publish(ctx, draft.ID, copyingPublish)
	requirePublishRunning(t, err, "a second publish while the first copies records")

	// Nothing else reshapes the chain under it either.
	_, err = svc.Archive(ctx, draft.ID)
	requirePublishRunning(t, err, "archiving the draft")
	_, err = svc.Archive(ctx, root.ID)
	requirePublishRunning(t, err, "archiving the live version")
	_, err = svc.DeleteVersion(ctx, draft.ID)
	requirePublishRunning(t, err, "discarding the draft")
	requirePublishRunning(t, svc.DeleteByID(ctx, root.ID), "deleting the project")

	release()
	require.NoError(t, <-first)

	require.EqualValues(t, 1, deps.copies.Load(), "the live records are copied once")
	requireOnePublish(t, s, root, draft, root.Handle+"-embed")

	// The chain is free again once the publish is over.
	_, err = svc.Publish(ctx, draft.ID, copyingPublish)
	require.EqualError(t, err, "only draft projects can be published")
}

func TestPublishTwoAtOnceOneSucceeds(t *testing.T) {
	ctx := context.Background()
	svc, s, root, draft := seedPublishChain(t)
	deps := &heldPublishDeps{hold: 100 * time.Millisecond}
	useDeps(svc, deps)

	var (
		start sync.WaitGroup
		done  sync.WaitGroup
		ok    atomic.Int32
	)
	start.Add(1)
	for i := 0; i < 2; i++ {
		done.Add(1)
		go func() {
			defer done.Done()
			start.Wait()
			if _, err := svc.Publish(ctx, draft.ID, copyingPublish); err == nil {
				ok.Add(1)
			}
		}()
	}
	start.Done()
	done.Wait()

	require.EqualValues(t, 1, ok.Load(), "exactly one of two simultaneous publishes succeeds")
	require.EqualValues(t, 1, deps.copies.Load(), "the live records are copied once")
	requireOnePublish(t, s, root, draft, root.Handle+"-embed")
}

// TestPublishSwapRunsOnceWithoutTheClaim covers the check inside the swap
// transaction: a publish whose claim was lost still finds the draft already
// published and leaves the chain and its embed key as the other one left them.
func TestPublishSwapRunsOnceWithoutTheClaim(t *testing.T) {
	ctx := context.Background()
	svc, s, root, draft := seedPublishChain(t)
	deps := &heldPublishDeps{entered: make(chan struct{}), release: make(chan struct{})}
	useDeps(svc, deps)
	var released sync.Once
	release := func() { released.Do(func() { close(deps.release) }) }
	t.Cleanup(release)

	first := make(chan error, 1)
	go func() {
		_, err := svc.Publish(ctx, draft.ID, copyingPublish)
		first <- err
	}()
	select {
	case <-deps.entered:
	case <-time.After(10 * time.Second):
		t.Fatal("the first publish never reached the record copy")
	}

	endPublish(root.ID)
	_, err := svc.Publish(ctx, draft.ID, copyingPublish)
	require.NoError(t, err)

	release()
	require.EqualError(t, <-first, "only draft projects can be published")
	requireOnePublish(t, s, root, draft, root.Handle+"-embed")
}

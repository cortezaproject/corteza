package service

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// recordingTAQRuntime records each project synced, with the project's status
// at the moment of the sync.
type recordingTAQRuntime struct {
	s      store.Storer
	synced []syncedProject
}

type syncedProject struct {
	id     uint64
	status types.ProjectStatus
}

func (r *recordingTAQRuntime) SyncProject(ctx context.Context, projectID uint64) error {
	p, err := store.LookupProjectByID(ctx, r.s, projectID)
	if err != nil {
		return err
	}
	r.synced = append(r.synced, syncedProject{id: projectID, status: p.Status})
	return nil
}

func withRecordingTAQRuntime(t *testing.T, s store.Storer) *recordingTAQRuntime {
	t.Helper()

	rec := &recordingTAQRuntime{s: s}
	prev := projectTAQs
	projectTAQs = func() projectTAQRuntime { return rec }
	t.Cleanup(func() { projectTAQs = prev })
	return rec
}

// pageCopyingCloner is the fake namespace cloner plus the namespace's pages,
// copied verbatim the way the envoy clone copies them.
type pageCopyingCloner struct{ fakeProjectNamespaceCloner }

func (c pageCopyingCloner) CloneFromStore(ctx context.Context, sourceNsID uint64, dup *composeTypes.Namespace) (*composeTypes.Namespace, error) {
	ns, err := c.fakeProjectNamespaceCloner.CloneFromStore(ctx, sourceNsID, dup)
	if err != nil {
		return nil, err
	}

	pp, _, err := store.SearchComposePages(ctx, c.s, composeTypes.PageFilter{NamespaceID: sourceNsID})
	if err != nil {
		return nil, err
	}

	for _, p := range pp {
		cp := *p
		cp.ID = nextID()
		cp.NamespaceID = ns.ID
		if err = store.CreateComposePage(ctx, c.s, &cp); err != nil {
			return nil, err
		}
	}

	return ns, nil
}

func taqConstraint(name, typ, value string) automationTypes.NgTriggerConstraint {
	return automationTypes.NgTriggerConstraint{
		Name:   name,
		Op:     "=",
		Values: []automationTypes.NgTriggerConstraintValue{{Type: typ, Value: value}},
	}
}

func seedTriggeredTAQ(t *testing.T, s store.Storer, projectID uint64, handle string, tt ...*automationTypes.NgAutomationTrigger) *automationTypes.NgAutomation {
	t.Helper()

	a := &automationTypes.NgAutomation{
		ID:        nextID(),
		ProjectID: projectID,
		Handle:    handle,
		Enabled:   true,
		Meta:      &automationTypes.NgAutomationMeta{Short: handle},
		Triggers:  tt,
		CreatedAt: time.Now(),
	}
	require.NoError(t, store.CreateAutomationNgAutomation(context.Background(), s, a))
	return a
}

func loadProjectTAQ(t *testing.T, s store.Storer, projectID uint64, handle string) *automationTypes.NgAutomation {
	t.Helper()

	a, err := store.LookupAutomationNgAutomationByProjectIDHandle(context.Background(), s, projectID, handle)
	require.NoError(t, err)
	return a
}

func setNamespaceSlug(t *testing.T, s store.Storer, nsID uint64, slug string) {
	t.Helper()

	ns, err := store.LookupComposeNamespaceByID(context.Background(), s, nsID)
	require.NoError(t, err)
	ns.Slug, ns.Enabled = slug, true
	require.NoError(t, store.UpdateComposeNamespace(context.Background(), s, ns))
}

func idStr(id uint64) string { return strconv.FormatUint(id, 10) }

// TL;DR: a draft's TAQ copies fire on the draft's own namespace and modules —
// ID constraints follow the clone's ID map, the namespace slug becomes the
// draft's — and are put on the eventbus as soon as the draft exists.
func TestCreateRevision_TAQTriggersFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	rec := withRecordingTAQRuntime(t, s)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "taq-follow")
	setNamespaceSlug(t, s, parent.Config.NamespaceID, parent.Handle)

	orders := seedCloneModule(t, s, parent.ID, parent.Config.NamespaceID, "orders", "Orders")
	unnamed := seedCloneModule(t, s, parent.ID, parent.Config.NamespaceID, "", "Unnamed")

	src := seedTriggeredTAQ(t, s, parent.ID, "on_order",
		&automationTypes.NgAutomationTrigger{
			ID: 1, Enabled: true, ResourceType: "compose:record", EventType: "afterCreate",
			Constraints: []automationTypes.NgTriggerConstraint{
				taqConstraint("namespace", "ID", idStr(parent.Config.NamespaceID)),
				taqConstraint("module", "ComposeModule", idStr(orders.ID)),
			},
		},
		&automationTypes.NgAutomationTrigger{
			ID: 2, Enabled: true, ResourceType: "compose:record", EventType: "afterUpdate",
			Constraints: []automationTypes.NgTriggerConstraint{
				taqConstraint("namespace", "Handle", parent.Handle),
				taqConstraint("module", "Handle", "orders"),
			},
		},
		&automationTypes.NgAutomationTrigger{
			ID: 3, Enabled: true, ResourceType: "compose:record", EventType: "afterDelete",
			Constraints: []automationTypes.NgTriggerConstraint{
				taqConstraint("module", "ID", idStr(unnamed.ID)),
			},
		},
	)

	draft, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	draftNs, err := store.LookupComposeNamespaceByID(ctx, s, draft.Config.NamespaceID)
	require.NoError(t, err)
	draftMods, _, err := store.SearchComposeModules(ctx, s, composeTypes.ModuleFilter{NamespaceID: draftNs.ID})
	require.NoError(t, err)
	draftOrders := draftMods.FindByHandle("orders")
	require.NotNil(t, draftOrders)

	cp := loadProjectTAQ(t, s, draft.ID, "on_order")
	require.Len(t, cp.Triggers, 3)

	byID := cp.Triggers[0].Constraints
	require.Equal(t, idStr(draftNs.ID), byID[0].Values[0].Value, "the namespace ID constraint names the draft's namespace")
	require.Equal(t, idStr(draftOrders.ID), byID[1].Values[0].Value, "the module ID constraint names the draft's module")
	require.True(t, cp.Triggers[0].Enabled)

	byHandle := cp.Triggers[1].Constraints
	require.Equal(t, draftNs.Slug, byHandle[0].Values[0].Value, "the namespace slug constraint names the draft's slug")
	require.NotEqual(t, parent.Handle, draftNs.Slug)
	require.Equal(t, "orders", byHandle[1].Values[0].Value, "a module handle survives the clone")

	require.False(t, cp.Triggers[2].Enabled, "a trigger on a parent module with no copy must not fire on the parent's data")

	orig := loadProjectTAQ(t, s, parent.ID, "on_order")
	require.Equal(t, src.Triggers, orig.Triggers, "the parent's own triggers are left alone")

	require.Equal(t, []syncedProject{{id: draft.ID, status: types.ProjectStatusDraft}}, rec.synced,
		"the draft's TAQ copies are registered once the draft exists")
}

// TL;DR: publishing hands the incoming revision's TAQs the live slug and
// re-syncs both revisions after the parent is deprecated, which takes the
// parent's TAQs off the eventbus.
func TestPublish_TAQsFollowTheLiveSlugAndTheParentRetires(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.dalSvc = fakeProjectPublishDeps{}
	svc.services.dalConns = fakeProjectPublishDeps{}
	svc.services.recordSvc = fakeProjectPublishDeps{}
	rec := withRecordingTAQRuntime(t, s)
	ctx := context.Background()

	root := seedRevisionProject(t, s, "taq-publish")
	setNamespaceSlug(t, s, root.Config.NamespaceID, root.Handle)

	seedTriggeredTAQ(t, s, root.ID, "by_slug", &automationTypes.NgAutomationTrigger{
		ID: 1, Enabled: true, ResourceType: "compose:record", EventType: "afterCreate",
		Constraints: []automationTypes.NgTriggerConstraint{taqConstraint("namespace", "Handle", root.Handle)},
	})

	draft, err := svc.CreateRevision(ctx, root.ID)
	require.NoError(t, err)
	require.Equal(t, root.Handle+"-rev1", loadProjectTAQ(t, s, draft.ID, "by_slug").Triggers[0].Constraints[0].Values[0].Value)

	approveDraft(t, svc, s, draft)
	rec.synced = nil

	_, err = svc.Publish(ctx, draft.ID, types.PublishRequest{Confirm: true, DiscardRecords: true})
	require.NoError(t, err)

	require.Equal(t, root.Handle, loadProjectTAQ(t, s, draft.ID, "by_slug").Triggers[0].Constraints[0].Values[0].Value,
		"the incoming revision's TAQs follow their namespace to the live slug")
	require.Equal(t, root.Handle, loadProjectTAQ(t, s, root.ID, "by_slug").Triggers[0].Constraints[0].Values[0].Value,
		"the outgoing revision's TAQs are not rewritten")

	require.Equal(t, []syncedProject{
		{id: root.ID, status: types.ProjectStatusDeprecated},
		{id: draft.ID, status: types.ProjectStatusActive},
	}, rec.synced, "both revisions are re-synced once the swap is committed")
}

// TL;DR: archiving or unarchiving a project re-syncs its TAQs.
func TestArchive_SyncsTheProjectTAQs(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	rec := withRecordingTAQRuntime(t, s)
	ctx := context.Background()

	p := seedRevisionProject(t, s, "taq-archive")

	_, err := svc.Archive(ctx, p.ID)
	require.NoError(t, err)
	_, err = svc.Unarchive(ctx, p.ID)
	require.NoError(t, err)

	require.Len(t, rec.synced, 2)
	require.Equal(t, p.ID, rec.synced[0].id)
	require.Equal(t, p.ID, rec.synced[1].id)
}

// TL;DR: a draft's Automation-block buttons and record-list selection buttons
// run the draft's TAQ copies, not the parent's; a button on a TAQ outside the
// project and a workflow button are left alone.
func TestCreateRevision_PageAutomationButtonsFollowTheDraft(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	svc.services.nsSvc = pageCopyingCloner{fakeProjectNamespaceCloner{s: s}}
	withRecordingTAQRuntime(t, s)
	ctx := context.Background()

	parent := seedRevisionProject(t, s, "taq-buttons")
	owned := seedCloneTAQ(t, s, parent.ID, "button_taq")
	shared := seedCloneTAQ(t, s, 0, "shared_button_taq")

	page := &composeTypes.Page{
		ID:          nextID(),
		ProjectID:   parent.ID,
		NamespaceID: parent.Config.NamespaceID,
		Handle:      "buttons",
		Title:       "Buttons",
		CreatedAt:   time.Now(),
		Blocks: composeTypes.PageBlocks{
			{Kind: "Automation", Options: map[string]interface{}{"buttons": []interface{}{
				map[string]interface{}{"label": "Owned", "automationID": idStr(owned.ID)},
				map[string]interface{}{"label": "Shared", "automationID": idStr(shared.ID)},
				map[string]interface{}{"label": "Workflow", "workflowID": "4242"},
			}}},
			{Kind: "RecordList", Options: map[string]interface{}{"selectionButtons": []interface{}{
				map[string]interface{}{"label": "Bulk", "automationID": idStr(owned.ID)},
			}}},
		},
	}
	require.NoError(t, store.CreateComposePage(ctx, s, page))

	draft, err := svc.CreateRevision(ctx, parent.ID)
	require.NoError(t, err)

	pp, _, err := store.SearchComposePages(ctx, s, composeTypes.PageFilter{NamespaceID: draft.Config.NamespaceID, Deleted: filter.StateInclusive})
	require.NoError(t, err)
	require.Len(t, pp, 1)

	copied := loadProjectTAQ(t, s, draft.ID, "button_taq")

	buttons := pp[0].Blocks[0].Options["buttons"].([]interface{})
	require.Equal(t, idStr(copied.ID), buttons[0].(map[string]interface{})["automationID"])
	require.Equal(t, idStr(shared.ID), buttons[1].(map[string]interface{})["automationID"])
	require.Equal(t, "4242", buttons[2].(map[string]interface{})["workflowID"])

	selection := pp[0].Blocks[1].Options["selectionButtons"].([]interface{})
	require.Equal(t, idStr(copied.ID), selection[0].(map[string]interface{})["automationID"])

	orig, err := store.LookupComposePageByID(ctx, s, page.ID)
	require.NoError(t, err)
	require.Equal(t, idStr(owned.ID), orig.Blocks[0].Options["buttons"].([]interface{})[0].(map[string]interface{})["automationID"],
		"the parent's page keeps running the parent's TAQ")
}

package agentic

import (
	"context"
	"errors"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type kbCalls struct {
	created, updated []*sysTypes.KnowledgeBase
	deleted          []uint64
}

// withKBFakes gives the draft project namespace 77 with modules ticket (21)
// and customer (22); module 99 lives in namespace 88. Knowledge base 300 is the
// draft's, 400 another project's.
func withKBFakes(t *testing.T) *kbCalls {
	t.Helper()
	withProjects(t,
		&sysTypes.Project{ID: draftProjectID, Status: sysTypes.ProjectStatusDraft, Config: sysTypes.ProjectConfig{NamespaceID: 77}},
		&sysTypes.Project{ID: activeProjectID, Status: sysTypes.ProjectStatusActive, Config: sysTypes.ProjectConfig{NamespaceID: 78}},
	)

	calls := &kbCalls{}
	kbs := map[uint64]*sysTypes.KnowledgeBase{
		300: {ID: 300, ProjectID: draftProjectID, Handle: "topics", Title: "Topics", AutoRetrieve: true, Context: kbContext(77, []uint64{21}, nil)},
		400: {ID: 400, ProjectID: otherProjectID, Handle: "theirs", Title: "Theirs"},
	}

	orig := projectKnowledgeBases
	t.Cleanup(func() { projectKnowledgeBases = orig })

	projectKnowledgeBases.find = func(_ context.Context, id uint64) (*sysTypes.KnowledgeBase, error) {
		if kb, ok := kbs[id]; ok {
			c := *kb
			return &c, nil
		}
		return nil, errors.New("knowledge base not found")
	}
	projectKnowledgeBases.resolve = func(ctx context.Context, projectID uint64, ref string, _ filter.State) (uint64, error) {
		return inProject("knowledge base", projectID, ref,
			func(id uint64) (owned, error) {
				kb, err := projectKnowledgeBases.find(ctx, id)
				if err != nil {
					return owned{}, err
				}
				return owned{kb.ID, kb.ProjectID}, nil
			},
			func(h string) ([]owned, error) {
				for _, kb := range kbs {
					if kb.Handle == h && kb.ProjectID == projectID {
						return []owned{{kb.ID, kb.ProjectID}}, nil
					}
				}
				return nil, nil
			},
		)
	}
	projectKnowledgeBases.create = func(_ context.Context, kb *sysTypes.KnowledgeBase) (*sysTypes.KnowledgeBase, error) {
		kb.ID = 500
		calls.created = append(calls.created, kb)
		return kb, nil
	}
	projectKnowledgeBases.update = func(_ context.Context, kb *sysTypes.KnowledgeBase) (*sysTypes.KnowledgeBase, error) {
		calls.updated = append(calls.updated, kb)
		return kb, nil
	}
	projectKnowledgeBases.delete = func(_ context.Context, id uint64) error {
		calls.deleted = append(calls.deleted, id)
		return nil
	}
	projectKnowledgeBases.module = func(_ context.Context, ns uint64, ref string) (*cmpTypes.Module, error) {
		switch ref {
		case "ticket", "21":
			return &cmpTypes.Module{ID: 21, NamespaceID: 77, Handle: "ticket", Fields: cmpTypes.ModuleFieldSet{
				{Name: "subject", Kind: "String"},
				{Name: "priority", Kind: "Number"},
			}}, nil
		case "customer":
			return &cmpTypes.Module{ID: 22, NamespaceID: 77, Handle: "customer"}, nil
		case "99":
			// A lookup by ID that does not scope by namespace.
			return &cmpTypes.Module{ID: 99, NamespaceID: 88}, nil
		}
		return nil, errors.New("module not found")
	}
	projectKnowledgeBases.moduleIDs = func(context.Context, uint64, []uint64) (cmpTypes.ModuleSet, error) { return nil, nil }
	return calls
}

func TestProjectKnowledgeBaseCreate(t *testing.T) {
	reg := projectTools(t)

	t.Run("modules are resolved in the project's namespace", func(t *testing.T) {
		calls := withKBFakes(t)
		out, err := reg.call(t, "system_project_knowledge_base_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "Support topics", "modules": `["ticket","customer"]`,
		})
		require.NoError(t, err)
		require.Len(t, calls.created, 1)
		kb := calls.created[0]
		assert.Equal(t, draftProjectID, kb.ProjectID)
		assert.Equal(t, []sysTypes.KnowledgeBaseNamespaceContext{{NamespaceID: 77, ModuleIDs: sysTypes.KnowledgeBaseIDList{21, 22}}}, kb.Context.Namespaces)
		assert.Len(t, out["modules"], 2)
	})

	t.Run("a module of another namespace is refused", func(t *testing.T) {
		calls := withKBFakes(t)
		_, err := reg.call(t, "system_project_knowledge_base_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "X", "modules": `["99"]`,
		})
		require.ErrorContains(t, err, "not in project")
		assert.Empty(t, calls.created)
	})

	t.Run("a non-draft project is refused", func(t *testing.T) {
		calls := withKBFakes(t)
		_, err := reg.call(t, "system_project_knowledge_base_create", map[string]any{
			"projectID": pid(activeProjectID), "title": "X",
		})
		require.ErrorContains(t, err, "not a draft")
		assert.Empty(t, calls.created)
	})
}

func TestProjectKnowledgeBaseWrites(t *testing.T) {
	reg := projectTools(t)

	t.Run("update merges and replaces modules", func(t *testing.T) {
		calls := withKBFakes(t)
		_, err := reg.call(t, "system_project_knowledge_base_update", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "description": "What tickets mean", "modules": `["customer"]`,
		})
		require.NoError(t, err)
		require.Len(t, calls.updated, 1)
		assert.Equal(t, "Topics", calls.updated[0].Title, "absent keeps it")
		assert.Equal(t, "What tickets mean", calls.updated[0].Description)
		assert.Equal(t, sysTypes.KnowledgeBaseIDList{22}, calls.updated[0].Context.Namespaces[0].ModuleIDs)
	})

	t.Run("another project's knowledge base is refused", func(t *testing.T) {
		calls := withKBFakes(t)
		_, err := reg.call(t, "system_project_knowledge_base_update", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "400", "title": "Mine now",
		})
		require.ErrorContains(t, err, "does not belong to project")
		_, err = reg.call(t, "system_project_knowledge_base_delete", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "theirs",
		})
		require.ErrorContains(t, err, "no knowledge base \"theirs\" in project")
		assert.Empty(t, calls.updated)
		assert.Empty(t, calls.deleted)
	})

	t.Run("delete on a non-draft project is refused", func(t *testing.T) {
		calls := withKBFakes(t)
		_, err := reg.call(t, "system_project_knowledge_base_delete", map[string]any{
			"projectID": pid(activeProjectID), "knowledgeBase": "300",
		})
		require.ErrorContains(t, err, "not a draft")
		assert.Empty(t, calls.deleted)
	})
}

func TestProjectKnowledgeBaseFieldsAndAutoRetrieve(t *testing.T) {
	reg := projectTools(t)

	t.Run("a module's searched fields are kept with it", func(t *testing.T) {
		calls := withKBFakes(t)
		out, err := reg.call(t, "system_project_knowledge_base_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "Support", "autoRetrieve": true,
			"modules": `["customer", {"module":"ticket","fields":["subject"]}]`,
		})
		require.NoError(t, err)
		require.Len(t, calls.created, 1)
		kb := calls.created[0]
		assert.True(t, kb.AutoRetrieve)
		assert.Equal(t, []sysTypes.KnowledgeBaseNamespaceContext{{
			NamespaceID: 77,
			ModuleIDs:   sysTypes.KnowledgeBaseIDList{22, 21},
			Fields:      []sysTypes.KnowledgeBaseModuleFields{{ModuleID: 21, Fields: []string{"subject"}}},
		}}, kb.Context.Namespaces)
		assert.Equal(t, true, out["autoRetrieve"])
		mods := out["modules"].([]any)
		assert.Equal(t, []any{}, mods[0].(map[string]any)["fields"])
		assert.Equal(t, []any{"subject"}, mods[1].(map[string]any)["fields"])
	})

	t.Run("an unknown or non-text field is refused", func(t *testing.T) {
		calls := withKBFakes(t)
		_, err := reg.call(t, "system_project_knowledge_base_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "X", "modules": `[{"module":"ticket","fields":["nope"]}]`,
		})
		require.ErrorContains(t, err, `has no field "nope"`)
		_, err = reg.call(t, "system_project_knowledge_base_create", map[string]any{
			"projectID": pid(draftProjectID), "title": "X", "modules": `[{"module":"ticket","fields":["priority"]}]`,
		})
		require.ErrorContains(t, err, "is a Number field")
		assert.Empty(t, calls.created)
	})

	t.Run("update keeps auto-retrieve unless it is sent", func(t *testing.T) {
		calls := withKBFakes(t)
		_, err := reg.call(t, "system_project_knowledge_base_update", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "title": "Renamed",
		})
		require.NoError(t, err)
		_, err = reg.call(t, "system_project_knowledge_base_update", map[string]any{
			"projectID": pid(draftProjectID), "knowledgeBase": "topics", "autoRetrieve": false,
		})
		require.NoError(t, err)
		require.Len(t, calls.updated, 2)
		assert.True(t, calls.updated[0].AutoRetrieve, "absent keeps it")
		assert.False(t, calls.updated[1].AutoRetrieve, "false switches it off")
		assert.Equal(t, sysTypes.KnowledgeBaseIDList{21}, calls.updated[0].Context.Namespaces[0].ModuleIDs, "absent modules keep the list")
	})
}

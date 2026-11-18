package runtime

import (
	"context"
	"fmt"
	"testing"

	"github.com/crusttech/human/server/system/agentic/policy"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

type fakeProjectResolver struct {
	fakeResolver
	projects map[uint64]uint64
}

func (f fakeProjectResolver) LookupProjectNamespace(_ context.Context, projectID uint64) (NsHandle, error) {
	nsID, ok := f.projects[projectID]
	if !ok {
		return NsHandle{}, fmt.Errorf("no project %d", projectID)
	}
	return NsHandle{ID: nsID, Handle: f.ns[nsID]}, nil
}

// TL;DR: a project agent's record tools reach the project's namespace.
// Example: an agent scoped to its project's namespace and granted
// system_project_record_lookup was refused every call with "namespace is
// required but was not specified": the variant takes projectID, and the policy
// only ever read a namespace argument.
func TestComposeNamespaceArg_ProjectVariant(t *testing.T) {
	policy.RegisterProjectVariant("system_project_record_lookup", "compose_record_lookup")
	policy.RegisterProjectVariant("system_project_taq_exec", "automation_taq_exec")

	ctx := context.Background()
	r := fakeProjectResolver{
		fakeResolver: fakeResolver{ns: map[uint64]string{100: "grants"}},
		projects:     map[uint64]uint64{5: 100},
	}

	t.Run("projectID resolves to the project's namespace", func(t *testing.T) {
		ns, isCompose, err := composeNamespaceArg(ctx, r, "system_project_record_lookup", map[string]any{"projectID": "5"})
		require.NoError(t, err)
		require.True(t, isCompose)
		require.Equal(t, "100", ns)

		d := policy.Evaluate(ctx, &types.Agent{Access: types.AgentAccess{
			Allow: []types.AgentAccessAllow{{NamespaceID: 100}},
			Tools: []types.AgentAccessTool{{Name: "system_project_record_lookup", Permission: "always"}},
		}}, "system_project_record_lookup", policy.MapValues{"projectID": "5", "namespaceID": ns}, nil)
		require.True(t, d.Allowed, "reason: %s", d.Reason)
	})

	t.Run("a namespace ID passed as projectID is named as the mistake", func(t *testing.T) {
		_, isCompose, err := composeNamespaceArg(ctx, r, "system_project_record_lookup", map[string]any{"projectID": "100"})
		require.True(t, isCompose)
		require.ErrorContains(t, err, "not a namespace ID")
	})

	t.Run("a missing projectID is refused", func(t *testing.T) {
		_, _, err := composeNamespaceArg(ctx, r, "system_project_record_lookup", map[string]any{})
		require.ErrorContains(t, err, "projectID is required")
	})

	t.Run("a compose tool keeps its namespace argument", func(t *testing.T) {
		ns, isCompose, err := composeNamespaceArg(ctx, r, "compose_record_lookup", map[string]any{"namespace": "grants"})
		require.NoError(t, err)
		require.True(t, isCompose)
		require.Equal(t, "grants", ns)
	})

	t.Run("a federation tool naming a local module keeps its namespace argument", func(t *testing.T) {
		ns, isCompose, err := composeNamespaceArg(ctx, r, "system_federation_module_mapping_create", map[string]any{"namespace": "grants"})
		require.NoError(t, err)
		require.True(t, isCompose)
		require.Equal(t, "grants", ns)
	})

	t.Run("a variant of a non-compose tool reaches no namespace", func(t *testing.T) {
		_, isCompose, err := composeNamespaceArg(ctx, r, "system_project_taq_exec", map[string]any{"projectID": "5"})
		require.NoError(t, err)
		require.False(t, isCompose)
	})

	t.Run("the prompt names the projectID", func(t *testing.T) {
		out := buildProjectContext(ctx, &types.Agent{ProjectID: 5}, r)
		require.Contains(t, out, `projectID="5"`)
		require.Contains(t, out, `id="100"`)
	})
}

// TL;DR: the IDs the policy derives never reach a project tool.
// Example: with the namespace resolved, every call still failed with
// "system_project_record_lookup does not take moduleID, namespaceID" — the
// policy's own keys were forwarded to a tool that refuses undeclared ones.
func TestToolCallArgs_ProjectVariantGetsOnlyItsOwn(t *testing.T) {
	policy.RegisterProjectVariant("system_project_record_lookup", "compose_record_lookup")

	sanitized := map[string]any{"projectID": "5", "module": "application", "namespaceID": "100", "moduleID": "11"}

	got := toolCallArgs("system_project_record_lookup", sanitized)
	require.Equal(t, map[string]any{"projectID": "5", "module": "application"}, got)
	require.Contains(t, sanitized, "namespaceID", "the decision's own args are left as they were")

	require.Equal(t, sanitized, toolCallArgs("compose_record_lookup", sanitized))
}

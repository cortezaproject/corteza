package envoy

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
)

const (
	wfBearer   = "wf-bearer-that-never-travels"
	wfPassword = "wf-password-that-never-travels"
	wfHeader   = "Basic wf-header-that-never-travels"
	wfJWT      = "wf-jwt-secret-that-never-travels"
)

// wfWithSecrets is a workflow outside a project whose steps hold credentials
// written out, a header that carries one, and a secret read from a variable
func wfWithSecrets(ctx context.Context, t *testing.T) *automationTypes.Workflow {
	t.Helper()
	wf := &automationTypes.Workflow{
		ID: id.Next(), Handle: "wf_secrets", Enabled: true, CreatedAt: time.Now(),
		Meta: &automationTypes.WorkflowMeta{Name: "Holds credentials"},
		Steps: automationTypes.WorkflowStepSet{
			{ID: 1, Kind: automationTypes.WorkflowStepKindFunction, Ref: "httpRequestSend", Arguments: []*automationTypes.Expr{
				{Target: "url", Type: "String", Value: "https://example.com/hook"},
				{Target: "headerAuthBearer", Type: "String", Value: wfBearer},
				{Target: "headerAuthPassword", Type: "String", Expr: `"` + wfPassword + `"`},
				{Target: "headers", Type: "KVV", Value: map[string]any{"Authorization": []any{wfHeader}, "Accept": []any{"application/json"}}},
			}},
			{ID: 2, Kind: automationTypes.WorkflowStepKindFunction, Ref: "jwtGenerate", Arguments: []*automationTypes.Expr{
				{Target: "secret", Type: "String", Value: wfJWT},
			}},
			{ID: 3, Kind: automationTypes.WorkflowStepKindFunction, Ref: "oauth2Authenticate", Arguments: []*automationTypes.Expr{
				{Target: "secret", Type: "String", Expr: "clientSecret"},
			}},
		},
	}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, defaultStore, wf))
	return wf
}

func wfArg(wf *automationTypes.Workflow, stepID uint64, name string) *automationTypes.Expr {
	for _, st := range wf.Steps {
		if st.ID != stepID {
			continue
		}
		for _, a := range st.Arguments {
			if a.ArgKey() == name {
				return a
			}
		}
	}
	return nil
}

func requireNoSecrets(t *testing.T, file string) {
	t.Helper()
	for _, s := range []string{wfBearer, wfPassword, "wf-header-that-never-travels", wfJWT} {
		require.NotContains(t, file, s)
	}
	require.Contains(t, file, "application/json", "other headers travel")
	require.Contains(t, file, "clientSecret", "an expression reading a credential from elsewhere travels")
}

// A workflow's credentials stay on the instance it is exported from, by every
// export that writes workflows
func TestWorkflowExportLeavesCredentials(t *testing.T) {
	ctx := context.Background()
	cleanup(t)
	wf := wfWithSecrets(ctx, t)

	t.Run("the workflow file", func(t *testing.T) {
		requireNoSecrets(t, wfExport(ctx, t, wf.ID))
	})

	t.Run("a selection", func(t *testing.T) {
		_, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{commands.ParseExportSelection("workflow", "wf_secrets")}})
		requireNoSecrets(t, file)
	})

	t.Run("the whole instance", func(t *testing.T) {
		var file bytes.Buffer
		_, err := commands.ExportInstanceFile(ctx, defaultStore, defaultDal, defaultEnvoy, &file)
		require.NoError(t, err)
		requireNoSecrets(t, file.String())
	})

	t.Run("the stored workflow keeps them", func(t *testing.T) {
		got := wfOne(ctx, t, "wf_secrets")
		require.Equal(t, wfBearer, wfArg(got, 1, "headerAuthBearer").Value)
		require.Equal(t, wfJWT, wfArg(got, 2, "secret").Value)
	})
}

// An update keeps the credentials this instance holds, a new workflow
// arrives without them, and a file that carries one writes it
func TestWorkflowImportKeepsCredentials(t *testing.T) {
	ctx := context.Background()
	cleanup(t)
	wf := wfWithSecrets(ctx, t)
	file := wfExport(ctx, t, wf.ID)

	t.Run("an update keeps the ones here", func(t *testing.T) {
		res, err := wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{})
		require.NoError(t, err)
		require.Len(t, res.Updated, 1)

		got := wfOne(ctx, t, "wf_secrets")
		require.Equal(t, wfBearer, wfArg(got, 1, "headerAuthBearer").Value)
		require.Equal(t, `"`+wfPassword+`"`, wfArg(got, 1, "headerAuthPassword").Expr)
		require.Equal(t, []any{wfHeader}, wfArg(got, 1, "headers").Value.(map[string]any)["Authorization"])
		require.Equal(t, wfJWT, wfArg(got, 2, "secret").Value)
	})

	t.Run("a copy is new and arrives without them", func(t *testing.T) {
		_, err := wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{Modes: map[string]automationEnvoy.WorkflowMode{"wf_secrets": automationEnvoy.WorkflowModeCopy}})
		require.NoError(t, err)
		cp := wfOne(ctx, t, "wf_secrets_copy")
		require.Nil(t, wfArg(cp, 1, "headerAuthBearer").Value)
		require.Nil(t, wfArg(cp, 2, "secret").Value)
		require.NotContains(t, wfArg(cp, 1, "headers").Value.(map[string]any), "Authorization")
	})

	t.Run("a file that carries one writes it", func(t *testing.T) {
		i := strings.Index(file, "target: headerAuthBearer")
		j := i + strings.Index(file[i:], "value: null")
		carried := file[:j] + "value: set-in-the-file" + file[j+len("value: null"):]
		require.Contains(t, carried, "set-in-the-file")
		_, err := wfImport(ctx, t, carried, automationEnvoy.WorkflowImportOptions{})
		require.NoError(t, err)
		require.Equal(t, "set-in-the-file", wfArg(wfOne(ctx, t, "wf_secrets"), 1, "headerAuthBearer").Value)
	})

	t.Run("a fresh instance gets none", func(t *testing.T) {
		cleanup(t)
		_, err := wfImport(ctx, t, file, automationEnvoy.WorkflowImportOptions{})
		require.NoError(t, err)
		got := wfOne(ctx, t, "wf_secrets")
		require.Nil(t, wfArg(got, 1, "headerAuthBearer").Value)
		require.Empty(t, wfArg(got, 1, "headerAuthPassword").Expr)
		require.Nil(t, wfArg(got, 2, "secret").Value)
		require.Equal(t, "clientSecret", wfArg(got, 3, "secret").Expr)
	})
}

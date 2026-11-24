package envoy

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/service"
)

func planLines(plan commands.InstanceImportPlan) (out []string) {
	out = []string{}
	for _, it := range plan.Items() {
		out = append(out, it.Action+" "+it.Kind+" "+it.Handle)
	}
	return
}

func TestOneImport(t *testing.T) {
	ctx := context.Background()
	pp := &fakePromoter{}
	dir := t.TempDir()

	yaml := filepath.Join(dir, "crm.yaml")
	require.NoError(t, os.WriteFile(yaml, []byte(promoStagingCompose), 0o600))

	whole := []string{
		"create chart crm/deal_chart", "create module crm/account", "create module crm/deal", "create namespace crm",
		"create page crm/accounts", "create page crm/deal_record", "create page crm/deals",
	}

	t.Run("a YAML file is planned and a check writes nothing", func(t *testing.T) {
		cleanup(t)
		ex, err := commands.OpenImport(yaml)
		require.NoError(t, err)
		defer ex.Close()

		plan, err := ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Empty(t, plan.Refusals())
		require.Equal(t, whole, planLines(plan))
		_, err = store.LookupComposeNamespaceBySlug(ctx, defaultStore, "crm")
		require.Error(t, err, "nothing was written")

		res, err := ex.Run(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.True(t, res.FileImported)
		require.Equal(t, "Deal from staging", promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal").Name)
	})

	t.Run("what is already here is updated, or skipped when asked", func(t *testing.T) {
		cleanup(t)
		require.NoError(t, promoImport(ctx, t, promoProductionCompose))
		ex, err := commands.OpenImport(yaml)
		require.NoError(t, err)
		defer ex.Close()

		plan, err := ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Contains(t, planLines(plan), "update module crm/deal")
		require.Contains(t, planLines(plan), "update namespace crm")
		require.Contains(t, planLines(plan), "create chart crm/deal_chart")

		plan, err = ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{OnExisting: commands.OnExistingSkip})
		require.NoError(t, err)
		require.Contains(t, planLines(plan), "skip module crm/deal")

		_, err = ex.Run(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{OnExisting: commands.OnExistingSkip})
		require.NoError(t, err)
		require.Equal(t, "Deal in production", promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal").Name)

		plan, _ = ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{OnExisting: "merge"})
		require.Contains(t, plan.FileRefusal, `unknown choice "merge"`)
	})

	t.Run("a namespace export, a zip of YAML, is read the same", func(t *testing.T) {
		cleanup(t)
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		f, err := zw.Create("crm.yaml")
		require.NoError(t, err)
		_, err = f.Write([]byte(promoStagingCompose))
		require.NoError(t, err)
		require.NoError(t, zw.Close())
		path := filepath.Join(dir, "namespace.zip")
		require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o600))

		ex, err := commands.OpenImport(path)
		require.NoError(t, err)
		defer ex.Close()
		plan, err := ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Equal(t, whole, planLines(plan))
	})

	t.Run("a workflow file plans its workflow", func(t *testing.T) {
		selectionStaging(ctx, t)
		path := filepath.Join(dir, "wf.yaml")
		require.NoError(t, os.WriteFile(path, []byte(wfStagingFile), 0o600))

		ex, err := commands.OpenImport(path)
		require.NoError(t, err)
		defer ex.Close()
		plan, err := ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Equal(t, []string{"update workflow wf_deal"}, planLines(plan))

		plan, err = ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{OnExisting: commands.OnExistingCopy})
		require.NoError(t, err)
		require.Len(t, plan.Items(), 1)
		require.Equal(t, commands.ImportActionCopy, plan.Items()[0].Action)
	})

	t.Run("a project package document plans its project", func(t *testing.T) {
		path := filepath.Join(dir, "desk.json")
		require.NoError(t, os.WriteFile(path, []byte(`{"format":"`+service.ProjectPackageFormat+`","source":{"handle":"desk","name":"Desk"}}`), 0o600))

		ex, err := commands.OpenImport(path)
		require.NoError(t, err)
		defer ex.Close()
		plan, err := ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, pp, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Equal(t, []string{"create project desk"}, planLines(plan))

		refusing := &fakePromoter{refuse: map[string]string{"desk": "the project has an open draft"}}
		plan, err = ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, refusing, commands.InstanceImportOptions{})
		require.NoError(t, err)
		require.Equal(t, []string{"refuse project desk"}, planLines(plan))
		require.NotEmpty(t, plan.Refusals())
	})

	t.Run("what is neither is refused", func(t *testing.T) {
		_, err := commands.OpenImport(filepath.Join(dir, "missing.yaml"))
		require.Error(t, err)
		_, err = commands.OpenImport()
		require.Error(t, err)
	})
}

func TestImportDanglingRefInNewNamespace(t *testing.T) {
	ctx := context.Background()
	cleanup(t)

	err := promoCLIImport(ctx, t, `
namespace:
  dangling:
    name: Dangling
    modules:
      holder:
        name: Holder
        fields:
          other: { label: Other, kind: Record, options: { module: missing } }
`, commands.ImportOptions{})
	require.ErrorContains(t, err, "references not found in the import or on this instance")
	require.ErrorContains(t, err, "corteza::compose:module [missing]")
}

func TestAPlanRefusedForUnresolvedReferencesListsItsLines(t *testing.T) {
	ctx := context.Background()
	cleanup(t)

	path := filepath.Join(t.TempDir(), "dangling.yaml")
	require.NoError(t, os.WriteFile(path, []byte(`
namespace:
  dangling:
    name: Dangling
    modules:
      holder:
        name: Holder
        fields:
          other: { label: Other, kind: Record, options: { module: missing } }
`), 0o600))
	ex, err := commands.OpenImport(path)
	require.NoError(t, err)
	defer ex.Close()

	plan, err := ex.Plan(ctx, defaultStore, defaultDal, defaultEnvoy, &fakePromoter{}, commands.InstanceImportOptions{})
	require.NoError(t, err)
	require.Len(t, plan.Refusals(), 1)
	require.Contains(t, plan.Refusals()[0], "corteza::compose:module [missing]")
	require.Equal(t, []string{"create module dangling/holder", "create namespace dangling"}, planLines(plan),
		"what it would do is listed beside the refusal")

	_, err = ex.Run(ctx, defaultStore, defaultDal, defaultEnvoy, &fakePromoter{}, commands.InstanceImportOptions{})
	require.ErrorContains(t, err, "nothing was imported")
	_, err = store.LookupComposeNamespaceBySlug(ctx, defaultStore, "dangling")
	require.Error(t, err, "nothing was written")
}

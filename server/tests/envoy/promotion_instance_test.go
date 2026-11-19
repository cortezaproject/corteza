package envoy

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/service"
	"github.com/stretchr/testify/require"
)

// An instance export's file carries what lives outside projects, and loads
// into an empty instance as the same configuration
func TestInstanceExportFile(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	req.NoError(promoCLIImport(ctx, t, wfStagingFile, commands.ImportOptions{}))
	_, err := wfImport(ctx, t, "workflow:\n  - { handle: wf_off, enabled: false, steps: [{ id: 1, kind: termination }] }\n", automationEnvoy.WorkflowImportOptions{})
	req.NoError(err)

	// what a project owns travels in its package
	projectID := id.Next()
	req.NoError(store.CreateComposeNamespace(ctx, defaultStore, &types.Namespace{
		ID: id.Next(), ProjectID: projectID, Slug: "of_project", Name: "Of a project", Enabled: true, CreatedAt: time.Now(),
	}))
	req.NoError(store.CreateAutomationWorkflow(ctx, defaultStore, &automationTypes.Workflow{
		ID: id.Next(), ProjectID: projectID, Handle: "wf_of_project", Enabled: true, CreatedAt: time.Now(),
	}))

	var file bytes.Buffer
	m, err := commands.ExportInstanceFile(ctx, defaultStore, defaultDal, defaultEnvoy, &file)
	req.NoError(err)

	req.Equal([]string{"crm"}, m.Namespaces)
	req.ElementsMatch([]string{"wf_deal", "wf_off"}, m.Workflows)
	req.NotContains(file.String(), "of_project")

	deal := promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal")

	cleanup(t)
	req.NoError(promoCLIImport(ctx, t, file.String(), commands.ImportOptions{}))

	ns := promoNamespace(ctx, t, "crm")
	got := promoModule(ctx, t, ns.ID, "deal")
	req.Equal(deal.Name, got.Name)

	pages, _, err := store.SearchComposePages(ctx, defaultStore, types.PageFilter{NamespaceID: ns.ID})
	req.NoError(err)
	req.Len(pages, 3)
	layouts, _, err := store.SearchComposePageLayouts(ctx, defaultStore, types.PageLayoutFilter{NamespaceID: ns.ID})
	req.NoError(err)
	req.Len(layouts, 2, "page layouts travel with their pages")
	charts, _, err := store.SearchComposeCharts(ctx, defaultStore, types.ChartFilter{NamespaceID: ns.ID})
	req.NoError(err)
	req.Len(charts, 1)

	req.NotEmpty(wfTriggers(ctx, t, wfOne(ctx, t, "wf_deal").ID), "a workflow travels with its triggers")
	req.False(wfOne(ctx, t, "wf_off").Enabled, "a disabled workflow travels, still disabled")
}

// The folder of an instance export: the file, a package per project and the
// manifest naming both
func TestInstanceExportFolder(t *testing.T) {
	req := require.New(t)
	dir := filepath.Join(t.TempDir(), "release")

	m, err := commands.WriteInstanceExport(dir, []byte("namespace: {}\n"), commands.InstanceManifest{File: commands.InstanceExportFile},
		[]service.LiveProjectPackage{
			{ProjectID: 42, Handle: "crm", Revision: 3, Package: &service.ProjectPackage{Name: "CRM"}},
			{ProjectID: 43, Package: &service.ProjectPackage{Name: "No handle"}},
		},
		[]service.ProjectNotPackaged{{Handle: "wip", Status: "draft", Reason: "no live version"}},
	)
	req.NoError(err)

	req.Equal("projects/crm.json", m.Projects[0].File)
	req.Equal("projects/43.json", m.Projects[1].File, "a project without a handle is filed under its ID")

	for _, f := range []string{"instance.yaml", "manifest.json", "projects/crm.json", "projects/43.json"} {
		_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f)))
		req.NoError(err, f)
	}

	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	req.NoError(err)
	read := commands.InstanceManifest{}
	req.NoError(json.Unmarshal(raw, &read))
	req.Equal(3, read.Projects[0].Revision)
	req.Equal("no live version", read.Skipped[0].Reason)

	pkg := service.ProjectPackage{}
	raw, err = os.ReadFile(filepath.Join(dir, "projects", "crm.json"))
	req.NoError(err)
	req.NoError(json.Unmarshal(raw, &pkg))
	req.Equal("CRM", pkg.Name)
}

// The namespace export of the command line carries a page's layouts
func TestNamespaceExportFilterCarriesPageLayouts(t *testing.T) {
	var (
		ctx = context.Background()
		req = require.New(t)
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))

	file := promoExport(ctx, t, commands.NamespaceExportFilter("crm", false, false, false))
	req.Contains(file, "Deals layout")
	req.Contains(file, "deal_chart")

	file = promoExport(ctx, t, commands.NamespaceExportFilter("crm", false, true, false))
	req.NotContains(file, "Deals layout", "layouts are left out with their pages")
	req.NotContains(file, "title: Deals")
}

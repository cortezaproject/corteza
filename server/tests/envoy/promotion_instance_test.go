package envoy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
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

	req.Equal("resources/instance.yaml", m.Path)
	req.Equal(bundle.PartResources, m.Kind)
	req.Equal([]string{"crm"}, holds(m, "namespace"))
	req.ElementsMatch([]string{"wf_deal", "wf_off"}, holds(m, "workflow"))
	req.Contains(m.Counts, "settings")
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

// holds lists the handles of one kind a part says it carries
func holds(p bundle.Part, kind string) (out []string) {
	for _, it := range p.Holds {
		if it.Kind == kind {
			out = append(out, it.Handle)
		}
	}
	return
}

// An instance export is a bundle, a folder or a zip file: the resources part,
// a package per project and the projects left out
func TestInstanceExportBundle(t *testing.T) {
	var (
		ctx       = context.Background()
		resources = bundle.Part{Path: commands.InstanceResourcesPart, Kind: bundle.PartResources, Holds: []bundle.Item{{Kind: "namespace", Handle: "crm"}}}
	)

	for _, name := range []string{"release", "release.zip"} {
		t.Run(name, func(t *testing.T) {
			req := require.New(t)
			path := filepath.Join(t.TempDir(), name)

			m, err := commands.WriteInstanceExport(ctx, path, []byte("namespace: {}\n"), resources, service.Project(),
				[]service.LiveProjectPackage{
					{ProjectID: 42, Handle: "crm", Revision: 3, Package: &service.ProjectPackage{Name: "CRM", Source: service.ProjectPackageSource{Handle: "crm"}}},
					{ProjectID: 43, Package: &service.ProjectPackage{Name: "No handle"}},
				},
				[]service.ProjectNotPackaged{{Handle: "wip", Status: "draft", Reason: "no live version"}},
			)
			req.NoError(err)

			req.Len(m.Parts, 3)
			req.Equal("resources/instance.yaml", m.Parts[0].Path)
			req.Equal("projects/crm/package.json", m.Parts[1].Path)
			req.Equal("projects/43/package.json", m.Parts[2].Path, "a project without a handle is filed under its ID")

			if name == "release" {
				for _, f := range []string{"manifest.json", "resources/instance.yaml", "projects/crm/package.json", "projects/43/package.json"} {
					_, err := os.Stat(filepath.Join(path, filepath.FromSlash(f)))
					req.NoError(err, f)
				}
			} else {
				st, err := os.Stat(path)
				req.NoError(err)
				req.False(st.IsDir(), "a .zip name writes one file")
			}

			r, err := bundle.Open(path)
			req.NoError(err)
			defer r.Close()
			req.NoError(r.Verify())

			read := r.Manifest()
			req.Equal([]string{"crm"}, holds(read.Parts[0], "namespace"))
			req.Equal(bundle.PartProject, read.Parts[1].Kind)
			req.Equal("crm", read.Parts[1].Handle)
			req.Equal(3, read.Parts[1].Revision)
			req.Equal([]bundle.Skipped{{Kind: "project", Handle: "wip", Status: "draft", Reason: "no live version"}}, read.Skipped)

			pkg, files, err := service.ReadPackage(r, read.Parts[1])
			req.NoError(err)
			req.Equal("CRM", pkg.Name)
			req.NotNil(files)
		})
	}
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

// fakePromoter stands in for the project service: it refuses the handles it
// is told to, records what it installs and reads each package's files through
// the opener it is given
type fakePromoter struct {
	refuse    map[string]string
	installed []string
	noOpener  []string
	read      map[string]string
}

func (f *fakePromoter) PlanPromotion(_ context.Context, in service.ProjectPackageInstall) (*service.PackagePromotion, error) {
	h := in.Package.Source.Handle
	return &service.PackagePromotion{Handle: h, Name: in.Package.Name, Refusal: f.refuse[h]}, nil
}

func (f *fakePromoter) Promote(_ context.Context, in service.ProjectPackageInstall) (*service.ProjectPackageResult, error) {
	h := in.Package.Source.Handle
	f.installed = append(f.installed, h)
	if in.Files == nil {
		f.noOpener = append(f.noOpener, h)
	}
	for _, pf := range in.Package.Files {
		rc, err := in.Files(pf.Hash)
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		if f.read == nil {
			f.read = map[string]string{}
		}
		f.read[h] = string(data)
	}
	return &service.ProjectPackageResult{Project: &systemTypes.Project{Handle: h}}, nil
}

// filePackageWriter writes a package the way the project service does, with
// one file for each project it is given content for
type filePackageWriter map[string]string

func (fw filePackageWriter) WritePackage(_ context.Context, w *bundle.Writer, dir string, pkg *service.ProjectPackage) (bundle.Part, error) {
	pkg.Files = nil
	if content, ok := fw[pkg.Source.Handle]; ok {
		f, err := w.AddFile(strings.NewReader(content), "refunds.txt", "text/plain")
		if err != nil {
			return bundle.Part{}, err
		}
		pkg.Files = []service.ProjectPackageFile{{Ref: 1, Hash: f.Hash, Name: f.Name, Size: f.Size, MediaType: f.MediaType}}
	}
	doc, err := json.Marshal(pkg)
	if err != nil {
		return bundle.Part{}, err
	}
	part := bundle.Part{Path: dir + "/" + service.ProjectPackageFileName, Kind: bundle.PartProject, Handle: pkg.Source.Handle, Name: pkg.Name}
	return part, w.Put(part.Path, doc)
}

// An instance import verifies the bundle, then checks the resources and every
// package before it writes, and one refusal stops all of it
func TestInstanceImport(t *testing.T) {
	var (
		ctx     = context.Background()
		req     = require.New(t)
		tmp     = t.TempDir()
		dir     = filepath.Join(tmp, "release")
		zipped  = filepath.Join(tmp, "release.zip")
		refunds = "Refunds are paid within 14 days."
		writer  = filePackageWriter{"crm": refunds}
	)

	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))
	req.NoError(promoCLIImport(ctx, t, wfStagingFile, commands.ImportOptions{}))

	var file bytes.Buffer
	m, err := commands.ExportInstanceFile(ctx, defaultStore, defaultDal, defaultEnvoy, &file)
	req.NoError(err)
	pkg := func(handle string) service.LiveProjectPackage {
		return service.LiveProjectPackage{Handle: handle, Package: &service.ProjectPackage{Name: handle, Source: service.ProjectPackageSource{Handle: handle}}}
	}
	for _, path := range []string{dir, zipped} {
		_, err = commands.WriteInstanceExport(ctx, path, file.Bytes(), m, writer, []service.LiveProjectPackage{pkg("crm"), pkg("desk")}, nil)
		req.NoError(err)
	}

	empty := func() {
		nss, _, err := store.SearchComposeNamespaces(ctx, defaultStore, types.NamespaceFilter{})
		req.NoError(err)
		req.Empty(nss)
		wff, _, err := store.SearchAutomationWorkflows(ctx, defaultStore, automationTypes.WorkflowFilter{})
		req.NoError(err)
		req.Empty(wff)
	}
	opt := commands.InstanceImportOptions{}

	t.Run("a check writes nothing", func(t *testing.T) {
		cleanup(t)
		pp := &fakePromoter{}
		plan, err := commands.PlanInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, dir, opt)
		req.NoError(err)
		req.Empty(plan.Refusals())
		req.Len(plan.Projects, 2)
		req.Empty(pp.installed)
		empty()
	})

	t.Run("one refused project stops the file and every package", func(t *testing.T) {
		cleanup(t)
		pp := &fakePromoter{refuse: map[string]string{"desk": "the project cannot take a new draft version"}}
		_, err := commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, dir, opt)
		req.ErrorContains(err, `project "desk": the project cannot take a new draft version`)
		req.Empty(pp.installed)
		empty()
	})

	t.Run("a file that cannot be imported stops every package", func(t *testing.T) {
		cleanup(t)
		broken := filepath.Join(t.TempDir(), "broken")
		raw := strings.Replace(file.String(), "module: deal", "module: no_such_module", 1)
		req.NotEqual(file.String(), raw)
		_, err := commands.WriteInstanceExport(ctx, broken, []byte(raw), m, writer, []service.LiveProjectPackage{pkg("crm")}, nil)
		req.NoError(err)

		pp := &fakePromoter{}
		_, err = commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, broken, opt)
		req.ErrorContains(err, "instance.yaml")
		req.Empty(pp.installed)
		empty()
	})

	for _, path := range []string{dir, zipped} {
		t.Run("the file, then each package in the manifest's order, from "+filepath.Base(path), func(t *testing.T) {
			cleanup(t)
			pp := &fakePromoter{}
			res, err := commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, path, opt)
			req.NoError(err)
			req.True(res.FileImported)
			req.Equal([]string{"crm", "desk"}, pp.installed)
			req.Len(res.Installed, 2)
			req.Empty(pp.noOpener, "a package from a bundle comes with the opener of its files")
			req.Equal(map[string]string{"crm": refunds}, pp.read)
			req.NotNil(promoModule(ctx, t, promoNamespace(ctx, t, "crm").ID, "deal"))
			req.NotNil(wfOne(ctx, t, "wf_deal"))
		})
	}

	t.Run("an altered file refuses the import and nothing is written", func(t *testing.T) {
		cleanup(t)
		altered := filepath.Join(t.TempDir(), "altered")
		_, err := commands.WriteInstanceExport(ctx, altered, file.Bytes(), m, writer, []service.LiveProjectPackage{pkg("crm")}, nil)
		req.NoError(err)

		ee, err := os.ReadDir(filepath.Join(altered, "files"))
		req.NoError(err)
		req.Len(ee, 1)
		req.NoError(os.WriteFile(filepath.Join(altered, "files", ee[0].Name()), []byte("Refunds are paid within 90 days."), 0o644))

		pp := &fakePromoter{}
		_, err = commands.RunInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, altered, opt)
		req.ErrorContains(err, "does not match its hash")
		req.Empty(pp.installed)
		empty()

		_, err = commands.PlanInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, pp, altered, opt)
		req.ErrorContains(err, "does not match its hash")
	})

	t.Run("a part path may not leave the bundle", func(t *testing.T) {
		evil := filepath.Join(t.TempDir(), "evil")
		_, err := commands.WriteInstanceExport(ctx, evil, file.Bytes(), m, writer, nil, nil)
		req.NoError(err)
		raw, err := os.ReadFile(filepath.Join(evil, "manifest.json"))
		req.NoError(err)
		raw = bytes.Replace(raw, []byte(`"parts": [`), []byte(`"parts": [{"path":"../../etc/passwd","kind":"project","handle":"x"},`), 1)
		req.NoError(os.WriteFile(filepath.Join(evil, "manifest.json"), raw, 0o644))

		_, err = commands.PlanInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, &fakePromoter{}, evil, opt)
		req.ErrorContains(err, "is not a path inside the bundle")
	})

	t.Run("a folder that is not a bundle is refused", func(t *testing.T) {
		_, err := commands.PlanInstanceImport(ctx, defaultStore, defaultDal, defaultEnvoy, &fakePromoter{}, t.TempDir(), opt)
		req.ErrorIs(err, bundle.ErrNotABundle)
		req.ErrorContains(err, "written by human export instance")
	})
}

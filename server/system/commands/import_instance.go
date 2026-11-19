package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
)

type (
	// InstanceImportOptions are the choices of an instance import
	InstanceImportOptions struct {
		// AllowUnresolved and Prune are those of the file's import
		AllowUnresolved bool
		Prune           bool

		// Owner owns the projects that are new here; whoever imports when zero
		Owner uint64
	}

	// InstanceImportPlan is what loading an instance export would do
	InstanceImportPlan struct {
		Manifest InstanceManifest

		// File reports on instance.yaml; FileRefusal is why it cannot be
		// imported, when it cannot
		File        ImportReport
		FileRefusal string

		Projects []*service.PackagePromotion
	}

	// InstanceImportResult is what an instance import wrote
	InstanceImportResult struct {
		FileImported bool
		File         ImportReport
		Installed    []*service.ProjectPackageResult
	}

	// ProjectPromoter plans and installs the packages of an instance export
	ProjectPromoter interface {
		PlanPromotion(context.Context, service.ProjectPackageInstall) (*service.PackagePromotion, error)
		Promote(context.Context, service.ProjectPackageInstall) (*service.ProjectPackageResult, error)
	}

	instanceExport struct {
		dir      string
		manifest InstanceManifest
		packages []*service.ProjectPackage
	}
)

// Refusals lists everything that stops the import; empty when it can run
func (p InstanceImportPlan) Refusals() (out []string) {
	if p.FileRefusal != "" {
		out = append(out, InstanceExportFile+": "+p.FileRefusal)
	}
	for _, pr := range p.Projects {
		if pr.Refusal != "" {
			out = append(out, fmt.Sprintf("project %q: %s", pr.Handle, pr.Refusal))
		}
	}
	return
}

// readInstanceExport reads the manifest of an instance export and the
// packages it lists
func readInstanceExport(dir string) (*instanceExport, error) {
	raw, err := os.ReadFile(filepath.Join(dir, InstanceExportManifest))
	if err != nil {
		return nil, fmt.Errorf("not an instance export: %w", err)
	}

	ex := &instanceExport{dir: dir}
	if err = json.Unmarshal(raw, &ex.manifest); err != nil {
		return nil, fmt.Errorf("%s: %w", InstanceExportManifest, err)
	}
	if ex.manifest.File == "" {
		return nil, fmt.Errorf("%s names no file; not an instance export", InstanceExportManifest)
	}

	for _, p := range ex.manifest.Projects {
		// a package is read from inside the export's folder only
		name := filepath.FromSlash(p.File)
		if !filepath.IsLocal(name) {
			return nil, fmt.Errorf("%s: package path %q leaves the export's folder", InstanceExportManifest, p.File)
		}
		if raw, err = os.ReadFile(filepath.Join(dir, name)); err != nil {
			return nil, err
		}
		pkg := &service.ProjectPackage{}
		if err = json.Unmarshal(raw, pkg); err != nil {
			return nil, fmt.Errorf("%s: %w", p.File, err)
		}
		ex.packages = append(ex.packages, pkg)
	}
	return ex, nil
}

func (ex *instanceExport) importFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, opt InstanceImportOptions, checkOnly bool) (ImportReport, error) {
	name := filepath.FromSlash(ex.manifest.File)
	if !filepath.IsLocal(name) {
		return ImportReport{}, fmt.Errorf("file path %q leaves the export's folder", ex.manifest.File)
	}
	abs, err := filepath.Abs(filepath.Join(ex.dir, name))
	if err != nil {
		return ImportReport{}, err
	}

	// decoded for each use: an import changes the nodes it is given
	nodes, providers, err := svc.Decode(ctx, envoyx.DecodeParams{
		Type:   envoyx.DecodeTypeURI,
		Params: map[string]any{"uri": "file://" + abs},
	})
	if err != nil {
		return ImportReport{}, err
	}

	return ImportNodesReport(ctx, s, dl, svc, providers, nodes, ImportOptions{
		AllowUnresolved: opt.AllowUnresolved,
		Prune:           opt.Prune,
		CheckOnly:       checkOnly,
	})
}

func (ex *instanceExport) install(pkg *service.ProjectPackage, opt InstanceImportOptions) service.ProjectPackageInstall {
	return service.ProjectPackageInstall{Package: pkg, LLMProviders: map[uint64]uint64{}, Owner: opt.Owner}
}

// PlanInstanceImport checks an instance export against this instance and
// writes nothing: the file's references, and for each project whether it
// arrives as a new project or as the next draft version of the one here.
func PlanInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, dir string, opt InstanceImportOptions) (plan InstanceImportPlan, err error) {
	ex, err := readInstanceExport(dir)
	if err != nil {
		return
	}
	return planInstanceImport(ctx, s, dl, svc, pp, ex, opt)
}

func planInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, ex *instanceExport, opt InstanceImportOptions) (plan InstanceImportPlan, err error) {
	plan.Manifest = ex.manifest

	if plan.File, err = ex.importFile(ctx, s, dl, svc, opt, true); err != nil {
		plan.FileRefusal, err = err.Error(), nil
	}

	for _, pkg := range ex.packages {
		var pr *service.PackagePromotion
		if pr, err = pp.PlanPromotion(ctx, ex.install(pkg, opt)); err != nil {
			return
		}
		plan.Projects = append(plan.Projects, pr)
	}
	return
}

// RunInstanceImport loads an instance export: everything is checked first and
// nothing is written when anything refuses. Then the file is imported in one
// transaction and each package installed as a draft, in its own. An error
// after the check comes with what was written before it.
func RunInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, dir string, opt InstanceImportOptions) (res InstanceImportResult, err error) {
	ex, err := readInstanceExport(dir)
	if err != nil {
		return
	}

	plan, err := planInstanceImport(ctx, s, dl, svc, pp, ex, opt)
	if err != nil {
		return
	}
	if rr := plan.Refusals(); len(rr) > 0 {
		return res, fmt.Errorf("nothing was imported:\n  %s", strings.Join(rr, "\n  "))
	}

	if res.File, err = ex.importFile(ctx, s, dl, svc, opt, false); err != nil {
		return res, fmt.Errorf("%s: %w", InstanceExportFile, err)
	}
	res.FileImported = true

	for i, pkg := range ex.packages {
		var installed *service.ProjectPackageResult
		if installed, err = pp.Promote(ctx, ex.install(pkg, opt)); err != nil {
			return res, fmt.Errorf("project %q: %w", ex.manifest.Projects[i].Handle, err)
		}
		res.Installed = append(res.Installed, installed)
	}
	return
}

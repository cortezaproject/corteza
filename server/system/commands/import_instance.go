package commands

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
)

type (
	// InstanceImportOptions are the choices of an instance import
	InstanceImportOptions struct {
		// AllowUnresolved and Prune are those of the resources' import
		AllowUnresolved bool
		Prune           bool

		// Owner owns the projects that are new here; whoever imports when zero
		Owner uint64
	}

	// InstanceImportPlan is what loading an instance export would do
	InstanceImportPlan struct {
		Manifest bundle.Manifest

		// File reports on the resources parts; FileRefusal is why they
		// cannot be imported, when they cannot
		File        ImportReport
		FileRefusal string

		Projects []*service.PackagePromotion
	}

	// InstanceImportResult is what an instance import wrote
	InstanceImportResult struct {
		Manifest     bundle.Manifest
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
		r        *bundle.Reader
		manifest bundle.Manifest
		projects []instanceProject
	}

	instanceProject struct {
		part  bundle.Part
		pkg   *service.ProjectPackage
		files service.PackageFileOpener
	}
)

// Refusals lists everything that stops the import; empty when it can run
func (p InstanceImportPlan) Refusals() (out []string) {
	if p.FileRefusal != "" {
		out = append(out, resourcesLabel(p.Manifest)+": "+p.FileRefusal)
	}
	for _, pr := range p.Projects {
		if pr.Refusal != "" {
			out = append(out, fmt.Sprintf("project %q: %s", pr.Handle, pr.Refusal))
		}
	}
	return
}

// resourcesLabel names the resources parts of a bundle
func resourcesLabel(m bundle.Manifest) string {
	var pp []string
	for _, p := range m.PartsOf(bundle.PartResources) {
		pp = append(pp, p.Path)
	}
	return strings.Join(pp, ", ")
}

// openBundle opens the bundle at path and checks every part and file it
// lists before anything is read from it
func openBundle(path string) (*bundle.Reader, error) {
	r, err := bundle.Open(path)
	if errors.Is(err, bundle.ErrNotABundle) {
		return nil, fmt.Errorf("%w; a bundle is a folder or .zip file written by human export instance", err)
	} else if err != nil {
		return nil, err
	}
	if err = r.Verify(); err != nil {
		r.Close()
		return nil, fmt.Errorf("%s does not match its manifest: %w", path, err)
	}
	return r, nil
}

// readInstanceExport opens a bundle and reads the packages it holds
func readInstanceExport(path string) (*instanceExport, error) {
	r, err := openBundle(path)
	if err != nil {
		return nil, err
	}

	ex := &instanceExport{r: r, manifest: r.Manifest()}
	for _, part := range ex.manifest.PartsOf(bundle.PartProject) {
		pkg, files, err := service.ReadPackage(r, part)
		if err != nil {
			r.Close()
			return nil, err
		}
		ex.projects = append(ex.projects, instanceProject{part: part, pkg: pkg, files: files})
	}
	return ex, nil
}

func (ex *instanceExport) close() {
	ex.r.Close()
}

func (ex *instanceExport) importFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, opt InstanceImportOptions, checkOnly bool) (ImportReport, error) {
	// decoded for each use: an import changes the nodes it is given
	var (
		nodes     envoyx.NodeSet
		providers []envoyx.Provider
	)
	for _, part := range ex.manifest.PartsOf(bundle.PartResources) {
		data, err := ex.r.Read(part.Path)
		if err != nil {
			return ImportReport{}, err
		}
		nn, pp, err := svc.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeIO,
			Params: map[string]any{"reader": bytes.NewReader(data), "mime": "text/yaml"},
		})
		if err != nil {
			return ImportReport{}, fmt.Errorf("%s: %w", part.Path, err)
		}
		nodes = append(nodes, nn...)
		providers = append(providers, pp...)
	}

	partial := ex.partial()
	if partial && opt.Prune {
		return ImportReport{}, fmt.Errorf("a bundle of chosen resources leaves everything else as it is; import it without --prune")
	}

	report, err := ImportNodesReport(ctx, s, dl, svc, providers, nodes, ImportOptions{
		AllowUnresolved: opt.AllowUnresolved,
		Prune:           opt.Prune,
		CheckOnly:       checkOnly,
	})
	if partial {
		// what a namespace holds beyond chosen resources is not left over
		report.Leftovers = nil
	}
	return report, err
}

// partial reports whether a resources part holds chosen resources only
func (ex *instanceExport) partial() bool {
	for _, part := range ex.manifest.PartsOf(bundle.PartResources) {
		if part.Partial {
			return true
		}
	}
	return false
}

func (ex *instanceExport) hasResources() bool {
	return len(ex.manifest.PartsOf(bundle.PartResources)) > 0
}

func (p instanceProject) install(opt InstanceImportOptions) service.ProjectPackageInstall {
	return service.ProjectPackageInstall{Package: p.pkg, LLMProviders: map[uint64]uint64{}, Owner: opt.Owner, Files: p.files}
}

// handle names the project of the part for a person
func (p instanceProject) handle() string {
	if p.part.Handle != "" {
		return p.part.Handle
	}
	return p.part.Path
}

// PlanInstanceImport checks an instance export against this instance and
// writes nothing: the resources' references, and for each project whether it
// arrives as a new project or as the next draft version of the one here.
func PlanInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, path string, opt InstanceImportOptions) (plan InstanceImportPlan, err error) {
	ex, err := readInstanceExport(path)
	if err != nil {
		return
	}
	defer ex.close()
	return planInstanceImport(ctx, s, dl, svc, pp, ex, opt)
}

func planInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, ex *instanceExport, opt InstanceImportOptions) (plan InstanceImportPlan, err error) {
	plan.Manifest = ex.manifest

	if ex.hasResources() {
		if plan.File, err = ex.importFile(ctx, s, dl, svc, opt, true); err != nil {
			plan.FileRefusal, err = err.Error(), nil
		}
	}

	for _, p := range ex.projects {
		var pr *service.PackagePromotion
		if pr, err = pp.PlanPromotion(ctx, p.install(opt)); err != nil {
			return
		}
		plan.Projects = append(plan.Projects, pr)
	}
	return
}

// RunInstanceImport loads an instance export: everything is checked first and
// nothing is written when anything refuses. Then the resources are imported in
// one transaction and each package installed as a draft, in its own. An error
// after the check comes with what was written before it.
func RunInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, path string, opt InstanceImportOptions) (res InstanceImportResult, err error) {
	ex, err := readInstanceExport(path)
	if err != nil {
		return
	}
	defer ex.close()

	res.Manifest = ex.manifest

	plan, err := planInstanceImport(ctx, s, dl, svc, pp, ex, opt)
	if err != nil {
		return
	}
	if rr := plan.Refusals(); len(rr) > 0 {
		return res, fmt.Errorf("nothing was imported:\n  %s", strings.Join(rr, "\n  "))
	}

	if ex.hasResources() {
		if res.File, err = ex.importFile(ctx, s, dl, svc, opt, false); err != nil {
			return res, fmt.Errorf("%s: %w", resourcesLabel(ex.manifest), err)
		}
		res.FileImported = true
	}

	for _, p := range ex.projects {
		var installed *service.ProjectPackageResult
		if installed, err = pp.Promote(ctx, p.install(opt)); err != nil {
			return res, fmt.Errorf("project %q: %w", p.handle(), err)
		}
		res.Installed = append(res.Installed, installed)
	}
	return
}

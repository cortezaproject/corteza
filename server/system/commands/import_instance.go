package commands

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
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

		// OnExisting is what happens to a resource this instance already
		// holds: update it (the default), skip it, or, for a workflow or TAQ,
		// copy it under a free handle
		OnExisting string

		// NameMatches and NameMatchesAll are those of the resources' import;
		// they answer for the packages' LLM providers found by name as well,
		// as llmProvider:<ref>
		NameMatches    map[string]string
		NameMatchesAll string

		// LLMProviders stand in, by the ref the packages give them, for
		// their LLM providers
		LLMProviders map[uint64]uint64

		// Diff is that of the resources' import
		Diff bool

		// Envoy overrides how envoy merges, for the older flags
		Envoy envoyx.EnvoyConfig

		// Authorize refuses resources the caller may not write, before
		// anything is checked against the store; nil allows everything
		Authorize func(ctx context.Context, nodes envoyx.NodeSet, prune bool) error
	}

	// InstanceImportPlan is what loading an instance export would do
	InstanceImportPlan struct {
		Manifest bundle.Manifest

		// Label names the resources that are imported, for a person
		Label string

		// File reports on the resources parts; FileRefusal is why they
		// cannot be imported, when they cannot
		File        ImportReport
		FileRefusal string

		Projects []*service.PackagePromotion
	}

	// InstanceImportResult is what an instance import wrote
	InstanceImportResult struct {
		Manifest     bundle.Manifest
		Label        string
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
		// r is nil for an import that is not a bundle
		r        *bundle.Reader
		manifest bundle.Manifest
		projects []instanceProject

		// loose are YAML files and folders imported as they are
		loose []string

		cleanup func()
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
		out = append(out, p.Label+": "+p.FileRefusal)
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
	if ex.r != nil {
		ex.r.Close()
	}
	if ex.cleanup != nil {
		ex.cleanup()
	}
}

// What an import does with what the instance already holds
const (
	OnExistingUpdate = "update"
	OnExistingSkip   = "skip"
	OnExistingCopy   = "copy"
)

// OpenImport reads what is to be imported: a bundle, as a folder or .zip; a
// project package document; a namespace export, a .zip of YAML; or YAML files
// and folders. Anything but a bundle is read as a bundle of one part.
func OpenImport(paths ...string) (*instanceExport, error) {
	if len(paths) == 0 {
		return nil, fmt.Errorf("nothing to import")
	}

	if len(paths) == 1 {
		path := paths[0]
		st, err := os.Stat(path)
		if err != nil {
			return nil, err
		}

		if st.IsDir() {
			if _, err := os.Stat(filepath.Join(path, bundle.ManifestName)); err == nil {
				return readInstanceExport(path)
			}
		} else if bundle.IsZip(path) {
			ex, err := readInstanceExport(path)
			if err == nil || !errors.Is(err, bundle.ErrNotABundle) {
				return ex, err
			}
			return openYAMLZip(path)
		} else if strings.EqualFold(filepath.Ext(path), ".json") {
			doc, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			pkg := &service.ProjectPackage{}
			if err = json.Unmarshal(doc, pkg); err != nil {
				return nil, fmt.Errorf("%s: not a project package: %w", path, err)
			}
			if pkg.Format != service.ProjectPackageFormat {
				return nil, fmt.Errorf("%s: not a project package", path)
			}
			part := bundle.Part{Path: filepath.Base(path), Kind: bundle.PartProject, Handle: pkg.Source.Handle}
			return &instanceExport{projects: []instanceProject{{part: part, pkg: pkg}}}, nil
		}
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			return nil, err
		}
	}
	return &instanceExport{loose: paths}, nil
}

// openYAMLZip unpacks a .zip of YAML files, as a namespace export is, to be
// imported as a folder
func openYAMLZip(path string) (*instanceExport, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	tmp, err := os.MkdirTemp("", "human-import-")
	if err != nil {
		return nil, err
	}
	ex := &instanceExport{loose: []string{tmp}, cleanup: func() { _ = os.RemoveAll(tmp) }}

	found := false
	for i, f := range zr.File {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if f.FileInfo().IsDir() || (ext != ".yaml" && ext != ".yml") {
			continue
		}
		src, err := f.Open()
		if err != nil {
			ex.close()
			return nil, err
		}
		doc, err := io.ReadAll(io.LimitReader(src, maxLooseYAML))
		src.Close()
		if err != nil {
			ex.close()
			return nil, err
		}
		if err = os.WriteFile(filepath.Join(tmp, fmt.Sprintf("%03d-%s", i, filepath.Base(f.Name))), doc, 0o600); err != nil {
			ex.close()
			return nil, err
		}
		found = true
	}
	if !found {
		ex.close()
		return nil, fmt.Errorf("%s holds neither a manifest.json nor a YAML file", path)
	}
	return ex, nil
}

// maxLooseYAML bounds one YAML file read out of a .zip
const maxLooseYAML = 64 << 20

func (ex *instanceExport) importFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, opt InstanceImportOptions, checkOnly bool) (ImportReport, error) {
	// decoded for each use: an import changes the nodes it is given
	var (
		nodes     envoyx.NodeSet
		providers []envoyx.Provider
	)
	for _, path := range ex.loose {
		nn, pp, err := svc.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeURI,
			Params: map[string]any{"uri": "file://" + path},
		})
		if err != nil {
			return ImportReport{}, fmt.Errorf("%s: %w", path, err)
		}
		nodes = append(nodes, nn...)
		providers = append(providers, pp...)
	}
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

	if opt.Authorize != nil {
		if err := opt.Authorize(ctx, nodes, opt.Prune); err != nil {
			return ImportReport{}, err
		}
	}

	within := ex.leftoversWithin()
	if within != nil && len(within) == 0 && opt.Prune {
		return ImportReport{}, fmt.Errorf("a bundle of chosen resources with no namespace chosen whole leaves everything else as it is" + PartialPruneHint)
	}

	in := ImportOptions{
		AllowUnresolved: opt.AllowUnresolved,
		Prune:           opt.Prune,
		LeftoversWithin: within,
		CheckOnly:       checkOnly,
		NameMatches:     opt.NameMatches,
		NameMatchesAll:  opt.NameMatchesAll,
		Diff:            opt.Diff,
	}
	in.Envoy = opt.Envoy
	switch opt.OnExisting {
	case "", OnExistingUpdate:
	case OnExistingSkip:
		in.Envoy.MergeAlg = envoyx.OnConflictSkip
	case OnExistingCopy:
		in.CopyExistingWorkflows = true
	default:
		return ImportReport{}, fmt.Errorf("unknown choice %q for what is already here: it is %s, %s or %s", opt.OnExisting, OnExistingUpdate, OnExistingSkip, OnExistingCopy)
	}

	return ImportNodesReport(ctx, s, dl, svc, providers, nodes, in)
}

// label names the resources the import holds
func (ex *instanceExport) label() string {
	if len(ex.loose) > 0 && ex.cleanup == nil {
		return strings.Join(ex.loose, ", ")
	}
	if l := resourcesLabel(ex.manifest); l != "" {
		return l
	}
	if ex.hasResources() {
		return "resources"
	}
	return ""
}

// Items is the plan as one list: what happens to each resource and each
// project the import holds
func (p InstanceImportPlan) Items() (out []ImportItem) {
	out = append(out, p.File.Items...)
	for _, pr := range p.Projects {
		it := ImportItem{Kind: instanceItemProject, Handle: pr.Handle, Name: pr.Name}
		switch {
		case pr.Refusal != "":
			it.Action, it.Reason = ImportActionRefuse, pr.Refusal
		case pr.Target != nil:
			it.Action, it.Reason = ImportActionUpdate, fmt.Sprintf("next draft version; revision %d is live", pr.Target.Revision)
		default:
			it.Action, it.Reason = ImportActionCreate, "new project, as a draft"
		}
		out = append(out, it)
	}
	return
}

// leftoversWithin names the namespaces compared for leftovers: nil when
// every namespace is, as for a whole instance; for chosen resources, those
// chosen whole
func (ex *instanceExport) leftoversWithin() map[string]bool {
	return LeftoversWithin(ex.manifest)
}

// LeftoversWithin names, by slug, the namespaces an import of the bundle
// compares for what they hold beyond it: nil when it compares every one it
// updates, as for a whole instance; for chosen resources, those chosen whole
func LeftoversWithin(m bundle.Manifest) (out map[string]bool) {
	for _, part := range m.PartsOf(bundle.PartResources) {
		if !part.Partial {
			continue
		}
		if out == nil {
			out = map[string]bool{}
		}
		for _, ns := range part.Whole {
			out[ns] = true
		}
	}
	return
}

func (ex *instanceExport) hasResources() bool {
	return len(ex.loose) > 0 || len(ex.manifest.PartsOf(bundle.PartResources)) > 0
}

func (p instanceProject) install(opt InstanceImportOptions) service.ProjectPackageInstall {
	in := service.ProjectPackageInstall{Package: p.pkg, LLMProviders: map[uint64]uint64{}, ProvidersByName: map[uint64]bool{}, Owner: opt.Owner, Files: p.files}
	for _, lp := range p.pkg.Requires.LLMProviders {
		if id := opt.LLMProviders[lp.Ref]; id != 0 {
			in.LLMProviders[lp.Ref] = id
			continue
		}
		choice, ok := opt.NameMatches[LLMProviderRef(lp.Ref)]
		if !ok {
			choice = opt.NameMatchesAll
		}
		switch choice {
		case NameMatchUpdate:
			in.ProvidersByName[lp.Ref] = true
		case NameMatchSkip:
			in.ProvidersByName[lp.Ref] = false
		}
	}
	return in
}

// LLMProviderRef is how an answer names a package's LLM provider
func LLMProviderRef(ref uint64) string {
	return "llmProvider:" + strconv.FormatUint(ref, 10)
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
	return planInstanceImport(ctx, s, dl, svc, pp, ex, opt, true)
}

// planInstanceImport checks an import; with lines, the resources refused only
// for unresolved references still list what they would do once those are
// allowed, so the plan can be read before that is decided
func planInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, ex *instanceExport, opt InstanceImportOptions, lines bool) (plan InstanceImportPlan, err error) {
	plan.Manifest = ex.manifest
	plan.Label = ex.label()

	if ex.hasResources() {
		if plan.File, err = ex.importFile(ctx, s, dl, svc, opt, true); err != nil {
			unresolved := refusedForUnresolved(err)
			plan.FileRefusal, err = err.Error(), nil

			if lines && unresolved && !opt.AllowUnresolved {
				allowed := opt
				allowed.AllowUnresolved = true
				if f, ferr := ex.importFile(ctx, s, dl, svc, allowed, true); ferr == nil {
					plan.File = f
				}
			}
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

// Plan checks an opened import against this instance and writes nothing
func (ex *instanceExport) Plan(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, opt InstanceImportOptions) (InstanceImportPlan, error) {
	return planInstanceImport(ctx, s, dl, svc, pp, ex, opt, true)
}

// Run imports an opened import, as RunInstanceImport does a bundle
func (ex *instanceExport) Run(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, opt InstanceImportOptions) (InstanceImportResult, error) {
	return runInstanceImport(ctx, s, dl, svc, pp, ex, opt)
}

// Manifest is the manifest of a bundle; empty for anything else
func (ex *instanceExport) Manifest() bundle.Manifest { return ex.manifest }

// Close releases what the import holds open
func (ex *instanceExport) Close() { ex.close() }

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
	return runInstanceImport(ctx, s, dl, svc, pp, ex, opt)
}

func runInstanceImport(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, pp ProjectPromoter, ex *instanceExport, opt InstanceImportOptions) (res InstanceImportResult, err error) {
	res.Manifest = ex.manifest
	res.Label = ex.label()

	plan, err := planInstanceImport(ctx, s, dl, svc, pp, ex, opt, false)
	if err != nil {
		return
	}
	if rr := plan.Refusals(); len(rr) > 0 {
		return res, fmt.Errorf("nothing was imported:\n  %s", strings.Join(rr, "\n  "))
	}

	if ex.hasResources() {
		if res.File, err = ex.importFile(ctx, s, dl, svc, opt, false); err != nil {
			return res, fmt.Errorf("%s: %w", ex.label(), err)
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

package commands

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	automationEnvoy "github.com/crusttech/human/server/automation/envoy"
	automationTypes "github.com/crusttech/human/server/automation/types"
	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// InstanceResourcesPart is where a bundle keeps what the instance holds
// outside its projects
const InstanceResourcesPart = "resources/instance.yaml"

const (
	// bundleProjectsDir holds a folder per project package
	bundleProjectsDir = "projects"

	// What the manifest's items, counts and skipped entries name
	instanceItemNamespace = "namespace"
	instanceItemWorkflow  = "workflow"
	instanceItemProject   = "project"
	instanceCountSettings = "settings"
)

type (
	// PackageWriter writes a project package into a bundle
	PackageWriter interface {
		WritePackage(ctx context.Context, w *bundle.Writer, dir string, pkg *service.ProjectPackage) (bundle.Part, error)
	}
)

// ExportInstanceFile writes what the instance holds outside its projects as
// envoy YAML: every namespace with its modules, pages, layouts and charts,
// every workflow with its triggers, every TAQ, every role but the built-in
// ones, every application and template, their permissions and translations,
// and the settings that may travel. The part that comes back
// describes the file.
func ExportInstanceFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, w io.Writer) (part bundle.Part, err error) {
	return exportInstanceFile(ctx, s, dl, svc, nil, w)
}

// ExportInstanceFileAs is ExportInstanceFile for a caller. One who may not
// export a namespace, module, page, chart, workflow, TAQ, role, application
// or template the instance holds is refused, and the refusal names each; permissions and
// settings are left out for one who may not read them.
func ExportInstanceFileAs(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, access ExportAccess, w io.Writer) (part bundle.Part, err error) {
	return exportInstanceFile(ctx, s, dl, svc, &access, w)
}

func exportInstanceFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, access *ExportAccess, w io.Writer) (part bundle.Part, err error) {
	part = bundle.Part{Path: InstanceResourcesPart, Kind: bundle.PartResources, Holds: []bundle.Item{}}

	decode := func(f map[string]envoyx.ResourceFilter) (envoyx.NodeSet, error) {
		nn, _, err := svc.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeStore,
			Params: map[string]any{"storer": s, "dal": dl},
			Filter: f,
		})
		return nn, err
	}

	nodes, holds, err := platformNodes(ctx, s, decode)
	if err != nil {
		return
	}
	if access != nil {
		if denied := access.Denied(nodes); len(denied) > 0 {
			return part, fmt.Errorf("you may not export everything this instance holds; exporting these is not allowed to you:\n  %s", strings.Join(denied, "\n  "))
		}
	}
	part.Holds = append(part.Holds, holds...)
	part.Unportable = unportableRefs(nodes)

	var settings envoyx.NodeSet
	if access == nil || !access.NoSettings {
		if settings, err = decode(map[string]envoyx.ResourceFilter{systemTypes.SettingValueResourceType: {}}); err != nil {
			return
		}
	}
	part.Counts = map[string]int{instanceCountSettings: len(settings)}

	var rules envoyx.NodeSet
	if access == nil || !access.NoRules {
		if rules, err = encodeRbacRules(ctx, s, nodes); err != nil {
			return
		}
		if access != nil && access.NoSystemRules {
			rules = withoutSystemRules(rules)
		}
	}
	translations, err := encodeLocale(ctx, s, nodes)
	if err != nil {
		return
	}
	nodes = append(nodes, rules...)
	nodes = append(nodes, translations...)
	nodes = append(nodes, settings...)

	// the roles the permissions name that the file does not carry are found
	// on the target
	roles, err := decode(map[string]envoyx.ResourceFilter{systemTypes.RoleResourceType: {}})
	if err != nil {
		return
	}
	nodes = append(nodes, rolePlaceholders(roles, nodes)...)

	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeIo, Params: map[string]any{}}
	gg, err := svc.Bake(ctx, p, nil, nodes...)
	if err != nil {
		return
	}
	p.Params["writer"] = w
	return part, svc.Encode(ctx, p, gg)
}

// platformNodes decodes what the instance holds outside its projects, less
// its settings: every namespace with what is in it, every workflow with its
// triggers, every TAQ, disabled ones too, and the roles, applications and
// templates of platformSystemNodes. holds names each of them, a
// namespace's content aside.
func platformNodes(ctx context.Context, s store.Storer, decode func(map[string]envoyx.ResourceFilter) (envoyx.NodeSet, error)) (nodes envoyx.NodeSet, holds []bundle.Item, err error) {
	nss, _, err := store.SearchComposeNamespaces(ctx, s, composeTypes.NamespaceFilter{})
	if err != nil {
		return nil, nil, err
	}
	for _, ns := range nss {
		if ns.ProjectID != 0 {
			continue
		}

		nn, derr := decode(NamespaceExportFilter(strconv.FormatUint(ns.ID, 10), false, false, false))
		if derr != nil {
			if now, lerr := store.LookupComposeNamespaceByID(ctx, s, ns.ID); deletedMeanwhile(lerr, now != nil && now.DeletedAt != nil) {
				continue
			}
			return nil, nil, fmt.Errorf("namespace %s: %w", ns.Slug, derr)
		}
		nodes = append(nodes, nn...)
		holds = append(holds, bundle.Item{Kind: instanceItemNamespace, Handle: ns.Slug, Name: ns.Name})
	}
	if err = composeEnvoy.PortablePageBlockRefs(ctx, s, nodes); err != nil {
		return nil, nil, err
	}

	// One decode per workflow: a decode adds its filter's identifiers to
	// every node it returns
	wff, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, wf := range wff {
		if wf.ProjectID != 0 {
			continue
		}

		nn, derr := decode(map[string]envoyx.ResourceFilter{
			automationTypes.WorkflowResourceType: {Identifiers: envoyx.MakeIdentifiers(wf.ID)},
		})
		if derr != nil {
			return nil, nil, fmt.Errorf("workflow %d: %w", wf.ID, derr)
		}
		// one deleted since the listing decodes as nothing
		if len(nn) == 0 {
			continue
		}
		nodes = append(nodes, nn...)

		label := wf.Handle
		if label == "" && wf.Meta != nil {
			label = wf.Meta.Name
		}
		if label == "" {
			label = strconv.FormatUint(wf.ID, 10)
		}
		holds = append(holds, bundle.Item{Kind: instanceItemWorkflow, Handle: label})
	}

	// One decode per TAQ, for the same reason
	taqs, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		Disabled: filter.StateInclusive,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, a := range taqs {
		if a.ProjectID != 0 {
			continue
		}

		nn, derr := decode(map[string]envoyx.ResourceFilter{
			automationTypes.NgAutomationResourceType: {Identifiers: envoyx.MakeIdentifiers(a.ID)},
		})
		if derr != nil {
			return nil, nil, fmt.Errorf("TAQ %s: %w", a.Handle, derr)
		}
		// one deleted since the listing decodes as nothing
		if len(nn) == 0 {
			continue
		}
		nodes = append(nodes, nn...)

		it := bundle.Item{Kind: selectionTAQ, Handle: a.Handle}
		if a.Meta != nil {
			it.Name = a.Meta.Short
		}
		holds = append(holds, it)
	}

	sys, sysHolds, err := platformSystemNodes(ctx, s)
	if err != nil {
		return nil, nil, err
	}
	return append(nodes, sys...), append(holds, sysHolds...), nil
}

// deletedMeanwhile reports whether a resource an export listed was deleted
// before its decode, by another session writing at the same time: looked up
// again, it is not there or is marked deleted
func deletedMeanwhile(lookupErr error, markedDeleted bool) bool {
	return errors.IsNotFound(lookupErr) || (lookupErr == nil && markedDeleted)
}

// unportableRefs lists the IDs the TAQs among the nodes hold that could not
// be written as handles, each with the TAQ and the place that holds it
func unportableRefs(nodes envoyx.NodeSet) (out []bundle.Item) {
	for _, n := range nodes {
		a, ok := n.Resource.(*automationTypes.NgAutomation)
		if !ok || n.Placeholder {
			continue
		}
		for _, u := range automationEnvoy.UnportableTAQRefs(a) {
			out = append(out, bundle.Item{Kind: u.Kind, Handle: u.Value, Name: selectionTAQ + " " + a.Handle + ", " + u.Where})
		}
	}
	return
}

// rolePlaceholders are the roles the nodes do not carry, to be found on the
// target rather than written
func rolePlaceholders(roles, nodes envoyx.NodeSet) (out envoyx.NodeSet) {
	for _, r := range roles {
		if carried(nodes, r) {
			continue
		}
		r.Placeholder = true
		out = append(out, r)
	}
	return
}

// WriteInstanceExport writes an instance export as a bundle at path, one zip
// file when the name ends in .zip and a folder otherwise: the resources part,
// one package per project under projects/ and the projects left out
func WriteInstanceExport(ctx context.Context, path string, file []byte, resources bundle.Part, pw PackageWriter, pkgs []service.LiveProjectPackage, skipped []service.ProjectNotPackaged) (m bundle.Manifest, err error) {
	return writeBundle(ctx, path, file, &resources, pw, pkgs, skipped)
}

// WriteReleaseExport writes chosen resources and projects as a bundle at
// path, one zip file when the name ends in .zip and a folder otherwise: the
// resources part when part is not nil, and one package per project under
// projects/
func WriteReleaseExport(ctx context.Context, path string, file []byte, part *bundle.Part, pw PackageWriter, pkgs []service.LiveProjectPackage) (bundle.Manifest, error) {
	return writeBundle(ctx, path, file, part, pw, pkgs, nil)
}

func writeBundle(ctx context.Context, path string, file []byte, resources *bundle.Part, pw PackageWriter, pkgs []service.LiveProjectPackage, skipped []service.ProjectNotPackaged) (m bundle.Manifest, err error) {
	w, err := bundle.Create(path)
	if err != nil {
		return
	}
	defer w.Abort()

	if resources != nil {
		if err = w.Put(resources.Path, file); err != nil {
			return
		}
		m.Parts = append(m.Parts, *resources)
	}

	for _, p := range pkgs {
		// a project without a handle is filed under its ID
		base := p.Handle
		if base == "" {
			base = strconv.FormatUint(p.ProjectID, 10)
		}
		var part bundle.Part
		if part, err = pw.WritePackage(ctx, w, bundleProjectsDir+"/"+base, p.Package); err != nil {
			return m, fmt.Errorf("project %q: %w", base, err)
		}
		if part.Handle == "" {
			part.Handle = p.Handle
		}
		if part.Revision == 0 {
			part.Revision = p.Revision
		}
		m.Parts = append(m.Parts, part)
	}

	for _, sk := range skipped {
		m.Skipped = append(m.Skipped, bundle.Skipped{Kind: instanceItemProject, Handle: sk.Handle, Status: string(sk.Status), Reason: sk.Reason})
	}

	m.ExportedAt = time.Now().UTC().Truncate(time.Second)
	if err = w.Close(m); err != nil {
		return
	}

	// the manifest as written, with the files the bundle holds
	r, err := bundle.Open(path)
	if err != nil {
		return
	}
	defer r.Close()
	return r.Manifest(), nil
}

func instanceFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service) ([]byte, bundle.Part, error) {
	var buf bytes.Buffer
	part, err := ExportInstanceFile(ctx, s, dl, svc, &buf)
	return buf.Bytes(), part, err
}

// totalKinds are the kinds an instance export counts, in the order it names them
var totalKinds = []string{instanceItemNamespace, instanceItemWorkflow, selectionTAQ, selectionRole, selectionApplication, selectionTemplate, instanceCountSettings}

// resourceTotals counts what the resources parts of a manifest hold whole, by
// kind, settings included
func resourceTotals(m bundle.Manifest) map[string]int {
	out := make(map[string]int, len(totalKinds))
	for _, p := range m.PartsOf(bundle.PartResources) {
		if p.Partial {
			continue
		}
		for _, it := range p.Holds {
			out[it.Kind]++
		}
		out[instanceCountSettings] += p.Counts[instanceCountSettings]
	}
	return out
}

// describeTotals names the counts of resourceTotals, "" when all are zero
func describeTotals(counts map[string]int) string {
	var (
		pp   []string
		some bool
	)
	for _, k := range totalKinds {
		some = some || counts[k] > 0
		if k == instanceCountSettings {
			pp = append(pp, fmt.Sprintf("%d setting(s)", counts[k]))
			continue
		}
		pp = append(pp, fmt.Sprintf("%d %s(s)", counts[k], k))
	}
	if !some {
		return ""
	}
	return strings.Join(pp, ", ")
}

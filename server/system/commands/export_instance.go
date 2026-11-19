package commands

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strconv"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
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
// their permissions and translations, every workflow with its triggers, and
// the settings that may travel. The part that comes back describes the file.
func ExportInstanceFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, w io.Writer) (part bundle.Part, err error) {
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
	part.Holds = append(part.Holds, holds...)

	settings, err := decode(map[string]envoyx.ResourceFilter{systemTypes.SettingValueResourceType: {}})
	if err != nil {
		return
	}
	part.Counts = map[string]int{instanceCountSettings: len(settings)}

	rules, err := encodeRbacRules(ctx, s, nodes)
	if err != nil {
		return
	}
	translations, err := encodeLocale(ctx, s, nodes)
	if err != nil {
		return
	}
	nodes = append(nodes, rules...)
	nodes = append(nodes, translations...)
	nodes = append(nodes, settings...)

	// roles the permissions name are found on the target, not carried
	roles, err := decode(map[string]envoyx.ResourceFilter{systemTypes.RoleResourceType: {}})
	if err != nil {
		return
	}
	for _, r := range roles {
		r.Placeholder = true
	}
	nodes = append(nodes, roles...)

	p := envoyx.EncodeParams{Type: envoyx.EncodeTypeIo, Params: map[string]any{}}
	gg, err := svc.Bake(ctx, p, nil, nodes...)
	if err != nil {
		return
	}
	p.Params["writer"] = w
	return part, svc.Encode(ctx, p, gg)
}

// platformNodes decodes what the instance holds outside its projects, less
// its settings: every namespace with what is in it and every workflow with
// its triggers. holds names each namespace and workflow.
func platformNodes(ctx context.Context, s store.Storer, decode func(map[string]envoyx.ResourceFilter) (envoyx.NodeSet, error)) (nodes envoyx.NodeSet, holds []bundle.Item, err error) {
	nss, _, err := store.SearchComposeNamespaces(ctx, s, composeTypes.NamespaceFilter{})
	if err != nil {
		return nil, nil, err
	}
	for _, ns := range nss {
		if ns.ProjectID != 0 {
			continue
		}

		var nn envoyx.NodeSet
		nn, err = decode(NamespaceExportFilter(strconv.FormatUint(ns.ID, 10), false, false, false))
		if err != nil {
			return nil, nil, fmt.Errorf("namespace %s: %w", ns.Slug, err)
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

		var nn envoyx.NodeSet
		nn, err = decode(map[string]envoyx.ResourceFilter{
			automationTypes.WorkflowResourceType: {Identifiers: envoyx.MakeIdentifiers(wf.ID)},
		})
		if err != nil {
			return nil, nil, fmt.Errorf("workflow %d: %w", wf.ID, err)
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
	return nodes, holds, nil
}

// WriteInstanceExport writes an instance export as a bundle at path, one zip
// file when the name ends in .zip and a folder otherwise: the resources part,
// one package per project under projects/ and the projects left out
func WriteInstanceExport(ctx context.Context, path string, file []byte, resources bundle.Part, pw PackageWriter, pkgs []service.LiveProjectPackage, skipped []service.ProjectNotPackaged) (m bundle.Manifest, err error) {
	w, err := bundle.Create(path)
	if err != nil {
		return
	}
	defer w.Abort()

	if err = w.Put(resources.Path, file); err != nil {
		return
	}
	m.Parts = append(m.Parts, resources)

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

// resourceTotals counts what the resources parts of a manifest hold whole
func resourceTotals(m bundle.Manifest) (namespaces, workflows, settings int) {
	for _, p := range m.PartsOf(bundle.PartResources) {
		if p.Partial {
			continue
		}
		for _, it := range p.Holds {
			switch it.Kind {
			case instanceItemNamespace:
				namespaces++
			case instanceItemWorkflow:
				workflows++
			}
		}
		settings += p.Counts[instanceCountSettings]
	}
	return
}

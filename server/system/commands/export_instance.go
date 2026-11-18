package commands

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

const (
	// The names an instance export gives its files
	InstanceExportFile     = "instance.yaml"
	InstanceExportManifest = "manifest.json"
	InstanceExportProjects = "projects"
)

type (
	// InstanceManifest lists what an instance export holds
	InstanceManifest struct {
		ExportedAt time.Time `json:"exportedAt"`

		// What instance.yaml carries: everything outside a project
		File       string   `json:"file"`
		Namespaces []string `json:"namespaces"`
		Workflows  []string `json:"workflows"`
		Settings   int      `json:"settings"`

		// One package per project, of its live version
		Projects []InstanceManifestProject `json:"projects"`

		// Projects no package is written for, and why
		Skipped []InstanceManifestSkipped `json:"skipped"`
	}

	InstanceManifestProject struct {
		Handle   string `json:"handle"`
		Name     string `json:"name"`
		Revision int    `json:"revision"`
		File     string `json:"file"`
	}

	InstanceManifestSkipped struct {
		Handle string `json:"handle"`
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
)

// ExportInstanceFile writes what the instance holds outside its projects as
// envoy YAML: every namespace with its modules, pages, layouts and charts,
// their permissions and translations, every workflow with its triggers, and
// the settings that may travel. The manifest comes back filled for the file.
func ExportInstanceFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service, w io.Writer) (m InstanceManifest, err error) {
	m.File = InstanceExportFile
	m.Namespaces = []string{}
	m.Workflows = []string{}

	decode := func(f map[string]envoyx.ResourceFilter) (envoyx.NodeSet, error) {
		nn, _, err := svc.Decode(ctx, envoyx.DecodeParams{
			Type:   envoyx.DecodeTypeStore,
			Params: map[string]any{"storer": s, "dal": dl},
			Filter: f,
		})
		return nn, err
	}

	var nodes envoyx.NodeSet

	nss, _, err := store.SearchComposeNamespaces(ctx, s, composeTypes.NamespaceFilter{})
	if err != nil {
		return
	}
	for _, ns := range nss {
		if ns.ProjectID != 0 {
			continue
		}

		var (
			ident = envoyx.MakeIdentifiers(strconv.FormatUint(ns.ID, 10))
			scp   = envoyx.Scope{ResourceType: composeTypes.NamespaceResourceType, Identifiers: ident}
			child = envoyx.ResourceFilter{
				Scope: scp,
				Refs: map[string]envoyx.Ref{
					"NamespaceID": {ResourceType: composeTypes.NamespaceResourceType, Identifiers: ident, Scope: scp},
				},
			}
			nn envoyx.NodeSet
		)

		nn, err = decode(map[string]envoyx.ResourceFilter{
			composeTypes.NamespaceResourceType:  {Identifiers: ident, Scope: scp},
			composeTypes.ModuleResourceType:     child,
			composeTypes.PageResourceType:       child,
			composeTypes.PageLayoutResourceType: child,
			composeTypes.ChartResourceType:      child,
		})
		if err != nil {
			return m, fmt.Errorf("namespace %s: %w", ns.Slug, err)
		}
		nodes = append(nodes, nn...)
		m.Namespaces = append(m.Namespaces, ns.Slug)
	}
	if err = composeEnvoy.PortablePageBlockRefs(ctx, s, nodes); err != nil {
		return
	}

	// One decode per workflow: a decode adds its filter's identifiers to
	// every node it returns
	wff, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return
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
			return m, fmt.Errorf("workflow %d: %w", wf.ID, err)
		}
		nodes = append(nodes, nn...)

		label := wf.Handle
		if label == "" && wf.Meta != nil {
			label = wf.Meta.Name
		}
		if label == "" {
			label = strconv.FormatUint(wf.ID, 10)
		}
		m.Workflows = append(m.Workflows, label)
	}

	settings, err := decode(map[string]envoyx.ResourceFilter{systemTypes.SettingValueResourceType: {}})
	if err != nil {
		return
	}
	m.Settings = len(settings)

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
	return m, svc.Encode(ctx, p, gg)
}

// WriteInstanceExport writes an instance export into dir: the file, one
// package per project and the manifest that lists them
func WriteInstanceExport(dir string, file []byte, m InstanceManifest, pkgs []service.LiveProjectPackage, skipped []service.ProjectNotPackaged) (InstanceManifest, error) {
	if err := os.MkdirAll(filepath.Join(dir, InstanceExportProjects), 0o755); err != nil {
		return m, err
	}
	if err := os.WriteFile(filepath.Join(dir, InstanceExportFile), file, 0o644); err != nil {
		return m, err
	}

	m.Projects = []InstanceManifestProject{}
	for _, p := range pkgs {
		doc, err := json.MarshalIndent(p.Package, "", "  ")
		if err != nil {
			return m, err
		}
		// a project without a handle is filed under its ID
		base := p.Handle
		if base == "" {
			base = strconv.FormatUint(p.ProjectID, 10)
		}
		name := filepath.Join(InstanceExportProjects, base+".json")
		if err = os.WriteFile(filepath.Join(dir, name), doc, 0o644); err != nil {
			return m, err
		}
		m.Projects = append(m.Projects, InstanceManifestProject{
			Handle:   p.Handle,
			Name:     p.Package.Name,
			Revision: p.Revision,
			File:     filepath.ToSlash(name),
		})
	}

	m.Skipped = []InstanceManifestSkipped{}
	for _, sk := range skipped {
		m.Skipped = append(m.Skipped, InstanceManifestSkipped{Handle: sk.Handle, Status: string(sk.Status), Reason: sk.Reason})
	}

	doc, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return m, err
	}
	return m, os.WriteFile(filepath.Join(dir, InstanceExportManifest), append(doc, '\n'), 0o644)
}

func instanceFile(ctx context.Context, s store.Storer, dl dal.FullService, svc *envoyx.Service) ([]byte, InstanceManifest, error) {
	var buf bytes.Buffer
	m, err := ExportInstanceFile(ctx, s, dl, svc, &buf)
	return buf.Bytes(), m, err
}

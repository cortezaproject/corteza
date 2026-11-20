package rest

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/system/commands"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// ExportBundle serves the chosen resources as a .zip bundle. A namespace's
// resources take the right to export it; a workflow, TAQ, role, application
// or template the right to read it. Permissions come along for a
// caller who may grant them on their component.
func (ctrl Namespace) ExportBundle(ctx context.Context, r *request.NamespaceExportBundle) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapRead); err != nil {
		return nil, err
	}

	var file bytes.Buffer
	part, err := ctrl.exportSelection(ctx, r.Select, r.Depth, r.Without, &file)
	if err != nil {
		return nil, err
	}

	tmp, err := os.MkdirTemp("", "human-export-bundle-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	path := filepath.Join(tmp, "bundle.zip")
	if _, err = commands.WriteSelectionExport(path, file.Bytes(), part); err != nil {
		return nil, err
	}
	archive, err := os.ReadFile(path)
	return ctrl.serveExport(ctx, commands.SelectionExportName(part), bytes.NewReader(archive), err)
}

// ExportPlan lists what ExportBundle would write for the same choice
func (ctrl Namespace) ExportPlan(ctx context.Context, r *request.NamespaceExportPlan) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapRead); err != nil {
		return nil, err
	}

	part, err := ctrl.exportSelection(ctx, r.Select, r.Depth, r.Without, io.Discard)
	if err != nil {
		return nil, err
	}

	return exportPlanPayload{
		Holds:      orEmpty(part.Holds),
		Requires:   orEmpty(part.Requires),
		UsedBy:     orEmpty(part.UsedBy),
		Unportable: orEmpty(part.Unportable),
	}, nil
}

// exportPlanPayload is what an export would write: what it holds, what the
// target has to hold, what here uses it, and the IDs it holds that could not
// be written portably (Kind is what the ID names, Handle the ID, Name where
// it sits)
type exportPlanPayload struct {
	Holds      []bundle.Item `json:"holds"`
	Requires   []bundle.Item `json:"requires"`
	UsedBy     []bundle.Item `json:"usedBy"`
	Unportable []bundle.Item `json:"unportable"`
}

func orEmpty(items []bundle.Item) []bundle.Item {
	if items == nil {
		return []bundle.Item{}
	}
	return items
}

// exportSelection writes the chosen resources the caller may export
func (ctrl Namespace) exportSelection(ctx context.Context, sel []string, depth string, without []string, w io.Writer) (part bundle.Part, err error) {
	req := commands.ExportRequest{Depth: depth}
	if req.Select, err = commands.ParseExportSelections(sel); err != nil {
		return part, errors.InvalidData("%s", err.Error())
	}
	if req.Without, err = commands.ParseExportSelections(without); err != nil {
		return part, errors.InvalidData("%s", err.Error())
	}

	sys := systemService.DefaultAccessControl
	access := commands.ExportAccess{
		Namespace: func(ns *types.Namespace) bool { return ctrl.ac.CanExportNamespace(ctx, ns) },
		Workflow: func(wf *automationTypes.Workflow) bool {
			return automationService.DefaultAccessControl.CanReadWorkflow(ctx, wf)
		},
		TAQ: func(a *automationTypes.NgAutomation) bool {
			return automationService.DefaultAccessControl.CanReadNgAutomation(ctx, a)
		},
		Role:          func(r *systemTypes.Role) bool { return sys.CanReadRole(ctx, r) },
		Application:   func(a *systemTypes.Application) bool { return sys.CanReadApplication(ctx, a) },
		Template:      func(t *systemTypes.Template) bool { return sys.CanReadTemplate(ctx, t) },
		NoRules:       !ctrl.ac.CanGrant(ctx),
		NoSystemRules: !sys.CanGrant(ctx),
	}

	if part, err = commands.ExportSelectionFile(ctx, systemService.DefaultStore, dal.Service(), envoyx.Global(), req, access, w); err != nil {
		return part, errors.InvalidData("%s", err.Error())
	}
	return part, nil
}

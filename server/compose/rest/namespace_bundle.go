package rest

import (
	"bytes"
	"context"
	"os"
	"path/filepath"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/system/commands"
	systemService "github.com/crusttech/human/server/system/service"
)

// ExportBundle serves the chosen resources as a .zip bundle. A namespace's
// resources take the right to export it, a workflow the right to read it;
// permissions come along for a caller who may grant them.
func (ctrl Namespace) ExportBundle(ctx context.Context, r *request.NamespaceExportBundle) (interface{}, error) {
	if err := scope.RequireCapability(ctx, scope.CapRead); err != nil {
		return nil, err
	}

	req := commands.ExportRequest{Depth: r.Depth}
	var err error
	if req.Select, err = commands.ParseExportSelections(r.Select); err != nil {
		return nil, errors.InvalidData("%s", err.Error())
	}
	if req.Without, err = commands.ParseExportSelections(r.Without); err != nil {
		return nil, errors.InvalidData("%s", err.Error())
	}

	access := commands.ExportAccess{
		Namespace: func(ns *types.Namespace) bool { return ctrl.ac.CanExportNamespace(ctx, ns) },
		Workflow: func(wf *automationTypes.Workflow) bool {
			return automationService.DefaultAccessControl.CanReadWorkflow(ctx, wf)
		},
		NoRules: !ctrl.ac.CanGrant(ctx),
	}

	var file bytes.Buffer
	part, err := commands.ExportSelectionFile(ctx, systemService.DefaultStore, dal.Service(), envoyx.Global(), req, access, &file)
	if err != nil {
		return nil, errors.InvalidData("%s", err.Error())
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
	return ctrl.serveExport(ctx, "bundle.zip", bytes.NewReader(archive), err)
}

package service

import (
	"strings"

	"github.com/crusttech/human/server/pkg/errors"
)

// The refusals of a workflow export or import, each naming what it refuses

func workflowTransferErr(e *errors.Error, key, value string) error {
	return e.Apply(errors.Meta(key, value))
}

func WorkflowErrExportOfNothing() error {
	return WorkflowErrExportNothingSelected()
}

func WorkflowErrExportOfDeleted(name string) error {
	return workflowTransferErr(WorkflowErrExportDeleted(&workflowActionProps{names: name}), "names", name)
}

func WorkflowErrExportOfProjectWorkflows(names []string) error {
	nn := strings.Join(names, ", ")
	return workflowTransferErr(WorkflowErrExportProjectWorkflows(&workflowActionProps{names: nn}), "names", nn)
}

func WorkflowErrImportOfInvalidFile(reason string) error {
	return workflowTransferErr(WorkflowErrImportInvalidFile(&workflowActionProps{reason: reason}), "reason", reason)
}

func WorkflowErrImportMayNotCreate(names []string) error {
	nn := strings.Join(names, ", ")
	return workflowTransferErr(WorkflowErrImportNotAllowedToCreate(&workflowActionProps{names: nn}), "names", nn)
}

func WorkflowErrImportMayNotUpdate(names []string) error {
	nn := strings.Join(names, ", ")
	return workflowTransferErr(WorkflowErrImportNotAllowedToUpdate(&workflowActionProps{names: nn}), "names", nn)
}

func WorkflowErrImportMayNotSetRunAs(names []string) error {
	nn := strings.Join(names, ", ")
	return workflowTransferErr(WorkflowErrImportNotAllowedToSetRunAs(&workflowActionProps{names: nn}), "names", nn)
}

func WorkflowErrImportOfUnresolved(reason string) error {
	return workflowTransferErr(WorkflowErrImportUnresolved(&workflowActionProps{reason: reason}), "reason", reason)
}

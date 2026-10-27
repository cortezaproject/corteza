package types

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"github.com/crusttech/human/server/pkg/cast2"
)

func (r Workflow) GetID() uint64 { return r.ID }

func (r *Workflow) GetValue(name string, pos uint) (any, error) {
	if r == nil {
		return nil, nil
	}

	switch name {
	case "createdAt", "CreatedAt":
		return r.CreatedAt, nil
	case "createdBy", "CreatedBy":
		return r.CreatedBy, nil
	case "deletedAt", "DeletedAt":
		return r.DeletedAt, nil
	case "deletedBy", "DeletedBy":
		return r.DeletedBy, nil
	case "enabled", "Enabled":
		return r.Enabled, nil
	case "handle", "Handle":
		return r.Handle, nil
	case "id", "ID":
		return r.ID, nil
	case "keepSessions", "KeepSessions":
		return r.KeepSessions, nil
	case "ownedBy", "OwnedBy":
		return r.OwnedBy, nil
	case "projectID", "ProjectID":
		return r.ProjectID, nil
	case "runAs", "RunAs":
		return r.RunAs, nil
	case "tenantID", "TenantID":
		return r.TenantID, nil
	case "updatedAt", "UpdatedAt":
		return r.UpdatedAt, nil
	case "updatedBy", "UpdatedBy":
		return r.UpdatedBy, nil

	}
	return nil, nil
}

func (r *Workflow) SetValue(name string, pos uint, value any) (err error) {
	if r == nil {
		r = &Workflow{}
	}

	switch name {
	case "createdAt", "CreatedAt":
		return cast2.Time(value, &r.CreatedAt)
	case "createdBy", "CreatedBy":
		return cast2.Uint64(value, &r.CreatedBy)
	case "deletedAt", "DeletedAt":
		return cast2.TimePtr(value, &r.DeletedAt)
	case "deletedBy", "DeletedBy":
		return cast2.Uint64(value, &r.DeletedBy)
	case "enabled", "Enabled":
		return cast2.Bool(value, &r.Enabled)
	case "handle", "Handle":
		return cast2.String(value, &r.Handle)
	case "id", "ID":
		return cast2.Uint64(value, &r.ID)
	case "keepSessions", "KeepSessions":
		return cast2.Int(value, &r.KeepSessions)
	case "ownedBy", "OwnedBy":
		return cast2.Uint64(value, &r.OwnedBy)
	case "projectID", "ProjectID":
		return cast2.Uint64(value, &r.ProjectID)
	case "runAs", "RunAs":
		return cast2.Uint64(value, &r.RunAs)
	case "tenantID", "TenantID":
		return cast2.Uint64(value, &r.TenantID)
	case "updatedAt", "UpdatedAt":
		return cast2.TimePtr(value, &r.UpdatedAt)
	case "updatedBy", "UpdatedBy":
		return cast2.Uint64(value, &r.UpdatedBy)

	default:
		return r.setValue(name, pos, value)

	}
	return nil
}

func (r Session) GetID() uint64 { return r.ID }

func (r *Session) GetValue(name string, pos uint) (any, error) {
	if r == nil {
		return nil, nil
	}

	switch name {
	case "completedAt", "CompletedAt":
		return r.CompletedAt, nil
	case "createdAt", "CreatedAt":
		return r.CreatedAt, nil
	case "createdBy", "CreatedBy":
		return r.CreatedBy, nil
	case "error", "Error":
		return r.Error, nil
	case "eventType", "EventType":
		return r.EventType, nil
	case "id", "ID":
		return r.ID, nil
	case "projectID", "ProjectID":
		return r.ProjectID, nil
	case "purgeAt", "PurgeAt":
		return r.PurgeAt, nil
	case "resourceType", "ResourceType":
		return r.ResourceType, nil
	case "suspendedAt", "SuspendedAt":
		return r.SuspendedAt, nil
	case "tenantID", "TenantID":
		return r.TenantID, nil
	case "traceID", "TraceID":
		return r.TraceID, nil
	case "workflowID", "WorkflowID":
		return r.WorkflowID, nil

	}
	return nil, nil
}

func (r *Session) SetValue(name string, pos uint, value any) (err error) {
	if r == nil {
		r = &Session{}
	}

	switch name {
	case "completedAt", "CompletedAt":
		return cast2.TimePtr(value, &r.CompletedAt)
	case "createdAt", "CreatedAt":
		return cast2.Time(value, &r.CreatedAt)
	case "createdBy", "CreatedBy":
		return cast2.Uint64(value, &r.CreatedBy)
	case "error", "Error":
		return cast2.String(value, &r.Error)
	case "eventType", "EventType":
		return cast2.String(value, &r.EventType)
	case "id", "ID":
		return cast2.Uint64(value, &r.ID)
	case "projectID", "ProjectID":
		return cast2.Uint64(value, &r.ProjectID)
	case "purgeAt", "PurgeAt":
		return cast2.TimePtr(value, &r.PurgeAt)
	case "resourceType", "ResourceType":
		return cast2.String(value, &r.ResourceType)
	case "suspendedAt", "SuspendedAt":
		return cast2.TimePtr(value, &r.SuspendedAt)
	case "tenantID", "TenantID":
		return cast2.Uint64(value, &r.TenantID)
	case "traceID", "TraceID":
		return cast2.String(value, &r.TraceID)
	case "workflowID", "WorkflowID":
		return cast2.Uint64(value, &r.WorkflowID)

	}
	return nil
}

func (r Trigger) GetID() uint64 { return r.ID }

func (r *Trigger) GetValue(name string, pos uint) (any, error) {
	if r == nil {
		return nil, nil
	}

	switch name {
	case "createdAt", "CreatedAt":
		return r.CreatedAt, nil
	case "createdBy", "CreatedBy":
		return r.CreatedBy, nil
	case "deletedAt", "DeletedAt":
		return r.DeletedAt, nil
	case "deletedBy", "DeletedBy":
		return r.DeletedBy, nil
	case "enabled", "Enabled":
		return r.Enabled, nil
	case "eventType", "EventType":
		return r.EventType, nil
	case "id", "ID":
		return r.ID, nil
	case "ownedBy", "OwnedBy":
		return r.OwnedBy, nil
	case "projectID", "ProjectID":
		return r.ProjectID, nil
	case "resourceType", "ResourceType":
		return r.ResourceType, nil
	case "stepID", "StepID":
		return r.StepID, nil
	case "tenantID", "TenantID":
		return r.TenantID, nil
	case "updatedAt", "UpdatedAt":
		return r.UpdatedAt, nil
	case "updatedBy", "UpdatedBy":
		return r.UpdatedBy, nil
	case "workflowID", "WorkflowID":
		return r.WorkflowID, nil

	}
	return nil, nil
}

func (r *Trigger) SetValue(name string, pos uint, value any) (err error) {
	if r == nil {
		r = &Trigger{}
	}

	switch name {
	case "createdAt", "CreatedAt":
		return cast2.Time(value, &r.CreatedAt)
	case "createdBy", "CreatedBy":
		return cast2.Uint64(value, &r.CreatedBy)
	case "deletedAt", "DeletedAt":
		return cast2.TimePtr(value, &r.DeletedAt)
	case "deletedBy", "DeletedBy":
		return cast2.Uint64(value, &r.DeletedBy)
	case "enabled", "Enabled":
		return cast2.Bool(value, &r.Enabled)
	case "eventType", "EventType":
		return cast2.String(value, &r.EventType)
	case "id", "ID":
		return cast2.Uint64(value, &r.ID)
	case "ownedBy", "OwnedBy":
		return cast2.Uint64(value, &r.OwnedBy)
	case "projectID", "ProjectID":
		return cast2.Uint64(value, &r.ProjectID)
	case "resourceType", "ResourceType":
		return cast2.String(value, &r.ResourceType)
	case "stepID", "StepID":
		return cast2.Uint64(value, &r.StepID)
	case "tenantID", "TenantID":
		return cast2.Uint64(value, &r.TenantID)
	case "updatedAt", "UpdatedAt":
		return cast2.TimePtr(value, &r.UpdatedAt)
	case "updatedBy", "UpdatedBy":
		return cast2.Uint64(value, &r.UpdatedBy)
	case "workflowID", "WorkflowID":
		return cast2.Uint64(value, &r.WorkflowID)

	}
	return nil
}

func (r NgAutomation) GetID() uint64 { return r.ID }

func (r *NgAutomation) GetValue(name string, pos uint) (any, error) {
	if r == nil {
		return nil, nil
	}

	switch name {
	case "createdAt", "CreatedAt":
		return r.CreatedAt, nil
	case "createdBy", "CreatedBy":
		return r.CreatedBy, nil
	case "deletedAt", "DeletedAt":
		return r.DeletedAt, nil
	case "deletedBy", "DeletedBy":
		return r.DeletedBy, nil
	case "enabled", "Enabled":
		return r.Enabled, nil
	case "handle", "Handle":
		return r.Handle, nil
	case "id", "ID":
		return r.ID, nil
	case "keepSessions", "KeepSessions":
		return r.KeepSessions, nil
	case "ownedBy", "OwnedBy":
		return r.OwnedBy, nil
	case "projectID", "ProjectID":
		return r.ProjectID, nil
	case "runAs", "RunAs":
		return r.RunAs, nil
	case "tenantID", "TenantID":
		return r.TenantID, nil
	case "updatedAt", "UpdatedAt":
		return r.UpdatedAt, nil
	case "updatedBy", "UpdatedBy":
		return r.UpdatedBy, nil

	}
	return nil, nil
}

func (r *NgAutomation) SetValue(name string, pos uint, value any) (err error) {
	if r == nil {
		r = &NgAutomation{}
	}

	switch name {
	case "createdAt", "CreatedAt":
		return cast2.Time(value, &r.CreatedAt)
	case "createdBy", "CreatedBy":
		return cast2.Uint64(value, &r.CreatedBy)
	case "deletedAt", "DeletedAt":
		return cast2.TimePtr(value, &r.DeletedAt)
	case "deletedBy", "DeletedBy":
		return cast2.Uint64(value, &r.DeletedBy)
	case "enabled", "Enabled":
		return cast2.Bool(value, &r.Enabled)
	case "handle", "Handle":
		return cast2.String(value, &r.Handle)
	case "id", "ID":
		return cast2.Uint64(value, &r.ID)
	case "keepSessions", "KeepSessions":
		return cast2.Int(value, &r.KeepSessions)
	case "ownedBy", "OwnedBy":
		return cast2.Uint64(value, &r.OwnedBy)
	case "projectID", "ProjectID":
		return cast2.Uint64(value, &r.ProjectID)
	case "runAs", "RunAs":
		return cast2.Uint64(value, &r.RunAs)
	case "tenantID", "TenantID":
		return cast2.Uint64(value, &r.TenantID)
	case "updatedAt", "UpdatedAt":
		return cast2.TimePtr(value, &r.UpdatedAt)
	case "updatedBy", "UpdatedBy":
		return cast2.Uint64(value, &r.UpdatedBy)

	}
	return nil
}

func (r NgExecution) GetID() uint64 { return r.ID }

func (r *NgExecution) GetValue(name string, pos uint) (any, error) {
	if r == nil {
		return nil, nil
	}

	switch name {
	case "automationID", "AutomationID":
		return r.AutomationID, nil
	case "completedAt", "CompletedAt":
		return r.CompletedAt, nil
	case "createdAt", "CreatedAt":
		return r.CreatedAt, nil
	case "createdBy", "CreatedBy":
		return r.CreatedBy, nil
	case "entryPoint", "EntryPoint":
		return r.EntryPoint, nil
	case "error", "Error":
		return r.Error, nil
	case "eventType", "EventType":
		return r.EventType, nil
	case "id", "ID":
		return r.ID, nil
	case "projectID", "ProjectID":
		return r.ProjectID, nil
	case "purgeAt", "PurgeAt":
		return r.PurgeAt, nil
	case "resourceType", "ResourceType":
		return r.ResourceType, nil
	case "revision", "Revision":
		return r.Revision, nil
	case "status", "Status":
		return r.Status, nil
	case "tenantID", "TenantID":
		return r.TenantID, nil
	case "traceID", "TraceID":
		return r.TraceID, nil
	case "updatedAt", "UpdatedAt":
		return r.UpdatedAt, nil

	}
	return nil, nil
}

func (r *NgExecution) SetValue(name string, pos uint, value any) (err error) {
	if r == nil {
		r = &NgExecution{}
	}

	switch name {
	case "automationID", "AutomationID":
		return cast2.Uint64(value, &r.AutomationID)
	case "completedAt", "CompletedAt":
		return cast2.TimePtr(value, &r.CompletedAt)
	case "createdAt", "CreatedAt":
		return cast2.Time(value, &r.CreatedAt)
	case "createdBy", "CreatedBy":
		return cast2.Uint64(value, &r.CreatedBy)
	case "entryPoint", "EntryPoint":
		return cast2.String(value, &r.EntryPoint)
	case "error", "Error":
		return cast2.String(value, &r.Error)
	case "eventType", "EventType":
		return cast2.String(value, &r.EventType)
	case "id", "ID":
		return cast2.Uint64(value, &r.ID)
	case "projectID", "ProjectID":
		return cast2.Uint64(value, &r.ProjectID)
	case "purgeAt", "PurgeAt":
		return cast2.TimePtr(value, &r.PurgeAt)
	case "resourceType", "ResourceType":
		return cast2.String(value, &r.ResourceType)
	case "revision", "Revision":
		return cast2.Int(value, &r.Revision)
	case "status", "Status":
		return cast2.String(value, &r.Status)
	case "tenantID", "TenantID":
		return cast2.Uint64(value, &r.TenantID)
	case "traceID", "TraceID":
		return cast2.String(value, &r.TraceID)
	case "updatedAt", "UpdatedAt":
		return cast2.TimePtr(value, &r.UpdatedAt)

	}
	return nil
}

func (r ScriptRun) GetID() uint64 { return r.ID }

func (r *ScriptRun) GetValue(name string, pos uint) (any, error) {
	if r == nil {
		return nil, nil
	}

	switch name {
	case "completedAt", "CompletedAt":
		return r.CompletedAt, nil
	case "createdAt", "CreatedAt":
		return r.CreatedAt, nil
	case "createdBy", "CreatedBy":
		return r.CreatedBy, nil
	case "error", "Error":
		return r.Error, nil
	case "eventType", "EventType":
		return r.EventType, nil
	case "id", "ID":
		return r.ID, nil
	case "kind", "Kind":
		return r.Kind, nil
	case "label", "Label":
		return r.Label, nil
	case "projectID", "ProjectID":
		return r.ProjectID, nil
	case "purgeAt", "PurgeAt":
		return r.PurgeAt, nil
	case "resourceType", "ResourceType":
		return r.ResourceType, nil
	case "result", "Result":
		return r.Result, nil
	case "runAs", "RunAs":
		return r.RunAs, nil
	case "script", "Script":
		return r.Script, nil
	case "stack", "Stack":
		return r.Stack, nil
	case "status", "Status":
		return r.Status, nil
	case "traceID", "TraceID":
		return r.TraceID, nil

	}
	return nil, nil
}

func (r *ScriptRun) SetValue(name string, pos uint, value any) (err error) {
	if r == nil {
		r = &ScriptRun{}
	}

	switch name {
	case "completedAt", "CompletedAt":
		return cast2.TimePtr(value, &r.CompletedAt)
	case "createdAt", "CreatedAt":
		return cast2.Time(value, &r.CreatedAt)
	case "createdBy", "CreatedBy":
		return cast2.Uint64(value, &r.CreatedBy)
	case "error", "Error":
		return cast2.String(value, &r.Error)
	case "eventType", "EventType":
		return cast2.String(value, &r.EventType)
	case "id", "ID":
		return cast2.Uint64(value, &r.ID)
	case "kind", "Kind":
		return cast2.String(value, &r.Kind)
	case "label", "Label":
		return cast2.String(value, &r.Label)
	case "projectID", "ProjectID":
		return cast2.Uint64(value, &r.ProjectID)
	case "purgeAt", "PurgeAt":
		return cast2.TimePtr(value, &r.PurgeAt)
	case "resourceType", "ResourceType":
		return cast2.String(value, &r.ResourceType)
	case "result", "Result":
		return cast2.String(value, &r.Result)
	case "runAs", "RunAs":
		return cast2.Uint64(value, &r.RunAs)
	case "script", "Script":
		return cast2.String(value, &r.Script)
	case "stack", "Stack":
		return cast2.String(value, &r.Stack)
	case "status", "Status":
		return cast2.String(value, &r.Status)
	case "traceID", "TraceID":
		return cast2.String(value, &r.TraceID)

	}
	return nil
}

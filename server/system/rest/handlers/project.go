package handlers

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//
// Definitions file that controls how this file is generated:
//

import (
	"context"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type (
	// Internal API interface
	ProjectAPI interface {
		List(context.Context, *request.ProjectList) (interface{}, error)
		Create(context.Context, *request.ProjectCreate) (interface{}, error)
		Read(context.Context, *request.ProjectRead) (interface{}, error)
		Update(context.Context, *request.ProjectUpdate) (interface{}, error)
		Delete(context.Context, *request.ProjectDelete) (interface{}, error)
		Undelete(context.Context, *request.ProjectUndelete) (interface{}, error)
		Archive(context.Context, *request.ProjectArchive) (interface{}, error)
		Unarchive(context.Context, *request.ProjectUnarchive) (interface{}, error)
		ListMembers(context.Context, *request.ProjectListMembers) (interface{}, error)
		AddMember(context.Context, *request.ProjectAddMember) (interface{}, error)
		RemoveMember(context.Context, *request.ProjectRemoveMember) (interface{}, error)
		ListRoles(context.Context, *request.ProjectListRoles) (interface{}, error)
		UpdateRole(context.Context, *request.ProjectUpdateRole) (interface{}, error)
		ResetRole(context.Context, *request.ProjectResetRole) (interface{}, error)
		ListConnections(context.Context, *request.ProjectListConnections) (interface{}, error)
		SetConnections(context.Context, *request.ProjectSetConnections) (interface{}, error)
		ListAiProviders(context.Context, *request.ProjectListAiProviders) (interface{}, error)
		SetAiProviders(context.Context, *request.ProjectSetAiProviders) (interface{}, error)
		GetInfrastructure(context.Context, *request.ProjectGetInfrastructure) (interface{}, error)
		SetInfrastructure(context.Context, *request.ProjectSetInfrastructure) (interface{}, error)
		ListPrivacyNotices(context.Context, *request.ProjectListPrivacyNotices) (interface{}, error)
		SetPrivacyNotice(context.Context, *request.ProjectSetPrivacyNotice) (interface{}, error)
		PrivacyNotice(context.Context, *request.ProjectPrivacyNotice) (interface{}, error)
		SavePrivacyNoticeDraft(context.Context, *request.ProjectSavePrivacyNoticeDraft) (interface{}, error)
		PublishPrivacyNotice(context.Context, *request.ProjectPublishPrivacyNotice) (interface{}, error)
		PrivacyNoticeSelf(context.Context, *request.ProjectPrivacyNoticeSelf) (interface{}, error)
		AcceptPrivacyNotice(context.Context, *request.ProjectAcceptPrivacyNotice) (interface{}, error)
		ListEndUsers(context.Context, *request.ProjectListEndUsers) (interface{}, error)
		AddEndUser(context.Context, *request.ProjectAddEndUser) (interface{}, error)
		RemoveEndUser(context.Context, *request.ProjectRemoveEndUser) (interface{}, error)
		CreateEndUser(context.Context, *request.ProjectCreateEndUser) (interface{}, error)
		Graph(context.Context, *request.ProjectGraph) (interface{}, error)
		CreateRevision(context.Context, *request.ProjectCreateRevision) (interface{}, error)
		DeleteVersion(context.Context, *request.ProjectDeleteVersion) (interface{}, error)
		ExportPackage(context.Context, *request.ProjectExportPackage) (interface{}, error)
		ExportPackageBundle(context.Context, *request.ProjectExportPackageBundle) (interface{}, error)
		CheckPackage(context.Context, *request.ProjectCheckPackage) (interface{}, error)
		InstallPackage(context.Context, *request.ProjectInstallPackage) (interface{}, error)
		CheckPackageBundle(context.Context, *request.ProjectCheckPackageBundle) (interface{}, error)
		InstallPackageBundle(context.Context, *request.ProjectInstallPackageBundle) (interface{}, error)
		ListRevisions(context.Context, *request.ProjectListRevisions) (interface{}, error)
		Gates(context.Context, *request.ProjectGates) (interface{}, error)
		Changelog(context.Context, *request.ProjectChangelog) (interface{}, error)
		EventLog(context.Context, *request.ProjectEventLog) (interface{}, error)
		EventChain(context.Context, *request.ProjectEventChain) (interface{}, error)
		EventLogCounts(context.Context, *request.ProjectEventLogCounts) (interface{}, error)
		McpSessions(context.Context, *request.ProjectMcpSessions) (interface{}, error)
		McpSessionFacets(context.Context, *request.ProjectMcpSessionFacets) (interface{}, error)
		McpSession(context.Context, *request.ProjectMcpSession) (interface{}, error)
		Approvals(context.Context, *request.ProjectApprovals) (interface{}, error)
		UpdateGates(context.Context, *request.ProjectUpdateGates) (interface{}, error)
		RaiseGateRequest(context.Context, *request.ProjectRaiseGateRequest) (interface{}, error)
		SignGateRequest(context.Context, *request.ProjectSignGateRequest) (interface{}, error)
		SendBackGateRequest(context.Context, *request.ProjectSendBackGateRequest) (interface{}, error)
		GetDeploymentPlan(context.Context, *request.ProjectGetDeploymentPlan) (interface{}, error)
		Publish(context.Context, *request.ProjectPublish) (interface{}, error)
	}

	// HTTP API interface
	Project struct {
		List                   func(http.ResponseWriter, *http.Request)
		Create                 func(http.ResponseWriter, *http.Request)
		Read                   func(http.ResponseWriter, *http.Request)
		Update                 func(http.ResponseWriter, *http.Request)
		Delete                 func(http.ResponseWriter, *http.Request)
		Undelete               func(http.ResponseWriter, *http.Request)
		Archive                func(http.ResponseWriter, *http.Request)
		Unarchive              func(http.ResponseWriter, *http.Request)
		ListMembers            func(http.ResponseWriter, *http.Request)
		AddMember              func(http.ResponseWriter, *http.Request)
		RemoveMember           func(http.ResponseWriter, *http.Request)
		ListRoles              func(http.ResponseWriter, *http.Request)
		UpdateRole             func(http.ResponseWriter, *http.Request)
		ResetRole              func(http.ResponseWriter, *http.Request)
		ListConnections        func(http.ResponseWriter, *http.Request)
		SetConnections         func(http.ResponseWriter, *http.Request)
		ListAiProviders        func(http.ResponseWriter, *http.Request)
		SetAiProviders         func(http.ResponseWriter, *http.Request)
		GetInfrastructure      func(http.ResponseWriter, *http.Request)
		SetInfrastructure      func(http.ResponseWriter, *http.Request)
		ListPrivacyNotices     func(http.ResponseWriter, *http.Request)
		SetPrivacyNotice       func(http.ResponseWriter, *http.Request)
		PrivacyNotice          func(http.ResponseWriter, *http.Request)
		SavePrivacyNoticeDraft func(http.ResponseWriter, *http.Request)
		PublishPrivacyNotice   func(http.ResponseWriter, *http.Request)
		PrivacyNoticeSelf      func(http.ResponseWriter, *http.Request)
		AcceptPrivacyNotice    func(http.ResponseWriter, *http.Request)
		ListEndUsers           func(http.ResponseWriter, *http.Request)
		AddEndUser             func(http.ResponseWriter, *http.Request)
		RemoveEndUser          func(http.ResponseWriter, *http.Request)
		CreateEndUser          func(http.ResponseWriter, *http.Request)
		Graph                  func(http.ResponseWriter, *http.Request)
		CreateRevision         func(http.ResponseWriter, *http.Request)
		DeleteVersion          func(http.ResponseWriter, *http.Request)
		ExportPackage          func(http.ResponseWriter, *http.Request)
		ExportPackageBundle    func(http.ResponseWriter, *http.Request)
		CheckPackage           func(http.ResponseWriter, *http.Request)
		InstallPackage         func(http.ResponseWriter, *http.Request)
		CheckPackageBundle     func(http.ResponseWriter, *http.Request)
		InstallPackageBundle   func(http.ResponseWriter, *http.Request)
		ListRevisions          func(http.ResponseWriter, *http.Request)
		Gates                  func(http.ResponseWriter, *http.Request)
		Changelog              func(http.ResponseWriter, *http.Request)
		EventLog               func(http.ResponseWriter, *http.Request)
		EventChain             func(http.ResponseWriter, *http.Request)
		EventLogCounts         func(http.ResponseWriter, *http.Request)
		McpSessions            func(http.ResponseWriter, *http.Request)
		McpSessionFacets       func(http.ResponseWriter, *http.Request)
		McpSession             func(http.ResponseWriter, *http.Request)
		Approvals              func(http.ResponseWriter, *http.Request)
		UpdateGates            func(http.ResponseWriter, *http.Request)
		RaiseGateRequest       func(http.ResponseWriter, *http.Request)
		SignGateRequest        func(http.ResponseWriter, *http.Request)
		SendBackGateRequest    func(http.ResponseWriter, *http.Request)
		GetDeploymentPlan      func(http.ResponseWriter, *http.Request)
		Publish                func(http.ResponseWriter, *http.Request)
	}
)

func NewProject(h ProjectAPI) *Project {
	return &Project{
		List: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectList()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.List(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Create: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectCreate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Create(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Read: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRead()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Read(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Update: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectUpdate()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Update(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Delete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectDelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Delete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Undelete: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectUndelete()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Undelete(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Archive: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectArchive()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Archive(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Unarchive: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectUnarchive()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Unarchive(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ListMembers: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectListMembers()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ListMembers(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AddMember: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectAddMember()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AddMember(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RemoveMember: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRemoveMember()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RemoveMember(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ListRoles: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectListRoles()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ListRoles(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		UpdateRole: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectUpdateRole()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.UpdateRole(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ResetRole: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectResetRole()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ResetRole(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ListConnections: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectListConnections()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ListConnections(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SetConnections: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSetConnections()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SetConnections(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ListAiProviders: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectListAiProviders()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ListAiProviders(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SetAiProviders: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSetAiProviders()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SetAiProviders(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		GetInfrastructure: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectGetInfrastructure()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.GetInfrastructure(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SetInfrastructure: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSetInfrastructure()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SetInfrastructure(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ListPrivacyNotices: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectListPrivacyNotices()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ListPrivacyNotices(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SetPrivacyNotice: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSetPrivacyNotice()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SetPrivacyNotice(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		PrivacyNotice: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectPrivacyNotice()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.PrivacyNotice(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SavePrivacyNoticeDraft: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSavePrivacyNoticeDraft()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SavePrivacyNoticeDraft(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		PublishPrivacyNotice: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectPublishPrivacyNotice()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.PublishPrivacyNotice(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		PrivacyNoticeSelf: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectPrivacyNoticeSelf()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.PrivacyNoticeSelf(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AcceptPrivacyNotice: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectAcceptPrivacyNotice()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AcceptPrivacyNotice(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ListEndUsers: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectListEndUsers()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ListEndUsers(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		AddEndUser: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectAddEndUser()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.AddEndUser(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RemoveEndUser: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRemoveEndUser()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RemoveEndUser(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		CreateEndUser: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectCreateEndUser()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.CreateEndUser(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Graph: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectGraph()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Graph(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		CreateRevision: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectCreateRevision()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.CreateRevision(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		DeleteVersion: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectDeleteVersion()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.DeleteVersion(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ExportPackage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectExportPackage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ExportPackage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ExportPackageBundle: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectExportPackageBundle()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ExportPackageBundle(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		CheckPackage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectCheckPackage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.CheckPackage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		InstallPackage: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectInstallPackage()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.InstallPackage(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		CheckPackageBundle: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectCheckPackageBundle()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.CheckPackageBundle(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		InstallPackageBundle: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectInstallPackageBundle()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.InstallPackageBundle(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		ListRevisions: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectListRevisions()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.ListRevisions(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Gates: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectGates()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Gates(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Changelog: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectChangelog()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Changelog(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		EventLog: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectEventLog()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.EventLog(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		EventChain: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectEventChain()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.EventChain(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		EventLogCounts: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectEventLogCounts()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.EventLogCounts(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		McpSessions: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMcpSessions()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.McpSessions(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		McpSessionFacets: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMcpSessionFacets()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.McpSessionFacets(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		McpSession: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectMcpSession()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.McpSession(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Approvals: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectApprovals()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Approvals(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		UpdateGates: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectUpdateGates()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.UpdateGates(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		RaiseGateRequest: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectRaiseGateRequest()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.RaiseGateRequest(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SignGateRequest: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSignGateRequest()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SignGateRequest(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		SendBackGateRequest: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectSendBackGateRequest()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.SendBackGateRequest(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		GetDeploymentPlan: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectGetDeploymentPlan()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.GetDeploymentPlan(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
		Publish: func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()
			params := request.NewProjectPublish()
			if err := params.Fill(r); err != nil {
				api.Send(w, r, err)
				return
			}

			value, err := h.Publish(r.Context(), params)
			if err != nil {
				api.Send(w, r, err)
				return
			}

			api.Send(w, r, value)
		},
	}
}

func (h Project) MountRoutes(r chi.Router, middlewares ...func(http.Handler) http.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(middlewares...)
		r.Get("/projects/", h.List)
		r.Post("/projects", h.Create)
		r.Get("/projects/{projectID}", h.Read)
		r.Put("/projects/{projectID}", h.Update)
		r.Delete("/projects/{projectID}", h.Delete)
		r.Post("/projects/{projectID}/undelete", h.Undelete)
		r.Post("/projects/{projectID}/archive", h.Archive)
		r.Post("/projects/{projectID}/unarchive", h.Unarchive)
		r.Get("/projects/{projectID}/members", h.ListMembers)
		r.Post("/projects/{projectID}/members", h.AddMember)
		r.Delete("/projects/{projectID}/members/{userID}", h.RemoveMember)
		r.Get("/projects/{projectID}/roles", h.ListRoles)
		r.Put("/projects/{projectID}/roles/{role}", h.UpdateRole)
		r.Delete("/projects/{projectID}/roles/{role}", h.ResetRole)
		r.Get("/projects/{projectID}/connections", h.ListConnections)
		r.Put("/projects/{projectID}/connections", h.SetConnections)
		r.Get("/projects/{projectID}/ai-providers", h.ListAiProviders)
		r.Put("/projects/{projectID}/ai-providers", h.SetAiProviders)
		r.Get("/projects/{projectID}/infrastructure", h.GetInfrastructure)
		r.Put("/projects/{projectID}/infrastructure", h.SetInfrastructure)
		r.Get("/projects/{projectID}/privacy-notices", h.ListPrivacyNotices)
		r.Put("/projects/{projectID}/privacy-notices/{userID}", h.SetPrivacyNotice)
		r.Get("/projects/{projectID}/privacy-notice", h.PrivacyNotice)
		r.Put("/projects/{projectID}/privacy-notice/draft", h.SavePrivacyNoticeDraft)
		r.Post("/projects/{projectID}/privacy-notice/publish", h.PublishPrivacyNotice)
		r.Get("/projects/{projectID}/privacy-notice/self", h.PrivacyNoticeSelf)
		r.Post("/projects/{projectID}/privacy-notice/self/accept", h.AcceptPrivacyNotice)
		r.Get("/projects/{projectID}/end-users", h.ListEndUsers)
		r.Put("/projects/{projectID}/end-users/{userID}", h.AddEndUser)
		r.Delete("/projects/{projectID}/end-users/{userID}", h.RemoveEndUser)
		r.Post("/projects/{projectID}/end-users", h.CreateEndUser)
		r.Get("/projects/{projectID}/graph", h.Graph)
		r.Post("/projects/{projectID}/revision", h.CreateRevision)
		r.Delete("/projects/{projectID}/version", h.DeleteVersion)
		r.Get("/projects/{projectID}/package", h.ExportPackage)
		r.Get("/projects/{projectID}/package/bundle", h.ExportPackageBundle)
		r.Post("/projects/package/check", h.CheckPackage)
		r.Post("/projects/package/install", h.InstallPackage)
		r.Post("/projects/package/bundle/check", h.CheckPackageBundle)
		r.Post("/projects/package/bundle/install", h.InstallPackageBundle)
		r.Get("/projects/{projectID}/revisions", h.ListRevisions)
		r.Get("/projects/{projectID}/gates", h.Gates)
		r.Get("/projects/{projectID}/changelog", h.Changelog)
		r.Get("/projects/{projectID}/event-log", h.EventLog)
		r.Get("/projects/{projectID}/event-log/{actionID}/chain", h.EventChain)
		r.Get("/projects/{projectID}/event-log/counts", h.EventLogCounts)
		r.Get("/projects/{projectID}/mcp-sessions", h.McpSessions)
		r.Get("/projects/{projectID}/mcp-sessions/facets", h.McpSessionFacets)
		r.Get("/projects/{projectID}/mcp-sessions/{sessionID}", h.McpSession)
		r.Get("/projects/{projectID}/approvals", h.Approvals)
		r.Put("/projects/{projectID}/gates", h.UpdateGates)
		r.Post("/projects/{projectID}/gates/requests", h.RaiseGateRequest)
		r.Post("/projects/{projectID}/gates/requests/{requestID}/sign", h.SignGateRequest)
		r.Post("/projects/{projectID}/gates/requests/{requestID}/send-back", h.SendBackGateRequest)
		r.Get("/projects/{projectID}/publish", h.GetDeploymentPlan)
		r.Post("/projects/{projectID}/publish", h.Publish)
	})
}

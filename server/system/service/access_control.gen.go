package service

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/pkg/actionlog"
	internalAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/spf13/cast"
	"strings"
)

type (
	rbacService interface {
		Can(rbac.Session, string, rbac.Resource) bool
		Trace(rbac.Session, string, rbac.Resource) *rbac.Trace
		Grant(context.Context, ...*rbac.Rule) error
		FindRulesByRoleID(roleID uint64) (rr rbac.RuleSet)
	}

	accessControl struct {
		actionlog actionlog.Recorder

		store store.Storer
		rbac  rbacService
	}
)

func AccessControl(s store.Storer) *accessControl {
	return &accessControl{
		store:     s,
		rbac:      rbac.Global(),
		actionlog: DefaultActionlog,
	}
}

func (svc accessControl) can(ctx context.Context, op string, res rbac.Resource) bool {
	return svc.rbac.Can(rbac.ContextToSession(ctx), op, res)
}

// Effective returns a list of effective permissions for all given resource
//
// This function is auto-generated
func (svc accessControl) Effective(ctx context.Context, rr ...rbac.Resource) (ee rbac.EffectiveSet) {
	for _, res := range rr {
		r := res.RbacResource()
		for op := range rbacResourceOperations(r) {
			ee.Push(r, op, svc.can(ctx, op, res))
		}
	}

	return
}

// Evaluate returns a list of permissions evaluated for the given user/roles combo
//
// This function is auto-generated
func (svc accessControl) Trace(ctx context.Context, userID uint64, roles []uint64, rr ...string) (ee []*rbac.Trace, err error) {
	// Reusing the grant permission since this is who the feature is for
	if !svc.CanGrant(ctx) {
		// @todo should be altered to check grant permissions PER resource
		return nil, AccessControlErrNotAllowedToSetPermissions()
	}

	var (
		resource  rbac.Resource
		resources []rbac.Resource
		members   systemTypes.RoleMemberSet
	)
	if len(rr) > 0 {
		resources = make([]rbac.Resource, 0, len(rr))
		for _, r := range rr {
			if err = rbacResourceValidator(r); err != nil {
				return nil, fmt.Errorf("can not use resource %q: %w", r, err)
			}

			resource, err = svc.resourceLoader(ctx, r)
			if err != nil {
				return
			}

			resources = append(resources, resource)
		}
	} else {
		resources = svc.Resources()
	}

	// User ID specified, load its roles
	if userID != 0 {
		if len(roles) > 0 {
			// should be prevented on the client
			return nil, fmt.Errorf("userID and roles are mutually exclusive")
		}

		members, _, err = store.SearchRoleMembers(ctx, svc.store, systemTypes.RoleMemberFilter{Resource: fmt.Sprintf("corteza::system:user/%d", userID)})
		if err != nil {
			return nil, err
		}

		for _, m := range members {
			roles = append(roles, m.RoleID)
		}

		for _, r := range internalAuth.AuthenticatedRoles() {
			roles = append(roles, r.ID)
		}
	}

	if len(roles) == 0 {
		// should be prevented on the client
		return nil, fmt.Errorf("no roles specified")
	}

	session := rbac.ParamsToSession(ctx, userID, roles...)
	for _, res := range resources {
		r := res.RbacResource()
		for op := range rbacResourceOperations(r) {
			ee = append(ee, svc.rbac.Trace(session, op, res))
		}
	}

	return
}

// Resources returns list of resources
//
// This function is auto-generated
func (svc accessControl) Resources() []rbac.Resource {
	return []rbac.Resource{
		rbac.NewResource(types.ApplicationRbacResource(0)),
		rbac.NewResource(types.ApigwRouteRbacResource(0)),
		rbac.NewResource(types.AuthClientRbacResource(0)),
		rbac.NewResource(types.DataPrivacyRequestRbacResource(0)),
		rbac.NewResource(types.QueueRbacResource(0)),
		rbac.NewResource(types.ReportRbacResource(0)),
		rbac.NewResource(types.RoleRbacResource(0)),
		rbac.NewResource(types.UserGroupRbacResource(0)),
		rbac.NewResource(types.TemplateRbacResource(0)),
		rbac.NewResource(types.UserRbacResource(0)),
		rbac.NewResource(types.DalConnectionRbacResource(0)),
		rbac.NewResource(types.ConnectionRbacResource(0)),
		rbac.NewResource(types.ConfiguredConnectionRbacResource(0)),
		rbac.NewResource(types.LlmProviderRbacResource(0)),
		rbac.NewResource(types.AgentRbacResource(0)),
		rbac.NewResource(types.AiConversationRbacResource(0)),
		rbac.NewResource(types.KnowledgeBaseRbacResource(0)),
		rbac.NewResource(types.ChatbotRbacResource(0)),
		rbac.NewResource(types.ChatbotSessionRbacResource(0)),
		rbac.NewResource(types.ChatbotSessionStepRbacResource(0)),
		rbac.NewResource(types.ChatbotSessionHandoffRbacResource(0)),
		rbac.NewResource(types.TenantRbacResource(0)),
		rbac.NewResource(types.ProjectRbacResource(0)),
		rbac.NewResource(types.ProjectAiSystemRbacResource(0)),
		rbac.NewResource(types.ProjectFriaScenarioRbacResource(0)),
		rbac.NewResource(types.ProjectPolicyRbacResource(0)),
		rbac.NewResource(types.ProjectSensitiveDataRbacResource(0)),
		rbac.NewResource(types.ProjectDpiaRbacResource(0)),
		rbac.NewResource(types.ProjectKnowledgeRegisterRbacResource(0)),
		rbac.NewResource(types.ProjectRuntimeEnforcementRbacResource(0)),
		rbac.NewResource(types.ProjectMonitoringRuleRbacResource(0)),
		rbac.NewResource(types.ProjectRiskFrameworkRbacResource(0)),
		rbac.NewResource(types.ProjectRequestRbacResource(0)),
		rbac.NewResource(types.ProjectIncidentRbacResource(0)),
		rbac.NewResource(types.ProjectFeatureRbacResource(0)),
		rbac.NewResource(types.ProjectPrivacyRbacResource(0)),
		rbac.NewResource(types.ProjectTaskRbacResource(0)),
		rbac.NewResource(types.ProjectReviewRbacResource(0)),
		rbac.NewResource(types.ProjectBacklogItemRbacResource(0)),
		rbac.NewResource(types.ComponentRbacResource()),
	}
}

// List returns list of operations on all resources
//
// This function is auto-generated
func (svc accessControl) List() (out []map[string]string) {
	def := []map[string]string{
		{
			"type": types.ApplicationResourceType,
			"any":  types.ApplicationRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ApplicationResourceType,
			"any":  types.ApplicationRbacResource(0),
			"op":   "access",
		},
		{
			"type": types.ApplicationResourceType,
			"any":  types.ApplicationRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ApplicationResourceType,
			"any":  types.ApplicationRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ApplicationResourceType,
			"any":  types.ApplicationRbacResource(0),
			"op":   "source.manage",
		},
		{
			"type": types.ApplicationResourceType,
			"any":  types.ApplicationRbacResource(0),
			"op":   "public.manage",
		},
		{
			"type": types.ApigwRouteResourceType,
			"any":  types.ApigwRouteRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ApigwRouteResourceType,
			"any":  types.ApigwRouteRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ApigwRouteResourceType,
			"any":  types.ApigwRouteRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.AuthClientResourceType,
			"any":  types.AuthClientRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.AuthClientResourceType,
			"any":  types.AuthClientRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.AuthClientResourceType,
			"any":  types.AuthClientRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.AuthClientResourceType,
			"any":  types.AuthClientRbacResource(0),
			"op":   "authorize",
		},
		{
			"type": types.DataPrivacyRequestResourceType,
			"any":  types.DataPrivacyRequestRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.DataPrivacyRequestResourceType,
			"any":  types.DataPrivacyRequestRbacResource(0),
			"op":   "approve",
		},
		{
			"type": types.QueueResourceType,
			"any":  types.QueueRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.QueueResourceType,
			"any":  types.QueueRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.QueueResourceType,
			"any":  types.QueueRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.QueueResourceType,
			"any":  types.QueueRbacResource(0),
			"op":   "queue.read",
		},
		{
			"type": types.QueueResourceType,
			"any":  types.QueueRbacResource(0),
			"op":   "queue.write",
		},
		{
			"type": types.ReportResourceType,
			"any":  types.ReportRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ReportResourceType,
			"any":  types.ReportRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ReportResourceType,
			"any":  types.ReportRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ReportResourceType,
			"any":  types.ReportRbacResource(0),
			"op":   "run",
		},
		{
			"type": types.RoleResourceType,
			"any":  types.RoleRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.RoleResourceType,
			"any":  types.RoleRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.RoleResourceType,
			"any":  types.RoleRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.RoleResourceType,
			"any":  types.RoleRbacResource(0),
			"op":   "members.manage",
		},
		{
			"type": types.UserGroupResourceType,
			"any":  types.UserGroupRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.UserGroupResourceType,
			"any":  types.UserGroupRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.UserGroupResourceType,
			"any":  types.UserGroupRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.UserGroupResourceType,
			"any":  types.UserGroupRbacResource(0),
			"op":   "members.manage",
		},
		{
			"type": types.TemplateResourceType,
			"any":  types.TemplateRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.TemplateResourceType,
			"any":  types.TemplateRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.TemplateResourceType,
			"any":  types.TemplateRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.TemplateResourceType,
			"any":  types.TemplateRbacResource(0),
			"op":   "render",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "suspend",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "unsuspend",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "email.unmask",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "name.unmask",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "impersonate",
		},
		{
			"type": types.UserResourceType,
			"any":  types.UserRbacResource(0),
			"op":   "credentials.manage",
		},
		{
			"type": types.DalConnectionResourceType,
			"any":  types.DalConnectionRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.DalConnectionResourceType,
			"any":  types.DalConnectionRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.DalConnectionResourceType,
			"any":  types.DalConnectionRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.DalConnectionResourceType,
			"any":  types.DalConnectionRbacResource(0),
			"op":   "dal-config.manage",
		},
		{
			"type": types.ConnectionResourceType,
			"any":  types.ConnectionRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ConnectionResourceType,
			"any":  types.ConnectionRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ConnectionResourceType,
			"any":  types.ConnectionRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ConnectionResourceType,
			"any":  types.ConnectionRbacResource(0),
			"op":   "install",
		},
		{
			"type": types.ConfiguredConnectionResourceType,
			"any":  types.ConfiguredConnectionRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ConfiguredConnectionResourceType,
			"any":  types.ConfiguredConnectionRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ConfiguredConnectionResourceType,
			"any":  types.ConfiguredConnectionRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.LlmProviderResourceType,
			"any":  types.LlmProviderRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.LlmProviderResourceType,
			"any":  types.LlmProviderRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.LlmProviderResourceType,
			"any":  types.LlmProviderRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.AgentResourceType,
			"any":  types.AgentRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.AgentResourceType,
			"any":  types.AgentRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.AgentResourceType,
			"any":  types.AgentRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.AiConversationResourceType,
			"any":  types.AiConversationRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.AiConversationResourceType,
			"any":  types.AiConversationRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.AiConversationResourceType,
			"any":  types.AiConversationRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.KnowledgeBaseResourceType,
			"any":  types.KnowledgeBaseRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.KnowledgeBaseResourceType,
			"any":  types.KnowledgeBaseRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.KnowledgeBaseResourceType,
			"any":  types.KnowledgeBaseRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ChatbotResourceType,
			"any":  types.ChatbotRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ChatbotResourceType,
			"any":  types.ChatbotRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ChatbotResourceType,
			"any":  types.ChatbotRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ChatbotResourceType,
			"any":  types.ChatbotRbacResource(0),
			"op":   "sessions.view",
		},
		{
			"type": types.ChatbotResourceType,
			"any":  types.ChatbotRbacResource(0),
			"op":   "sessions.manage",
		},
		{
			"type": types.ChatbotResourceType,
			"any":  types.ChatbotRbacResource(0),
			"op":   "sessions.handoff.manage",
		},
		{
			"type": types.ChatbotSessionResourceType,
			"any":  types.ChatbotSessionRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ChatbotSessionResourceType,
			"any":  types.ChatbotSessionRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ChatbotSessionResourceType,
			"any":  types.ChatbotSessionRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ChatbotSessionStepResourceType,
			"any":  types.ChatbotSessionStepRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ChatbotSessionStepResourceType,
			"any":  types.ChatbotSessionStepRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ChatbotSessionStepResourceType,
			"any":  types.ChatbotSessionStepRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ChatbotSessionHandoffResourceType,
			"any":  types.ChatbotSessionHandoffRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ChatbotSessionHandoffResourceType,
			"any":  types.ChatbotSessionHandoffRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ChatbotSessionHandoffResourceType,
			"any":  types.ChatbotSessionHandoffRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.TenantResourceType,
			"any":  types.TenantRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.TenantResourceType,
			"any":  types.TenantRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.TenantResourceType,
			"any":  types.TenantRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.TenantResourceType,
			"any":  types.TenantRbacResource(0),
			"op":   "suspend",
		},
		{
			"type": types.TenantResourceType,
			"any":  types.TenantRbacResource(0),
			"op":   "members.manage",
		},
		{
			"type": types.ProjectResourceType,
			"any":  types.ProjectRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectResourceType,
			"any":  types.ProjectRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectResourceType,
			"any":  types.ProjectRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectResourceType,
			"any":  types.ProjectRbacResource(0),
			"op":   "members.manage",
		},
		{
			"type": types.ProjectResourceType,
			"any":  types.ProjectRbacResource(0),
			"op":   "revise",
		},
		{
			"type": types.ProjectResourceType,
			"any":  types.ProjectRbacResource(0),
			"op":   "publish",
		},
		{
			"type": types.ProjectResourceType,
			"any":  types.ProjectRbacResource(0),
			"op":   "build",
		},
		{
			"type": types.ProjectAiSystemResourceType,
			"any":  types.ProjectAiSystemRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectAiSystemResourceType,
			"any":  types.ProjectAiSystemRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectAiSystemResourceType,
			"any":  types.ProjectAiSystemRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectAiSystemResourceType,
			"any":  types.ProjectAiSystemRbacResource(0),
			"op":   "resources.manage",
		},
		{
			"type": types.ProjectFriaScenarioResourceType,
			"any":  types.ProjectFriaScenarioRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectFriaScenarioResourceType,
			"any":  types.ProjectFriaScenarioRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectFriaScenarioResourceType,
			"any":  types.ProjectFriaScenarioRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectPolicyResourceType,
			"any":  types.ProjectPolicyRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectPolicyResourceType,
			"any":  types.ProjectPolicyRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectPolicyResourceType,
			"any":  types.ProjectPolicyRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectSensitiveDataResourceType,
			"any":  types.ProjectSensitiveDataRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectSensitiveDataResourceType,
			"any":  types.ProjectSensitiveDataRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectSensitiveDataResourceType,
			"any":  types.ProjectSensitiveDataRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectDpiaResourceType,
			"any":  types.ProjectDpiaRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectDpiaResourceType,
			"any":  types.ProjectDpiaRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectDpiaResourceType,
			"any":  types.ProjectDpiaRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectKnowledgeRegisterResourceType,
			"any":  types.ProjectKnowledgeRegisterRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectKnowledgeRegisterResourceType,
			"any":  types.ProjectKnowledgeRegisterRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectKnowledgeRegisterResourceType,
			"any":  types.ProjectKnowledgeRegisterRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectRuntimeEnforcementResourceType,
			"any":  types.ProjectRuntimeEnforcementRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectRuntimeEnforcementResourceType,
			"any":  types.ProjectRuntimeEnforcementRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectRuntimeEnforcementResourceType,
			"any":  types.ProjectRuntimeEnforcementRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectMonitoringRuleResourceType,
			"any":  types.ProjectMonitoringRuleRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectMonitoringRuleResourceType,
			"any":  types.ProjectMonitoringRuleRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectMonitoringRuleResourceType,
			"any":  types.ProjectMonitoringRuleRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectRiskFrameworkResourceType,
			"any":  types.ProjectRiskFrameworkRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectRiskFrameworkResourceType,
			"any":  types.ProjectRiskFrameworkRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectRiskFrameworkResourceType,
			"any":  types.ProjectRiskFrameworkRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectRequestResourceType,
			"any":  types.ProjectRequestRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectRequestResourceType,
			"any":  types.ProjectRequestRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectRequestResourceType,
			"any":  types.ProjectRequestRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectIncidentResourceType,
			"any":  types.ProjectIncidentRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectIncidentResourceType,
			"any":  types.ProjectIncidentRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectIncidentResourceType,
			"any":  types.ProjectIncidentRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectFeatureResourceType,
			"any":  types.ProjectFeatureRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectFeatureResourceType,
			"any":  types.ProjectFeatureRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectFeatureResourceType,
			"any":  types.ProjectFeatureRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectPrivacyResourceType,
			"any":  types.ProjectPrivacyRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectPrivacyResourceType,
			"any":  types.ProjectPrivacyRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectPrivacyResourceType,
			"any":  types.ProjectPrivacyRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectTaskResourceType,
			"any":  types.ProjectTaskRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectTaskResourceType,
			"any":  types.ProjectTaskRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectTaskResourceType,
			"any":  types.ProjectTaskRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectReviewResourceType,
			"any":  types.ProjectReviewRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectReviewResourceType,
			"any":  types.ProjectReviewRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectReviewResourceType,
			"any":  types.ProjectReviewRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ProjectBacklogItemResourceType,
			"any":  types.ProjectBacklogItemRbacResource(0),
			"op":   "read",
		},
		{
			"type": types.ProjectBacklogItemResourceType,
			"any":  types.ProjectBacklogItemRbacResource(0),
			"op":   "update",
		},
		{
			"type": types.ProjectBacklogItemResourceType,
			"any":  types.ProjectBacklogItemRbacResource(0),
			"op":   "delete",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "grant",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "action-log.read",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "settings.read",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "settings.manage",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "auth-client.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "auth-clients.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "role.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "roles.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "user-group.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "user-groups.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "user.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "users.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "dal-connection.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "dal-connections.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "dal-sensitivity-level.manage",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "labels.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "corredor-scripts.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "application.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "applications.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "application.flag.self",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "application.flag.global",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "template.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "templates.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "report.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "reports.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "reminder.assign",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "queue.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "queues.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "apigw-route.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "apigw-routes.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "resource-translations.manage",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "dal-schema-alterations.manage",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "connection.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "connections.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "configured-connection.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "configured-connections.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "data-privacy-request.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "data-privacy-requests.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "notification.assign",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "llm-provider.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "llm-providers.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "agent.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "agents.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-request.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-requests.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-incident.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-incidents.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-feature.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-features.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-privacy.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-privacys.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-task.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-tasks.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-review.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-reviews.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-backlog-item.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-backlog-items.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "ai-conversation.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "ai-conversations.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "knowledge-base.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "knowledge-bases.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbot.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbots.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbot-session.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbot-sessions.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbot-session-step.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbot-session-steps.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbot-session-handoff.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "chatbot-session-handoffs.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "tenant.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "tenants.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "projects.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-ai-system.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-ai-systems.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-fria-scenario.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-fria-scenarios.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-policy.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-policys.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-sensitive-data.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-sensitive-datas.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-dpia.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-dpias.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-knowledge-register.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-knowledge-registers.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-runtime-enforcement.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-runtime-enforcements.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-monitoring-rule.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-monitoring-rules.search",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-risk-framework.create",
		},
		{
			"type": types.ComponentResourceType,
			"any":  types.ComponentRbacResource(),
			"op":   "project-risk-frameworks.search",
		},
	}

	func(svc interface{}) {
		if svc, is := svc.(interface{}).(interface{ list() []map[string]string }); is {
			def = append(def, svc.list()...)
		}
	}(svc)

	return def
}

// Grant applies one or more RBAC rules
//
// This function is auto-generated
func (svc accessControl) Grant(ctx context.Context, rr ...*rbac.Rule) error {
	if !svc.CanGrant(ctx) {
		// @todo should be altered to check grant permissions PER resource
		return AccessControlErrNotAllowedToSetPermissions()
	}

	for _, r := range rr {
		err := rbacResourceValidator(r.Resource, r.Operation)
		if err != nil {
			return err
		}
	}

	// What the role's owner allows: a project role's rules are locked with
	// its version and stay inside its project.
	if err := rbac.EnforceRuleGuard(ctx, rr...); err != nil {
		return err
	}

	// The ceiling: a permission is passed on, never invented. Enforced here
	// rather than at each entry point so REST, the MCP tools and anything else
	// that writes rules carry the same one.
	if err := rbac.EnforceGrantCeiling(ctx, rr...); err != nil {
		return err
	}

	if err := svc.rbac.Grant(ctx, rr...); err != nil {
		return AccessControlErrGeneric().Wrap(err)
	}

	svc.logGrants(ctx, rr)

	return nil
}

// This function is auto-generated
func (svc accessControl) logGrants(ctx context.Context, rr []*rbac.Rule) {
	if svc.actionlog == nil {
		return
	}

	for _, r := range rr {
		g := AccessControlActionGrant(&accessControlActionProps{rule: r})
		g.log = r.String()
		g.resource = r.Resource

		svc.actionlog.Record(ctx, g.ToAction())
	}
}

// FindRules find all rules based on filters
//
// This function is auto-generated
func (svc accessControl) FindRules(ctx context.Context, roleID uint64, rr ...string) (out rbac.RuleSet, err error) {
	if !svc.CanGrant(ctx) {
		return nil, AccessControlErrNotAllowedToSetPermissions()
	}

	out, err = svc.FindRulesByRoleID(ctx, roleID)
	if err != nil {
		return
	}

	var resources []rbac.Resource
	if len(rr) > 0 {
		resources = make([]rbac.Resource, 0, len(rr))
		for _, r := range rr {
			if err = rbacResourceValidator(r); err != nil {
				return nil, fmt.Errorf("can not use resource %q: %w", r, err)
			}

			resources = append(resources, rbac.NewResource(r))
		}
	} else {
		resources = svc.Resources()
	}

	return out.FilterResource(resources...), nil
}

// FindRulesByRoleID find all rules for a specific role
//
// This function is auto-generated
func (svc accessControl) FindRulesByRoleID(ctx context.Context, roleID uint64) (rbac.RuleSet, error) {
	if !svc.CanGrant(ctx) {
		return nil, AccessControlErrNotAllowedToSetPermissions()
	}

	return svc.rbac.FindRulesByRoleID(roleID), nil
}

// CanReadApplication checks if current user can read application
//
// This function is auto-generated
func (svc accessControl) CanReadApplication(ctx context.Context, r *types.Application) bool {
	return svc.can(ctx, "read", r)
}

// CanAccessApplication checks if current user can access application
//
// This function is auto-generated
func (svc accessControl) CanAccessApplication(ctx context.Context, r *types.Application) bool {
	return svc.can(ctx, "access", r)
}

// CanUpdateApplication checks if current user can update application
//
// This function is auto-generated
func (svc accessControl) CanUpdateApplication(ctx context.Context, r *types.Application) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteApplication checks if current user can delete application
//
// This function is auto-generated
func (svc accessControl) CanDeleteApplication(ctx context.Context, r *types.Application) bool {
	return svc.can(ctx, "delete", r)
}

// CanManageSourceOnApplication checks if current user can replace the html source of a custom application
//
// This function is auto-generated
func (svc accessControl) CanManageSourceOnApplication(ctx context.Context, r *types.Application) bool {
	return svc.can(ctx, "source.manage", r)
}

// CanManagePublicOnApplication checks if current user can open a custom application to anyone with its link, and choose who it runs as
//
// This function is auto-generated
func (svc accessControl) CanManagePublicOnApplication(ctx context.Context, r *types.Application) bool {
	return svc.can(ctx, "public.manage", r)
}

// CanReadApigwRoute checks if current user can read api gateway route
//
// This function is auto-generated
func (svc accessControl) CanReadApigwRoute(ctx context.Context, r *types.ApigwRoute) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateApigwRoute checks if current user can update api gateway route
//
// This function is auto-generated
func (svc accessControl) CanUpdateApigwRoute(ctx context.Context, r *types.ApigwRoute) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteApigwRoute checks if current user can delete api gateway route
//
// This function is auto-generated
func (svc accessControl) CanDeleteApigwRoute(ctx context.Context, r *types.ApigwRoute) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadAuthClient checks if current user can read authorization client
//
// This function is auto-generated
func (svc accessControl) CanReadAuthClient(ctx context.Context, r *types.AuthClient) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateAuthClient checks if current user can update authorization client
//
// This function is auto-generated
func (svc accessControl) CanUpdateAuthClient(ctx context.Context, r *types.AuthClient) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteAuthClient checks if current user can delete authorization client
//
// This function is auto-generated
func (svc accessControl) CanDeleteAuthClient(ctx context.Context, r *types.AuthClient) bool {
	return svc.can(ctx, "delete", r)
}

// CanAuthorizeAuthClient checks if current user can authorize authorization client
//
// This function is auto-generated
func (svc accessControl) CanAuthorizeAuthClient(ctx context.Context, r *types.AuthClient) bool {
	return svc.can(ctx, "authorize", r)
}

// CanReadDataPrivacyRequest checks if current user can read data privacy request
//
// This function is auto-generated
func (svc accessControl) CanReadDataPrivacyRequest(ctx context.Context, r *types.DataPrivacyRequest) bool {
	return svc.can(ctx, "read", r)
}

// CanApproveDataPrivacyRequest checks if current user can approve/reject data privacy request
//
// This function is auto-generated
func (svc accessControl) CanApproveDataPrivacyRequest(ctx context.Context, r *types.DataPrivacyRequest) bool {
	return svc.can(ctx, "approve", r)
}

// CanReadQueue checks if current user can read queue
//
// This function is auto-generated
func (svc accessControl) CanReadQueue(ctx context.Context, r *types.Queue) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateQueue checks if current user can update queue
//
// This function is auto-generated
func (svc accessControl) CanUpdateQueue(ctx context.Context, r *types.Queue) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteQueue checks if current user can delete queue
//
// This function is auto-generated
func (svc accessControl) CanDeleteQueue(ctx context.Context, r *types.Queue) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadQueueOnQueue checks if current user can read from queue
//
// This function is auto-generated
func (svc accessControl) CanReadQueueOnQueue(ctx context.Context, r *types.Queue) bool {
	return svc.can(ctx, "queue.read", r)
}

// CanWriteQueueOnQueue checks if current user can write to queue
//
// This function is auto-generated
func (svc accessControl) CanWriteQueueOnQueue(ctx context.Context, r *types.Queue) bool {
	return svc.can(ctx, "queue.write", r)
}

// CanReadReport checks if current user can read report
//
// This function is auto-generated
func (svc accessControl) CanReadReport(ctx context.Context, r *types.Report) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateReport checks if current user can update report
//
// This function is auto-generated
func (svc accessControl) CanUpdateReport(ctx context.Context, r *types.Report) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteReport checks if current user can delete report
//
// This function is auto-generated
func (svc accessControl) CanDeleteReport(ctx context.Context, r *types.Report) bool {
	return svc.can(ctx, "delete", r)
}

// CanRunReport checks if current user can run report
//
// This function is auto-generated
func (svc accessControl) CanRunReport(ctx context.Context, r *types.Report) bool {
	return svc.can(ctx, "run", r)
}

// CanReadRole checks if current user can read role
//
// This function is auto-generated
func (svc accessControl) CanReadRole(ctx context.Context, r *types.Role) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateRole checks if current user can update role
//
// This function is auto-generated
func (svc accessControl) CanUpdateRole(ctx context.Context, r *types.Role) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteRole checks if current user can delete role
//
// This function is auto-generated
func (svc accessControl) CanDeleteRole(ctx context.Context, r *types.Role) bool {
	return svc.can(ctx, "delete", r)
}

// CanManageMembersOnRole checks if current user can manage members
//
// This function is auto-generated
func (svc accessControl) CanManageMembersOnRole(ctx context.Context, r *types.Role) bool {
	return svc.can(ctx, "members.manage", r)
}

// CanReadUserGroup checks if current user can read user group
//
// This function is auto-generated
func (svc accessControl) CanReadUserGroup(ctx context.Context, r *types.UserGroup) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateUserGroup checks if current user can update user group
//
// This function is auto-generated
func (svc accessControl) CanUpdateUserGroup(ctx context.Context, r *types.UserGroup) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteUserGroup checks if current user can delete user group
//
// This function is auto-generated
func (svc accessControl) CanDeleteUserGroup(ctx context.Context, r *types.UserGroup) bool {
	return svc.can(ctx, "delete", r)
}

// CanManageMembersOnUserGroup checks if current user can manage members
//
// This function is auto-generated
func (svc accessControl) CanManageMembersOnUserGroup(ctx context.Context, r *types.UserGroup) bool {
	return svc.can(ctx, "members.manage", r)
}

// CanReadTemplate checks if current user can read template
//
// This function is auto-generated
func (svc accessControl) CanReadTemplate(ctx context.Context, r *types.Template) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateTemplate checks if current user can update template
//
// This function is auto-generated
func (svc accessControl) CanUpdateTemplate(ctx context.Context, r *types.Template) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteTemplate checks if current user can delete template
//
// This function is auto-generated
func (svc accessControl) CanDeleteTemplate(ctx context.Context, r *types.Template) bool {
	return svc.can(ctx, "delete", r)
}

// CanRenderTemplate checks if current user can render template
//
// This function is auto-generated
func (svc accessControl) CanRenderTemplate(ctx context.Context, r *types.Template) bool {
	return svc.can(ctx, "render", r)
}

// CanReadUser checks if current user can read user
//
// This function is auto-generated
func (svc accessControl) CanReadUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateUser checks if current user can update user
//
// This function is auto-generated
func (svc accessControl) CanUpdateUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteUser checks if current user can delete user
//
// This function is auto-generated
func (svc accessControl) CanDeleteUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "delete", r)
}

// CanSuspendUser checks if current user can suspend user
//
// This function is auto-generated
func (svc accessControl) CanSuspendUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "suspend", r)
}

// CanUnsuspendUser checks if current user can unsuspend user
//
// This function is auto-generated
func (svc accessControl) CanUnsuspendUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "unsuspend", r)
}

// CanUnmaskEmailOnUser checks if current user can unmask email
//
// This function is auto-generated
func (svc accessControl) CanUnmaskEmailOnUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "email.unmask", r)
}

// CanUnmaskNameOnUser checks if current user can unmask name
//
// This function is auto-generated
func (svc accessControl) CanUnmaskNameOnUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "name.unmask", r)
}

// CanImpersonateUser checks if current user can impersonate user
//
// This function is auto-generated
func (svc accessControl) CanImpersonateUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "impersonate", r)
}

// CanManageCredentialsOnUser checks if current user can manage user's credentials
//
// This function is auto-generated
func (svc accessControl) CanManageCredentialsOnUser(ctx context.Context, r *types.User) bool {
	return svc.can(ctx, "credentials.manage", r)
}

// CanReadDalConnection checks if current user can read connection
//
// This function is auto-generated
func (svc accessControl) CanReadDalConnection(ctx context.Context, r *types.DalConnection) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateDalConnection checks if current user can update connection
//
// This function is auto-generated
func (svc accessControl) CanUpdateDalConnection(ctx context.Context, r *types.DalConnection) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteDalConnection checks if current user can delete connection
//
// This function is auto-generated
func (svc accessControl) CanDeleteDalConnection(ctx context.Context, r *types.DalConnection) bool {
	return svc.can(ctx, "delete", r)
}

// CanManageDalConfigOnDalConnection checks if current user can manage dal configuration
//
// This function is auto-generated
func (svc accessControl) CanManageDalConfigOnDalConnection(ctx context.Context, r *types.DalConnection) bool {
	return svc.can(ctx, "dal-config.manage", r)
}

// CanReadConnection checks if current user can read connection
//
// This function is auto-generated
func (svc accessControl) CanReadConnection(ctx context.Context, r *types.Connection) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateConnection checks if current user can update connection
//
// This function is auto-generated
func (svc accessControl) CanUpdateConnection(ctx context.Context, r *types.Connection) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteConnection checks if current user can delete connection
//
// This function is auto-generated
func (svc accessControl) CanDeleteConnection(ctx context.Context, r *types.Connection) bool {
	return svc.can(ctx, "delete", r)
}

// CanInstallConnection checks if current user can install connection
//
// This function is auto-generated
func (svc accessControl) CanInstallConnection(ctx context.Context, r *types.Connection) bool {
	return svc.can(ctx, "install", r)
}

// CanReadConfiguredConnection checks if current user can read connection
//
// This function is auto-generated
func (svc accessControl) CanReadConfiguredConnection(ctx context.Context, r *types.ConfiguredConnection) bool {
	return svc.can(ctx, "read", r)
}

// CanDeleteConfiguredConnection checks if current user can delete connection
//
// This function is auto-generated
func (svc accessControl) CanDeleteConfiguredConnection(ctx context.Context, r *types.ConfiguredConnection) bool {
	return svc.can(ctx, "delete", r)
}

// CanUpdateConfiguredConnection checks if current user can update connection
//
// This function is auto-generated
func (svc accessControl) CanUpdateConfiguredConnection(ctx context.Context, r *types.ConfiguredConnection) bool {
	return svc.can(ctx, "update", r)
}

// CanReadLlmProvider checks if current user can read llm provider
//
// This function is auto-generated
func (svc accessControl) CanReadLlmProvider(ctx context.Context, r *types.LlmProvider) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateLlmProvider checks if current user can update llm provider
//
// This function is auto-generated
func (svc accessControl) CanUpdateLlmProvider(ctx context.Context, r *types.LlmProvider) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteLlmProvider checks if current user can delete llm provider
//
// This function is auto-generated
func (svc accessControl) CanDeleteLlmProvider(ctx context.Context, r *types.LlmProvider) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadAgent checks if current user can read agent
//
// This function is auto-generated
func (svc accessControl) CanReadAgent(ctx context.Context, r *types.Agent) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateAgent checks if current user can update agent
//
// This function is auto-generated
func (svc accessControl) CanUpdateAgent(ctx context.Context, r *types.Agent) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteAgent checks if current user can delete agent
//
// This function is auto-generated
func (svc accessControl) CanDeleteAgent(ctx context.Context, r *types.Agent) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadAiConversation checks if current user can read ai conversation
//
// This function is auto-generated
func (svc accessControl) CanReadAiConversation(ctx context.Context, r *types.AiConversation) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateAiConversation checks if current user can update ai conversation
//
// This function is auto-generated
func (svc accessControl) CanUpdateAiConversation(ctx context.Context, r *types.AiConversation) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteAiConversation checks if current user can delete ai conversation
//
// This function is auto-generated
func (svc accessControl) CanDeleteAiConversation(ctx context.Context, r *types.AiConversation) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadKnowledgeBase checks if current user can read knowledge base
//
// This function is auto-generated
func (svc accessControl) CanReadKnowledgeBase(ctx context.Context, r *types.KnowledgeBase) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateKnowledgeBase checks if current user can update knowledge base
//
// This function is auto-generated
func (svc accessControl) CanUpdateKnowledgeBase(ctx context.Context, r *types.KnowledgeBase) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteKnowledgeBase checks if current user can delete knowledge base
//
// This function is auto-generated
func (svc accessControl) CanDeleteKnowledgeBase(ctx context.Context, r *types.KnowledgeBase) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadChatbot checks if current user can read chatbot
//
// This function is auto-generated
func (svc accessControl) CanReadChatbot(ctx context.Context, r *types.Chatbot) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateChatbot checks if current user can update chatbot
//
// This function is auto-generated
func (svc accessControl) CanUpdateChatbot(ctx context.Context, r *types.Chatbot) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteChatbot checks if current user can delete chatbot
//
// This function is auto-generated
func (svc accessControl) CanDeleteChatbot(ctx context.Context, r *types.Chatbot) bool {
	return svc.can(ctx, "delete", r)
}

// CanViewSessionsOnChatbot checks if current user can view chatbot sessions
//
// This function is auto-generated
func (svc accessControl) CanViewSessionsOnChatbot(ctx context.Context, r *types.Chatbot) bool {
	return svc.can(ctx, "sessions.view", r)
}

// CanManageSessionsOnChatbot checks if current user can manage chatbot sessions (advance, close)
//
// This function is auto-generated
func (svc accessControl) CanManageSessionsOnChatbot(ctx context.Context, r *types.Chatbot) bool {
	return svc.can(ctx, "sessions.manage", r)
}

// CanManageSessionsHandoffOnChatbot checks if current user can manage chatbot session handoffs
//
// This function is auto-generated
func (svc accessControl) CanManageSessionsHandoffOnChatbot(ctx context.Context, r *types.Chatbot) bool {
	return svc.can(ctx, "sessions.handoff.manage", r)
}

// CanReadChatbotSession checks if current user can read chatbot session
//
// This function is auto-generated
func (svc accessControl) CanReadChatbotSession(ctx context.Context, r *types.ChatbotSession) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateChatbotSession checks if current user can update chatbot session
//
// This function is auto-generated
func (svc accessControl) CanUpdateChatbotSession(ctx context.Context, r *types.ChatbotSession) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteChatbotSession checks if current user can delete chatbot session
//
// This function is auto-generated
func (svc accessControl) CanDeleteChatbotSession(ctx context.Context, r *types.ChatbotSession) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadChatbotSessionStep checks if current user can read chatbot session step
//
// This function is auto-generated
func (svc accessControl) CanReadChatbotSessionStep(ctx context.Context, r *types.ChatbotSessionStep) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateChatbotSessionStep checks if current user can update chatbot session step
//
// This function is auto-generated
func (svc accessControl) CanUpdateChatbotSessionStep(ctx context.Context, r *types.ChatbotSessionStep) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteChatbotSessionStep checks if current user can delete chatbot session step
//
// This function is auto-generated
func (svc accessControl) CanDeleteChatbotSessionStep(ctx context.Context, r *types.ChatbotSessionStep) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadChatbotSessionHandoff checks if current user can read chatbot session handoff
//
// This function is auto-generated
func (svc accessControl) CanReadChatbotSessionHandoff(ctx context.Context, r *types.ChatbotSessionHandoff) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateChatbotSessionHandoff checks if current user can update chatbot session handoff
//
// This function is auto-generated
func (svc accessControl) CanUpdateChatbotSessionHandoff(ctx context.Context, r *types.ChatbotSessionHandoff) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteChatbotSessionHandoff checks if current user can delete chatbot session handoff
//
// This function is auto-generated
func (svc accessControl) CanDeleteChatbotSessionHandoff(ctx context.Context, r *types.ChatbotSessionHandoff) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadTenant checks if current user can read tenant
//
// This function is auto-generated
func (svc accessControl) CanReadTenant(ctx context.Context, r *types.Tenant) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateTenant checks if current user can update tenant
//
// This function is auto-generated
func (svc accessControl) CanUpdateTenant(ctx context.Context, r *types.Tenant) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteTenant checks if current user can delete tenant
//
// This function is auto-generated
func (svc accessControl) CanDeleteTenant(ctx context.Context, r *types.Tenant) bool {
	return svc.can(ctx, "delete", r)
}

// CanSuspendTenant checks if current user can suspend tenant
//
// This function is auto-generated
func (svc accessControl) CanSuspendTenant(ctx context.Context, r *types.Tenant) bool {
	return svc.can(ctx, "suspend", r)
}

// CanManageMembersOnTenant checks if current user can manage tenant members
//
// This function is auto-generated
func (svc accessControl) CanManageMembersOnTenant(ctx context.Context, r *types.Tenant) bool {
	return svc.can(ctx, "members.manage", r)
}

// CanReadProject checks if current user can read project
//
// This function is auto-generated
func (svc accessControl) CanReadProject(ctx context.Context, r *types.Project) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProject checks if current user can update project
//
// This function is auto-generated
func (svc accessControl) CanUpdateProject(ctx context.Context, r *types.Project) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProject checks if current user can delete project
//
// This function is auto-generated
func (svc accessControl) CanDeleteProject(ctx context.Context, r *types.Project) bool {
	return svc.can(ctx, "delete", r)
}

// CanManageMembersOnProject checks if current user can manage project members
//
// This function is auto-generated
func (svc accessControl) CanManageMembersOnProject(ctx context.Context, r *types.Project) bool {
	return svc.can(ctx, "members.manage", r)
}

// CanReviseProject checks if current user can create a revision of a project
//
// This function is auto-generated
func (svc accessControl) CanReviseProject(ctx context.Context, r *types.Project) bool {
	return svc.can(ctx, "revise", r)
}

// CanPublishProject checks if current user can publish a project revision
//
// This function is auto-generated
func (svc accessControl) CanPublishProject(ctx context.Context, r *types.Project) bool {
	return svc.can(ctx, "publish", r)
}

// CanBuildProject checks if current user can build in a project draft
//
// This function is auto-generated
func (svc accessControl) CanBuildProject(ctx context.Context, r *types.Project) bool {
	return svc.can(ctx, "build", r)
}

// CanReadProjectAiSystem checks if current user can read ai system
//
// This function is auto-generated
func (svc accessControl) CanReadProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectAiSystem checks if current user can update ai system
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectAiSystem checks if current user can delete ai system
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool {
	return svc.can(ctx, "delete", r)
}

// CanManageResourcesOnProjectAiSystem checks if current user can manage ai system resources
//
// This function is auto-generated
func (svc accessControl) CanManageResourcesOnProjectAiSystem(ctx context.Context, r *types.ProjectAiSystem) bool {
	return svc.can(ctx, "resources.manage", r)
}

// CanReadProjectFriaScenario checks if current user can read fria risk scenario
//
// This function is auto-generated
func (svc accessControl) CanReadProjectFriaScenario(ctx context.Context, r *types.ProjectFriaScenario) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectFriaScenario checks if current user can update fria risk scenario
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectFriaScenario(ctx context.Context, r *types.ProjectFriaScenario) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectFriaScenario checks if current user can delete fria risk scenario
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectFriaScenario(ctx context.Context, r *types.ProjectFriaScenario) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectPolicy checks if current user can read policy
//
// This function is auto-generated
func (svc accessControl) CanReadProjectPolicy(ctx context.Context, r *types.ProjectPolicy) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectPolicy checks if current user can update policy
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectPolicy(ctx context.Context, r *types.ProjectPolicy) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectPolicy checks if current user can delete policy
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectPolicy(ctx context.Context, r *types.ProjectPolicy) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectSensitiveData checks if current user can read sensitive data register entry
//
// This function is auto-generated
func (svc accessControl) CanReadProjectSensitiveData(ctx context.Context, r *types.ProjectSensitiveData) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectSensitiveData checks if current user can update sensitive data register entry
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectSensitiveData(ctx context.Context, r *types.ProjectSensitiveData) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectSensitiveData checks if current user can delete sensitive data register entry
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectSensitiveData(ctx context.Context, r *types.ProjectSensitiveData) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectDpia checks if current user can read dpia process
//
// This function is auto-generated
func (svc accessControl) CanReadProjectDpia(ctx context.Context, r *types.ProjectDpia) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectDpia checks if current user can update dpia process
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectDpia(ctx context.Context, r *types.ProjectDpia) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectDpia checks if current user can delete dpia process
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectDpia(ctx context.Context, r *types.ProjectDpia) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectKnowledgeRegister checks if current user can read knowledge register entry
//
// This function is auto-generated
func (svc accessControl) CanReadProjectKnowledgeRegister(ctx context.Context, r *types.ProjectKnowledgeRegister) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectKnowledgeRegister checks if current user can update knowledge register entry
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectKnowledgeRegister(ctx context.Context, r *types.ProjectKnowledgeRegister) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectKnowledgeRegister checks if current user can delete knowledge register entry
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectKnowledgeRegister(ctx context.Context, r *types.ProjectKnowledgeRegister) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectRuntimeEnforcement checks if current user can read runtime enforcement
//
// This function is auto-generated
func (svc accessControl) CanReadProjectRuntimeEnforcement(ctx context.Context, r *types.ProjectRuntimeEnforcement) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectRuntimeEnforcement checks if current user can update runtime enforcement
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectRuntimeEnforcement(ctx context.Context, r *types.ProjectRuntimeEnforcement) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectRuntimeEnforcement checks if current user can delete runtime enforcement
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectRuntimeEnforcement(ctx context.Context, r *types.ProjectRuntimeEnforcement) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectMonitoringRule checks if current user can read monitoring rule
//
// This function is auto-generated
func (svc accessControl) CanReadProjectMonitoringRule(ctx context.Context, r *types.ProjectMonitoringRule) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectMonitoringRule checks if current user can update monitoring rule
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectMonitoringRule(ctx context.Context, r *types.ProjectMonitoringRule) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectMonitoringRule checks if current user can delete monitoring rule
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectMonitoringRule(ctx context.Context, r *types.ProjectMonitoringRule) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectRiskFramework checks if current user can read risk framework
//
// This function is auto-generated
func (svc accessControl) CanReadProjectRiskFramework(ctx context.Context, r *types.ProjectRiskFramework) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectRiskFramework checks if current user can update risk framework
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectRiskFramework(ctx context.Context, r *types.ProjectRiskFramework) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectRiskFramework checks if current user can delete risk framework
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectRiskFramework(ctx context.Context, r *types.ProjectRiskFramework) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectRequest checks if current user can read request
//
// This function is auto-generated
func (svc accessControl) CanReadProjectRequest(ctx context.Context, r *types.ProjectRequest) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectRequest checks if current user can update request
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectRequest(ctx context.Context, r *types.ProjectRequest) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectRequest checks if current user can delete request
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectRequest(ctx context.Context, r *types.ProjectRequest) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectIncident checks if current user can read project incident
//
// This function is auto-generated
func (svc accessControl) CanReadProjectIncident(ctx context.Context, r *types.ProjectIncident) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectIncident checks if current user can update project incident
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectIncident(ctx context.Context, r *types.ProjectIncident) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectIncident checks if current user can delete project incident
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectIncident(ctx context.Context, r *types.ProjectIncident) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectFeature checks if current user can read project feature
//
// This function is auto-generated
func (svc accessControl) CanReadProjectFeature(ctx context.Context, r *types.ProjectFeature) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectFeature checks if current user can update project feature
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectFeature(ctx context.Context, r *types.ProjectFeature) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectFeature checks if current user can delete project feature
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectFeature(ctx context.Context, r *types.ProjectFeature) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectPrivacy checks if current user can read project privacy
//
// This function is auto-generated
func (svc accessControl) CanReadProjectPrivacy(ctx context.Context, r *types.ProjectPrivacy) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectPrivacy checks if current user can update project privacy
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectPrivacy(ctx context.Context, r *types.ProjectPrivacy) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectPrivacy checks if current user can delete project privacy
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectPrivacy(ctx context.Context, r *types.ProjectPrivacy) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectTask checks if current user can read project task
//
// This function is auto-generated
func (svc accessControl) CanReadProjectTask(ctx context.Context, r *types.ProjectTask) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectTask checks if current user can update project task
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectTask(ctx context.Context, r *types.ProjectTask) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectTask checks if current user can delete project task
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectTask(ctx context.Context, r *types.ProjectTask) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectReview checks if current user can read project review
//
// This function is auto-generated
func (svc accessControl) CanReadProjectReview(ctx context.Context, r *types.ProjectReview) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectReview checks if current user can update project review
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectReview(ctx context.Context, r *types.ProjectReview) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectReview checks if current user can delete project review
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectReview(ctx context.Context, r *types.ProjectReview) bool {
	return svc.can(ctx, "delete", r)
}

// CanReadProjectBacklogItem checks if current user can read project backlog item
//
// This function is auto-generated
func (svc accessControl) CanReadProjectBacklogItem(ctx context.Context, r *types.ProjectBacklogItem) bool {
	return svc.can(ctx, "read", r)
}

// CanUpdateProjectBacklogItem checks if current user can update project backlog item
//
// This function is auto-generated
func (svc accessControl) CanUpdateProjectBacklogItem(ctx context.Context, r *types.ProjectBacklogItem) bool {
	return svc.can(ctx, "update", r)
}

// CanDeleteProjectBacklogItem checks if current user can delete project backlog item
//
// This function is auto-generated
func (svc accessControl) CanDeleteProjectBacklogItem(ctx context.Context, r *types.ProjectBacklogItem) bool {
	return svc.can(ctx, "delete", r)
}

// CanGrant checks if current user can manage system permissions
//
// This function is auto-generated
func (svc accessControl) CanGrant(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "grant", r)
}

// CanReadActionLog checks if current user can access to the event log
//
// This function is auto-generated
func (svc accessControl) CanReadActionLog(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "action-log.read", r)
}

// CanReadSettings checks if current user can read system settings
//
// This function is auto-generated
func (svc accessControl) CanReadSettings(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "settings.read", r)
}

// CanManageSettings checks if current user can manage system settings
//
// This function is auto-generated
func (svc accessControl) CanManageSettings(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "settings.manage", r)
}

// CanCreateAuthClient checks if current user can create auth clients
//
// This function is auto-generated
func (svc accessControl) CanCreateAuthClient(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "auth-client.create", r)
}

// CanSearchAuthClients checks if current user can list, search or filter auth clients
//
// This function is auto-generated
func (svc accessControl) CanSearchAuthClients(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "auth-clients.search", r)
}

// CanCreateRole checks if current user can create roles
//
// This function is auto-generated
func (svc accessControl) CanCreateRole(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "role.create", r)
}

// CanSearchRoles checks if current user can list, search or filter roles
//
// This function is auto-generated
func (svc accessControl) CanSearchRoles(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "roles.search", r)
}

// CanCreateUserGroup checks if current user can create user groups
//
// This function is auto-generated
func (svc accessControl) CanCreateUserGroup(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "user-group.create", r)
}

// CanSearchUserGroups checks if current user can list, search or filter user groups
//
// This function is auto-generated
func (svc accessControl) CanSearchUserGroups(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "user-groups.search", r)
}

// CanCreateUser checks if current user can create users
//
// This function is auto-generated
func (svc accessControl) CanCreateUser(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "user.create", r)
}

// CanSearchUsers checks if current user can list, search or filter users
//
// This function is auto-generated
func (svc accessControl) CanSearchUsers(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "users.search", r)
}

// CanCreateDalConnection checks if current user can create dal connections
//
// This function is auto-generated
func (svc accessControl) CanCreateDalConnection(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "dal-connection.create", r)
}

// CanSearchDalConnections checks if current user can list, search or filter dal connections
//
// This function is auto-generated
func (svc accessControl) CanSearchDalConnections(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "dal-connections.search", r)
}

// CanManageDalSensitivityLevel checks if current user can can manage dal sensitivity levels
//
// This function is auto-generated
func (svc accessControl) CanManageDalSensitivityLevel(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "dal-sensitivity-level.manage", r)
}

// CanSearchLabels checks if current user can list, search or filter labels
//
// This function is auto-generated
func (svc accessControl) CanSearchLabels(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "labels.search", r)
}

// CanSearchCorredorScripts checks if current user can list, search or filter corredor scripts
//
// This function is auto-generated
func (svc accessControl) CanSearchCorredorScripts(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "corredor-scripts.search", r)
}

// CanCreateApplication checks if current user can create applications
//
// This function is auto-generated
func (svc accessControl) CanCreateApplication(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "application.create", r)
}

// CanSearchApplications checks if current user can list, search or filter auth clients
//
// This function is auto-generated
func (svc accessControl) CanSearchApplications(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "applications.search", r)
}

// CanSelfApplicationFlag checks if current user can manage private flags for applications
//
// This function is auto-generated
func (svc accessControl) CanSelfApplicationFlag(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "application.flag.self", r)
}

// CanGlobalApplicationFlag checks if current user can manage global flags for applications
//
// This function is auto-generated
func (svc accessControl) CanGlobalApplicationFlag(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "application.flag.global", r)
}

// CanCreateTemplate checks if current user can create template
//
// This function is auto-generated
func (svc accessControl) CanCreateTemplate(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "template.create", r)
}

// CanSearchTemplates checks if current user can list, search or filter templates
//
// This function is auto-generated
func (svc accessControl) CanSearchTemplates(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "templates.search", r)
}

// CanCreateReport checks if current user can create report
//
// This function is auto-generated
func (svc accessControl) CanCreateReport(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "report.create", r)
}

// CanSearchReports checks if current user can list, search or filter reports
//
// This function is auto-generated
func (svc accessControl) CanSearchReports(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "reports.search", r)
}

// CanAssignReminder checks if current user can  assign reminders
//
// This function is auto-generated
func (svc accessControl) CanAssignReminder(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "reminder.assign", r)
}

// CanCreateQueue checks if current user can create messagebus queues
//
// This function is auto-generated
func (svc accessControl) CanCreateQueue(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "queue.create", r)
}

// CanSearchQueues checks if current user can list, search or filter messagebus queues
//
// This function is auto-generated
func (svc accessControl) CanSearchQueues(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "queues.search", r)
}

// CanCreateApigwRoute checks if current user can create api gateway route
//
// This function is auto-generated
func (svc accessControl) CanCreateApigwRoute(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "apigw-route.create", r)
}

// CanSearchApigwRoutes checks if current user can list search or filter api gateway routes
//
// This function is auto-generated
func (svc accessControl) CanSearchApigwRoutes(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "apigw-routes.search", r)
}

// CanManageResourceTranslations checks if current user can list, search, create, or update resource translations
//
// This function is auto-generated
func (svc accessControl) CanManageResourceTranslations(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "resource-translations.manage", r)
}

// CanManageDalSchemaAlterations checks if current user can list, search, apply, or dismiss dal alterations
//
// This function is auto-generated
func (svc accessControl) CanManageDalSchemaAlterations(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "dal-schema-alterations.manage", r)
}

// CanCreateConnection checks if current user can create connections
//
// This function is auto-generated
func (svc accessControl) CanCreateConnection(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "connection.create", r)
}

// CanSearchConnections checks if current user can list, search or filter connections
//
// This function is auto-generated
func (svc accessControl) CanSearchConnections(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "connections.search", r)
}

// CanCreateConfiguredConnection checks if current user can install connection connections
//
// This function is auto-generated
func (svc accessControl) CanCreateConfiguredConnection(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "configured-connection.create", r)
}

// CanSearchConfiguredConnections checks if current user can list, search or filter connection connections
//
// This function is auto-generated
func (svc accessControl) CanSearchConfiguredConnections(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "configured-connections.search", r)
}

// CanCreateDataPrivacyRequest checks if current user can create data privacy requests
//
// This function is auto-generated
func (svc accessControl) CanCreateDataPrivacyRequest(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "data-privacy-request.create", r)
}

// CanSearchDataPrivacyRequests checks if current user can list, search or filter data privacy requests
//
// This function is auto-generated
func (svc accessControl) CanSearchDataPrivacyRequests(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "data-privacy-requests.search", r)
}

// CanAssignNotification checks if current user can assign notifications to other users
//
// This function is auto-generated
func (svc accessControl) CanAssignNotification(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "notification.assign", r)
}

// CanCreateLlmProvider checks if current user can create llm providers
//
// This function is auto-generated
func (svc accessControl) CanCreateLlmProvider(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "llm-provider.create", r)
}

// CanSearchLlmProviders checks if current user can list, search or filter llm providers
//
// This function is auto-generated
func (svc accessControl) CanSearchLlmProviders(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "llm-providers.search", r)
}

// CanCreateAgent checks if current user can create agents
//
// This function is auto-generated
func (svc accessControl) CanCreateAgent(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "agent.create", r)
}

// CanSearchAgents checks if current user can list, search or filter agents
//
// This function is auto-generated
func (svc accessControl) CanSearchAgents(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "agents.search", r)
}

// CanCreateProjectRequest checks if current user can create manage requests
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectRequest(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-request.create", r)
}

// CanSearchProjectRequests checks if current user can list, search or filter manage requests
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectRequests(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-requests.search", r)
}

// CanCreateProjectIncident checks if current user can create project incidents
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectIncident(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-incident.create", r)
}

// CanSearchProjectIncidents checks if current user can list, search or filter project incidents
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectIncidents(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-incidents.search", r)
}

// CanCreateProjectFeature checks if current user can create project features
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectFeature(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-feature.create", r)
}

// CanSearchProjectFeatures checks if current user can list, search or filter project features
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectFeatures(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-features.search", r)
}

// CanCreateProjectPrivacy checks if current user can create project privacy items
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectPrivacy(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-privacy.create", r)
}

// CanSearchProjectPrivacys checks if current user can list, search or filter project privacy items
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectPrivacys(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-privacys.search", r)
}

// CanCreateProjectTask checks if current user can create project tasks
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectTask(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-task.create", r)
}

// CanSearchProjectTasks checks if current user can list, search or filter project tasks
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectTasks(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-tasks.search", r)
}

// CanCreateProjectReview checks if current user can create project reviews
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectReview(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-review.create", r)
}

// CanSearchProjectReviews checks if current user can list, search or filter project reviews
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectReviews(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-reviews.search", r)
}

// CanCreateProjectBacklogItem checks if current user can create project backlog items
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectBacklogItem(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-backlog-item.create", r)
}

// CanSearchProjectBacklogItems checks if current user can list, search or filter project backlog items
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectBacklogItems(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-backlog-items.search", r)
}

// CanCreateAiConversation checks if current user can create ai conversations
//
// This function is auto-generated
func (svc accessControl) CanCreateAiConversation(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "ai-conversation.create", r)
}

// CanSearchAiConversations checks if current user can list, search or filter ai conversations
//
// This function is auto-generated
func (svc accessControl) CanSearchAiConversations(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "ai-conversations.search", r)
}

// CanCreateKnowledgeBase checks if current user can create knowledge bases
//
// This function is auto-generated
func (svc accessControl) CanCreateKnowledgeBase(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "knowledge-base.create", r)
}

// CanSearchKnowledgeBases checks if current user can list, search or filter knowledge bases
//
// This function is auto-generated
func (svc accessControl) CanSearchKnowledgeBases(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "knowledge-bases.search", r)
}

// CanCreateChatbot checks if current user can create chatbots
//
// This function is auto-generated
func (svc accessControl) CanCreateChatbot(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbot.create", r)
}

// CanSearchChatbots checks if current user can list, search or filter chatbots
//
// This function is auto-generated
func (svc accessControl) CanSearchChatbots(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbots.search", r)
}

// CanCreateChatbotSession checks if current user can create chatbot sessions
//
// This function is auto-generated
func (svc accessControl) CanCreateChatbotSession(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbot-session.create", r)
}

// CanSearchChatbotSessions checks if current user can list, search or filter chatbot sessions
//
// This function is auto-generated
func (svc accessControl) CanSearchChatbotSessions(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbot-sessions.search", r)
}

// CanCreateChatbotSessionStep checks if current user can create chatbot session steps
//
// This function is auto-generated
func (svc accessControl) CanCreateChatbotSessionStep(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbot-session-step.create", r)
}

// CanSearchChatbotSessionSteps checks if current user can list, search or filter chatbot session steps
//
// This function is auto-generated
func (svc accessControl) CanSearchChatbotSessionSteps(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbot-session-steps.search", r)
}

// CanCreateChatbotSessionHandoff checks if current user can create chatbot session handoffs
//
// This function is auto-generated
func (svc accessControl) CanCreateChatbotSessionHandoff(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbot-session-handoff.create", r)
}

// CanSearchChatbotSessionHandoffs checks if current user can list, search or filter chatbot session handoffs
//
// This function is auto-generated
func (svc accessControl) CanSearchChatbotSessionHandoffs(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "chatbot-session-handoffs.search", r)
}

// CanCreateTenant checks if current user can create tenants
//
// This function is auto-generated
func (svc accessControl) CanCreateTenant(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "tenant.create", r)
}

// CanSearchTenants checks if current user can list, search or filter tenants
//
// This function is auto-generated
func (svc accessControl) CanSearchTenants(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "tenants.search", r)
}

// CanCreateProject checks if current user can create projects
//
// This function is auto-generated
func (svc accessControl) CanCreateProject(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project.create", r)
}

// CanSearchProjects checks if current user can list, search or filter projects
//
// This function is auto-generated
func (svc accessControl) CanSearchProjects(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "projects.search", r)
}

// CanCreateProjectAiSystem checks if current user can create ai systems
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectAiSystem(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-ai-system.create", r)
}

// CanSearchProjectAiSystems checks if current user can list, search or filter ai systems
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectAiSystems(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-ai-systems.search", r)
}

// CanCreateProjectFriaScenario checks if current user can create fria risk scenarios
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectFriaScenario(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-fria-scenario.create", r)
}

// CanSearchProjectFriaScenarios checks if current user can list, search or filter fria risk scenarios
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectFriaScenarios(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-fria-scenarios.search", r)
}

// CanCreateProjectPolicy checks if current user can create policies
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectPolicy(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-policy.create", r)
}

// CanSearchProjectPolicys checks if current user can list, search or filter policies
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectPolicys(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-policys.search", r)
}

// CanCreateProjectSensitiveData checks if current user can create sensitive data register entries
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectSensitiveData(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-sensitive-data.create", r)
}

// CanSearchProjectSensitiveDatas checks if current user can list, search or filter sensitive data register entries
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectSensitiveDatas(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-sensitive-datas.search", r)
}

// CanCreateProjectDpia checks if current user can create dpia processes
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectDpia(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-dpia.create", r)
}

// CanSearchProjectDpias checks if current user can list, search or filter dpia processes
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectDpias(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-dpias.search", r)
}

// CanCreateProjectKnowledgeRegister checks if current user can create knowledge register entries
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectKnowledgeRegister(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-knowledge-register.create", r)
}

// CanSearchProjectKnowledgeRegisters checks if current user can list, search or filter knowledge register entries
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectKnowledgeRegisters(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-knowledge-registers.search", r)
}

// CanCreateProjectRuntimeEnforcement checks if current user can create runtime enforcements
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectRuntimeEnforcement(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-runtime-enforcement.create", r)
}

// CanSearchProjectRuntimeEnforcements checks if current user can list, search or filter runtime enforcements
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectRuntimeEnforcements(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-runtime-enforcements.search", r)
}

// CanCreateProjectMonitoringRule checks if current user can create monitoring rules
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectMonitoringRule(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-monitoring-rule.create", r)
}

// CanSearchProjectMonitoringRules checks if current user can list, search or filter monitoring rules
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectMonitoringRules(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-monitoring-rules.search", r)
}

// CanCreateProjectRiskFramework checks if current user can create risk frameworks
//
// This function is auto-generated
func (svc accessControl) CanCreateProjectRiskFramework(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-risk-framework.create", r)
}

// CanSearchProjectRiskFrameworks checks if current user can list, search or filter risk frameworks
//
// This function is auto-generated
func (svc accessControl) CanSearchProjectRiskFrameworks(ctx context.Context) bool {
	r := &types.Component{}
	return svc.can(ctx, "project-risk-frameworks.search", r)
}

// rbacResourceValidator validates known component's resource by routing it to the appropriate validator
//
// This function is auto-generated
func rbacResourceValidator(r string, oo ...string) error {
	switch rbac.ResourceType(r) {
	case types.ApplicationResourceType:
		return rbacApplicationResourceValidator(r, oo...)
	case types.ApigwRouteResourceType:
		return rbacApigwRouteResourceValidator(r, oo...)
	case types.AuthClientResourceType:
		return rbacAuthClientResourceValidator(r, oo...)
	case types.DataPrivacyRequestResourceType:
		return rbacDataPrivacyRequestResourceValidator(r, oo...)
	case types.QueueResourceType:
		return rbacQueueResourceValidator(r, oo...)
	case types.ReportResourceType:
		return rbacReportResourceValidator(r, oo...)
	case types.RoleResourceType:
		return rbacRoleResourceValidator(r, oo...)
	case types.UserGroupResourceType:
		return rbacUserGroupResourceValidator(r, oo...)
	case types.TemplateResourceType:
		return rbacTemplateResourceValidator(r, oo...)
	case types.UserResourceType:
		return rbacUserResourceValidator(r, oo...)
	case types.DalConnectionResourceType:
		return rbacDalConnectionResourceValidator(r, oo...)
	case types.ConnectionResourceType:
		return rbacConnectionResourceValidator(r, oo...)
	case types.ConfiguredConnectionResourceType:
		return rbacConfiguredConnectionResourceValidator(r, oo...)
	case types.LlmProviderResourceType:
		return rbacLlmProviderResourceValidator(r, oo...)
	case types.AgentResourceType:
		return rbacAgentResourceValidator(r, oo...)
	case types.AiConversationResourceType:
		return rbacAiConversationResourceValidator(r, oo...)
	case types.KnowledgeBaseResourceType:
		return rbacKnowledgeBaseResourceValidator(r, oo...)
	case types.ChatbotResourceType:
		return rbacChatbotResourceValidator(r, oo...)
	case types.ChatbotSessionResourceType:
		return rbacChatbotSessionResourceValidator(r, oo...)
	case types.ChatbotSessionStepResourceType:
		return rbacChatbotSessionStepResourceValidator(r, oo...)
	case types.ChatbotSessionHandoffResourceType:
		return rbacChatbotSessionHandoffResourceValidator(r, oo...)
	case types.TenantResourceType:
		return rbacTenantResourceValidator(r, oo...)
	case types.ProjectResourceType:
		return rbacProjectResourceValidator(r, oo...)
	case types.ProjectAiSystemResourceType:
		return rbacProjectAiSystemResourceValidator(r, oo...)
	case types.ProjectFriaScenarioResourceType:
		return rbacProjectFriaScenarioResourceValidator(r, oo...)
	case types.ProjectPolicyResourceType:
		return rbacProjectPolicyResourceValidator(r, oo...)
	case types.ProjectSensitiveDataResourceType:
		return rbacProjectSensitiveDataResourceValidator(r, oo...)
	case types.ProjectDpiaResourceType:
		return rbacProjectDpiaResourceValidator(r, oo...)
	case types.ProjectKnowledgeRegisterResourceType:
		return rbacProjectKnowledgeRegisterResourceValidator(r, oo...)
	case types.ProjectRuntimeEnforcementResourceType:
		return rbacProjectRuntimeEnforcementResourceValidator(r, oo...)
	case types.ProjectMonitoringRuleResourceType:
		return rbacProjectMonitoringRuleResourceValidator(r, oo...)
	case types.ProjectRiskFrameworkResourceType:
		return rbacProjectRiskFrameworkResourceValidator(r, oo...)
	case types.ProjectRequestResourceType:
		return rbacProjectRequestResourceValidator(r, oo...)
	case types.ProjectIncidentResourceType:
		return rbacProjectIncidentResourceValidator(r, oo...)
	case types.ProjectFeatureResourceType:
		return rbacProjectFeatureResourceValidator(r, oo...)
	case types.ProjectPrivacyResourceType:
		return rbacProjectPrivacyResourceValidator(r, oo...)
	case types.ProjectTaskResourceType:
		return rbacProjectTaskResourceValidator(r, oo...)
	case types.ProjectReviewResourceType:
		return rbacProjectReviewResourceValidator(r, oo...)
	case types.ProjectBacklogItemResourceType:
		return rbacProjectBacklogItemResourceValidator(r, oo...)
	case types.ComponentResourceType:
		return rbacComponentResourceValidator(r, oo...)
	}

	return fmt.Errorf("unknown resource type %q", r)
}

// resourceLoader loads resource from store
//
// # Notes
// Function assumes existence of loader functions for all resource types
//
// This function is auto-generated
func (svc accessControl) resourceLoader(ctx context.Context, resource string) (rbac.Resource, error) {
	var (
		hasWildcard       = false
		resourceType, ids = rbac.ParseResourceID(resource)
	)

	for _, id := range ids {
		if id == 0 {
			hasWildcard = true
			break
		}
	}

	switch rbac.ResourceType(resourceType) {
	case types.ApplicationResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ApplicationRbacResource(ids[0])), nil
		}

		return loadApplication(ctx, svc.store, ids[0])
	case types.ApigwRouteResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ApigwRouteRbacResource(ids[0])), nil
		}

		return loadApigwRoute(ctx, svc.store, ids[0])
	case types.AuthClientResourceType:
		if hasWildcard {
			return rbac.NewResource(types.AuthClientRbacResource(ids[0])), nil
		}

		return loadAuthClient(ctx, svc.store, ids[0])
	case types.DataPrivacyRequestResourceType:
		if hasWildcard {
			return rbac.NewResource(types.DataPrivacyRequestRbacResource(ids[0])), nil
		}

		return loadDataPrivacyRequest(ctx, svc.store, ids[0])
	case types.QueueResourceType:
		if hasWildcard {
			return rbac.NewResource(types.QueueRbacResource(ids[0])), nil
		}

		return loadQueue(ctx, svc.store, ids[0])
	case types.ReportResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ReportRbacResource(ids[0])), nil
		}

		return loadReport(ctx, svc.store, ids[0])
	case types.RoleResourceType:
		if hasWildcard {
			return rbac.NewResource(types.RoleRbacResource(ids[0])), nil
		}

		return loadRole(ctx, svc.store, ids[0])
	case types.UserGroupResourceType:
		if hasWildcard {
			return rbac.NewResource(types.UserGroupRbacResource(ids[0])), nil
		}

		return loadUserGroup(ctx, svc.store, ids[0])
	case types.TemplateResourceType:
		if hasWildcard {
			return rbac.NewResource(types.TemplateRbacResource(ids[0])), nil
		}

		return loadTemplate(ctx, svc.store, ids[0])
	case types.UserResourceType:
		if hasWildcard {
			return rbac.NewResource(types.UserRbacResource(ids[0])), nil
		}

		return loadUser(ctx, svc.store, ids[0])
	case types.DalConnectionResourceType:
		if hasWildcard {
			return rbac.NewResource(types.DalConnectionRbacResource(ids[0])), nil
		}

		return loadDalConnection(ctx, svc.store, ids[0])
	case types.ConnectionResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ConnectionRbacResource(ids[0])), nil
		}

		return loadConnection(ctx, svc.store, ids[0])
	case types.ConfiguredConnectionResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ConfiguredConnectionRbacResource(ids[0])), nil
		}

		return loadConfiguredConnection(ctx, svc.store, ids[0])
	case types.LlmProviderResourceType:
		if hasWildcard {
			return rbac.NewResource(types.LlmProviderRbacResource(ids[0])), nil
		}

		return loadLlmProvider(ctx, svc.store, ids[0])
	case types.AgentResourceType:
		if hasWildcard {
			return rbac.NewResource(types.AgentRbacResource(ids[0])), nil
		}

		return loadAgent(ctx, svc.store, ids[0])
	case types.AiConversationResourceType:
		if hasWildcard {
			return rbac.NewResource(types.AiConversationRbacResource(ids[0])), nil
		}

		return loadAiConversation(ctx, svc.store, ids[0])
	case types.KnowledgeBaseResourceType:
		if hasWildcard {
			return rbac.NewResource(types.KnowledgeBaseRbacResource(ids[0])), nil
		}

		return loadKnowledgeBase(ctx, svc.store, ids[0])
	case types.ChatbotResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ChatbotRbacResource(ids[0])), nil
		}

		return loadChatbot(ctx, svc.store, ids[0])
	case types.ChatbotSessionResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ChatbotSessionRbacResource(ids[0])), nil
		}

		return loadChatbotSession(ctx, svc.store, ids[0])
	case types.ChatbotSessionStepResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ChatbotSessionStepRbacResource(ids[0])), nil
		}

		return loadChatbotSessionStep(ctx, svc.store, ids[0])
	case types.ChatbotSessionHandoffResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ChatbotSessionHandoffRbacResource(ids[0])), nil
		}

		return loadChatbotSessionHandoff(ctx, svc.store, ids[0])
	case types.TenantResourceType:
		if hasWildcard {
			return rbac.NewResource(types.TenantRbacResource(ids[0])), nil
		}

		return loadTenant(ctx, svc.store, ids[0])
	case types.ProjectResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectRbacResource(ids[0])), nil
		}

		return loadProject(ctx, svc.store, ids[0])
	case types.ProjectAiSystemResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectAiSystemRbacResource(ids[0])), nil
		}

		return loadProjectAiSystem(ctx, svc.store, ids[0])
	case types.ProjectFriaScenarioResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectFriaScenarioRbacResource(ids[0])), nil
		}

		return loadProjectFriaScenario(ctx, svc.store, ids[0])
	case types.ProjectPolicyResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectPolicyRbacResource(ids[0])), nil
		}

		return loadProjectPolicy(ctx, svc.store, ids[0])
	case types.ProjectSensitiveDataResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectSensitiveDataRbacResource(ids[0])), nil
		}

		return loadProjectSensitiveData(ctx, svc.store, ids[0])
	case types.ProjectDpiaResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectDpiaRbacResource(ids[0])), nil
		}

		return loadProjectDpia(ctx, svc.store, ids[0])
	case types.ProjectKnowledgeRegisterResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectKnowledgeRegisterRbacResource(ids[0])), nil
		}

		return loadProjectKnowledgeRegister(ctx, svc.store, ids[0])
	case types.ProjectRuntimeEnforcementResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectRuntimeEnforcementRbacResource(ids[0])), nil
		}

		return loadProjectRuntimeEnforcement(ctx, svc.store, ids[0])
	case types.ProjectMonitoringRuleResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectMonitoringRuleRbacResource(ids[0])), nil
		}

		return loadProjectMonitoringRule(ctx, svc.store, ids[0])
	case types.ProjectRiskFrameworkResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectRiskFrameworkRbacResource(ids[0])), nil
		}

		return loadProjectRiskFramework(ctx, svc.store, ids[0])
	case types.ProjectRequestResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectRequestRbacResource(ids[0])), nil
		}

		return loadProjectRequest(ctx, svc.store, ids[0])
	case types.ProjectIncidentResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectIncidentRbacResource(ids[0])), nil
		}

		return loadProjectIncident(ctx, svc.store, ids[0])
	case types.ProjectFeatureResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectFeatureRbacResource(ids[0])), nil
		}

		return loadProjectFeature(ctx, svc.store, ids[0])
	case types.ProjectPrivacyResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectPrivacyRbacResource(ids[0])), nil
		}

		return loadProjectPrivacy(ctx, svc.store, ids[0])
	case types.ProjectTaskResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectTaskRbacResource(ids[0])), nil
		}

		return loadProjectTask(ctx, svc.store, ids[0])
	case types.ProjectReviewResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectReviewRbacResource(ids[0])), nil
		}

		return loadProjectReview(ctx, svc.store, ids[0])
	case types.ProjectBacklogItemResourceType:
		if hasWildcard {
			return rbac.NewResource(types.ProjectBacklogItemRbacResource(ids[0])), nil
		}

		return loadProjectBacklogItem(ctx, svc.store, ids[0])
	case types.ComponentResourceType:
		return &types.Component{}, nil
	}

	_ = ids
	return nil, fmt.Errorf("unknown resource type %q", resourceType)
}

// rbacResourceOperations returns defined operations for a requested resource
//
// This function is auto-generated
func rbacResourceOperations(r string) map[string]bool {
	switch rbac.ResourceType(r) {
	case types.ApplicationResourceType:
		return map[string]bool{
			"read":          true,
			"access":        true,
			"update":        true,
			"delete":        true,
			"source.manage": true,
			"public.manage": true,
		}
	case types.ApigwRouteResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.AuthClientResourceType:
		return map[string]bool{
			"read":      true,
			"update":    true,
			"delete":    true,
			"authorize": true,
		}
	case types.DataPrivacyRequestResourceType:
		return map[string]bool{
			"read":    true,
			"approve": true,
		}
	case types.QueueResourceType:
		return map[string]bool{
			"read":        true,
			"update":      true,
			"delete":      true,
			"queue.read":  true,
			"queue.write": true,
		}
	case types.ReportResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
			"run":    true,
		}
	case types.RoleResourceType:
		return map[string]bool{
			"read":           true,
			"update":         true,
			"delete":         true,
			"members.manage": true,
		}
	case types.UserGroupResourceType:
		return map[string]bool{
			"read":           true,
			"update":         true,
			"delete":         true,
			"members.manage": true,
		}
	case types.TemplateResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
			"render": true,
		}
	case types.UserResourceType:
		return map[string]bool{
			"read":               true,
			"update":             true,
			"delete":             true,
			"suspend":            true,
			"unsuspend":          true,
			"email.unmask":       true,
			"name.unmask":        true,
			"impersonate":        true,
			"credentials.manage": true,
		}
	case types.DalConnectionResourceType:
		return map[string]bool{
			"read":              true,
			"update":            true,
			"delete":            true,
			"dal-config.manage": true,
		}
	case types.ConnectionResourceType:
		return map[string]bool{
			"read":    true,
			"update":  true,
			"delete":  true,
			"install": true,
		}
	case types.ConfiguredConnectionResourceType:
		return map[string]bool{
			"read":   true,
			"delete": true,
			"update": true,
		}
	case types.LlmProviderResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.AgentResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.AiConversationResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.KnowledgeBaseResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ChatbotResourceType:
		return map[string]bool{
			"read":                    true,
			"update":                  true,
			"delete":                  true,
			"sessions.view":           true,
			"sessions.manage":         true,
			"sessions.handoff.manage": true,
		}
	case types.ChatbotSessionResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ChatbotSessionStepResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ChatbotSessionHandoffResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.TenantResourceType:
		return map[string]bool{
			"read":           true,
			"update":         true,
			"delete":         true,
			"suspend":        true,
			"members.manage": true,
		}
	case types.ProjectResourceType:
		return map[string]bool{
			"read":           true,
			"update":         true,
			"delete":         true,
			"members.manage": true,
			"revise":         true,
			"publish":        true,
			"build":          true,
		}
	case types.ProjectAiSystemResourceType:
		return map[string]bool{
			"read":             true,
			"update":           true,
			"delete":           true,
			"resources.manage": true,
		}
	case types.ProjectFriaScenarioResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectPolicyResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectSensitiveDataResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectDpiaResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectKnowledgeRegisterResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectRuntimeEnforcementResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectMonitoringRuleResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectRiskFrameworkResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectRequestResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectIncidentResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectFeatureResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectPrivacyResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectTaskResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectReviewResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ProjectBacklogItemResourceType:
		return map[string]bool{
			"read":   true,
			"update": true,
			"delete": true,
		}
	case types.ComponentResourceType:
		return map[string]bool{
			"grant":                               true,
			"action-log.read":                     true,
			"settings.read":                       true,
			"settings.manage":                     true,
			"auth-client.create":                  true,
			"auth-clients.search":                 true,
			"role.create":                         true,
			"roles.search":                        true,
			"user-group.create":                   true,
			"user-groups.search":                  true,
			"user.create":                         true,
			"users.search":                        true,
			"dal-connection.create":               true,
			"dal-connections.search":              true,
			"dal-sensitivity-level.manage":        true,
			"labels.search":                       true,
			"corredor-scripts.search":             true,
			"application.create":                  true,
			"applications.search":                 true,
			"application.flag.self":               true,
			"application.flag.global":             true,
			"template.create":                     true,
			"templates.search":                    true,
			"report.create":                       true,
			"reports.search":                      true,
			"reminder.assign":                     true,
			"queue.create":                        true,
			"queues.search":                       true,
			"apigw-route.create":                  true,
			"apigw-routes.search":                 true,
			"resource-translations.manage":        true,
			"dal-schema-alterations.manage":       true,
			"connection.create":                   true,
			"connections.search":                  true,
			"configured-connection.create":        true,
			"configured-connections.search":       true,
			"data-privacy-request.create":         true,
			"data-privacy-requests.search":        true,
			"notification.assign":                 true,
			"llm-provider.create":                 true,
			"llm-providers.search":                true,
			"agent.create":                        true,
			"agents.search":                       true,
			"project-request.create":              true,
			"project-requests.search":             true,
			"project-incident.create":             true,
			"project-incidents.search":            true,
			"project-feature.create":              true,
			"project-features.search":             true,
			"project-privacy.create":              true,
			"project-privacys.search":             true,
			"project-task.create":                 true,
			"project-tasks.search":                true,
			"project-review.create":               true,
			"project-reviews.search":              true,
			"project-backlog-item.create":         true,
			"project-backlog-items.search":        true,
			"ai-conversation.create":              true,
			"ai-conversations.search":             true,
			"knowledge-base.create":               true,
			"knowledge-bases.search":              true,
			"chatbot.create":                      true,
			"chatbots.search":                     true,
			"chatbot-session.create":              true,
			"chatbot-sessions.search":             true,
			"chatbot-session-step.create":         true,
			"chatbot-session-steps.search":        true,
			"chatbot-session-handoff.create":      true,
			"chatbot-session-handoffs.search":     true,
			"tenant.create":                       true,
			"tenants.search":                      true,
			"project.create":                      true,
			"projects.search":                     true,
			"project-ai-system.create":            true,
			"project-ai-systems.search":           true,
			"project-fria-scenario.create":        true,
			"project-fria-scenarios.search":       true,
			"project-policy.create":               true,
			"project-policys.search":              true,
			"project-sensitive-data.create":       true,
			"project-sensitive-datas.search":      true,
			"project-dpia.create":                 true,
			"project-dpias.search":                true,
			"project-knowledge-register.create":   true,
			"project-knowledge-registers.search":  true,
			"project-runtime-enforcement.create":  true,
			"project-runtime-enforcements.search": true,
			"project-monitoring-rule.create":      true,
			"project-monitoring-rules.search":     true,
			"project-risk-framework.create":       true,
			"project-risk-frameworks.search":      true,
		}
	}

	return nil
}

// rbacApplicationResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacApplicationResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ApplicationResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for application resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ApplicationResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for application resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacApigwRouteResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacApigwRouteResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ApigwRouteResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for apigwRoute resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ApigwRouteResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for apigwRoute resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacAuthClientResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacAuthClientResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.AuthClientResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for authClient resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.AuthClientResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for authClient resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacDataPrivacyRequestResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacDataPrivacyRequestResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.DataPrivacyRequestResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for dataPrivacyRequest resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.DataPrivacyRequestResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for dataPrivacyRequest resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacQueueResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacQueueResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.QueueResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for queue resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.QueueResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for queue resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacReportResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacReportResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ReportResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for report resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ReportResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for report resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacRoleResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacRoleResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.RoleResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for role resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.RoleResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for role resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacUserGroupResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacUserGroupResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.UserGroupResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for userGroup resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.UserGroupResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for userGroup resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacTemplateResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacTemplateResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.TemplateResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for template resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.TemplateResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for template resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacUserResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacUserResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.UserResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for user resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.UserResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for user resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacDalConnectionResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacDalConnectionResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.DalConnectionResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for dalConnection resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.DalConnectionResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for dalConnection resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacConnectionResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacConnectionResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ConnectionResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for connection resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ConnectionResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for connection resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacConfiguredConnectionResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacConfiguredConnectionResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ConfiguredConnectionResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for configuredConnection resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ConfiguredConnectionResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for configuredConnection resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacLlmProviderResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacLlmProviderResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.LlmProviderResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for llmProvider resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.LlmProviderResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for llmProvider resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacAgentResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacAgentResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.AgentResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for agent resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.AgentResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for agent resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacAiConversationResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacAiConversationResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.AiConversationResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for aiConversation resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.AiConversationResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for aiConversation resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacKnowledgeBaseResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacKnowledgeBaseResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.KnowledgeBaseResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for knowledgeBase resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.KnowledgeBaseResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for knowledgeBase resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacChatbotResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacChatbotResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ChatbotResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for chatbot resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ChatbotResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for chatbot resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacChatbotSessionResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacChatbotSessionResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ChatbotSessionResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for chatbotSession resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ChatbotSessionResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for chatbotSession resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacChatbotSessionStepResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacChatbotSessionStepResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ChatbotSessionStepResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for chatbotSessionStep resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ChatbotSessionStepResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for chatbotSessionStep resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacChatbotSessionHandoffResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacChatbotSessionHandoffResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ChatbotSessionHandoffResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for chatbotSessionHandoff resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ChatbotSessionHandoffResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for chatbotSessionHandoff resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacTenantResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacTenantResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.TenantResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for tenant resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.TenantResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for tenant resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for project resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for project resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectAiSystemResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectAiSystemResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectAiSystemResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectAiSystem resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectAiSystemResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectAiSystem resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectFriaScenarioResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectFriaScenarioResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectFriaScenarioResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectFriaScenario resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectFriaScenarioResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectFriaScenario resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectPolicyResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectPolicyResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectPolicyResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectPolicy resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectPolicyResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectPolicy resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectSensitiveDataResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectSensitiveDataResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectSensitiveDataResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectSensitiveData resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectSensitiveDataResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectSensitiveData resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectDpiaResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectDpiaResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectDpiaResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectDpia resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectDpiaResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectDpia resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectKnowledgeRegisterResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectKnowledgeRegisterResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectKnowledgeRegisterResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectKnowledgeRegister resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectKnowledgeRegisterResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectKnowledgeRegister resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectRuntimeEnforcementResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectRuntimeEnforcementResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectRuntimeEnforcementResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectRuntimeEnforcement resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectRuntimeEnforcementResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectRuntimeEnforcement resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectMonitoringRuleResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectMonitoringRuleResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectMonitoringRuleResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectMonitoringRule resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectMonitoringRuleResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectMonitoringRule resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectRiskFrameworkResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectRiskFrameworkResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectRiskFrameworkResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectRiskFramework resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectRiskFrameworkResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectRiskFramework resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectRequestResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectRequestResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectRequestResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectRequest resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectRequestResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectRequest resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectIncidentResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectIncidentResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectIncidentResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectIncident resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectIncidentResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectIncident resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectFeatureResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectFeatureResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectFeatureResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectFeature resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectFeatureResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectFeature resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectPrivacyResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectPrivacyResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectPrivacyResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectPrivacy resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectPrivacyResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectPrivacy resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectTaskResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectTaskResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectTaskResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectTask resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectTaskResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectTask resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectReviewResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectReviewResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectReviewResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectReview resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectReviewResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectReview resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacProjectBacklogItemResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacProjectBacklogItemResourceValidator(r string, oo ...string) error {
	if !strings.HasPrefix(r, types.ProjectBacklogItemResourceType) {
		// expecting resource to always include path
		return fmt.Errorf("invalid resource type")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for projectBacklogItem resource", o)
		}
	}

	const sep = "/"
	var (
		pp  = strings.Split(strings.Trim(r[len(types.ProjectBacklogItemResourceType):], sep), sep)
		prc = []string{
			"ID",
		}
	)

	if len(pp) != len(prc) {
		return fmt.Errorf("invalid resource path structure")
	}

	for i := 0; i < len(pp); i++ {
		if pp[i] != "*" {
			if i > 0 && pp[i-1] == "*" {
				return fmt.Errorf("invalid path wildcard level (%d) for projectBacklogItem resource", i)
			}

			if _, err := cast.ToUint64E(pp[i]); err != nil {
				return fmt.Errorf("invalid reference for %s: '%s'", prc[i], pp[i])
			}
		}
	}
	return nil
}

// rbacComponentResourceValidator checks validity of RBAC resource and operations
//
// # Notes
// Can be called without operations to check for validity of resource string only
//
// This function is auto-generated
func rbacComponentResourceValidator(r string, oo ...string) error {
	if r != types.ComponentResourceType+"/" {
		// expecting resource to always include path
		return fmt.Errorf("invalid component resource, expecting " + types.ComponentResourceType + "/")
	}

	defOps := rbacResourceOperations(r)
	for _, o := range oo {
		if !defOps[o] {
			return fmt.Errorf("invalid operation '%s' for system component resource", o)
		}
	}

	return nil
}

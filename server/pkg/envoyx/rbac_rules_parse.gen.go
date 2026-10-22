package envoyx

// This file is auto-generated.
//
// Changes to this file may cause incorrect behavior and will be lost if
// the code is regenerated.
//

import (
	"fmt"
	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	federationTypes "github.com/crusttech/human/server/federation/types"
	systemTypes "github.com/crusttech/human/server/system/types"
	"strings"
)

// Parse generates resource setting logic for each resource
//
// Resources with "envoy: false" are skipped
//
// This function is auto-generated
func ParseRule(res string) (string, *Ref, []*Ref, error) {
	if res == "" {
		return "", nil, nil, fmt.Errorf("empty resource")
	}

	sp := "/"

	res = strings.TrimSpace(res)
	res = strings.TrimRight(res, sp)
	rr := strings.Split(res, sp)

	// only service defined (corteza::system, corteza::compose, ...)
	if len(rr) == 1 {
		return res, nil, nil, nil
	}

	// full thing
	resourceType, path := rr[0], rr[1:]

	for p := 1; p < len(path); p++ {
		if path[p] != "*" && path[p-1] == "*" {
			return "", nil, nil, fmt.Errorf("invalid path wildcard combination for '%s'", res)
		}
	}

	// @todo this is to support res. tr. resources also.
	//       Split it into a separate function and remove this.
	if !strings.HasPrefix(resourceType, "corteza::") {
		resourceType = "corteza::" + resourceType
	}

	// make the resource provide the slice of parent resources we should nest under
	switch resourceType {
	case systemTypes.ApplicationResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemApplicationRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ApigwRouteResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemApigwRouteRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.AuthClientResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemAuthClientRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.DataPrivacyRequestResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemDataPrivacyRequestRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.QueueResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemQueueRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ReportResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemReportRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.RoleResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemRoleRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.UserGroupResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemUserGroupRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.TemplateResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemTemplateRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.UserResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemUserRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.DalConnectionResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemDalConnectionRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ConnectionResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemConnectionRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ConfiguredConnectionResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemConfiguredConnectionRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.LlmProviderResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemLlmProviderRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.AgentResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemAgentRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.AiConversationResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemAiConversationRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.KnowledgeBaseResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemKnowledgeBaseRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ChatbotResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemChatbotRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ChatbotSessionResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemChatbotSessionRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ChatbotSessionStepResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemChatbotSessionStepRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ChatbotSessionHandoffResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemChatbotSessionHandoffRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.TenantResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemTenantRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectAiSystemResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectAiSystemRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectFriaScenarioResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectFriaScenarioRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectPolicyResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectPolicyRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectSensitiveDataResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectSensitiveDataRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectDpiaResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectDpiaRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectKnowledgeRegisterResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectKnowledgeRegisterRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectRuntimeEnforcementResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectRuntimeEnforcementRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectMonitoringRuleResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectMonitoringRuleRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectRiskFrameworkResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectRiskFrameworkRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectRequestResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectRequestRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectIncidentResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectIncidentRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectFeatureResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectFeatureRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectPrivacyResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectPrivacyRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectTaskResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectTaskRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectReviewResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectReviewRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case systemTypes.ProjectBacklogItemResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := SystemProjectBacklogItemRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case composeTypes.ChartResourceType:
		if len(path) != 2 {
			return "", nil, nil, fmt.Errorf("expecting 2 reference components in path, got %d", len(path))
		}
		ref, pp, err := ComposeChartRbacReferences(
			path[0],
			path[1],
		)
		return resourceType, ref, pp, err

	case composeTypes.ModuleResourceType:
		if len(path) != 2 {
			return "", nil, nil, fmt.Errorf("expecting 2 reference components in path, got %d", len(path))
		}
		ref, pp, err := ComposeModuleRbacReferences(
			path[0],
			path[1],
		)
		return resourceType, ref, pp, err

	case composeTypes.ModuleFieldResourceType:
		if len(path) != 3 {
			return "", nil, nil, fmt.Errorf("expecting 3 reference components in path, got %d", len(path))
		}
		ref, pp, err := ComposeModuleFieldRbacReferences(
			path[0],
			path[1],
			path[2],
		)
		return resourceType, ref, pp, err

	case composeTypes.NamespaceResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := ComposeNamespaceRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case composeTypes.PageResourceType:
		if len(path) != 2 {
			return "", nil, nil, fmt.Errorf("expecting 2 reference components in path, got %d", len(path))
		}
		ref, pp, err := ComposePageRbacReferences(
			path[0],
			path[1],
		)
		return resourceType, ref, pp, err

	case composeTypes.PageLayoutResourceType:
		if len(path) != 3 {
			return "", nil, nil, fmt.Errorf("expecting 3 reference components in path, got %d", len(path))
		}
		ref, pp, err := ComposePageLayoutRbacReferences(
			path[0],
			path[1],
			path[2],
		)
		return resourceType, ref, pp, err

	case composeTypes.RecordResourceType:
		if len(path) != 3 {
			return "", nil, nil, fmt.Errorf("expecting 3 reference components in path, got %d", len(path))
		}
		ref, pp, err := ComposeRecordRbacReferences(
			path[0],
			path[1],
			path[2],
		)
		return resourceType, ref, pp, err

	case automationTypes.WorkflowResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := AutomationWorkflowRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case automationTypes.NgAutomationResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := AutomationNgAutomationRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case federationTypes.NodeResourceType:
		if len(path) != 1 {
			return "", nil, nil, fmt.Errorf("expecting 1 reference components in path, got %d", len(path))
		}
		ref, pp, err := FederationNodeRbacReferences(
			path[0],
		)
		return resourceType, ref, pp, err

	case federationTypes.ExposedModuleResourceType:
		if len(path) != 2 {
			return "", nil, nil, fmt.Errorf("expecting 2 reference components in path, got %d", len(path))
		}
		ref, pp, err := FederationExposedModuleRbacReferences(
			path[0],
			path[1],
		)
		return resourceType, ref, pp, err

	case federationTypes.SharedModuleResourceType:
		if len(path) != 2 {
			return "", nil, nil, fmt.Errorf("expecting 2 reference components in path, got %d", len(path))
		}
		ref, pp, err := FederationSharedModuleRbacReferences(
			path[0],
			path[1],
		)
		return resourceType, ref, pp, err

	case systemTypes.ComponentResourceType:
		if len(path) != 0 {
			return "", nil, nil, fmt.Errorf("expecting 0 reference components in path, got %d", len(path))
		}

		// Component resource, no path
		return resourceType, nil, nil, nil
	case composeTypes.ComponentResourceType:
		if len(path) != 0 {
			return "", nil, nil, fmt.Errorf("expecting 0 reference components in path, got %d", len(path))
		}

		// Component resource, no path
		return resourceType, nil, nil, nil
	case automationTypes.ComponentResourceType:
		if len(path) != 0 {
			return "", nil, nil, fmt.Errorf("expecting 0 reference components in path, got %d", len(path))
		}

		// Component resource, no path
		return resourceType, nil, nil, nil
	case federationTypes.ComponentResourceType:
		if len(path) != 0 {
			return "", nil, nil, fmt.Errorf("expecting 0 reference components in path, got %d", len(path))
		}

		// Component resource, no path
		return resourceType, nil, nil, nil
	}

	// return unhandled resource as-is
	return resourceType, nil, nil, nil
}

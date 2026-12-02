package agentic

import (
	"context"
	"reflect"
	"strings"

	autTypes "github.com/crusttech/human/server/automation/types"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// versionLocked are the resource types a project version that is not a draft
// refuses to change: those whose service guards its writes with the project
// lock. byNamespace marks the compose ones, whose project is their
// namespace's.
var versionLocked = map[string]struct{ byNamespace bool }{
	cmpTypes.NamespaceResourceType:  {true},
	cmpTypes.ModuleResourceType:     {true},
	cmpTypes.PageResourceType:       {true},
	cmpTypes.PageLayoutResourceType: {true},
	cmpTypes.ChartResourceType:      {true},

	sysTypes.RoleResourceType:                      {},
	sysTypes.AgentResourceType:                     {},
	sysTypes.ChatbotResourceType:                   {},
	sysTypes.ApplicationResourceType:               {},
	sysTypes.ConfiguredConnectionResourceType:      {},
	sysTypes.KnowledgeBaseResourceType:             {},
	sysTypes.LabelDefinitionResourceType:           {},
	sysTypes.ProjectAiSystemResourceType:           {},
	sysTypes.ProjectFriaScenarioResourceType:       {},
	sysTypes.ProjectPolicyResourceType:             {},
	sysTypes.ProjectSensitiveDataResourceType:      {},
	sysTypes.ProjectDpiaResourceType:               {},
	sysTypes.ProjectExternalFormResourceType:       {},
	sysTypes.ProjectPwaResourceType:                {},
	sysTypes.ProjectCdnResourceType:                {},
	sysTypes.ProjectKnowledgeRegisterResourceType:  {},
	sysTypes.ProjectRuntimeEnforcementResourceType: {},
	sysTypes.ProjectMonitoringRuleResourceType:     {},
	sysTypes.ProjectRiskFrameworkResourceType:      {},

	autTypes.WorkflowResourceType:     {},
	autTypes.NgAutomationResourceType: {},
}

// liveOps are the operations a locked version still takes: reading, running,
// its records, who holds its roles, and the sessions of its chatbots and
// workflows.
var liveOps = map[string]bool{
	"read": true, "export": true, "run": true, "execute": true,
	"members.manage": true, "record.create": true, "owned-record.create": true,
	"sessions.view": true, "sessions.manage": true, "sessions.handoff.manage": true,
	"executions.manage": true,
}

func liveOp(op string) bool {
	return liveOps[op] || strings.HasSuffix(op, ".search") || strings.HasSuffix(op, ".export")
}

// ItemAccess answers what a lookup lists on each item it returns: the
// operations the caller's roles allow on it, and, in a project version that
// is not a draft, that version's status, with only what it still takes left
// in the list.
func ItemAccess(ctx context.Context) func(toolkit.Resource) ([]string, string, bool) {
	var (
		comps    = components()
		statuses = map[uint64]string{}
		nsProj   = map[uint64]uint64{}
	)

	status := func(projectID uint64) string {
		if projectID == 0 || sysService.DefaultStore == nil {
			return ""
		}
		if s, ok := statuses[projectID]; ok {
			return s
		}
		var s string
		if p, err := store.LookupProjectByID(ctx, sysService.DefaultStore, projectID); err == nil && p.Status != sysTypes.ProjectStatusDraft {
			s = string(p.Status)
		}
		statuses[projectID] = s
		return s
	}

	namespaceProject := func(namespaceID uint64) uint64 {
		if namespaceID == 0 || sysService.DefaultStore == nil {
			return 0
		}
		if p, ok := nsProj[namespaceID]; ok {
			return p
		}
		var p uint64
		if ns, err := store.LookupComposeNamespaceByID(ctx, sysService.DefaultStore, namespaceID); err == nil {
			p = ns.ProjectID
		}
		nsProj[namespaceID] = p
		return p
	}

	return func(item toolkit.Resource) ([]string, string, bool) {
		res := item.RbacResource()
		c, ok := componentIn(comps, res)
		if !ok {
			return nil, "", false
		}

		var can []string
		for _, e := range c.ac.Effective(ctx, item) {
			if e.Allow {
				can = append(can, e.Operation)
			}
		}

		lock, ok := versionLocked[rbac.ResourceType(res)]
		if !ok {
			return can, "", true
		}

		var locked string
		if lock.byNamespace {
			if _, ids := rbac.ParseResourceID(res); len(ids) > 0 {
				locked = status(namespaceProject(ids[0]))
			}
		} else {
			locked = status(projectOf(item))
		}
		if locked == "" {
			return can, "", true
		}

		kept := can[:0]
		for _, op := range can {
			if liveOp(op) {
				kept = append(kept, op)
			}
		}
		return kept, locked, true
	}
}

// projectOf is the ProjectID an item carries, or 0.
func projectOf(item any) uint64 {
	v := reflect.ValueOf(item)
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return 0
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return 0
	}
	f := v.FieldByName("ProjectID")
	if !f.IsValid() {
		return 0
	}
	switch f.Kind() {
	case reflect.Uint64, reflect.Uint:
		return f.Uint()
	}
	return 0
}

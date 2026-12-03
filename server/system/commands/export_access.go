package commands

import (
	"context"

	automationService "github.com/crusttech/human/server/automation/service"
	automationTypes "github.com/crusttech/human/server/automation/types"
	composeService "github.com/crusttech/human/server/compose/service"
	composeTypes "github.com/crusttech/human/server/compose/types"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// CallerExportAccess is what the caller may take into an export: each
// resource by its export operation, a module, page or chart also by its
// namespace's modules.export, pages.export or charts.export. Permissions
// come along for a caller who may grant them on their component, settings
// for one who may read them.
func CallerExportAccess(ctx context.Context) ExportAccess {
	var (
		cmp = composeService.DefaultAccessControl
		aut = automationService.DefaultAccessControl
		sys = systemService.DefaultAccessControl
	)
	return ExportAccess{
		Namespace: func(ns *composeTypes.Namespace) bool { return cmp.CanExportNamespace(ctx, ns) },
		Module: func(ns *composeTypes.Namespace, m *composeTypes.Module) bool {
			return cmp.CanExportModulesOnNamespace(ctx, ns) && cmp.CanExportModule(ctx, m)
		},
		Page: func(ns *composeTypes.Namespace, p *composeTypes.Page) bool {
			return cmp.CanExportPagesOnNamespace(ctx, ns) && cmp.CanExportPage(ctx, p)
		},
		Chart: func(ns *composeTypes.Namespace, c *composeTypes.Chart) bool {
			return cmp.CanExportChartsOnNamespace(ctx, ns) && cmp.CanExportChart(ctx, c)
		},
		Workflow:      func(wf *automationTypes.Workflow) bool { return aut.CanExportWorkflow(ctx, wf) },
		TAQ:           func(a *automationTypes.NgAutomation) bool { return aut.CanExportNgAutomation(ctx, a) },
		Role:          func(r *systemTypes.Role) bool { return sys.CanExportRole(ctx, r) },
		Application:   func(a *systemTypes.Application) bool { return sys.CanExportApplication(ctx, a) },
		Template:      func(t *systemTypes.Template) bool { return sys.CanExportTemplate(ctx, t) },
		NoRules:       !cmp.CanGrant(ctx),
		NoSystemRules: !sys.CanGrant(ctx),
		NoSettings:    !sys.CanReadSettings(ctx),
	}
}

package agentic

import (
	"context"
	"fmt"
	"strings"

	cmpService "github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in chart_color_scheme_tools.go, in the same order.

// The project a namespace belongs to, zero for none; a test swaps it.
var namespaceProject = func(ctx context.Context, nsID uint64) (uint64, error) {
	ns, err := cmpService.DefaultNamespace.FindByID(ctx, nsID)
	if err != nil {
		return 0, toolkit.Errf("namespace lookup", err)
	}
	return ns.ProjectID, nil
}

// The service the tools write through; a test swaps it.
var chartColorSchemeOverride chartColorSchemeService

type chartColorSchemeService interface {
	List(context.Context, sysService.ChartColorSchemeFilter) ([]sysTypes.ChartColorScheme, error)
	Create(context.Context, sysTypes.ChartColorScheme) (*sysTypes.ChartColorScheme, error)
	Update(context.Context, sysTypes.ChartColorScheme) (*sysTypes.ChartColorScheme, error)
	Delete(context.Context, string) error
}

func colorSchemeService() chartColorSchemeService {
	if chartColorSchemeOverride != nil {
		return chartColorSchemeOverride
	}
	return sysService.DefaultChartColorScheme
}

// schemeProject is the project of the namespace a call names, zero without one.
func schemeProject(ctx context.Context, args map[string]any) (uint64, error) {
	if strings.TrimSpace(toolkit.Str(args, "namespace")) == "" {
		return 0, nil
	}
	ns, err := lookupNamespaceArg(ctx, args)
	if err != nil {
		return 0, err
	}
	return ns.ProjectID, nil
}

func (h *chartHandler) colorSchemeLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	projectID, err := schemeProject(ctx, args)
	if err != nil {
		return nil, err
	}

	own, err := colorSchemeService().List(ctx, sysService.ChartColorSchemeFilter{ProjectID: projectID})
	if err != nil {
		return nil, toolkit.Errf("chart colour schemes", err)
	}

	families := map[string]int{}
	for _, name := range chartColorSchemes {
		families[name[:strings.IndexByte(name, '.')]]++
	}

	out := map[string]any{"custom": own, "builtinFamilies": families}

	if family := strings.ToLower(strings.TrimSpace(toolkit.Str(args, "family"))); family != "" {
		if _, ok := families[family]; !ok {
			return nil, fmt.Errorf("no built-in family %q — the families are %s", family, familiesOf())
		}
		builtin := []map[string]any{}
		for _, name := range chartColorSchemes {
			if strings.HasPrefix(name, family+".") {
				builtin = append(builtin, map[string]any{"id": name, "colors": builtinChartColorSchemes[name]})
			}
		}
		out["builtin"] = builtin
	}

	return toolkit.JSONResult(out)
}

func (h *chartHandler) colorSchemeCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	projectID, err := schemeProject(ctx, args)
	if err != nil {
		return nil, err
	}

	s, err := schemeArgs(args)
	if err != nil {
		return nil, err
	}
	s.ProjectID = projectID

	created, err := colorSchemeService().Create(ctx, s)
	if err != nil {
		return nil, toolkit.Errf("chart colour scheme creation", err)
	}
	return toolkit.JSONResult(created)
}

func (h *chartHandler) colorSchemeUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ReqStr(args, "scheme")
	if err != nil {
		return nil, err
	}

	s, err := schemeArgs(args)
	if err != nil {
		return nil, err
	}
	s.ID = strings.TrimSpace(id)

	updated, err := colorSchemeService().Update(ctx, s)
	if err != nil {
		return nil, toolkit.Errf("chart colour scheme update", err)
	}
	return toolkit.JSONResult(updated)
}

func (h *chartHandler) colorSchemeDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	id, err := toolkit.ReqStr(args, "scheme")
	if err != nil {
		return nil, err
	}

	if err = colorSchemeService().Delete(ctx, strings.TrimSpace(id)); err != nil {
		return nil, toolkit.Errf("chart colour scheme deletion", err)
	}
	return toolkit.JSONResult(map[string]any{"deleted": strings.TrimSpace(id)})
}

func schemeArgs(args map[string]any) (sysTypes.ChartColorScheme, error) {
	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return sysTypes.ChartColorScheme{}, err
	}

	var colors []string
	present, err := toolkit.JSONArg(args, "colors", "colors", &colors)
	if err != nil {
		return sysTypes.ChartColorScheme{}, err
	}
	if !present || len(colors) == 0 {
		return sysTypes.ChartColorScheme{}, toolkit.Requiredf(`colors is required: a JSON array of hex colours, e.g. ["#09344E","#F28E2B"]`)
	}

	return sysTypes.ChartColorScheme{Name: name, Colors: colors}, nil
}

// checkChartColorSchemeIn refuses a custom scheme a chart in this namespace
// cannot use: one the instance does not have, or one tied to another project.
// It draws in the default palette otherwise, with no error anywhere. Built-in
// names are checked by validateChartColorScheme.
func checkChartColorSchemeIn(ctx context.Context, nsID uint64, scheme string) error {
	if !strings.Contains(strings.ToLower(scheme), "custom") {
		return nil
	}

	projectID, err := namespaceProject(ctx, nsID)
	if err != nil {
		return err
	}

	usable, err := colorSchemeService().List(ctx, sysService.ChartColorSchemeFilter{ProjectID: projectID})
	if err != nil {
		return toolkit.Errf("chart colour schemes", err)
	}

	ids := make([]string, 0, len(usable))
	for _, s := range usable {
		if s.ID == scheme {
			return nil
		}
		ids = append(ids, fmt.Sprintf("%q (%s)", s.ID, s.Name))
	}

	if len(ids) == 0 {
		return fmt.Errorf("config: colorScheme %q is not a scheme this chart may use, and this namespace has no custom schemes; create one with compose_chart_color_scheme_create or use a built-in such as \"tableau.Tableau10\"", scheme)
	}
	return fmt.Errorf("config: colorScheme %q is not a scheme this chart may use (it does not exist, or belongs to another project); the custom schemes here are %s", scheme, strings.Join(ids, ", "))
}

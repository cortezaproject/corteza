package system

import (
	"context"
	"fmt"
	"testing"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// An import takes, before anything else, the import operation of every kind
// it carries; the rights writing each resource takes come on top
func TestBundleImportTakesEachKindsImportOperation(t *testing.T) {
	ctx := context.Background()
	h := newHelper(t)
	h.noError(store.TruncateComposeNamespaces(ctx, service.DefaultStore))
	h.noError(store.TruncateComposeModules(ctx, service.DefaultStore))
	h.noError(store.TruncateAutomationWorkflows(ctx, service.DefaultStore))
	helpers.AllowMe(h, composeTypes.ComponentRbacResource(), "namespace.create")
	helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "workflow.create")
	helpers.AllowMe(h, types.ComponentRbacResource(), "project.create")

	t.Run("an upload or a fetch is refused to someone who may import nothing", func(t *testing.T) {
		bb := h.bundleImportCall("POST", "/import/", nil, bundleImportNamespace, "ns.yaml")
		h.a.Contains(string(bb), "you may not import anything")

		bb = h.bundleImportCall("POST", "/import/fetch", map[string]string{"url": "https://example.tld/x"}, "", "")
		h.a.Contains(string(bb), "you may not import anything")
	})

	t.Run("one import operation on a namespace of no project opens a session", func(t *testing.T) {
		ns := &composeTypes.Namespace{ID: id.Next(), Slug: "ops_held", Name: "Held", Enabled: true}
		h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))
		helpers.AllowMe(h, composeTypes.NamespaceRbacResource(ns.ID), "pages.import")
		h.bundleImportUpload(bundleImportNamespace, "ns.yaml")
		helpers.DenyMe(h, composeTypes.NamespaceRbacResource(ns.ID), "pages.import")
	})

	helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "workflows.import")
	sessionID := h.bundleImportUpload(bundleImportNamespace+bundleImportWorkflow, "mixed.yaml")

	t.Run("the plan names every resource whose import operation is missing", func(t *testing.T) {
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Len(plan.Refusals, 1)
		h.a.Contains(plan.Refusals[0], `namespace "imp_ns" (namespaces.import)`)
		h.a.Contains(plan.Refusals[0], `module "thing" (modules.import on its namespace)`)
		h.a.NotContains(plan.Refusals[0], "workflow", "the workflow's import operation is held")

		bb := h.bundleImportCall("POST", fmt.Sprintf("/import/%s/apply", sessionID), nil, "", "")
		h.a.Contains(string(bb), "nothing was imported")
		_, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.a.Error(err)
	})

	t.Run("with the namespace and its modules importable the plan goes through", func(t *testing.T) {
		helpers.AllowMe(h, composeTypes.ComponentRbacResource(), "namespaces.import")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Len(plan.Refusals, 1)
		h.a.NotContains(plan.Refusals[0], "namespaces.import")
		h.a.Contains(plan.Refusals[0], "modules.import")

		helpers.AllowMe(h, composeTypes.NamespaceRbacResource(0), "modules.import")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)

		bb := h.bundleImportCall("POST", fmt.Sprintf("/import/%s/apply", sessionID), nil, "", "")
		_, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.a.NoError(err, string(bb))
	})

	t.Run("a module landing in a namespace is judged on that namespace", func(t *testing.T) {
		ns, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.noError(err)
		helpers.AllowMe(h, composeTypes.NamespaceRbacResource(ns.ID), "update")
		helpers.DenyMe(h, composeTypes.NamespaceRbacResource(0), "modules.import")

		sessionID := h.bundleImportUpload(bundleImportModule, "module.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Len(plan.Refusals, 1)
		h.a.Contains(plan.Refusals[0], `module "thing" (modules.import on its namespace)`)

		helpers.AllowMe(h, composeTypes.NamespaceRbacResource(ns.ID), "modules.import")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
	})

	t.Run("a project package takes projects import", func(t *testing.T) {
		pkg := fmt.Sprintf(`{"format":%q,"version":1,"source":{"handle":"ops_project","name":"Imported project"},"name":"Imported project","resources":{}}`, service.ProjectPackageFormat)
		sessionID := h.bundleImportUpload(pkg, "project.json")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Equal([]string{"refuse project ops_project"}, plan.lines())
		h.a.Contains(plan.Items[0].Reason, "projects.import")

		helpers.AllowMe(h, types.ComponentRbacResource(), "projects.import")
		bb := h.bundleImportCall("POST", fmt.Sprintf("/import/%s/plan", sessionID), nil, "", "")
		h.a.NotContains(string(bb), "projects.import")
	})
}

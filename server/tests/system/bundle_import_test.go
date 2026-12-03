package system

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

const bundleImportNamespace = `
namespace:
  imp_ns:
    name: Imported
    enabled: true
    modules:
      thing:
        name: Thing
        fields:
          title: { label: Title }
`

const bundleImportModule = `
module:
  - handle: thing
    name: Thing, changed
    namespaceID: imp_ns
`

const bundleImportWorkflow = `
workflow:
  - handle: imp_wf
    enabled: true
    meta: { name: Imported workflow }
`

type (
	bundleImportPlan struct {
		Items []struct {
			Kind, Handle, Action, Reason string
		}
		Refusals            []string
		LeftoversCompared   bool
		LeftoversComparedIn []string
	}
)

func (h helper) bundleImportCall(method, path string, form map[string]string, file, name string) []byte {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if name != "" {
		part, err := writer.CreateFormFile("upload", name)
		h.noError(err)
		_, err = part.Write([]byte(file))
		h.noError(err)
	}
	for k, v := range form {
		h.noError(writer.WriteField(k, v))
	}
	h.noError(writer.Close())

	out := h.apiInit().
		Method(method).
		URL(path).
		Header("Accept", "application/json").
		Body(body.String()).
		ContentType(writer.FormDataContentType()).
		Expect(h.t).
		End()
	defer out.Response.Body.Close()
	bb, err := io.ReadAll(out.Response.Body)
	h.noError(err)
	return bb
}

// grantImports lets the caller import every kind an import can carry, so
// what a test checks is the rights writing each resource takes
func (h helper) grantImports() {
	helpers.AllowMe(h, composeTypes.ComponentRbacResource(), "namespaces.import")
	helpers.AllowMe(h, composeTypes.NamespaceRbacResource(0), "modules.import", "pages.import", "charts.import")
	helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "workflows.import", "ng-automations.import")
	helpers.AllowMe(h, types.ComponentRbacResource(), "roles.import", "applications.import", "templates.import", "users.import", "projects.import")
}

func (h helper) bundleImportUpload(file, name string) string {
	var aux struct {
		Response struct {
			SessionID string `json:"sessionID"`
		}
	}
	bb := h.bundleImportCall("POST", "/import/", nil, file, name)
	h.noError(json.Unmarshal(bb, &aux))
	h.a.NotEmpty(aux.Response.SessionID, string(bb))
	return aux.Response.SessionID
}

func (h helper) bundleImportPlan(sessionID string, form map[string]string) (plan bundleImportPlan) {
	var aux struct{ Response bundleImportPlan }
	bb := h.bundleImportCall("POST", fmt.Sprintf("/import/%s/plan", sessionID), form, "", "")
	h.noError(json.Unmarshal(bb, &aux))
	h.a.NotContains(string(bb), `"error"`, string(bb))
	return aux.Response
}

// bundleImportJSON plans or applies a session the way the webapp does, with
// its choices in a JSON body
func (h helper) bundleImportJSON(op, sessionID string, nameMatches []string) []byte {
	body, err := json.Marshal(map[string]any{"nameMatches": nameMatches})
	h.noError(err)
	out := h.apiInit().
		Post(fmt.Sprintf("/import/%s/%s", sessionID, op)).
		Header("Accept", "application/json").
		JSON(string(body)).
		Expect(h.t).
		End()
	defer out.Response.Body.Close()
	bb, err := io.ReadAll(out.Response.Body)
	h.noError(err)
	return bb
}

func (plan bundleImportPlan) lines() (out []string) {
	out = []string{}
	for _, it := range plan.Items {
		out = append(out, it.Action+" "+it.Kind+" "+it.Handle)
	}
	return
}

func TestBundleImport(t *testing.T) {
	h := newHelper(t)
	h.grantImports()
	ctx := context.Background()
	h.noError(store.TruncateComposeNamespaces(ctx, service.DefaultStore))
	h.noError(store.TruncateComposeModules(ctx, service.DefaultStore))
	h.noError(store.TruncateAutomationWorkflows(ctx, service.DefaultStore))

	t.Run("an upload that is none of the kinds is refused", func(t *testing.T) {
		bb := h.bundleImportCall("POST", "/import/", nil, "x", "notes.txt")
		h.a.Contains(string(bb), "an import is a .zip, .json or .yaml file")
	})

	sessionID := h.bundleImportUpload(bundleImportNamespace, "ns.yaml")

	t.Run("a new namespace needs the right to create one", func(t *testing.T) {
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)
		h.a.Empty(plan.Items)
		h.a.True(plan.LeftoversCompared, "a namespace file is compared for leftovers")

		bb := h.bundleImportCall("POST", fmt.Sprintf("/import/%s/apply", sessionID), nil, "", "")
		h.a.Contains(string(bb), "nothing was imported")
		_, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.a.Error(err)
	})

	t.Run("with it the plan lists what is created and apply writes it", func(t *testing.T) {
		helpers.AllowMe(h, composeTypes.ComponentRbacResource(), "namespace.create")

		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"create module imp_ns/thing", "create namespace imp_ns"}, plan.lines())
		_, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.a.Error(err, "a plan writes nothing")

		bb := h.bundleImportCall("POST", fmt.Sprintf("/import/%s/apply", sessionID), nil, "", "")
		ns, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.a.NoError(err, string(bb))
		h.a.Equal("Imported", ns.Name)

		bb = h.bundleImportCall("POST", fmt.Sprintf("/import/%s/plan", sessionID), nil, "", "")
		h.a.Contains(string(bb), "import session not found", "an applied session is closed")
	})

	t.Run("a module landing in a namespace needs update on that namespace", func(t *testing.T) {
		ns, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.noError(err)
		sessionID := h.bundleImportUpload(bundleImportModule, "module.yaml")

		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)

		helpers.AllowMe(h, composeTypes.NamespaceRbacResource(ns.ID), "update")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"update module imp_ns/thing"}, plan.lines())

		plan = h.bundleImportPlan(sessionID, map[string]string{"onExisting": "skip"})
		h.a.Equal([]string{"skip module imp_ns/thing"}, plan.lines())

		plan = h.bundleImportPlan(sessionID, map[string]string{"prune": "true"})
		h.a.NotEmpty(plan.Refusals, "pruning needs delete on the namespace")
	})

	t.Run("a workflow needs the right to create one", func(t *testing.T) {
		sessionID := h.bundleImportUpload(bundleImportWorkflow, "wf.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)

		helpers.AllowMe(h, automationTypes.ComponentRbacResource(), "workflow.create")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"create workflow imp_wf"}, plan.lines())
	})

	t.Run("a workflow that is here needs update, and triggers manage for its triggers", func(t *testing.T) {
		wf := &automationTypes.Workflow{ID: id.Next(), Handle: "held_wf", Meta: &automationTypes.WorkflowMeta{Name: "Held"}, CreatedAt: time.Now()}
		h.noError(store.CreateAutomationWorkflow(ctx, service.DefaultStore, wf))

		plain := h.bundleImportUpload("workflow:\n  - handle: held_wf\n    enabled: true\n    meta: { name: Held, changed }\n", "held.yaml")
		plan := h.bundleImportPlan(plain, nil)
		h.a.NotEmpty(plan.Refusals, "creating workflows is not updating this one")

		helpers.AllowMe(h, wf.RbacResource(), "update")
		plan = h.bundleImportPlan(plain, nil)
		h.a.Empty(plan.Refusals)
		h.a.Equal([]string{"update workflow held_wf"}, plan.lines())

		withTrigger := h.bundleImportUpload("workflow:\n  - handle: held_wf\n    enabled: true\n    meta: { name: Held }\n    steps:\n      - { id: 1, kind: termination }\ntrigger:\n  - workflowID: held_wf\n    enabled: true\n    stepID: 1\n    resourceType: corteza::system\n    eventType: onManual\n", "held_trigger.yaml")
		plan = h.bundleImportPlan(withTrigger, nil)
		h.a.NotEmpty(plan.Refusals, "its triggers need triggers manage")
		h.a.Contains(plan.Refusals[0], "triggers.manage")

		helpers.AllowMe(h, wf.RbacResource(), "triggers.manage")
		plan = h.bundleImportPlan(withTrigger, nil)
		h.a.Empty(plan.Refusals)
	})

	t.Run("a project's workflow of the same handle is not the one updated", func(t *testing.T) {
		theirs := &automationTypes.Workflow{ID: id.Next(), Handle: "shared_handle", ProjectID: id.Next(), Meta: &automationTypes.WorkflowMeta{Name: "Theirs"}, CreatedAt: time.Now()}
		h.noError(store.CreateAutomationWorkflow(ctx, service.DefaultStore, theirs))
		helpers.DenyMe(h, theirs.RbacResource(), "update")

		sessionID := h.bundleImportUpload("workflow:\n  - handle: shared_handle\n    enabled: true\n    meta: { name: Ours }\n", "shared.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals, "it is created, which the caller may do")
		h.a.Equal([]string{"create workflow shared_handle"}, plan.lines())
	})

	t.Run("settings need the right to manage settings", func(t *testing.T) {
		sessionID := h.bundleImportUpload("settings:\n  ui.topbar.hide-app-selector: true\n", "settings.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)
		h.a.Contains(plan.Refusals[0], "settings")

		helpers.AllowMe(h, types.ComponentRbacResource(), "settings.manage")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)
	})

	t.Run("what is found by its name alone waits for an answer", func(t *testing.T) {
		ns, err := store.LookupComposeNamespaceBySlug(ctx, service.DefaultStore, "imp_ns")
		h.noError(err)
		here := &composeTypes.Module{ID: id.Next(), NamespaceID: ns.ID, Name: "Loose", CreatedAt: time.Now()}
		h.noError(store.CreateComposeModule(ctx, service.DefaultStore, here))
		sessionID := h.bundleImportUpload("module:\n  - id: 4242\n    name: Loose\n    namespaceID: imp_ns\n", "loose.yaml")

		var plan struct {
			Response struct {
				Items []struct {
					Kind, Handle, Action, Ref, Choice string
					MatchedByName                     bool
				}
				Refusals []string
			}
		}
		h.noError(json.Unmarshal(h.bundleImportJSON("plan", sessionID, nil), &plan))
		h.a.Empty(plan.Response.Refusals)
		h.a.Len(plan.Response.Items, 1)
		it := plan.Response.Items[0]
		h.a.True(it.MatchedByName)
		h.a.Equal("module:4242", it.Ref)
		h.a.Empty(it.Choice)

		bb := h.bundleImportJSON("apply", sessionID, nil)
		h.a.Contains(string(bb), "found here by name alone")
		h.a.Contains(string(bb), "(Loose)")
		h.a.NotContains(string(bb), "--name-matches", "the API is answered in nameMatches")

		bb = h.bundleImportJSON("plan", sessionID, []string{it.Ref + "=skip"})
		h.noError(json.Unmarshal(bb, &plan))
		h.a.Equal("skip", plan.Response.Items[0].Choice, string(bb))
		h.a.Equal("skip", plan.Response.Items[0].Action)

		bb = h.bundleImportJSON("apply", sessionID, []string{it.Ref + "=update"})
		h.a.NotContains(string(bb), `"error"`, string(bb))
		mm, _, err := store.SearchComposeModules(ctx, service.DefaultStore, composeTypes.ModuleFilter{NamespaceID: ns.ID})
		h.noError(err)
		var loose int
		for _, m := range mm {
			if m.Name == "Loose" {
				loose++
				h.a.Equal(here.ID, m.ID, "the one found by name is the one updated")
			}
		}
		h.a.Equal(1, loose)
	})

	t.Run("a refusal over the API does not name a command line flag", func(t *testing.T) {
		sessionID := h.bundleImportUpload("namespace:\n  dangling_ns:\n    name: Dangling\n    modules:\n      holder:\n        name: Holder\n        fields:\n          other: { label: Other, kind: Record, options: { module: missing } }\n", "dangling.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals)
		h.a.Contains(plan.Refusals[0], "references not found")
		h.a.NotContains(plan.Refusals[0], "--allow-unresolved")
	})

	t.Run("permission rules need grant and stay on what the import carries", func(t *testing.T) {
		role := h.MyRole()
		h.noError(store.UpsertRole(ctx, service.DefaultStore, &types.Role{ID: role, Name: "importer", Handle: "importer", CreatedAt: time.Now()}))
		own := fmt.Sprintf("namespace:\n  ruled_ns:\n    name: Ruled\nallow:\n  %d:\n    corteza::compose:namespace/ruled_ns: [read]\n", role)
		outside := fmt.Sprintf("namespace:\n  ruled_ns:\n    name: Ruled\nallow:\n  %d:\n    corteza::compose:namespace/ruled_ns: [read]\n    corteza::system/: [grant]\n", role)

		sessionID := h.bundleImportUpload(own, "own.yaml")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals, "rules need grant")

		helpers.AllowMe(h, composeTypes.ComponentRbacResource(), "grant")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.Empty(plan.Refusals)

		sessionID = h.bundleImportUpload(outside, "outside.yaml")
		plan = h.bundleImportPlan(sessionID, nil)
		h.a.NotEmpty(plan.Refusals, "a rule on the system is outside the import")
		h.a.Contains(plan.Refusals[0], "permission rule")
	})

	t.Run("a rule on everything of a kind in an imported namespace stays inside it", func(t *testing.T) {
		role := h.MyRole()
		helpers.AllowMe(h, composeTypes.ComponentRbacResource(), "grant")
		inside := fmt.Sprintf("namespace:\n  ruled_ns:\n    name: Ruled\nallow:\n  %d:\n    corteza::compose:module/ruled_ns/*: [read]\n    corteza::compose:record/ruled_ns/*/*: [read]\n", role)
		everywhere := fmt.Sprintf("namespace:\n  ruled_ns:\n    name: Ruled\nallow:\n  %d:\n    corteza::compose:module/*/*: [read]\n", role)

		plan := h.bundleImportPlan(h.bundleImportUpload(inside, "inside.yaml"), nil)
		h.a.Empty(plan.Refusals)

		plan = h.bundleImportPlan(h.bundleImportUpload(everywhere, "everywhere.yaml"), nil)
		h.a.NotEmpty(plan.Refusals, "every module of every namespace is outside the import")
		h.a.Contains(plan.Refusals[0], "outside what it imports")
	})

	t.Run("a project package needs the right to create projects", func(t *testing.T) {
		bb := h.bundleImportCall("POST", "/import/", nil, `{"some":"json"}`, "other.json")
		h.a.Contains(string(bb), "not a project package")

		pkg := fmt.Sprintf(`{"format":%q,"version":1,"source":{"handle":"imp_project","name":"Imported project"},"name":"Imported project","resources":{}}`, service.ProjectPackageFormat)
		sessionID := h.bundleImportUpload(pkg, "project.json")
		plan := h.bundleImportPlan(sessionID, nil)
		h.a.Equal([]string{"refuse project imp_project"}, plan.lines())
		h.a.Equal("not allowed to create projects", plan.Items[0].Reason)

		helpers.AllowMe(h, types.ComponentRbacResource(), "project.create")
		bb = h.bundleImportCall("POST", fmt.Sprintf("/import/%s/plan", sessionID), nil, "", "")
		h.a.NotContains(string(bb), "not allowed to create projects")
	})

	t.Run("a session belongs to who opened it", func(t *testing.T) {
		bb := h.bundleImportCall("POST", "/import/123/plan", nil, "", "")
		h.a.Contains(string(bb), "import session not found")
	})
}

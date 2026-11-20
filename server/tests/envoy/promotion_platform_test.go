package envoy

import (
	"bytes"
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	"github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// platformFixture is the staging compose fixture with a role, an application,
// two templates and a report outside any project, each with a twin that
// belongs to a project, and the built-in super-admin role
type platformFixture struct {
	nsID, dealID uint64
	role         *systemTypes.Role
	app          *systemTypes.Application
	header       *systemTypes.Template
	invoice      *systemTypes.Template
	report       *systemTypes.Report
}

const platformSecret = "public-key-that-never-travels"

func platformStaging(ctx context.Context, t *testing.T) (f platformFixture) {
	t.Helper()
	req := require.New(t)
	cleanup(t)
	req.NoError(promoImport(ctx, t, promoStagingCompose))

	ns := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, ns.ID, "deal")
	f.nsID, f.dealID = ns.ID, deal.ID

	var (
		now       = time.Now()
		projectID = id.Next()
		ownerID   = id.Next()
	)

	f.role = &systemTypes.Role{ID: id.Next(), Handle: "sales", Name: "Sales", CreatedAt: now}
	req.NoError(store.CreateRole(ctx, defaultStore, f.role,
		&systemTypes.Role{ID: id.Next(), Handle: "proj_sales", Name: "Project sales", ProjectID: projectID, CreatedAt: now},
		&systemTypes.Role{ID: id.Next(), Handle: "super-admin", Name: "Super admin", CreatedAt: now},
	))

	appID := id.Next()
	f.app = &systemTypes.Application{
		ID: appID, Name: "Contacts desk", Enabled: true, OwnerID: ownerID, CreatedAt: now,
		Unify:  &systemTypes.ApplicationUnify{Name: "Contacts desk", Kind: "custom", Url: service.CustomApplicationPath(appID), IconID: id.Next()},
		Source: "<title>Desk</title><p>hello</p>",
		SourceMeta: &systemTypes.ApplicationSourceMeta{
			Namespace: "crm", NamespaceID: ns.ID,
			Modules: []string{"deal"}, ModuleIDs: map[string]string{"deal": strconv.FormatUint(deal.ID, 10)},
		},
		Public:    &systemTypes.ApplicationPublic{Enabled: true, RunAs: ownerID},
		PublicKey: platformSecret,
	}
	req.NoError(store.CreateApplication(ctx, defaultStore, f.app,
		&systemTypes.Application{ID: id.Next(), Name: "Project app", ProjectID: projectID, CreatedAt: now},
	))

	f.header = &systemTypes.Template{ID: id.Next(), Handle: "header", Type: "text/html", Partial: true, Template: "<h1>Head</h1>", OwnerID: ownerID, Meta: systemTypes.TemplateMeta{Short: "Header"}, CreatedAt: now}
	f.invoice = &systemTypes.Template{ID: id.Next(), Handle: "invoice", Type: "text/html", Template: "<p>Invoice</p>", OwnerID: ownerID, Meta: systemTypes.TemplateMeta{Short: "Invoice", HeaderTemplateID: f.header.ID}, CreatedAt: now}
	req.NoError(store.CreateTemplate(ctx, defaultStore, f.header, f.invoice,
		&systemTypes.Template{ID: id.Next(), Handle: "proj_tpl", ProjectID: projectID, Type: "text/html", CreatedAt: now},
	))

	f.report = &systemTypes.Report{
		ID: id.Next(), Handle: "deals", OwnedBy: ownerID, CreatedBy: ownerID, CreatedAt: now,
		Meta: &systemTypes.ReportMeta{Name: "Deals"},
		Sources: systemTypes.ReportDataSourceSet{{Step: &systemTypes.ReportStep{Load: &systemTypes.ReportStepLoad{
			Name: "deals", Source: "composeRecords",
			Definition: map[string]any{"namespaceID": strconv.FormatUint(ns.ID, 10), "moduleID": strconv.FormatUint(deal.ID, 10)},
		}}}},
	}
	req.NoError(store.CreateReport(ctx, defaultStore, f.report,
		&systemTypes.Report{ID: id.Next(), Handle: "proj_report", ProjectID: projectID, CreatedAt: now},
	))

	// sales may read the report and the namespace; nobody else's rules come
	req.NoError(store.CreateRbacRule(ctx, defaultStore,
		&rbac.Rule{RoleID: f.role.ID, Resource: f.report.RbacResource(), Operation: "read", Access: rbac.Allow},
		&rbac.Rule{RoleID: f.role.ID, Resource: f.role.RbacResource(), Operation: "read", Access: rbac.Allow},
	))
	return
}

func TestPlatformSelectionExport(t *testing.T) {
	ctx := context.Background()
	f := platformStaging(ctx, t)

	sel := func(kind, handle string) commands.ExportRequest {
		return commands.ExportRequest{Select: []commands.ExportSelection{commands.ParseExportSelection(kind, handle)}}
	}
	depth := func(r commands.ExportRequest, d string) commands.ExportRequest {
		r.Depth = d
		return r
	}

	t.Run("a role alone is itself", func(t *testing.T) {
		for _, d := range []string{commands.DepthBare, commands.DepthAlone, commands.DepthRelated, commands.DepthEverything} {
			part, file := selectionExport(ctx, t, depth(sel("role", "sales"), d))
			require.Equal(t, []string{"role sales"}, items(part.Holds), d)
			require.Empty(t, part.Requires, d)
			require.Contains(t, file, "corteza::system:role/sales", "a rule on the role itself comes with it")
			require.NotContains(t, file, "corteza::system:report/", "a rule on a resource the file does not carry stays")
		}
	})

	t.Run("a report alone needs what it reads, related takes it", func(t *testing.T) {
		part, file := selectionExport(ctx, t, depth(sel("report", "deals"), commands.DepthAlone))
		require.Equal(t, []string{"report deals"}, items(part.Holds))
		require.Equal(t, []string{"module crm/deal", "namespace crm"}, items(part.Requires))
		require.Contains(t, file, "module: deal", "the data source names its module by handle")
		require.NotContains(t, file, strconv.FormatUint(f.dealID, 10), "and not by an ID another instance does not share")
		require.NotContains(t, file, "ownedby: \""+strconv.FormatUint(f.report.OwnedBy, 10))

		for _, d := range []string{commands.DepthRelated, commands.DepthEverything} {
			part, _ = selectionExport(ctx, t, depth(sel("report", "deals"), d))
			require.Equal(t, []string{"module crm/account", "module crm/deal", "namespace crm", "page crm/deal_record", "report deals"}, items(part.Holds), d)
			require.Empty(t, part.Requires, d)
		}
	})

	t.Run("an application related takes the namespace and modules its page declares", func(t *testing.T) {
		part, file := selectionExport(ctx, t, depth(sel("application", "Contacts desk"), commands.DepthAlone))
		require.Equal(t, []string{"application Contacts desk"}, items(part.Holds))
		require.Equal(t, []string{"module crm/deal", "namespace crm"}, items(part.Requires))
		require.NotContains(t, file, platformSecret, "the public key stays")
		require.NotContains(t, file, strconv.FormatUint(f.app.OwnerID, 10), "users never travel")

		part, _ = selectionExport(ctx, t, sel("application", "Contacts desk"))
		require.Contains(t, items(part.Holds), "namespace crm")
		require.Contains(t, items(part.Holds), "module crm/deal")
	})

	t.Run("a template brings its header when related", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, depth(sel("template", "invoice"), commands.DepthBare))
		require.Equal(t, []string{"template invoice"}, items(part.Holds))
		require.Equal(t, []string{"template header"}, items(part.Requires))

		part, _ = selectionExport(ctx, t, sel("template", "invoice"))
		require.Equal(t, []string{"template header", "template invoice"}, items(part.Holds))

		part, _ = selectionExport(ctx, t, depth(sel("template", "header"), commands.DepthAlone))
		require.Equal(t, []string{"template invoice"}, items(part.UsedBy), "what uses it is listed, not taken")
	})

	t.Run("what reads a module is listed among its users", func(t *testing.T) {
		part, _ := selectionExport(ctx, t, depth(sel("module", "crm/deal"), commands.DepthAlone))
		require.Contains(t, items(part.UsedBy), "report deals")
		require.Contains(t, items(part.UsedBy), "application Contacts desk")
	})

	t.Run("what belongs to a project or is built in is refused by name", func(t *testing.T) {
		for req, says := range map[*commands.ExportRequest]string{
			{Select: []commands.ExportSelection{{Kind: "role", Handle: "proj_sales"}}}:         "no role proj_sales outside a project",
			{Select: []commands.ExportSelection{{Kind: "application", Handle: "Project app"}}}: "no application Project app outside a project",
			{Select: []commands.ExportSelection{{Kind: "template", Handle: "proj_tpl"}}}:       "no template proj_tpl outside a project",
			{Select: []commands.ExportSelection{{Kind: "report", Handle: "proj_report"}}}:      "no report proj_report outside a project",
			{Select: []commands.ExportSelection{{Kind: "role", Handle: "super-admin"}}}:        "role super-admin is built in",
			{Select: []commands.ExportSelection{{Kind: "role", Handle: "Authenticated"}}}:      "is built in",
			{Select: []commands.ExportSelection{{Kind: "application", Handle: ""}}}:            "chosen by its name",
			{Select: []commands.ExportSelection{commands.ParseExportSelection("role", "a/b")}}: "no role a/b",
		} {
			_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, *req, commands.ExportAccess{}, &bytes.Buffer{})
			require.ErrorContains(t, err, says)
		}
	})

	t.Run("rules on system resources stay out when asked", func(t *testing.T) {
		var file bytes.Buffer
		_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, sel("role", "sales"), commands.ExportAccess{NoSystemRules: true}, &file)
		require.NoError(t, err)
		require.NotContains(t, file.String(), "corteza::system:role/sales")
	})

	t.Run("each kind is held to its own read check", func(t *testing.T) {
		deny := commands.ExportAccess{
			Role:        func(*systemTypes.Role) bool { return false },
			Application: func(*systemTypes.Application) bool { return false },
			Template:    func(*systemTypes.Template) bool { return false },
			Report:      func(*systemTypes.Report) bool { return false },
		}
		for _, r := range []commands.ExportRequest{sel("role", "sales"), sel("application", "Contacts desk"), sel("template", "invoice"), sel("report", "deals")} {
			_, err := commands.ExportSelectionFile(ctx, defaultStore, defaultDal, defaultEnvoy, depth(r, commands.DepthAlone), deny, &bytes.Buffer{})
			require.ErrorContains(t, err, "not allowed to export", r.Select[0].String())
		}
	})
}

// platformPlan is an import's plan as lines
func platformPlan(ctx context.Context, t *testing.T, src string, opt commands.ImportOptions) []string {
	t.Helper()
	opt.CheckOnly = true
	report, err := promoCLIImportReport(ctx, t, src, opt)
	require.NoError(t, err)
	var out []string
	for _, it := range report.Items {
		line := it.Action + " " + it.Kind + " " + it.Handle
		if it.Reason != "" {
			line += ": " + it.Reason
		}
		out = append(out, line)
	}
	return out
}

func TestPlatformInstanceRoundTrip(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	f := platformStaging(ctx, t)

	var file bytes.Buffer
	part, err := commands.ExportInstanceFile(ctx, defaultStore, defaultDal, defaultEnvoy, &file)
	req.NoError(err)
	req.Equal([]string{"sales"}, holds(part, "role"), "the built-in and the project's roles stay")
	req.Equal([]string{"Contacts desk"}, holds(part, "application"))
	req.ElementsMatch([]string{"header", "invoice"}, holds(part, "template"))
	req.Equal([]string{"deals"}, holds(part, "report"))
	req.NotContains(file.String(), platformSecret)
	req.NotContains(file.String(), "proj_")

	// a fresh instance with its own built-in role
	cleanup(t)
	here := &systemTypes.Role{ID: id.Next(), Handle: "super-admin", Name: "Super admin here", CreatedAt: time.Now()}
	req.NoError(store.CreateRole(ctx, defaultStore, here))

	req.Equal([]string{
		"create application Contacts desk",
		"create chart crm/deal_chart",
		"create module crm/account",
		"create module crm/deal",
		"create namespace crm",
		"create page crm/accounts",
		"create page crm/deal_record",
		"create page crm/deals",
		"create report deals",
		"create role sales",
		"create template header",
		"create template invoice",
	}, platformPlan(ctx, t, file.String(), commands.ImportOptions{}))

	req.NoError(promoCLIImport(ctx, t, file.String(), commands.ImportOptions{}))

	ns := promoNamespace(ctx, t, "crm")
	deal := promoModule(ctx, t, ns.ID, "deal")
	req.NotEqual(f.nsID, ns.ID, "a fresh instance gives new IDs")

	role, err := store.LookupRoleByHandle(ctx, defaultStore, "sales")
	req.NoError(err)
	req.Equal("Sales", role.Name)
	req.Zero(role.ProjectID)

	apps, _, err := store.SearchApplications(ctx, defaultStore, systemTypes.ApplicationFilter{})
	req.NoError(err)
	req.Len(apps, 1)
	app := apps[0]
	req.Equal(f.app.Source, app.Source)
	req.Equal(ns.ID, app.SourceMeta.NamespaceID, "the page reads the namespace as it is here")
	req.Equal(strconv.FormatUint(deal.ID, 10), app.SourceMeta.ModuleIDs["deal"])
	req.Equal(service.CustomApplicationPath(app.ID), app.Unify.Url, "the app is served under its own ID")
	req.Zero(app.Unify.IconID, "an icon the instance does not hold is left out")
	req.True(app.Public == nil || (!app.Public.Enabled && app.Public.RunAs == 0), "what it was shared with stays behind")
	req.Empty(app.PublicKey)
	req.NotEqual(f.app.OwnerID, app.OwnerID, "users never travel")

	header, err := store.LookupTemplateByHandle(ctx, defaultStore, "header")
	req.NoError(err)
	invoice, err := store.LookupTemplateByHandle(ctx, defaultStore, "invoice")
	req.NoError(err)
	req.Equal(header.ID, invoice.Meta.HeaderTemplateID, "the header is the one that arrived with it")

	report, err := store.LookupReportByHandle(ctx, defaultStore, "deals")
	req.NoError(err)
	def := report.Sources[0].Step.Load.Definition
	req.Equal(strconv.FormatUint(ns.ID, 10), def["namespaceID"])
	req.Equal(strconv.FormatUint(deal.ID, 10), def["moduleID"])
	req.NotContains(def, "module")

	rr, _, err := store.SearchRbacRules(ctx, defaultStore, rbac.RuleFilter{})
	req.NoError(err)
	var rules []string
	for _, r := range rr {
		req.Equal(role.ID, r.RoleID)
		rules = append(rules, r.Resource+" "+r.Operation)
	}
	req.ElementsMatch([]string{report.RbacResource() + " read", role.RbacResource() + " read"}, rules)

	got, err := store.LookupRoleByHandle(ctx, defaultStore, "super-admin")
	req.NoError(err)
	req.Equal(here.ID, got.ID)
	req.Equal("Super admin here", got.Name)

	t.Run("again it updates, skips or still updates when workflows are copied", func(t *testing.T) {
		upd := []string{
			"update application Contacts desk", "update report deals", "update role sales", "update template header", "update template invoice",
		}
		filter := func(lines []string) (out []string) {
			for _, l := range lines {
				for _, k := range []string{" application ", " report ", " role ", " template "} {
					if bytes.Contains([]byte(l), []byte(k)) {
						out = append(out, l)
					}
				}
			}
			return
		}
		require.Equal(t, upd, filter(platformPlan(ctx, t, file.String(), commands.ImportOptions{})))
		require.Equal(t, upd, filter(platformPlan(ctx, t, file.String(), commands.ImportOptions{CopyExistingWorkflows: true})))
		require.Equal(t, []string{
			"skip application Contacts desk", "skip report deals", "skip role sales", "skip template header", "skip template invoice",
		}, filter(platformPlan(ctx, t, file.String(), commands.ImportOptions{Envoy: envoyx.EnvoyConfig{MergeAlg: envoyx.OnConflictSkip}})))

		require.NoError(t, promoCLIImport(ctx, t, file.String(), commands.ImportOptions{}))
		again, err := store.LookupRoleByHandle(ctx, defaultStore, "sales")
		require.NoError(t, err)
		require.Equal(t, role.ID, again.ID)
	})
}

func TestPlatformImportKeepsBuiltinRoles(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	cleanup(t)

	here := &systemTypes.Role{ID: id.Next(), Handle: "super-admin", Name: "Super admin here", CreatedAt: time.Now()}
	req.NoError(store.CreateRole(ctx, defaultStore, here))
	src := "roles:\n  super-admin: { name: Renamed by an import }\n  Authenticated: { name: Everybody }\n"

	req.Equal([]string{
		"skip role Authenticated: built in; this instance keeps its own",
		"skip role super-admin: built in; this instance keeps its own",
	}, platformPlan(ctx, t, src, commands.ImportOptions{}))
	req.NoError(promoCLIImport(ctx, t, src, commands.ImportOptions{}))

	got, err := store.LookupRoleByHandle(ctx, defaultStore, "super-admin")
	req.NoError(err)
	req.Equal("Super admin here", got.Name)
	_, err = store.LookupRoleByHandle(ctx, defaultStore, "authenticated")
	req.ErrorIs(err, store.ErrNotFound, "a built-in role is never created by an import")

	// a role named otherwise that carries the built-in role's ID renames nothing
	byID := "roles:\n  - handle: other\n    id: " + strconv.FormatUint(here.ID, 10) + "\n    name: Taken over\n"
	req.NoError(promoCLIImport(ctx, t, byID, commands.ImportOptions{}))
	got, err = store.LookupRoleByID(ctx, defaultStore, here.ID)
	req.NoError(err)
	req.Equal("super-admin", got.Handle)
	req.Equal("Super admin here", got.Name)
}

func TestPlatformImportLeavesProjectResources(t *testing.T) {
	ctx := context.Background()
	req := require.New(t)
	cleanup(t)

	now := time.Now()
	theirs := &systemTypes.Role{ID: id.Next(), Handle: "sales", Name: "A project's", ProjectID: id.Next(), CreatedAt: now}
	theirTpl := &systemTypes.Template{ID: id.Next(), Handle: "invoice", Type: "text/html", Template: "theirs", ProjectID: id.Next(), CreatedAt: now}
	theirApp := &systemTypes.Application{ID: id.Next(), Name: "Desk", ProjectID: id.Next(), CreatedAt: now}
	theirReport := &systemTypes.Report{ID: id.Next(), Handle: "deals", ProjectID: id.Next(), CreatedAt: now}
	req.NoError(store.CreateRole(ctx, defaultStore, theirs))
	req.NoError(store.CreateTemplate(ctx, defaultStore, theirTpl))
	req.NoError(store.CreateApplication(ctx, defaultStore, theirApp))
	req.NoError(store.CreateReport(ctx, defaultStore, theirReport))

	src := "roles:\n  sales: { name: Ours }\n" +
		"applications:\n  - { name: Desk, enabled: true }\n"
	req.Equal([]string{"create application Desk", "create role sales"}, platformPlan(ctx, t, src, commands.ImportOptions{}))
	req.NoError(promoCLIImport(ctx, t, src, commands.ImportOptions{}))

	got, err := store.LookupRoleByID(ctx, defaultStore, theirs.ID)
	req.NoError(err)
	req.Equal("A project's", got.Name)
	roles, _, err := store.SearchRoles(ctx, defaultStore, systemTypes.RoleFilter{})
	req.NoError(err)
	req.Len(roles, 2, "ours arrived next to theirs")
	apps, _, err := store.SearchApplications(ctx, defaultStore, systemTypes.ApplicationFilter{})
	req.NoError(err)
	req.Len(apps, 2)
	gotApp, err := store.LookupApplicationByID(ctx, defaultStore, theirApp.ID)
	req.NoError(err)
	req.False(gotApp.Enabled, "theirs is as it was")

	// a template's and a report's handle is the instance's, so one a project
	// holds is refused by name rather than taken over
	taken := "templates:\n  invoice: { type: text/html, template: ours }\n" +
		"reports:\n  deals: { meta: { name: Ours } }\n"
	err = promoCLIImport(ctx, t, taken, commands.ImportOptions{})
	req.ErrorContains(err, "template invoice")
	req.ErrorContains(err, "report deals")
	tpl, err := store.LookupTemplateByID(ctx, defaultStore, theirTpl.ID)
	req.NoError(err)
	req.Equal("theirs", tpl.Template)
	rep, err := store.LookupReportByID(ctx, defaultStore, theirReport.ID)
	req.NoError(err)
	req.Equal(theirReport.ProjectID, rep.ProjectID)
}

func TestPlatformImportRefusesWhatIsNotHere(t *testing.T) {
	ctx := context.Background()
	for kind, handle := range map[string]string{"report": "deals", "application": "Contacts desk", "template": "invoice"} {
		t.Run(kind, func(t *testing.T) {
			platformStaging(ctx, t)
			_, file := selectionExport(ctx, t, commands.ExportRequest{Select: []commands.ExportSelection{{Kind: kind, Handle: handle}}, Depth: commands.DepthAlone})

			cleanup(t)
			// the role its rules name is here; what it reads is not
			require.NoError(t, store.CreateRole(ctx, defaultStore, &systemTypes.Role{ID: id.Next(), Handle: "sales", Name: "Sales", CreatedAt: time.Now()}))
			err := promoCLIImport(ctx, t, file, commands.ImportOptions{})
			require.ErrorContains(t, err, "references not found")
			require.ErrorContains(t, err, kind)

			require.NoError(t, promoCLIImport(ctx, t, file, commands.ImportOptions{AllowUnresolved: true}))
		})
	}
}

package agentic

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	autService "github.com/crusttech/human/server/automation/service"
	autTypes "github.com/crusttech/human/server/automation/types"
	cmpService "github.com/crusttech/human/server/compose/service"
	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/pkg/rbac"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_permission_tools.go, in the
// same order.

type (
	// permRow is one resource of a version with its capabilities.
	permRow struct {
		Kind       string
		ID         string
		Module     string
		Name       string
		RecordPage bool
		verbs      permVerbs

		// owned are the non-compose resources the row's operations name that
		// the version owns; globals are the operations on resources every
		// project shares that the row may take.
		owned   map[string]bool
		globals map[permOp]bool
	}

	permRowItem struct {
		Kind       string            `json:"kind"`
		ID         string            `json:"id,omitempty"`
		Module     string            `json:"module,omitempty"`
		Name       string            `json:"name,omitempty"`
		RecordPage bool              `json:"recordPage,omitempty"`
		Verbs      map[string]string `json:"verbs"`
		Scopes     map[string]string `json:"scopes,omitempty"`
	}

	// permissionTracer is the part of a component's access controller that
	// resolves a role's access to resources.
	permissionTracer interface {
		Trace(ctx context.Context, userID uint64, roles []uint64, rr ...string) ([]*rbac.Trace, error)
	}

	permResourceArg struct {
		Kind   string `json:"kind"`
		Ref    string `json:"ref"`
		Module string `json:"module"`
		// ID is the "id" system_project_permission_lookup lists a resource
		// under, taken as its ref.
		ID string `json:"id"`
	}
)

// projectPermissions are the calls the permission tools make; a variable so
// tests can stand in for the services and RBAC.
var projectPermissions = struct {
	rows  func(ctx context.Context, p *sysTypes.Project, kind string) ([]*permRow, error)
	row   func(ctx context.Context, p *sysTypes.Project, arg permResourceArg) (*permRow, error)
	trace func(ctx context.Context, roleID uint64, resources []string) (map[permOp]string, []string)
	owner func(ctx context.Context, roleID uint64, ensure bool) (uint64, error)
	rules func(roleID uint64) map[permOp]string
	holds func(ctx context.Context, resource, op string) bool
	write func(ctx context.Context, roleID uint64, rules []permRule) error
}{
	rows:  versionPermRows,
	row:   versionPermRow,
	trace: traceRole,
	owner: ownerRole,
	rules: roleRules,
	holds: callerHolds,
	write: writeRoleRules,
}

// roleAccess is the role's access to the resources, and its owner role's to
// the scoped ops: from the owner role's own rules, since a context role
// cannot be traced on a wildcard resource.
func roleAccess(ctx context.Context, roleID uint64, resources []string) (map[permOp]string, []string) {
	access, failed := projectPermissions.trace(ctx, roleID, resources)

	ownerID, err := projectPermissions.owner(ctx, roleID, false)
	if err != nil {
		return access, append(failed, "owner role: "+err.Error())
	}

	var rules map[permOp]string
	if ownerID != 0 {
		rules = projectPermissions.rules(ownerID)
	}
	for _, res := range resources {
		for _, op := range []string{"read", "update", "delete"} {
			o := permOp{Resource: res, Op: op}
			if s, ok := rules[o]; ok {
				access[ownOp(o)] = s
			} else {
				access[ownOp(o)] = permInherit
			}
		}
	}
	return access, failed
}

func (h *projectHandler) permissionLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, toolkit.Errf("project lookup", err)
	}

	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	roles := st.roles
	ref, err := toolkit.Ref(args, "role")
	if err != nil {
		return nil, err
	}
	if ref = strings.TrimSpace(ref); ref != "" {
		r, err := st.endUserRole(p, ref)
		if err != nil {
			return nil, err
		}
		roles = sysTypes.RoleSet{r}
	}

	kind := strings.TrimSpace(toolkit.Str(args, "kind"))
	if kind != "" && !contains(permissionKinds, kind) {
		return nil, fmt.Errorf("kind must be one of %s", strings.Join(permissionKinds, ", "))
	}

	rows, err := projectPermissions.rows(ctx, p, kind)
	if err != nil {
		return nil, err
	}

	limit := int(toolkit.Page(args).Limit)
	truncated := len(rows) > limit
	if truncated {
		rows = rows[:limit]
	}

	var resources []string
	for _, r := range rows {
		resources = append(resources, opResources(r.verbs.all())...)
	}

	type roleItem struct {
		RoleID     string        `json:"roleID"`
		Name       string        `json:"name"`
		Resources  []permRowItem `json:"resources"`
		Unreadable []string      `json:"unreadable,omitempty"`
	}

	out := make([]roleItem, 0, len(roles))
	for _, role := range roles {
		access, failed := roleAccess(ctx, role.ID, resources)
		item := roleItem{RoleID: idStr(role.ID), Name: role.Name, Resources: make([]permRowItem, 0, len(rows)), Unreadable: failed}
		for _, r := range rows {
			item.Resources = append(item.Resources, r.item(lookupAccess(access)))
		}
		out = append(out, item)
	}

	res := map[string]any{"projectID": idStr(p.ID), "roles": out}
	if truncated {
		res["truncated"] = true
	}
	if len(roles) == 0 {
		res["note"] = "the version has no end-user role; create one with system_project_role_create on the draft"
	}
	return toolkit.JSONResultWith(res, map[string]string{"url": projectSectionURL(p.ID, "build", "permissions")})
}

func (h *projectHandler) permissionAllow(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.permissionChange(ctx, req, true)
}

func (h *projectHandler) permissionRevoke(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.permissionChange(ctx, req, false)
}

// permissionChange allows or revokes one capability of one end-user role.
func (h *projectHandler) permissionChange(ctx context.Context, req mcp.CallToolRequest, allow bool) (*mcp.CallToolResult, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, err
	}

	p, err := requireDraftProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	roleRef, err := toolkit.ReqRef(args, "role")
	if err != nil {
		return nil, err
	}
	st, err := loadEndUsers(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	role, err := st.endUserRole(p, strings.TrimSpace(roleRef))
	if err != nil {
		return nil, err
	}

	var target permResourceArg
	present, err := decodeJSONArg(args, "resource", `a JSON object {"kind":"module","ref":"<ID or handle>"}`, &target)
	if err != nil {
		return nil, err
	}
	if !present || strings.TrimSpace(target.Kind) == "" {
		return nil, toolkit.Requiredf(`resource is required: {"kind":"module","ref":"<ID or handle>"}`)
	}
	target.Kind, target.Ref, target.Module = strings.TrimSpace(target.Kind), strings.TrimSpace(target.Ref), strings.TrimSpace(target.Module)
	if target.Ref == "" {
		target.Ref = strings.TrimSpace(target.ID)
	}

	row, err := projectPermissions.row(ctx, p, target)
	if err != nil {
		return nil, err
	}

	verb := strings.TrimSpace(toolkit.Str(args, "verb"))
	v, ok := row.verbs.verbs[verb]
	if !ok {
		return nil, fmt.Errorf("a %s offers %s, not %q", row.Kind, strings.Join(row.verbs.order, ", "), verb)
	}

	scope := strings.TrimSpace(toolkit.Str(args, "scope"))
	switch {
	case scope == "" || scope == scopeAll:
	case scope != scopeOwn:
		return nil, fmt.Errorf("scope must be all or own, not %q", scope)
	case !allow:
		return nil, fmt.Errorf("scope is for system_project_permission_allow: a revoke takes the capability away in both scopes")
	case v.Scoped == nil:
		return nil, fmt.Errorf("scope own is only for a module's view, edit and delete, not %s on a %s", verb, row.Kind)
	}

	resources := opResources(row.verbs.all())
	access, failed := roleAccess(ctx, role.ID, resources)
	if !allow && len(failed) > 0 {
		return nil, fmt.Errorf("cannot read what role %q holds on %s, so a revoke cannot tell which shared operations to keep; nothing was changed", role.Name, strings.Join(failed, ", "))
	}

	plan := togglePlan(row.verbs, verb, allow, lookupAccess(access), scope)
	if err = planInVersion(plan, p.Config.NamespaceID, row); err != nil {
		return nil, err
	}
	for _, r := range plan {
		if !projectPermissions.holds(ctx, r.Resource, r.Operation) {
			return nil, toolkit.WithCode(fmt.Errorf(
				"permission allow refused: you do not hold %q on %s yourself, and a permission can only be passed on by someone who holds it. Nothing was changed",
				r.Operation, r.Resource,
			), toolkit.CodeForbidden, "an administrator, or someone who holds the permission, sets it; no change to the arguments will")
		}
	}

	if err = writePlan(ctx, role.ID, plan); err != nil {
		return nil, toolkit.Errf("permission change", err)
	}

	after, _ := roleAccess(ctx, role.ID, resources)
	note := "people already signed in get the change when they sign in again"
	if row.Kind == "field" {
		note = "a field follows its module's view and edit; hiding it is a deny on that field, which wins over any other role the person holds. " + note
	}
	return toolkit.JSONResultWith(map[string]any{
		"projectID": idStr(p.ID),
		"roleID":    idStr(role.ID),
		"role":      role.Name,
		"resource":  row.item(lookupAccess(after)),
		"note":      note,
	}, map[string]string{"url": projectSectionURL(p.ID, "build", "permissions")})
}

// planInVersion refuses a rule naming anything but the version's own
// resources and the globals its row may take.
func planInVersion(plan []permRule, namespaceID uint64, row *permRow) error {
	for _, r := range plan {
		if row.globals[permOp{Resource: r.Resource, Op: r.Operation}] || row.owned[r.Resource] {
			continue
		}
		if namespacedPermTypes[rbac.ResourceType(r.Resource)] {
			if _, ids := rbac.ParseResourceID(r.Resource); len(ids) > 0 && ids[0] == namespaceID && namespaceID != 0 {
				continue
			}
		}
		return fmt.Errorf("permission set refused: %s on %s is outside the project version; nothing was changed", r.Operation, r.Resource)
	}
	return nil
}

// namespacedPermTypes are the compose kinds whose first path segment is the
// namespace that owns them.
var namespacedPermTypes = map[string]bool{
	cmpTypes.NamespaceResourceType:   true,
	cmpTypes.ModuleResourceType:      true,
	cmpTypes.ModuleFieldResourceType: true,
	cmpTypes.RecordResourceType:      true,
	cmpTypes.PageResourceType:        true,
	cmpTypes.PageLayoutResourceType:  true,
	cmpTypes.ChartResourceType:       true,
}

func (r *permRow) item(access accessOf) permRowItem {
	it := permRowItem{Kind: r.Kind, ID: r.ID, Module: r.Module, Name: r.Name, RecordPage: r.RecordPage, Verbs: map[string]string{}}
	for _, k := range r.verbs.order {
		v := r.verbs.verbs[k]
		it.Verbs[k] = verbState(v, access)
		if v.Scoped != nil && it.Verbs[k] != permDeny && it.Verbs[k] != permUnknown {
			if it.Scopes == nil {
				it.Scopes = map[string]string{}
			}
			it.Scopes[k] = verbScope(v, access)
		}
	}
	return it
}

func lookupAccess(m map[permOp]string) accessOf {
	return func(o permOp) (string, bool) {
		s, ok := m[o]
		return s, ok
	}
}

func opResources(ops []permOp) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ops))
	for _, o := range ops {
		if !seen[o.Resource] {
			seen[o.Resource] = true
			out = append(out, o.Resource)
		}
	}
	return out
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// --- RBAC ---

// traceRole reads the role's access to every operation on the resources, per
// component; the components that could not be read are returned by name.
func traceRole(ctx context.Context, roleID uint64, resources []string) (map[permOp]string, []string) {
	byComponent := map[string][]string{}
	seen := map[string]bool{}
	for _, r := range resources {
		if !seen[r] {
			seen[r] = true
			byComponent[permComponent(r)] = append(byComponent[permComponent(r)], r)
		}
	}

	access := map[permOp]string{}
	var failed []string
	for _, c := range components() {
		list := byComponent[c.name]
		if len(list) == 0 {
			continue
		}
		t, ok := c.ac.(permissionTracer)
		if !ok {
			failed = append(failed, c.name)
			continue
		}
		traces, err := t.Trace(ctx, 0, []uint64{roleID}, list...)
		if err != nil {
			failed = append(failed, c.name+": "+err.Error())
			continue
		}
		for _, tr := range traces {
			if tr == nil {
				continue
			}
			access[permOp{Resource: tr.Resource, Op: tr.Operation}] = tr.Access.String()
		}
	}
	return access, failed
}

// ownerRole is the owner role of a role, created when ensure is set and it
// has none; 0 when it has none.
func ownerRole(ctx context.Context, roleID uint64, ensure bool) (uint64, error) {
	var (
		r   *sysTypes.Role
		err error
	)
	if ensure {
		r, err = sysService.DefaultRole.EnsureOwnerRole(ctx, roleID)
	} else {
		r, err = sysService.DefaultRole.OwnerRoleOf(ctx, roleID)
	}
	if err != nil || r == nil {
		return 0, err
	}
	return r.ID, nil
}

// roleRules are a role's rules as written, by resource and operation.
func roleRules(roleID uint64) map[permOp]string {
	out := map[permOp]string{}
	for _, r := range rbac.Global().FindRulesByRoleID(roleID) {
		out[permOp{Resource: r.Resource, Op: r.Operation}] = r.Access.String()
	}
	return out
}

// writePlan writes a toggle plan: the own rules to the role's owner role,
// made when one of them allows, the rest to the role.
func writePlan(ctx context.Context, roleID uint64, plan []permRule) error {
	var (
		base, own []permRule
		ensure    bool
	)
	for _, r := range plan {
		if r.Own {
			own = append(own, r)
			ensure = ensure || r.Access == permAllow
		} else {
			base = append(base, r)
		}
	}

	if len(own) > 0 {
		ownerID, err := projectPermissions.owner(ctx, roleID, ensure)
		if err != nil {
			return err
		}
		if ownerID != 0 {
			if err = projectPermissions.write(ctx, ownerID, own); err != nil {
				return err
			}
		}
	}

	if len(base) == 0 {
		return nil
	}
	return projectPermissions.write(ctx, roleID, base)
}

// writeRoleRules writes the role's rules through the component owning each.
func writeRoleRules(ctx context.Context, roleID uint64, rules []permRule) error {
	byComponent := map[string][]*rbac.Rule{}
	acs := map[string]permissionAccessControl{}
	for _, r := range rules {
		target := roleID
		c, ok := componentFor(r.Resource)
		if !ok {
			return fmt.Errorf("no component owns %s", r.Resource)
		}
		access := rbac.Inherit
		switch r.Access {
		case permAllow:
			access = rbac.Allow
		case permDeny:
			access = rbac.Deny
		}
		byComponent[c.name] = append(byComponent[c.name], &rbac.Rule{RoleID: target, Resource: r.Resource, Operation: r.Operation, Access: access})
		acs[c.name] = c.ac
	}
	for name, rr := range byComponent {
		if err := acs[name].Grant(ctx, rr...); err != nil {
			return err
		}
	}
	return nil
}

// --- the version's resources ---

// versionPermRows lists every resource of the version as a permission row,
// in the console's group order; kind narrows to one kind.
func versionPermRows(ctx context.Context, p *sysTypes.Project, kind string) ([]*permRow, error) {
	ns := p.Config.NamespaceID
	nsStr := idStr(ns)
	want := func(k string) bool { return kind == "" || kind == k }
	all := filter.Paging{Limit: 500}

	var out []*permRow

	if want("app") && ns != 0 {
		row, err := appRow(ctx, p)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}

	if want("module") && ns != 0 {
		set, _, err := cmpService.DefaultModule.Find(ctx, cmpTypes.ModuleFilter{NamespaceID: ns, Paging: all})
		if err != nil {
			return nil, toolkit.Errf("module list", err)
		}
		for _, m := range set {
			out = append(out, &permRow{Kind: "module", ID: idStr(m.ID), Name: firstOf(m.Name, m.Handle), verbs: recordVerbs(nsStr, idStr(m.ID))})
		}
	}

	// Field rows only when asked for: one per field of every module.
	if kind == "field" && ns != 0 {
		set, _, err := cmpService.DefaultModule.Find(ctx, cmpTypes.ModuleFilter{NamespaceID: ns, Paging: all})
		if err != nil {
			return nil, toolkit.Errf("module list", err)
		}
		for _, m := range set {
			for _, f := range m.Fields {
				out = append(out, fieldRow(nsStr, m, f))
			}
		}
	}

	if want("page") && ns != 0 {
		set, _, err := cmpService.DefaultPage.Find(ctx, cmpTypes.PageFilter{NamespaceID: ns, Paging: all})
		if err != nil {
			return nil, toolkit.Errf("page list", err)
		}
		for _, pg := range set {
			out = append(out, pageRow(nsStr, pg))
		}
	}

	if want("agent") {
		set, _, err := sysService.DefaultAgent.Search(ctx, sysTypes.AgentFilter{ProjectID: p.ID, Paging: all})
		if err != nil {
			return nil, toolkit.Errf("agent list", err)
		}
		for _, a := range set {
			out = append(out, ownedRow("agent", idStr(a.ID), firstOf(a.Meta.Short, a.Handle), agentVerbs(idStr(a.ID))))
		}
	}

	if want("chatbot") {
		set, _, err := sysService.DefaultChatbot.Search(ctx, sysTypes.ChatbotFilter{ProjectID: p.ID, Paging: all})
		if err != nil {
			return nil, toolkit.Errf("chatbot list", err)
		}
		for _, c := range set {
			out = append(out, ownedRow("chatbot", idStr(c.ID), firstOf(c.Name, c.Handle), chatbotVerbs(idStr(c.ID))))
		}
	}

	if want("taq") {
		f := projectTAQCountFilter(p.ID)
		f.Paging = all
		set, _, err := autService.DefaultNgAutomation.Search(ctx, f)
		if err != nil {
			return nil, toolkit.Errf("TAQ list", err)
		}
		for _, t := range set {
			out = append(out, ownedRow("taq", idStr(t.ID), taqLabel(t), taqVerbs(idStr(t.ID))))
		}
	}

	if want("workflow") {
		f := projectWorkflowCountFilter(p.ID)
		f.Paging = all
		set, _, err := autService.DefaultWorkflow.Search(ctx, f)
		if err != nil {
			return nil, toolkit.Errf("workflow list", err)
		}
		for _, w := range set {
			out = append(out, ownedRow("workflow", idStr(w.ID), workflowLabel(w), workflowVerbs(idStr(w.ID))))
		}
	}

	if want("application") {
		set, _, err := sysService.DefaultApplication.Search(ctx, sysTypes.ApplicationFilter{ProjectID: p.ID, Paging: all})
		if err != nil {
			return nil, toolkit.Errf("application list", err)
		}
		for _, a := range set {
			out = append(out, ownedRow("application", idStr(a.ID), a.Name, customAppVerbs(idStr(a.ID))))
		}
	}

	return out, nil
}

// versionPermRow resolves one resource of the version.
func versionPermRow(ctx context.Context, p *sysTypes.Project, arg permResourceArg) (*permRow, error) {
	var (
		ns    = p.Config.NamespaceID
		nsStr = idStr(ns)
		kind  = arg.Kind
		ref   = arg.Ref
	)

	if kind != "app" && ref == "" {
		return nil, toolkit.Requiredf("resource.ref is required for a %s: its ID as a string or its handle", kind)
	}
	if ns == 0 && (kind == "app" || kind == "module" || kind == "field" || kind == "page") {
		return nil, fmt.Errorf("project %s has no namespace", projectName(p))
	}

	switch kind {
	case "app":
		return appRow(ctx, p)

	case "module":
		m, err := cmpService.DefaultModule.FindByAny(ctx, ns, ref)
		if err != nil {
			return nil, fmt.Errorf("no module %q in project %s's namespace; system_project_module_lookup lists them: %w", ref, projectName(p), err)
		}
		if m.NamespaceID != ns {
			return nil, fmt.Errorf("module %q is not in project %s's namespace", ref, projectName(p))
		}
		return &permRow{Kind: "module", ID: idStr(m.ID), Name: firstOf(m.Name, m.Handle), verbs: recordVerbs(nsStr, idStr(m.ID))}, nil

	case "field":
		if arg.Module == "" {
			return nil, toolkit.Requiredf(`resource.module is required for a field: {"kind":"field","module":"<module ID or handle>","ref":"<field name or ID>"}`)
		}
		m, err := cmpService.DefaultModule.FindByAny(ctx, ns, arg.Module)
		if err != nil {
			return nil, fmt.Errorf("no module %q in project %s's namespace; system_project_module_lookup lists them: %w", arg.Module, projectName(p), err)
		}
		if m.NamespaceID != ns {
			return nil, fmt.Errorf("module %q is not in project %s's namespace", arg.Module, projectName(p))
		}
		for _, f := range m.Fields {
			if f.Name == ref || idStr(f.ID) == ref {
				return fieldRow(nsStr, m, f), nil
			}
		}
		return nil, fmt.Errorf("module %q has no field %q", firstOf(m.Name, m.Handle), ref)

	case "page":
		var (
			pg  *cmpTypes.Page
			err error
		)
		if id, perr := strconv.ParseUint(ref, 10, 64); perr == nil {
			pg, err = cmpService.DefaultPage.FindByID(ctx, ns, id)
		} else {
			pg, err = cmpService.DefaultPage.FindByHandle(ctx, ns, ref)
		}
		if err != nil {
			return nil, fmt.Errorf("no page %q in project %s's namespace; system_project_page_lookup lists them: %w", ref, projectName(p), err)
		}
		if pg.NamespaceID != ns {
			return nil, fmt.Errorf("page %q is not in project %s's namespace", ref, projectName(p))
		}
		return pageRow(nsStr, pg), nil

	case "agent":
		id, err := agentInProject(ctx, p.ID, ref)
		if err != nil {
			return nil, err
		}
		return ownedRow("agent", idStr(id), ref, agentVerbs(idStr(id))), nil

	case "chatbot":
		id, err := chatbotInProject(ctx, p.ID, ref)
		if err != nil {
			return nil, err
		}
		return ownedRow("chatbot", idStr(id), ref, chatbotVerbs(idStr(id))), nil

	case "taq":
		id, err := taqInProject(ctx, p.ID, ref)
		if err != nil {
			return nil, err
		}
		return ownedRow("taq", idStr(id), ref, taqVerbs(idStr(id))), nil

	case "workflow":
		id, err := workflowInProject(ctx, p.ID, ref)
		if err != nil {
			return nil, err
		}
		return ownedRow("workflow", idStr(id), ref, workflowVerbs(idStr(id))), nil

	case "application":
		id, err := applicationInProject(ctx, p.ID, ref)
		if err != nil {
			return nil, err
		}
		return ownedRow("application", idStr(id), ref, customAppVerbs(idStr(id))), nil
	}

	return nil, fmt.Errorf("resource.kind must be one of %s", strings.Join(permissionKinds, ", "))
}

// appRow is the app row: the version's namespace and the global entry
// application, whose read and access, with the compose component's namespace
// listing, are the only global operations a project role is given.
func appRow(ctx context.Context, p *sysTypes.Project) (*permRow, error) {
	entry, err := entryApplicationID(ctx)
	if err != nil {
		return nil, err
	}
	return appRowFor(p.Config.NamespaceID, entry), nil
}

func appRowFor(namespaceID uint64, entryAppID string) *permRow {
	row := &permRow{
		Kind:  "app",
		Name:  "Application access",
		verbs: appVerbs(idStr(namespaceID), entryAppID),
		globals: map[permOp]bool{
			pop(permRes.composeComponent, "namespaces.search"): true,
		},
	}
	if entryAppID != "" {
		row.globals[pop(permRes.application(entryAppID), "read")] = true
		row.globals[pop(permRes.application(entryAppID), "access")] = true
	}
	return row
}

// entryApplicationID is the application end-users open a project's namespace
// in, or empty when the instance has none.
var entryApplicationID = func(ctx context.Context) (string, error) {
	set, _, err := sysService.DefaultApplication.Search(ctx, sysTypes.ApplicationFilter{Paging: filter.Paging{Limit: 500}})
	if err != nil {
		return "", toolkit.Errf("application list", err)
	}
	for _, a := range set {
		if a.Unify != nil && a.Unify.Url == entryAppURL && a.DeletedAt == nil && a.ProjectID == 0 {
			return idStr(a.ID), nil
		}
	}
	return "", nil
}

func fieldRow(ns string, m *cmpTypes.Module, f *cmpTypes.ModuleField) *permRow {
	return &permRow{
		Kind: "field", ID: idStr(f.ID), Module: idStr(m.ID), Name: firstOf(f.Label, f.Name),
		verbs: fieldVerbs(ns, idStr(m.ID), idStr(f.ID)),
	}
}

func pageRow(ns string, pg *cmpTypes.Page) *permRow {
	return &permRow{
		Kind: "page", ID: idStr(pg.ID), Name: firstOf(pg.Title, pg.Handle), RecordPage: pg.ModuleID != 0,
		verbs: pageVerbs(ns, idStr(pg.ID)),
	}
}

// ownedRow is a row over a resource the version owns by its project column;
// every operation it takes names that resource.
func ownedRow(kind, id, name string, verbs permVerbs) *permRow {
	row := &permRow{Kind: kind, ID: id, Name: name, verbs: verbs, owned: map[string]bool{}, globals: map[permOp]bool{}}
	shared := map[permOp]bool{}
	for _, k := range verbs.order {
		for _, o := range verbs.verbs[k].Shares {
			shared[o] = true
			row.globals[o] = true
		}
	}
	for _, o := range verbs.all() {
		if !shared[o] {
			row.owned[o.Resource] = true
		}
	}
	return row
}

func taqLabel(t *autTypes.NgAutomation) string {
	if t.Meta != nil && t.Meta.Short != "" {
		return t.Meta.Short
	}
	return t.Handle
}

func workflowLabel(w *autTypes.Workflow) string {
	if w.Meta != nil && w.Meta.Name != "" {
		return w.Meta.Name
	}
	return w.Handle
}

func firstOf(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

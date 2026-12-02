package agentic

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/iconargs"
	"strconv"
	"strings"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in project_auth_client_tools.go, in the
// same order.

// projectAuthClients are the calls the project auth client tools make; a
// variable so tests can stand in for the services.
var projectAuthClients = struct {
	lookup    func(ctx context.Context, id uint64) (*sysTypes.AuthClient, error)
	search    func(ctx context.Context, f sysTypes.AuthClientFilter) (sysTypes.AuthClientSet, sysTypes.AuthClientFilter, error)
	create    func(ctx context.Context, c *sysTypes.AuthClient) (*sysTypes.AuthClient, error)
	update    func(ctx context.Context, c *sysTypes.AuthClient) (*sysTypes.AuthClient, error)
	delete    func(ctx context.Context, id uint64) error
	isDefault func(c *sysTypes.AuthClient) bool
	findGroup func(ctx context.Context, ref string) (*sysTypes.UserGroup, error)
}{
	lookup: func(ctx context.Context, id uint64) (*sysTypes.AuthClient, error) {
		return sysService.DefaultAuthClient.LookupByID(ctx, id)
	},
	search: func(ctx context.Context, f sysTypes.AuthClientFilter) (sysTypes.AuthClientSet, sysTypes.AuthClientFilter, error) {
		return sysService.DefaultAuthClient.Search(ctx, f)
	},
	create: func(ctx context.Context, c *sysTypes.AuthClient) (*sysTypes.AuthClient, error) {
		return sysService.DefaultAuthClient.Create(ctx, c)
	},
	update: func(ctx context.Context, c *sysTypes.AuthClient) (*sysTypes.AuthClient, error) {
		return sysService.DefaultAuthClient.Update(ctx, c)
	},
	delete: func(ctx context.Context, id uint64) error {
		return sysService.DefaultAuthClient.DeleteByID(ctx, id)
	},
	isDefault: func(c *sysTypes.AuthClient) bool {
		return sysService.DefaultAuthClient.IsDefaultClient(c)
	},
	findGroup: func(ctx context.Context, ref string) (*sysTypes.UserGroup, error) {
		return sysService.DefaultUserGroup.FindByAny(ctx, ref)
	},
}

// authClientGrants are the OAuth2 grants a project's auth client may take.
var authClientGrants = []string{"authorization_code", "client_credentials"}

func (h *projectHandler) authClientLookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, p, err := authClientProjectArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.Ref(args, "authClient")
	if err != nil {
		return nil, err
	}
	if ref != "" {
		client, err := projectAuthClient(ctx, p, ref)
		if err != nil {
			return nil, err
		}
		return toolkit.JSONResultWith(client, projectAuthClientLinks(p))
	}

	f := sysTypes.AuthClientFilter{ProjectID: p.RootProjectID(), Handle: toolkit.Str(args, "handle")}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}
	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := projectAuthClients.search(ctx, f)
	if err != nil {
		return nil, toolkit.Errf("auth client list", err)
	}

	items := make([]authClientItem, 0, len(set))
	for _, client := range set {
		if client.ProjectID != p.RootProjectID() {
			continue
		}
		items = append(items, projectAuthClientItem(client))
	}

	return toolkit.JSONResultWith(map[string]any{
		"projectID":      idStr(p.ID),
		"authClients":    items,
		"nextPageCursor": out.NextPage,
	}, projectAuthClientLinks(p))
}

// authClientCreate is the one project handler that returns a credential: the
// secret generated during create is never readable again through any tool.
func (h *projectHandler) authClientCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, p, err := authClientProjectArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	name, err := toolkit.ReqStr(args, "name")
	if err != nil {
		return nil, err
	}

	client := &sysTypes.AuthClient{
		ProjectID:   p.RootProjectID(),
		Handle:      toolkit.Str(args, "handle"),
		ValidGrant:  strings.TrimSpace(toolkit.Str(args, "validGrant")),
		RedirectURI: toolkit.Str(args, "redirectURI"),
		Scope:       toolkit.Str(args, "scope"),
		Enabled:     true,
		Trusted:     toolkit.Bool(args, "trusted"),
		Meta: &sysTypes.AuthClientMeta{
			Name:        name,
			Description: toolkit.Str(args, "description"),
		},
		Security: &sysTypes.AuthClientSecurity{},
	}
	if err = authClientGrantArg(client.ValidGrant); err != nil {
		return nil, err
	}
	if err = iconargs.Apply(args, &client.Meta.Icon, &client.Meta.Color); err != nil {
		return nil, err
	}

	if _, ok := args["enabled"]; ok {
		client.Enabled = toolkit.Bool(args, "enabled")
	}
	if client.ValidFrom, err = optTime(args, "validFrom"); err != nil {
		return nil, err
	}
	if client.ExpiresAt, err = optTime(args, "expiresAt"); err != nil {
		return nil, err
	}

	if ref := strings.TrimSpace(toolkit.Str(args, "impersonateUser")); ref != "" {
		u, err := projectMembers.findUser(ctx, ref)
		if err != nil {
			return nil, toolkit.Errf("impersonated user lookup", err)
		}
		client.Security.ImpersonateUser = u.ID
	}
	if client.ValidGrant == "client_credentials" && client.Security.ImpersonateUser == 0 {
		return nil, toolkit.Requiredf("impersonateUser is required for a client_credentials client: an end-user (system_project_end_user_lookup) or a member (system_project_member_lookup) of the project")
	}

	if ref := strings.TrimSpace(toolkit.Str(args, "userGroup")); ref != "" {
		g, err := projectAuthClients.findGroup(ctx, ref)
		if err != nil {
			return nil, toolkit.Errf("user group lookup", err)
		}
		client.Security.UserGroup = g.ID
	}

	if err = authClientRoleArgs(ctx, args, p, client.Security); err != nil {
		return nil, err
	}
	if client.Labels, err = labelargs.Apply(ctx, args, p.ID, client); err != nil {
		return nil, err
	}

	res, err := projectAuthClients.create(ctx, client)
	if err != nil {
		return nil, toolkit.Errf("auth client creation", err)
	}

	return toolkit.JSONResultWith(res, withNote(projectAuthClientLinks(p),
		"the 'secret' above is shown here and nowhere else — no tool reads it back or regenerates one. Record it now; a lost secret means creating a new client."))
}

func (h *projectHandler) authClientUpdate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, p, err := authClientProjectArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "authClient")
	if err != nil {
		return nil, err
	}
	client, err := projectAuthClient(ctx, p, ref)
	if err != nil {
		return nil, err
	}

	// Absent leaves a field alone; present-and-empty clears it. Security is
	// handed back as it was read.
	if v, ok := args["handle"]; ok {
		client.Handle, _ = v.(string)
	}
	if v, ok := args["validGrant"]; ok {
		s, _ := v.(string)
		if err = authClientGrantArg(strings.TrimSpace(s)); err != nil {
			return nil, err
		}
		client.ValidGrant = strings.TrimSpace(s)
	}
	if v, ok := args["redirectURI"]; ok {
		client.RedirectURI, _ = v.(string)
	}
	if v, ok := args["scope"]; ok {
		client.Scope, _ = v.(string)
	}
	if _, ok := args["enabled"]; ok {
		client.Enabled = toolkit.Bool(args, "enabled")
	}
	if _, ok := args["trusted"]; ok {
		client.Trusted = toolkit.Bool(args, "trusted")
	}

	if client.Meta == nil {
		client.Meta = &sysTypes.AuthClientMeta{}
	}
	if v, ok := args["name"]; ok {
		client.Meta.Name, _ = v.(string)
	}
	if v, ok := args["description"]; ok {
		client.Meta.Description, _ = v.(string)
	}
	if err = iconargs.Apply(args, &client.Meta.Icon, &client.Meta.Color); err != nil {
		return nil, err
	}

	if v, ok := args["validFrom"]; ok {
		if s, _ := v.(string); s == "" {
			client.ValidFrom = nil
		} else if client.ValidFrom, err = optTime(args, "validFrom"); err != nil {
			return nil, err
		}
	}
	if v, ok := args["expiresAt"]; ok {
		if s, _ := v.(string); s == "" {
			client.ExpiresAt = nil
		} else if client.ExpiresAt, err = optTime(args, "expiresAt"); err != nil {
			return nil, err
		}
	}

	if client.Labels, err = labelargs.Apply(ctx, args, p.ID, client); err != nil {
		return nil, err
	}

	if client.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	res, err := projectAuthClients.update(ctx, client)
	if err != nil {
		return nil, toolkit.Errf("auth client update", err)
	}

	// Update returns the stored row, secret included.
	return toolkit.JSONResultWith(withoutSecret(res), projectAuthClientLinks(p))
}

func (h *projectHandler) authClientDelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, p, err := authClientProjectArgs(ctx, req)
	if err != nil {
		return nil, err
	}

	ref, err := toolkit.ReqRef(args, "authClient")
	if err != nil {
		return nil, err
	}
	client, err := projectAuthClient(ctx, p, ref)
	if err != nil {
		return nil, err
	}

	if err = projectAuthClients.delete(ctx, client.ID); err != nil {
		return nil, toolkit.Errf("auth client deletion", err)
	}
	return toolkit.Done("auth client %d of project %s deleted", client.ID, projectName(p)), nil
}

// authClientProjectArgs unwraps the arguments and loads the project named.
func authClientProjectArgs(ctx context.Context, req mcp.CallToolRequest) (map[string]any, *sysTypes.Project, error) {
	args, projectID, err := recordArgs(req)
	if err != nil {
		return nil, nil, err
	}
	p, err := findProject(ctx, projectID)
	if err != nil {
		return nil, nil, toolkit.Errf("project lookup", err)
	}
	return args, p, nil
}

// projectAuthClient resolves a reference — an ID or a handle — to one of the
// project's auth clients, with its secret blanked. A client of any other
// project, or of none, is not found.
func projectAuthClient(ctx context.Context, p *sysTypes.Project, ref string) (*sysTypes.AuthClient, error) {
	root := p.RootProjectID()
	notFound := toolkit.NotFoundf("auth client %q is not an auth client of project %s; system_project_auth_client_lookup lists them", ref, projectName(p))

	if id, err := strconv.ParseUint(ref, 10, 64); err == nil {
		client, err := projectAuthClients.lookup(ctx, id)
		if err != nil {
			return nil, toolkit.Errf("auth client lookup", err)
		}
		if client == nil || client.ProjectID != root {
			return nil, notFound
		}
		return withoutSecret(client), nil
	}

	set, _, err := projectAuthClients.search(ctx, sysTypes.AuthClientFilter{ProjectID: root, Handle: ref})
	if err != nil {
		return nil, toolkit.Errf("auth client lookup", err)
	}

	var match sysTypes.AuthClientSet
	for _, client := range set {
		if client.ProjectID == root {
			match = append(match, client)
		}
	}
	switch len(match) {
	case 0:
		return nil, notFound
	case 1:
		return withoutSecret(match[0]), nil
	default:
		ids := make([]string, 0, len(match))
		for _, client := range match {
			ids = append(ids, idStr(client.ID))
		}
		return nil, fmt.Errorf(
			"auth client %q is ambiguous: %d clients of project %s share that handle (IDs %s) — refer to one by ID",
			ref, len(match), projectName(p), strings.Join(ids, ", "),
		)
	}
}

// authClientGrantArg refuses a grant a project's auth client cannot take;
// empty leaves it unset.
func authClientGrantArg(grant string) error {
	if grant == "" {
		return nil
	}
	for _, g := range authClientGrants {
		if g == grant {
			return nil
		}
	}
	return fmt.Errorf("validGrant %q is not one of %s", grant, strings.Join(authClientGrants, ", "))
}

// authClientRoleArgs reads the permitted, prohibited and forced roles as
// end-user roles of the version a project's auth clients name: the live one,
// or the draft before the first publish.
func authClientRoleArgs(ctx context.Context, args map[string]any, p *sysTypes.Project, sec *sysTypes.AuthClientSecurity) error {
	fields := []struct {
		key string
		dst *[]string
	}{
		{"permittedRoles", &sec.PermittedRoles},
		{"prohibitedRoles", &sec.ProhibitedRoles},
		{"forcedRoles", &sec.ForcedRoles},
	}

	var (
		v  *sysTypes.Project
		st *endUserState
	)
	for _, fld := range fields {
		var refs []string
		present, err := decodeJSONArg(args, fld.key, "a JSON array of role IDs, handles or names", &refs)
		if err != nil {
			return err
		}
		if !present || len(refs) == 0 {
			continue
		}

		if st == nil {
			if v, err = authClientRoleVersion(ctx, p); err != nil {
				return err
			}
			if st, err = endUserRoleState(ctx, v); err != nil {
				return err
			}
		}

		roles, err := st.endUserRoleRefs(v, refs)
		if err != nil {
			return err
		}
		for _, r := range roles {
			*fld.dst = append(*fld.dst, idStr(r.ID))
		}
	}
	return nil
}

// authClientRoleVersion is the version whose end-user roles a project's auth
// clients name: the live one, or the draft before the first publish.
func authClientRoleVersion(ctx context.Context, p *sysTypes.Project) (*sysTypes.Project, error) {
	set, err := listRevisions(ctx, p.ID)
	if err != nil {
		return nil, toolkit.Errf("project version list", err)
	}

	var draft *sysTypes.Project
	for _, v := range set {
		switch v.Status {
		case sysTypes.ProjectStatusActive:
			return v, nil
		case sysTypes.ProjectStatusDraft:
			draft = v
		}
	}
	if draft == nil {
		return nil, fmt.Errorf("project %s has neither a live version nor a draft whose end-user roles a client could name", projectName(p))
	}
	return draft, nil
}

// endUserRoleState is the version's end-user roles, without who holds them.
func endUserRoleState(ctx context.Context, v *sysTypes.Project) (*endUserState, error) {
	roles, err := projectEndUsers.roles(ctx, v.ID)
	if err != nil {
		return nil, toolkit.Errf("end-user role list", err)
	}
	st := &endUserState{}
	for _, r := range roles {
		if r.ProjectID == v.ID && r.DeletedAt == nil {
			st.roles = append(st.roles, r)
		}
	}
	return st, nil
}

// withoutSecret blanks the client's secret; only create hands one back.
func withoutSecret(c *sysTypes.AuthClient) *sysTypes.AuthClient {
	if c != nil {
		c.Secret = ""
	}
	return c
}

// projectAuthClientItem is a project client in list mode; see authClientItem
// for why it carries no secret.
func projectAuthClientItem(c *sysTypes.AuthClient) authClientItem {
	item := authClientItem{
		src:          c,
		AuthClientID: idStr(c.ID),
		Handle:       c.Handle,
		Enabled:      c.Enabled,
		IsDefault:    projectAuthClients.isDefault(c),
		ValidFrom:    c.ValidFrom,
		ExpiresAt:    c.ExpiresAt,
		DeletedAt:    c.DeletedAt,
		Labels:       labelargs.Keys(c.Labels),
	}
	if c.Meta != nil {
		item.Name = c.Meta.Name
	}
	return item
}

func projectAuthClientLinks(p *sysTypes.Project) map[string]string {
	return map[string]string{"url": projectSectionURL(p.ID, "build", "clients")}
}

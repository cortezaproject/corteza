package agentic

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/system/agentic/labelargs"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/mark3labs/mcp-go/mcp"
)

// Declarations for these handlers are in user_tools.go, in the same order.
type userHandler struct {
	reg toolRegistrar
}

func UserHandler(reg toolRegistrar) *userHandler {
	h := &userHandler{reg: reg}
	h.register()
	return h
}

// userItem is the compact projection returned by list mode. Single-item lookups
// return the service type unchanged; lists must not, because meta and settings
// per row are noise when the caller is picking one user out of many.
type userItem struct {
	src         toolkit.Resource
	UserID      string     `json:"userID"`
	Email       string     `json:"email"`
	Handle      string     `json:"handle"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	SuspendedAt *time.Time `json:"suspendedAt"`
	DeletedAt   *time.Time `json:"deletedAt"`
	Labels      []string   `json:"labels,omitempty"`
}

func (h *userHandler) lookup(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// Reference param is never Required, so an empty ref means "list".
	ref, err := toolkit.Ref(args, "user")
	if err != nil {
		return nil, err
	} else if ref != "" {
		u, err := sysService.DefaultUser.FindByAny(ctx, callerUserRef(ctx, ref))
		if err != nil {
			return nil, toolkit.Errf("user lookup", err)
		}
		return h.one(ctx, u)
	}

	// an ID passed as the search text fetches that person, as 'user' would
	if id, ok := queryUserID(toolkit.Str(args, "query")); ok {
		if u, err := sysService.DefaultUser.FindByID(ctx, id); err == nil {
			return h.one(ctx, u)
		}
	}

	kind := sysTypes.UserKind(toolkit.Str(args, "kind"))
	if kind != sysTypes.NormalUser && kind != sysTypes.SystemUser {
		return nil, fmt.Errorf("invalid kind: expected \"\" for ordinary users or %q for system users, got %q", sysTypes.SystemUser, kind)
	}

	f := sysTypes.UserFilter{
		Query:    toolkit.Str(args, "query"),
		Email:    toolkit.Str(args, "email"),
		Handle:   toolkit.Str(args, "handle"),
		Username: toolkit.Str(args, "username"),
		Kind:     kind,
		AllKinds: toolkit.Bool(args, "allKinds"),
	}

	// Both default to StateExcluded, so deleted and suspended users are hidden
	// unless the caller opts in.
	if toolkit.Bool(args, "includeDeleted") {
		f.Deleted = filter.StateInclusive
	}
	if toolkit.Bool(args, "includeSuspended") {
		f.Suspended = filter.StateInclusive
	}
	if f.Labels, err = labelargs.Filter(args); err != nil {
		return nil, err
	}

	if ref, err := toolkit.Ref(args, "role"); err != nil {
		return nil, err
	} else if ref != "" {
		r, err := sysService.DefaultRole.FindByAny(ctx, ref)
		if err != nil {
			return nil, toolkit.Errf("role lookup", err)
		}
		f.RoleID = []string{strconv.FormatUint(r.ID, 10)}
	}

	if ref, err := toolkit.Ref(args, "userGroup"); err != nil {
		return nil, err
	} else if ref != "" {
		g, err := sysService.DefaultUserGroup.FindByAny(ctx, ref)
		if err != nil {
			return nil, toolkit.Errf("user group lookup", err)
		}
		f.UserGroupID = g.ID
	}

	page := toolkit.Page(args)
	if f.Paging, err = filter.NewPaging(page.Limit, page.Cursor); err != nil {
		return nil, fmt.Errorf("invalid pageCursor: %w", err)
	}

	set, out, err := sysService.DefaultUser.Search(ctx, f)
	if err != nil {
		return nil, userListError(err)
	}

	items := make([]userItem, 0, len(set))
	for _, u := range set {
		items = append(items, userItem{
			src:         u,
			UserID:      strconv.FormatUint(u.ID, 10),
			Email:       u.Email,
			Handle:      u.Handle,
			Name:        u.Name,
			Kind:        string(u.Kind),
			SuspendedAt: u.SuspendedAt,
			DeletedAt:   u.DeletedAt,
			Labels:      labelargs.Keys(u.Labels),
		})
	}

	// Pass the cursor itself, not its String(): String is a human-readable debug
	// rendering ("<id: 123, [FWD]>") while parseCursor expects base64 of the
	// cursor JSON, which is what MarshalJSON emits. json.Marshal renders a nil
	// pointer as null, so the last page is safe.
	return toolkit.JSONResult(map[string]any{
		"users":          items,
		"nextPageCursor": out.NextPage,
	})
}

// one is a user as a lookup by reference returns it: the stored record, its
// link, the roles the person holds and the user group they are in.
func (h *userHandler) one(ctx context.Context, u *sysTypes.User) (*mcp.CallToolResult, error) {
	direct, _, err := sysService.DefaultRole.Search(ctx, sysTypes.RoleFilter{MemberID: u.ID})
	if err != nil {
		return nil, toolkit.Errf("role lookup", err)
	}

	var (
		viaGroup sysTypes.RoleSet
		group    *userGroupRef
	)
	if u.UserGroupID > 0 {
		if viaGroup, _, err = sysService.DefaultRole.Search(ctx, sysTypes.RoleFilter{UserGroupID: u.UserGroupID}); err != nil {
			return nil, toolkit.Errf("role lookup", err)
		}
		group = &userGroupRef{UserGroupID: strconv.FormatUint(u.UserGroupID, 10)}
		if g, err := sysService.DefaultUserGroup.FindByID(ctx, u.UserGroupID); err == nil {
			group.Name = g.Handle
			if g.Meta != nil && g.Meta.Short != "" {
				group.Name = g.Meta.Short
			}
		}
	}

	extra := map[string]any{"roles": userRoles(direct, viaGroup)}
	if group != nil {
		extra["userGroup"] = group
	}
	for k, v := range userLinks(u) {
		extra[k] = v
	}
	return toolkit.JSONResultWithAny(u, extra)
}

type (
	// userRole is a role a person holds, and how: "direct", "group" (through
	// their user group) or "direct and group".
	userRole struct {
		RoleID string `json:"roleID"`
		Name   string `json:"name"`
		Handle string `json:"handle"`
		Via    string `json:"via"`
	}

	// userGroupRef is the user group a person is in; its name only when the
	// caller may read the group.
	userGroupRef struct {
		UserGroupID string `json:"userGroupID"`
		Name        string `json:"name,omitempty"`
	}
)

// queryUserID is the user ID a search text is, when it is nothing but one.
func queryUserID(q string) (uint64, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(q), 10, 64)
	return id, err == nil && id > 0
}

// userRoles is each role of direct and of viaGroup once, in that order, with
// how the person holds it.
func userRoles(direct, viaGroup sysTypes.RoleSet) []userRole {
	var (
		out = []userRole{}
		at  = map[uint64]int{}
	)
	add := func(rr sysTypes.RoleSet, via string) {
		for _, r := range rr {
			if i, ok := at[r.ID]; ok {
				if out[i].Via != via {
					out[i].Via = "direct and group"
				}
				continue
			}
			at[r.ID] = len(out)
			out = append(out, userRole{RoleID: strconv.FormatUint(r.ID, 10), Name: r.Name, Handle: r.Handle, Via: via})
		}
	}
	add(direct, "direct")
	add(viaGroup, "group")
	return out
}

func (h *userHandler) create(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	email, err := toolkit.ReqStr(args, "email")
	if err != nil {
		return nil, err
	}

	u := &sysTypes.User{
		Email:  email,
		Name:   toolkit.Str(args, "name"),
		Handle: toolkit.Str(args, "handle"),
	}
	if u.Labels, err = labelargs.Apply(ctx, args, u.ProjectID, u); err != nil {
		return nil, err
	}

	u, err = sysService.DefaultUser.Create(ctx, u)
	if err != nil {
		return nil, toolkit.Errf("user creation", err)
	}

	extra := userLinks(u)
	extra["invite"] = string(u.Invite())
	return toolkit.JSONResultWith(u, extra)
}

func (h *userHandler) update(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	u, err := resolveUser(ctx, args)
	if err != nil {
		return nil, err
	}

	_, emailGiven := args["email"]
	_, nameGiven := args["name"]

	// Every read path masks in place when the caller may not unmask, and the
	// update below writes the loaded user back: refuse rather than persist a
	// mask over a value the caller was never shown and is not replacing.
	if u.Email == sysService.MaskedEmail && !emailGiven {
		return nil, fmt.Errorf("user update refused: this user's email is masked by the privacy settings for your permissions, and updating would overwrite the real address — pass a replacement email, or ask an administrator with unmask permission")
	}
	if u.Name == sysService.MaskedName && !nameGiven {
		return nil, fmt.Errorf("user update refused: this user's name is masked by the privacy settings for your permissions, and updating would overwrite the real name — pass a replacement name, or ask an administrator with unmask permission")
	}

	// Absent leaves the field alone; present-and-empty clears it. Email is the
	// exception: the service rejects an address that does not parse, so an empty
	// string is refused here with a message that says why rather than surfacing
	// a bare validation error.
	if emailGiven {
		email, _ := args["email"].(string)
		if email == "" {
			return nil, fmt.Errorf("email cannot be cleared: it is the identity the user signs in with, so pass a valid address or omit the field")
		}
		u.Email = email
	}
	if nameGiven {
		u.Name, _ = args["name"].(string)
	}
	if v, ok := args["handle"]; ok {
		u.Handle, _ = v.(string)
	}
	if u.Labels, err = labelargs.Apply(ctx, args, u.ProjectID, u); err != nil {
		return nil, err
	}

	if u.UpdatedAt, err = toolkit.OptTime(args, toolkit.UpdatedAtArg); err != nil {
		return nil, err
	}

	u, err = sysService.DefaultUser.Update(ctx, u)
	if err != nil {
		return nil, toolkit.Errf("user update", err)
	}
	return toolkit.JSONResultWith(u, userLinks(u))
}

func (h *userHandler) delete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	u, err := resolveUser(ctx, args)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultUser.DeleteByID(ctx, u.ID); err != nil {
		return nil, toolkit.Errf("user deletion", err)
	}
	return toolkit.Done("user %d deleted; restore it with system_user_undelete using that ID", u.ID), nil
}

func (h *userHandler) undelete(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// Deleted users are only reachable by ID: the store's handle, email and
	// username lookups all exclude deleted rows, so FindByAny would fail on
	// anything but a numeric reference.
	id, err := toolkit.ReqID(args, "user")
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultUser.UndeleteByID(ctx, id); err != nil {
		return nil, toolkit.Errf("user undeletion", err)
	}
	return toolkit.Done("user %d restored", id), nil
}

func (h *userHandler) suspend(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	u, err := resolveUser(ctx, args)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultUser.Suspend(ctx, u.ID); err != nil {
		return nil, toolkit.Errf("user suspension", err)
	}
	return toolkit.Done("user %d suspended; access tokens revoked", u.ID), nil
}

func (h *userHandler) unsuspend(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	u, err := resolveUser(ctx, args)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultUser.Unsuspend(ctx, u.ID); err != nil {
		return nil, toolkit.Errf("user unsuspension", err)
	}
	return toolkit.Done("user %d unsuspended", u.ID), nil
}

func (h *userHandler) setEmailConfirmed(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, err := toolkit.Args(req)
	if err != nil {
		return nil, err
	}

	// False is a meaningful value here, so an absent argument must not be read
	// as one — the caller has to say which way round they mean it.
	if _, ok := args["confirmed"]; !ok {
		return nil, toolkit.Requiredf("confirmed is required: pass true to mark the address confirmed or false to mark it unconfirmed")
	}
	confirmed := toolkit.Bool(args, "confirmed")

	u, err := resolveUser(ctx, args)
	if err != nil {
		return nil, err
	}

	if err = sysService.DefaultUser.ToggleEmailConfirmation(ctx, u.ID, confirmed); err != nil {
		return nil, toolkit.Errf("user email confirmation change", err)
	}
	if confirmed {
		return toolkit.Done("user %d email marked confirmed", u.ID), nil
	}
	return toolkit.Done("user %d email marked unconfirmed", u.ID), nil
}

// userListError points a caller refused the user list at the one account they
// may always read, their own
func userListError(err error) error {
	wrapped := toolkit.Errf("user list", err)

	var e *errors.Error
	if errors.As(err, &e) {
		if kind, _ := e.MetaValue("type"); strings.HasPrefix(fmt.Sprint(kind), "notAllowedTo") {
			return toolkit.WithCode(wrapped, toolkit.CodeForbidden, `your roles do not allow listing users; to read your own account, call this tool with user: "${userID}"`)
		}
	}

	return wrapped
}

// callerUserRef reads ${userID} as the ID of the user asking, the way a record
// filter does
func callerUserRef(ctx context.Context, ref string) string {
	if strings.TrimSpace(ref) != "${userID}" {
		return ref
	}
	return strconv.FormatUint(auth.GetIdentityFromContext(ctx).Identity(), 10)
}

// resolveUser turns the required 'user' reference — ID, handle or email — into
// a user. Every op but undelete shares it; undelete cannot, because the store
// resolves neither handle nor email to a deleted account.
func resolveUser(ctx context.Context, args map[string]any) (*sysTypes.User, error) {
	ref, err := toolkit.ReqRef(args, "user")
	if err != nil {
		return nil, err
	}

	u, err := sysService.DefaultUser.FindByAny(ctx, ref)
	if err != nil {
		return nil, toolkit.Errf("user lookup", err)
	}
	return u, nil
}

func (i userItem) ItemSource() toolkit.Resource { return i.src }

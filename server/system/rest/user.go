package rest

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoy"
	"github.com/crusttech/human/server/pkg/envoy/resource"
	envoyStore "github.com/crusttech/human/server/pkg/envoy/store"
	"github.com/crusttech/human/server/pkg/envoy/yaml"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
	"github.com/gabriel-vasile/mimetype"
	"github.com/spf13/cast"
)

type (
	User struct {
		user   service.UserService
		role   service.RoleService
		cred   userCredentials
		invite userInviter

		userAc userAccessController
		roleAc roleAccessController
	}

	userPayload struct {
		*types.User

		CanGrant         bool `json:"canGrant"`
		CanUpdateUser    bool `json:"canUpdateUser"`
		CanDeleteUser    bool `json:"canDeleteUser"`
		CanSuspendUser   bool `json:"canSuspendUser"`
		CanUnsuspendUser bool `json:"canUnsuspendUser"`

		CanImpersonateUser bool `json:"canImpersonateUser"`

		// On the answer to a creation only: what became of the invitation
		// email, when one was due.
		Invite types.UserInvite `json:"invite,omitempty"`
	}

	userSetPayload struct {
		Filter types.UserFilter `json:"filter"`
		Set    []*userPayload   `json:"set"`
	}

	credentialPayload struct {
		ID          uint64     `json:"credentialsID,string"`
		OwnerID     uint64     `json:"ownerID,string"`
		Label       string     `json:"label"`
		Kind        string     `json:"kind"`
		Credentials string     `json:"credentials,omitempty"`
		LastUsedAt  *time.Time `json:"lastUsedAt,omitempty"`
		ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
		CreatedAt   time.Time  `json:"createdAt,omitempty"`
		UpdatedAt   *time.Time `json:"updatedAt,omitempty"`
		DeletedAt   *time.Time `json:"deletedAt,omitempty"`
	}

	credentialSetPayload []credentialPayload

	userInviter interface {
		SendInvite(ctx context.Context, u *types.User) error
	}

	userCredentials interface {
		List(ctx context.Context, userID uint64) (cc types.CredentialSet, err error)
		Delete(ctx context.Context, userID, credentialsID uint64) (err error)
	}

	userAccessController interface {
		CanGrant(context.Context) bool

		CanCreateUser(context.Context) bool
		CanImportUsers(context.Context) bool
		CanUpdateUser(context.Context, *types.User) bool
		CanDeleteUser(context.Context, *types.User) bool
		CanSuspendUser(context.Context, *types.User) bool
		CanUnsuspendUser(context.Context, *types.User) bool
		CanImpersonateUser(context.Context, *types.User) bool
	}
)

func (User) New() *User {
	return &User{
		user: service.DefaultUser,
		role: service.DefaultRole,
		cred: service.DefaultCredentials,

		invite: service.DefaultAuth,

		userAc: service.DefaultAccessControl,
		roleAc: service.DefaultAccessControl,
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl User) makeFilter(ctx context.Context, r *request.UserList) (types.UserFilter, error) {
	var (
		err error
		f   = types.UserFilter{
			UserID:    r.UserID,
			RoleID:    r.RoleID,
			Query:     r.Query,
			Email:     r.Email,
			Username:  r.Username,
			Handle:    r.Handle,
			Kind:      r.Kind,
			Labels:    r.Labels,
			Suspended: filter.State(r.Suspended),
			Deleted:   filter.State(r.Deleted),
		}
	)

	// @todo improve this either on the request parsing stage or query building stage
	if len(f.UserID) == 1 && f.UserID[0] == "" {
		f.UserID = nil
	}

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	if r.IncSuspended && f.Suspended == 0 {
		f.Suspended = filter.StateInclusive
	}

	if r.IncDeleted && f.Deleted == 0 {
		f.Deleted = filter.StateInclusive
	}

	return f, nil
}

func (ctrl User) Create(ctx context.Context, r *request.UserCreate) (interface{}, error) {
	user := &types.User{
		Email:  r.Email,
		Name:   r.Name,
		Handle: r.Handle,
		Kind:   r.Kind,
		Labels: r.Labels,
		Meta:   r.Meta,

		UserGroupID: r.UserGroupID,
	}

	res, err := ctrl.user.Create(ctx, user)
	pl, err := ctrl.makePayload(ctx, res, err)
	if pl != nil {
		pl.Invite = res.Invite()
	}

	return pl, err
}

func (ctrl User) Update(ctx context.Context, r *request.UserUpdate) (interface{}, error) {
	user := &types.User{
		ID:        r.UserID,
		Email:     r.Email,
		Name:      r.Name,
		Handle:    r.Handle,
		Kind:      r.Kind,
		Labels:    r.Labels,
		Meta:      r.Meta,
		UpdatedAt: r.UpdatedAt,

		UserGroupID: r.UserGroupID,
	}

	res, err := ctrl.user.Update(ctx, user)
	return ctrl.makePayload(ctx, res, err)
}

func (ctrl User) ProfileAvatar(ctx context.Context, r *request.UserProfileAvatar) (interface{}, error) {
	return api.OK(), ctrl.user.UploadAvatar(ctx, r.UserID, r.Upload)
}

func (ctrl User) ProfileAvatarInitial(ctx context.Context, r *request.UserProfileAvatarInitial) (interface{}, error) {
	return api.OK(), ctrl.user.GenerateAvatar(ctx, r.UserID, r.AvatarBgColor, r.AvatarColor)
}

func (ctrl User) DeleteAvatar(ctx context.Context, r *request.UserDeleteAvatar) (interface{}, error) {
	return api.OK(), ctrl.user.DeleteAvatar(ctx, r.UserID)
}

type (
	patchOp struct {
		Operation string          `json:"op"`
		Path      string          `json:"path"`
		Value     json.RawMessage `json:"value"`
	}
)

// PartialUpdate applies JSON Patch (RFC 6902) replace operations to the stored
// user and saves it through the normal update, so a field no operation names
// keeps its stored value. The paths it takes are a person's own settings and
// the multi-factor and email-confirmed flags.
func (ctrl User) PartialUpdate(ctx context.Context, r *request.UserPartialUpdate) (interface{}, error) {
	u, err := ctrl.user.FindByID(ctx, r.UserID)
	if err != nil {
		return nil, err
	}

	if u.Meta == nil {
		u.Meta = &types.UserMeta{}
	}

	return func(w http.ResponseWriter, r *http.Request) {
		err = func() (err error) {
			var (
				ops = make([]*patchOp, 0)
			)

			if err = json.NewDecoder(r.Body).Decode(&ops); err != nil {
				return err
			}

			for _, p := range ops {
				if p.Operation != "replace" {
					return fmt.Errorf("unsupported operation '%s'", p.Operation)
				}

				var aux interface{}
				if err = json.Unmarshal(p.Value, &aux); err != nil {
					return fmt.Errorf("could not replace value of %s: %w", p.Path, err)
				}

				switch p.Path {
				case "/meta/preferredLanguage":
					u.Meta.PreferredLanguage, err = cast.ToStringE(aux)

				case "/meta/theme":
					u.Meta.Theme, err = cast.ToStringE(aux)

				case "/meta/textDirection":
					u.Meta.TextDirection, err = cast.ToStringE(aux)

				case "/meta/homeApplicationID":
					u.Meta.HomeApplicationID, err = patchID(p.Value)

				case "/meta/onboarding/welcomeDismissedAt",
					"/meta/onboarding/wizardClosedAt",
					"/meta/onboarding/checklistHiddenAt",
					"/meta/onboarding/checklistShownAt":
					err = patchOnboarding(u.Meta, strings.TrimPrefix(p.Path, "/meta/onboarding/"), p.Value)

				case "/meta/securityPolicy/mfa/enforcedEmailOTP":
					u.Meta.SecurityPolicy.MFA.EnforcedEmailOTP, err = cast.ToBoolE(aux)

				case "/meta/securityPolicy/mfa/enforcedTOTP":
					u.Meta.SecurityPolicy.MFA.EnforcedTOTP, err = cast.ToBoolE(aux)

				case "/emailConfirmed":
					// saved on its own, the update does not write it
					if u.EmailConfirmed, err = cast.ToBoolE(aux); err != nil {
						break
					}

					if err = ctrl.user.ToggleEmailConfirmation(ctx, u.ID, u.EmailConfirmed); err != nil {
						return err
					}

				default:
					return fmt.Errorf("unknown path: %s", p.Path)
				}

				if err != nil {
					return fmt.Errorf("could not replace value of %s: %w", p.Path, err)
				}
			}

			u, err = ctrl.user.Update(ctx, u)
			return err
		}()

		if err != nil {
			api.Send(w, r, err)
			return
		}

		api.Send(w, r, u)
	}, nil
}

// patchID reads an ID sent as a string, as the API writes them, or a number
func patchID(raw json.RawMessage) (uint64, error) {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strconv.ParseUint(s, 10, 64)
	}

	var n uint64
	return n, json.Unmarshal(raw, &n)
}

// patchOnboarding sets one home-page moment to the time sent
func patchOnboarding(meta *types.UserMeta, moment string, raw json.RawMessage) error {
	var at time.Time
	if err := json.Unmarshal(raw, &at); err != nil {
		return err
	}

	if meta.Onboarding == nil {
		meta.Onboarding = &types.UserOnboarding{}
	}

	o := meta.Onboarding
	switch moment {
	case "welcomeDismissedAt":
		o.WelcomeDismissedAt = &at
	case "wizardClosedAt":
		o.WizardClosedAt = &at
	case "checklistHiddenAt":
		o.ChecklistHiddenAt = &at
	case "checklistShownAt":
		o.ChecklistShownAt = &at
	}

	return nil
}

func (ctrl User) Suspend(ctx context.Context, r *request.UserSuspend) (interface{}, error) {
	return api.OK(), ctrl.user.Suspend(ctx, r.UserID)
}

func (ctrl User) Unsuspend(ctx context.Context, r *request.UserUnsuspend) (interface{}, error) {
	return api.OK(), ctrl.user.Unsuspend(ctx, r.UserID)
}

func (ctrl User) SetPassword(ctx context.Context, r *request.UserSetPassword) (interface{}, error) {
	return api.OK(), ctrl.user.SetPassword(ctx, r.UserID, r.Password)
}

func (ctrl User) MembershipList(ctx context.Context, r *request.UserMembershipList) (interface{}, error) {
	// only for users that can be read
	if _, err := ctrl.user.FindByID(ctx, r.UserID); err != nil {
		return nil, err
	}

	mm, err := ctrl.role.Membership(ctx, r.UserID)
	if err != nil {
		return nil, err
	}

	rval := make([]string, 0, len(mm))
	for i := range mm {
		// skip roles that can not be read
		if _, err = ctrl.role.FindByID(ctx, mm[i].RoleID); err != nil {
			continue
		}

		rval = append(rval, payload.Uint64toa(mm[i].RoleID))
	}

	return rval, nil
}

func (ctrl User) MembershipAdd(ctx context.Context, r *request.UserMembershipAdd) (interface{}, error) {
	return api.OK(), ctrl.role.MemberAdd(ctx, r.RoleID, r.UserID)
}

func (ctrl User) MembershipRemove(ctx context.Context, r *request.UserMembershipRemove) (interface{}, error) {
	return api.OK(), ctrl.role.MemberRemove(ctx, r.RoleID, r.UserID)
}

func (ctrl *User) TriggerScript(ctx context.Context, r *request.UserTriggerScript) (rsp interface{}, err error) {
	var (
		user *types.User
	)

	if user, err = ctrl.user.FindByID(ctx, r.UserID); err != nil {
		return
	}

	// @todo implement same behaviour as we have on record - user+oldUser
	err = corredor.Service().Exec(ctx, r.Script, corredor.ExtendScriptArgs(event.UserOnManual(user, user), r.Args))
	return user, err

}

// SendInvite emails the user a link to set a password and sign in; it takes
// the permission to update that user.
func (ctrl *User) SendInvite(ctx context.Context, r *request.UserSendInvite) (interface{}, error) {
	user, err := ctrl.user.FindByID(ctx, r.UserID)
	if err != nil {
		return nil, err
	}

	if !ctrl.userAc.CanUpdateUser(ctx, user) {
		return nil, service.UserErrNotAllowedToUpdate()
	}

	return api.OK(), ctrl.invite.SendInvite(ctx, user)
}

func (ctrl *User) SessionsRemove(ctx context.Context, r *request.UserSessionsRemove) (rsp interface{}, err error) {
	var (
		user *types.User
	)

	if user, err = ctrl.user.FindByID(ctx, r.UserID); err != nil {
		return
	}

	if err = ctrl.user.DeleteAuthSessionsByUserID(ctx, user.ID); err != nil {
		return
	}

	if err = ctrl.user.DeleteAuthTokensByUserID(ctx, user.ID); err != nil {
		return
	}

	return
}

func (ctrl *User) ListCredentials(ctx context.Context, r *request.UserListCredentials) (rsp interface{}, err error) {
	cc, err := ctrl.cred.List(ctx, r.UserID)
	if err != nil {
		return
	}

	// @todo some credentials need to be accessible from the front-end; consider
	// something less error prone, for now this is ok
	out := make(credentialSetPayload, len(cc))
	for i, c := range cc {
		out[i] = credentialPayload{
			ID:          c.ID,
			OwnerID:     c.OwnerID,
			Label:       c.Label,
			Kind:        c.Kind,
			Credentials: string(c.Credentials),
			LastUsedAt:  c.LastUsedAt,
			ExpiresAt:   c.ExpiresAt,
			CreatedAt:   c.CreatedAt,
			UpdatedAt:   c.UpdatedAt,
			DeletedAt:   c.DeletedAt,
		}
		if !strings.HasPrefix(out[i].Kind, "access-") {
			out[i].Credentials = ""
		}
	}

	return out, nil
}

func (ctrl *User) DeleteCredentials(ctx context.Context, r *request.UserDeleteCredentials) (rsp interface{}, err error) {
	return true, ctrl.cred.Delete(ctx, r.UserID, r.CredentialsID)
}

// Export exports users with optional role membership and related roles
//
// @note this is a temporary implementation; it will be reworked when we rework Envoy and related bits.
func (ctrl *User) Export(ctx context.Context, r *request.UserExport) (rsp interface{}, err error) {
	// Users
	uu, err := ctrl.user.Export(ctx)
	if err != nil {
		return
	}

	// Roles, read only for the membership they name
	roleIndex := make(map[uint64]*types.Role)
	roleResIndex := make(map[uint64]resource.Interface)
	if r.InclRoleMembership {
		var rr types.RoleSet
		rr, _, err = ctrl.role.Search(ctx, types.RoleFilter{Paging: filter.Paging{Limit: 0}})
		if err != nil {
			return
		}
		for _, r := range rr {
			roleIndex[r.ID] = r
		}
	}

	// Membership
	resources := make(resource.InterfaceSet, 0, len(uu))
	var membership types.RoleMemberSet
	for _, u := range uu {
		usrRes := resource.NewUser(u)

		if r.InclRoleMembership {
			membership, err = ctrl.role.Membership(ctx, u.ID)
			if err != nil {
				return
			}

			aux := make(types.RoleSet, 0, 2)

			for _, m := range membership {
				if _, ok := roleResIndex[m.RoleID]; !ok {
					// If it's not here then it was probably deleted/archived
					// @todo consider adding a flag to control what happens on
					//       archived/deleted resources
					if _, ok := roleIndex[m.RoleID]; !ok {
						continue
					}

					roleResIndex[m.RoleID] = resource.NewRole(roleIndex[m.RoleID])
					if r.InclRoles {
						resources = append(resources, roleResIndex[m.RoleID])
					}
				}
				aux = append(aux, roleIndex[m.RoleID])
			}

			usrRes.AddRoles(aux...)
		}

		resources = append(resources, usrRes)
	}

	// Encode
	ye := yaml.NewYamlEncoder(&yaml.EncoderConfig{})
	bld := envoy.NewBuilder(ye)
	g, err := bld.Build(ctx, resources...)
	if err != nil {
		return nil, err
	}

	err = envoy.Encode(ctx, g, ye)
	if err != nil {
		return
	}

	// make archive
	buf := bytes.NewBuffer(nil)
	w := zip.NewWriter(buf)

	var (
		f  io.Writer
		bb []byte
	)
	for _, s := range ye.Stream() {
		// @todo generalize when needed
		f, err = w.Create(fmt.Sprintf("%s.yaml", s.Resource))
		if err != nil {
			return
		}

		bb, err = ioutil.ReadAll(s.Source)
		if err != nil {
			return
		}

		_, err = f.Write(bb)
		if err != nil {
			return
		}
	}

	err = w.Close()
	if err != nil {
		return
	}
	return ctrl.serve(ctx, fmt.Sprintf("%s.zip", r.Filename), bytes.NewReader(buf.Bytes()), nil)
}

// Import imports users with optional role membership and related roles
//
// @note this is a temporary implementation; it will be reworked when we rework Envoy and related bits.
func (ctrl *User) Import(ctx context.Context, r *request.UserImport) (rsp interface{}, err error) {
	if !ctrl.userAc.CanImportUsers(ctx) {
		err = service.UserErrNotAllowedToImport()
		return
	}
	if !ctrl.userAc.CanCreateUser(ctx) {
		err = fmt.Errorf("cannot import users: not allowed to create users")
		return
	}
	if !ctrl.roleAc.CanCreateRole(ctx) {
		err = fmt.Errorf("cannot import users: not allowed to create roles")
		return
	}

	// Parse inputs
	f, err := r.Upload.Open()
	if err != nil {
		return
	}
	defer f.Close()

	mt, err := mimetype.DetectReader(f)
	if err != nil {
		return
	}
	_, err = f.Seek(0, 0)
	if err != nil {
		return
	}

	if !mt.Is("application/zip") {
		err = fmt.Errorf("cannot import users: unsupported file format")
		return
	}

	// un-archive
	archive, err := zip.NewReader(f, r.Upload.Size)
	if err != nil {
		return
	}

	// decode with Envoy
	yd := yaml.Decoder()
	nn := make([]resource.Interface, 0, 10)
	var mm []resource.Interface
	for _, archF := range archive.File {
		if archF.FileInfo().IsDir() {
			continue
		}
		var f io.ReadCloser

		f, err = archF.Open()
		if err != nil {
			return
		}
		defer f.Close()

		mm, err = yd.Decode(ctx, f, nil)
		if err != nil {
			return
		}
		nn = append(nn, mm...)
	}

	// Validate
	for _, n := range nn {
		switch n.ResourceType() {
		case types.UserResourceType,
			types.RoleResourceType:
			continue

		default:
			err = fmt.Errorf("cannot import users: invalid resource provided: %s", n.ResourceType())
			return
		}
	}

	if err = ctrl.checkImportedMemberships(ctx, nn); err != nil {
		return
	}

	se := envoyStore.NewStoreEncoder(service.DefaultStore, dal.Service(), &envoyStore.EncoderConfig{
		OnExisting: resource.Skip,
	})

	bld := envoy.NewBuilder(se)
	g, err := bld.Build(ctx, nn...)
	if err != nil {
		return
	}

	err = envoy.Encode(ctx, g, se)
	return api.OK(), err
}

// checkImportedMemberships refuses an import that places a user in an existing
// role the caller could not add them to by hand. A membership names a role by
// ID, handle or name, and so does any role in the import it matches, since an
// imported role that already exists is not created but used.
func (ctrl *User) checkImportedMemberships(ctx context.Context, nn []resource.Interface) error {
	var roles []resource.Interface
	for _, n := range nn {
		if n.ResourceType() == types.RoleResourceType {
			roles = append(roles, n)
		}
	}

	for _, n := range nn {
		u, ok := n.(*resource.User)
		if !ok {
			continue
		}

		for _, m := range u.RoleMembership {
			ii := m.Clone()
			for _, r := range roles {
				if r.Identifiers().HasAny(m) {
					ii = ii.Add(r.Identifiers()...)
				}
			}

			for _, i := range ii {
				rl, err := existingRole(ctx, i)
				if err != nil {
					return err
				}
				if rl == nil {
					continue
				}
				if err = ctrl.role.CheckMemberAdd(ctx, rl.ID); err != nil {
					return fmt.Errorf("cannot import users: not allowed to add members to role %q: %w", firstNonEmpty(rl.Handle, rl.Name), err)
				}
			}
		}
	}

	return nil
}

// existingRole is the stored role an import identifier names, by ID, handle
// or name; nil when there is none
func existingRole(ctx context.Context, i string) (*types.Role, error) {
	s := service.DefaultStore

	if id, err := strconv.ParseUint(i, 10, 64); err == nil && id > 0 {
		if rl, err := store.LookupRoleByID(ctx, s, id); err == nil {
			return rl, nil
		} else if !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
	}

	if rl, err := store.LookupRoleByHandle(ctx, s, i); err == nil {
		return rl, nil
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}

	rr, _, err := store.SearchRoles(ctx, s, types.RoleFilter{Name: i})
	if err != nil || len(rr) == 0 {
		return nil, err
	}
	return rr[0], nil
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func (ctrl User) makePayload(ctx context.Context, res *types.User, err error) (*userPayload, error) {
	if err != nil || res == nil {
		return nil, err
	}

	pl := &userPayload{
		User: res,

		CanGrant: ctrl.userAc.CanGrant(ctx),

		CanUpdateUser:    ctrl.userAc.CanUpdateUser(ctx, res),
		CanDeleteUser:    ctrl.userAc.CanDeleteUser(ctx, res),
		CanSuspendUser:   ctrl.userAc.CanSuspendUser(ctx, res),
		CanUnsuspendUser: ctrl.userAc.CanUnsuspendUser(ctx, res),

		CanImpersonateUser: ctrl.userAc.CanImpersonateUser(ctx, res),
	}

	return pl, nil
}

func (ctrl User) makeFilterPayload(ctx context.Context, rr types.UserSet, f types.UserFilter, err error) (*userSetPayload, error) {
	if err != nil {
		return nil, err
	}

	out := &userSetPayload{Filter: f, Set: make([]*userPayload, len(rr))}
	for i := range rr {
		out.Set[i], _ = ctrl.makePayload(ctx, rr[i], nil)
	}

	return out, nil
}

func (ctrl User) serve(ctx context.Context, fn string, archive io.ReadSeeker, err error) (interface{}, error) {
	if err != nil {
		return nil, err
	}

	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Add("Content-Disposition", "attachment; filename="+fn)

		http.ServeContent(w, req, fn, time.Now(), archive)
	}, nil
}

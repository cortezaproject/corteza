package service

import (
	"context"
	"fmt"
	"github.com/crusttech/human/server/pkg/scope"
	"io"
	"mime/multipart"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	internalAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// What a user's email and name read as to a caller the privacy mask hides
// them from
const (
	MaskedEmail = "####.#######@######.###"
	MaskedName  = "##### ##########"
)

type (
	userServices struct {
		settings     *types.AppSettings
		auth         userAuth
		eventbus     eventDispatcher
		opt          UserOptions
		preloaded    map[string]*types.User
		att          AttachmentService
		groups       userGroupTree
		defaultGroup userDefaultGroup
	}

	// userGroupTree is the live org tree that places each user in one group.
	userGroupTree interface {
		AssignGroupMembers(group id.ID, members ...id.ID) error
		RemoveGroupMembers(group id.ID, members ...id.ID) error
	}

	// userDefaultGroup resolves the group a new user without one is placed in.
	userDefaultGroup interface {
		DefaultUserGroupID(ctx context.Context) (uint64, error)
	}

	synteticUserDataGen interface {
		Name() string
		Username() string
		Number(int, int) int
	}

	UserOptions struct {
		LimitUsers int
	}

	userAuth interface {
		CheckPasswordStrength(string) bool
		SetPasswordCredentials(context.Context, uint64, string) error
		RemovePasswordCredentials(context.Context, uint64) error
		RemoveAccessTokens(context.Context, *types.User) error
		SendInvite(context.Context, *types.User) error
	}

	withoutInviteKey struct{}

	userAccessController interface {
		CanSearchUsers(context.Context) bool
		CanExportUsers(context.Context) bool
		CanCreateUser(context.Context) bool
		CanReadUser(context.Context, *types.User) bool
		CanUpdateUser(context.Context, *types.User) bool
		CanDeleteUser(context.Context, *types.User) bool
		CanSuspendUser(context.Context, *types.User) bool
		CanUnsuspendUser(context.Context, *types.User) bool
		CanUnmaskEmailOnUser(context.Context, *types.User) bool
		CanUnmaskNameOnUser(context.Context, *types.User) bool
		UnmasksEveryUser(ctx context.Context, op string) bool
		CanSelfApplicationFlag(context.Context) bool
		CanManageMembersOnUserGroup(context.Context, *types.UserGroup) bool
	}

	UserService interface {
		Export(ctx context.Context) (types.UserSet, error)
		FindByEmail(ctx context.Context, email string) (*types.User, error)
		FindByHandle(ctx context.Context, handle string) (*types.User, error)
		FindByID(ctx context.Context, id uint64) (*types.User, error)
		FindByAny(ctx context.Context, identifier interface{}) (*types.User, error)
		Find(context.Context, types.UserFilter) (types.UserSet, types.UserFilter, error)
		Search(context.Context, types.UserFilter) (types.UserSet, types.UserFilter, error)

		Create(ctx context.Context, input *types.User) (*types.User, error)
		Update(ctx context.Context, mod *types.User) (*types.User, error)
		ToggleEmailConfirmation(ctx context.Context, userID uint64, confirm bool) error

		CreateWithAvatar(ctx context.Context, input *types.User, avatar io.Reader) (*types.User, error)
		UpdateWithAvatar(ctx context.Context, mod *types.User, avatar io.Reader) (*types.User, error)

		Delete(ctx context.Context, id uint64) error
		DeleteByID(ctx context.Context, id uint64) error
		Suspend(ctx context.Context, id uint64) error
		Unsuspend(ctx context.Context, id uint64) error
		Undelete(ctx context.Context, id uint64) error
		UndeleteByID(ctx context.Context, id uint64) error

		SetPassword(ctx context.Context, userID uint64, password string) error
		SetUsername(ctx context.Context, userID uint64, username string) error

		DeleteAuthTokensByUserID(ctx context.Context, userID uint64) (err error)
		DeleteAuthSessionsByUserID(ctx context.Context, userID uint64) (err error)

		UploadAvatar(ctx context.Context, userID uint64, Upload *multipart.FileHeader) (err error)
		GenerateAvatar(ctx context.Context, userID uint64, bgColor string, initialColor string) (err error)
		DeleteAvatar(ctx context.Context, id uint64) error
	}
)

func User(opt UserOptions) *user {
	return &user{
		ac:        DefaultAccessControl,
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		services: &userServices{
			eventbus:     eventbus.Service(),
			settings:     CurrentSettings,
			auth:         DefaultAuth,
			opt:          opt,
			preloaded:    make(map[string]*types.User),
			att:          DefaultAttachment,
			groups:       rbac.Global(),
			defaultGroup: DefaultAuthClient,
		},
	}
}

// FindByAny finds user by given identifier (context, id, handle, email)
func (svc user) FindByAny(ctx context.Context, identifier interface{}) (u *types.User, err error) {
	if ctx, ok := identifier.(context.Context); ok {
		identifier = internalAuth.GetIdentityFromContext(ctx).Identity()
	}

	if ID, ok := identifier.(uint64); ok {
		u, err = svc.FindByID(ctx, ID)
	} else if identity, ok := identifier.(internalAuth.Identifiable); ok {
		u, err = svc.FindByID(ctx, identity.Identity())
	} else if strIdentifier, ok := identifier.(string); ok {
		if ID, _ := strconv.ParseUint(strIdentifier, 10, 64); ID > 0 {
			u, err = svc.FindByID(ctx, ID)
		} else if strings.Contains(strIdentifier, "@") {
			u, err = svc.FindByEmail(ctx, strIdentifier)
		} else {
			u, err = svc.FindByHandle(ctx, strIdentifier)
		}
	} else {
		err = UserErrInvalidID()
	}

	if err != nil {
		return
	}

	rr, _, err := store.SearchRoles(ctx, svc.store, types.RoleFilter{Resource: fmt.Sprintf("corteza::system:user/%d", u.ID)})
	if err != nil {
		return nil, err
	}

	u.SetRoles(rr.IDs()...)
	return
}

// Find interacts with backend storage
func (svc user) Find(ctx context.Context, filter types.UserFilter) (uu types.UserSet, f types.UserFilter, err error) {
	return svc.Search(ctx, filter)
}

// Export is every user the caller may read, for one who may export users
func (svc *user) Export(ctx context.Context) (set types.UserSet, err error) {
	aProps := &userActionProps{}

	err = func() error {
		if err = svc.checkScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanExportUsers(ctx) {
			return UserErrNotAllowedToExport()
		}
		set, _, err = svc.onSearch(ctx, types.UserFilter{}, aProps)
		return err
	}()

	return set, svc.recordAction(ctx, aProps, UserActionExport, err)
}

func (svc user) CreateWithAvatar(ctx context.Context, input *types.User, avatar io.Reader) (out *types.User, err error) {
	return svc.Create(ctx, input)
}

func (svc user) UpdateWithAvatar(ctx context.Context, mod *types.User, avatar io.Reader) (out *types.User, err error) {
	return svc.Update(ctx, mod)
}

// Delete soft-deletes a user by ID
func (svc user) Delete(ctx context.Context, userID uint64) error {
	return svc.DeleteByID(ctx, userID)
}

// Undelete restores a soft-deleted user by ID
func (svc user) Undelete(ctx context.Context, userID uint64) error {
	return svc.UndeleteByID(ctx, userID)
}

func (svc user) proc(ctx context.Context, u *types.User, err error) (*types.User, error) {
	if err != nil {
		if errors.IsNotFound(err) {
			return nil, UserErrNotFound()
		}

		return nil, err
	}

	svc.handlePrivateData(ctx, u)

	return u, nil
}

func (svc *user) Get(ctx context.Context, h string) (u *types.User, err error) {
	if svc.services.preloaded[h] == nil {
		svc.services.preloaded[h], err = svc.FindByHandle(ctx, h)
		if err != nil {
			svc.services.preloaded[h] = &types.User{}
			return
		}
	}

	if svc.services.preloaded[h] == nil || svc.services.preloaded[h].ID == 0 {
		return nil, UserErrNotFound()
	}

	return svc.services.preloaded[h], nil
}

func (svc user) checkLimits(ctx context.Context) error {
	if svc.services.opt.LimitUsers == 0 {
		return nil
	}

	if c, err := countValidUsers(ctx, svc.store); err != nil {
		return err
	} else if c >= uint(svc.services.opt.LimitUsers) {
		return UserErrMaxUserLimitReached()
	}

	return nil
}

// Masks (or leaves as-is) private data on user
func (svc user) handlePrivateData(ctx context.Context, u *types.User) {
	if svc.maskEmail(ctx, u) {
		u.Email = MaskedEmail
	}

	if svc.maskName(ctx, u) {
		u.Name = MaskedName
	}
}

// canReadUser answers whether the caller may read u; everybody may read
// themselves
func (svc user) canReadUser(ctx context.Context, u *types.User) bool {
	return isCaller(ctx, u) || svc.ac.CanReadUser(ctx, u)
}

func isCaller(ctx context.Context, u *types.User) bool {
	id := internalAuth.GetIdentityFromContext(ctx).Identity()
	return id != 0 && u != nil && u.ID == id
}

func (svc user) maskEmail(ctx context.Context, u *types.User) bool {
	return svc.services.settings.Privacy.Mask.Email && !isCaller(ctx, u) && !svc.ac.CanUnmaskEmailOnUser(ctx, u)
}

func (svc user) maskName(ctx context.Context, u *types.User) bool {
	return svc.services.settings.Privacy.Mask.Name && !isCaller(ctx, u) && !svc.ac.CanUnmaskNameOnUser(ctx, u)
}

func countValidUsers(ctx context.Context, s store.Users) (c uint, err error) {
	return store.CountUsers(ctx, s, types.UserFilter{Kind: types.NormalUser})
}

// uniqueUserCheck verifies user's email, username and handle
func uniqueUserCheck(ctx context.Context, s store.Storer, u *types.User) (err error) {
	isUnique := func(field string) bool {
		f := types.UserFilter{
			// If user exists and is deleted -- not a dup
			Deleted: filter.StateExcluded,

			// If user exists and is suspended -- duplicate
			Suspended: filter.StateInclusive,
		}

		f.Limit = 1

		switch field {
		case "email":
			if u.Email == "" {
				return true
			}

			f.Email = u.Email

		case "username":
			if u.Username == "" {
				return true
			}

			f.Username = u.Username
		case "handle":
			if u.Handle == "" {
				return true
			}

			f.Handle = u.Handle
		}

		set, _, err := store.SearchUsers(ctx, s, f)
		if err != nil || len(set) > 1 {
			return false
		}

		return len(set) == 0 || set[0].ID == u.ID
	}

	if !isUnique("email") {
		return UserErrEmailNotUnique()
	}

	if !isUnique("username") {
		return UserErrUsernameNotUnique()
	}

	if !isUnique("handle") {
		return UserErrHandleNotUnique()
	}

	return nil
}

func createUserHandle(ctx context.Context, s store.Users, u *types.User) {
	if u.Handle == "" {
		n := []string{
			fmt.Sprintf("%s_%s", u.Name, u.Username),
			regexp.
				MustCompile("(@.*)$").
				ReplaceAllString(u.Email, ""),
		}

		for i := 1; i <= 10; i++ {
			n = append(n, fmt.Sprintf("%s_%s%d", u.Name, u.Username, i))
		}

		u.Handle, _ = handle.Cast(
			func(lookup string) bool {
				e, err := s.LookupUserByHandle(ctx, lookup)
				return err == store.ErrNotFound && (e == nil || e.ID == u.ID)
			},
			n...,
		)
	}
}

func syntheticUser(src synteticUserDataGen) (r *types.User) {
	r = &types.User{
		ID:             nextID(),
		Kind:           types.NormalUser,
		Name:           src.Name(),
		Handle:         "synthetic_" + src.Username(),
		EmailConfirmed: src.Number(0, 1) > 0,

		// Make sure all users are created in the past
		CreatedAt: time.Now().Add(time.Hour * time.Duration(src.Number(100000, 1000000)*-1)),
	}

	r.Email = strings.ToLower(strings.ReplaceAll(r.Name, " ", ".")) + "@synthetic.tld"

	if src.Number(0, 1) > 0 {
		aux := time.Now().Add(time.Hour * time.Duration(src.Number(100, 100000)*-1))
		r.UpdatedAt = &aux
	}

	return
}

// UserInitials are the letters a user without an avatar picture is shown by
func UserInitials(u *types.User) (initial string) {
	var (
		chars string
		parts []string
	)

	if u.Name != "" {
		parts = strings.Fields(u.Name)
		if len(parts) > 2 {
			chars = string(parts[0][0]) + string(parts[1][0]) + string(parts[2][0])
		} else if len(parts) > 1 {
			chars = string(parts[0][0]) + string(parts[1][0])
		} else {
			if len(parts[0]) > 1 {
				chars = string(parts[0][0]) + string(parts[0][1])
			} else {
				chars = string(parts[0][0])
			}
		}
	} else if u.Handle != "" {
		if strings.ContainsAny(u.Handle, "._-") {
			for _, del := range "._-" {
				if strings.Contains(u.Handle, string(del)) {
					parts = strings.Split(u.Handle, string(del))
					break
				}
			}

			chars = string(parts[0][0]) + string(parts[1][0])
		} else {
			chars = string(u.Handle[0])
		}
	} else {
		email := strings.Split(u.Email, "@")
		if strings.ContainsAny(email[0], "._-") {
			for _, del := range "._-" {
				if strings.Contains(email[0], string(del)) {
					parts = strings.Split(email[0], string(del))
					break
				}
			}

			chars = string(parts[0][0]) + string(parts[1][0])
		} else {
			chars = string(email[0][0])
		}
	}

	for _, c := range chars {
		if unicode.IsLetter(c) {
			initial += string(c)
		}
		continue
	}
	if initial == "" {
		initial = "CU"
	}

	initial = strings.ToUpper(initial)

	return
}

// --- on-hooks called by generated wrappers ---

func (svc *user) onLookup(ctx context.Context, ID uint64, aProps *userActionProps) (*types.User, error) {
	u, err := loadUser(ctx, svc.store, ID)
	if u, err = svc.proc(ctx, u, err); err != nil {
		return nil, err
	}

	aProps.setUser(u)

	if !svc.canReadUser(ctx, u) {
		return nil, UserErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, u); err != nil {
		return nil, err
	}

	return u, nil
}

// searchMatcher reports whether a value matches query the way the store's
// search does: anywhere in it, in any case, with % for any run of characters
// and _ for any one
func searchMatcher(query string) func(string) bool {
	var expr strings.Builder
	expr.WriteString("(?is)^.*")
	for _, r := range query {
		switch r {
		case '%':
			expr.WriteString(".*")
		case '_':
			expr.WriteString(".")
		default:
			expr.WriteString(regexp.QuoteMeta(string(r)))
		}
	}
	expr.WriteString(".*$")

	re, err := regexp.Compile(expr.String())
	if err != nil {
		return func(string) bool { return false }
	}
	return re.MatchString
}

func (svc *user) onSearch(ctx context.Context, f types.UserFilter, aProps *userActionProps) (types.UserSet, types.UserFilter, error) {
	f.MaskedEmailsEnabled = svc.services.settings.Privacy.Mask.Email
	f.MaskedNamesEnabled = svc.services.settings.Privacy.Mask.Name
	matches := searchMatcher(f.Query)
	f.Check = func(res *types.User) (bool, error) {
		if !svc.canReadUser(ctx, res) {
			return false, nil
		}

		maskedEmail, maskedName := svc.maskEmail(ctx, res), svc.maskName(ctx, res)

		if maskedEmail && f.Email != "" && strings.EqualFold(res.Email, f.Email) {
			return false, nil
		}

		// A query finds a masked user only through what the caller can see of them
		if f.Query != "" && (maskedEmail || maskedName) {
			seen := matches(res.Handle) || matches(res.Username) ||
				(!maskedEmail && matches(res.Email)) ||
				(!maskedName && matches(res.Name))
			if !seen {
				return false, nil
			}
		}

		return true, nil
	}

	if f.Deleted > 0 {
		// If list with deleted users is requested
		// user must have access permissions to system (ie: is admin)
		//
		// not the best solution but ATM it allows us to have at least
		// some kind of control over who can see deleted users
	}

	var err error
	if f.Sort, err = svc.guardMaskedOrder(ctx, f.Sort, f.PageCursor); err != nil {
		return nil, f, err
	}

	if len(f.Labels) > 0 {
		f.LabeledIDs, err = label.Search(
			ctx,
			svc.store,
			types.User{}.LabelResourceKind(),
			f.Labels,
		)

		if err != nil {
			return nil, f, err
		}

		if len(f.LabeledIDs) == 0 {
			return nil, f, nil
		}
	}

	uu, out, err := store.SearchUsers(ctx, svc.store, f)
	if err != nil {
		return nil, out, err
	}

	if err = label.Load(ctx, svc.store, toLabeledUsers(uu)...); err != nil {
		return nil, out, err
	}

	err = uu.Walk(func(u *types.User) error {
		svc.handlePrivateData(ctx, u)
		return nil
	})

	return uu, out, err
}

func (svc *user) onCreate(ctx context.Context, new *types.User) error {
	if new.Kind == types.SystemUser {
		return UserErrNotAllowedToCreateSystem()
	}

	if !handle.IsValid(new.Handle) {
		return UserErrInvalidHandle()
	}

	if _, err := mail.ParseAddress(new.Email); err != nil {
		return UserErrInvalidEmail()
	}

	if err := svc.checkLimits(ctx); err != nil {
		return err
	}

	if err := svc.services.eventbus.WaitFor(ctx, event.UserBeforeCreate(new, nil)); err != nil {
		return err
	}

	if new.Handle == "" {
		createUserHandle(ctx, DefaultStore, new)
	}

	if err := uniqueUserCheck(ctx, svc.store, new); err != nil {
		return err
	}

	if new.Meta == nil {
		new.Meta = &types.UserMeta{}
	}

	new.ID = nextID()
	new.CreatedAt = *now()
	new.EmailConfirmed = true

	asked := new.UserGroupID
	if err := placeInDefaultGroup(ctx, svc.services.defaultGroup, new); err != nil {
		return err
	}

	if asked != 0 {
		if err := svc.checkGroupChange(ctx, &types.User{ID: new.ID}, asked); err != nil {
			return err
		}
	}

	if err := store.CreateUser(ctx, svc.store, new); err != nil {
		return err
	}

	if err := label.Create(ctx, svc.store, new); err != nil {
		return err
	}

	placeInGroup(ctx, svc.services.groups, new.ID, 0, new.UserGroupID)

	_ = svc.services.eventbus.WaitForEach(ctx, event.UserAfterCreate(new, nil))

	svc.inviteCreated(ctx, new)
	return nil
}

// WithoutInvite marks a creation whose account is due no invitation email:
// one that gets its password where it is created, or one no person signs in
// to.
func WithoutInvite(ctx context.Context) context.Context {
	return context.WithValue(ctx, withoutInviteKey{}, true)
}

// inviteCreated emails a new user their invitation when the settings ask for
// one on every new account and password sign-in is on, and notes on the user
// what became of it. A failed email leaves the account as created; the auth
// service logs the failure.
func (svc *user) inviteCreated(ctx context.Context, u *types.User) {
	internal := svc.services.settings.Auth.Internal
	if svc.services.auth == nil || !internal.Enabled || !internal.SendUserInviteEmail.Enabled {
		return
	}

	if skip, _ := ctx.Value(withoutInviteKey{}).(bool); skip {
		return
	}

	if err := svc.services.auth.SendInvite(ctx, u); err != nil {
		u.SetInvite(types.UserInviteFailed)
		return
	}

	u.SetInvite(types.UserInviteSent)
}

func (svc *user) onUpdate(ctx context.Context, s store.Storer, upd, res *types.User, aProps *userActionProps, before, after func() error) error {
	defer invalidateRbacUser(res.ID)

	if upd.Kind == types.SystemUser || res.Kind == types.SystemUser {
		return UserErrNotAllowedToUpdateSystem()
	}

	if upd.Meta != nil {
		upd.Meta.KeepUnsent(res.Meta)
	}

	if !svc.ac.CanUpdateUser(ctx, res) {
		if upd.ID != internalAuth.GetIdentityFromContext(ctx).Identity() {
			return UserErrNotAllowedToUpdate()
		}

		if ignored := ignoredOnSelfUpdate(res, upd); len(ignored) > 0 {
			// values are kept as they are, leave a trace for the admins
			logger.Default().Warn(
				"ignoring changes of restricted fields on user self-update, permission to update the user is required",
				zap.Uint64("userID", res.ID),
				zap.Strings("fields", ignored),
			)
		}

		// Users can update their own profile (name, handle, meta),
		// everything else requires permissions to update the user
		upd.Email = res.Email
		upd.Username = res.Username
		upd.UserGroupID = res.UserGroupID
		upd.Kind = res.Kind
		upd.Labels = res.Labels
		if upd.Meta != nil {
			keepSecurityPolicy(upd.Meta, res.Meta)
		}
	}

	if _, err := mail.ParseAddress(upd.Email); err != nil {
		return UserErrInvalidEmail()
	}

	if err := before(); err != nil {
		return err
	}

	res.Kind = upd.Kind
	if upd.Meta != nil {
		svc.keepHomeApplication(ctx, upd, res)
		keepAvatar(upd.Meta, res.Meta)
		keepOnboarding(upd.Meta, res.Meta)
		res.Meta = upd.Meta
	}

	if err := svc.services.eventbus.WaitFor(ctx, event.UserBeforeUpdate(upd, res)); err != nil {
		return err
	}

	if err := uniqueUserCheck(ctx, svc.store, res); err != nil {
		return err
	}

	if upd.UserGroupID != res.UserGroupID {
		if err := svc.checkGroupChange(ctx, res, upd.UserGroupID); err != nil {
			return err
		}

		placeInGroup(ctx, svc.services.groups, res.ID, res.UserGroupID, upd.UserGroupID)
	}

	if err := after(); err != nil {
		return err
	}

	_ = svc.services.eventbus.WaitForEach(ctx, event.UserAfterUpdate(upd, res))
	return nil
}

// keepHomeApplication keeps the user's home application as it was when they
// change their own without the permission to pick one.
// keepAvatar carries the stored avatar picture into an update's meta; only an
// upload or a delete of the avatar changes it
func keepAvatar(upd, stored *types.UserMeta) {
	if stored == nil {
		upd.AvatarID, upd.AvatarKind = 0, ""
		return
	}

	upd.AvatarID, upd.AvatarKind = stored.AvatarID, stored.AvatarKind
}

// keepOnboarding carries the stored home-page onboarding into an update's
// meta: a moment the update leaves out keeps its stored value, so a save from
// a client that never read it neither drops nor reopens anything
func keepOnboarding(upd, stored *types.UserMeta) {
	if stored == nil || stored.Onboarding == nil {
		return
	}

	if upd.Onboarding == nil {
		upd.Onboarding = &types.UserOnboarding{}
	}

	keep := func(u **time.Time, s *time.Time) {
		if *u == nil {
			*u = s
		}
	}

	o, so := upd.Onboarding, stored.Onboarding
	keep(&o.WelcomeDismissedAt, so.WelcomeDismissedAt)
	keep(&o.WizardClosedAt, so.WizardClosedAt)
	keep(&o.ChecklistHiddenAt, so.ChecklistHiddenAt)
	keep(&o.ChecklistShownAt, so.ChecklistShownAt)
}

// keepSecurityPolicy carries the stored multi-factor settings into a
// self-update's meta; the auth pages change them, each with its own checks
func keepSecurityPolicy(upd, stored *types.UserMeta) {
	if stored == nil {
		upd.SecurityPolicy = types.UserMeta{}.SecurityPolicy
		return
	}

	upd.SecurityPolicy = stored.SecurityPolicy
}

func (svc *user) keepHomeApplication(ctx context.Context, upd, res *types.User) {
	var was uint64
	if res.Meta != nil {
		was = res.Meta.HomeApplicationID
	}

	if upd.Meta.HomeApplicationID == was || upd.ID != internalAuth.GetIdentityFromContext(ctx).Identity() {
		return
	}

	if svc.ac.CanSelfApplicationFlag(ctx) {
		return
	}

	logger.Default().Warn(
		"ignoring home application change on user self-update, permission to pick one is required",
		zap.Uint64("userID", res.ID),
	)
	upd.Meta.HomeApplicationID = was
}

// ignoredOnSelfUpdate returns restricted fields the update tried to change
//
// Empty values are skipped, clients often send only part of the user
func ignoredOnSelfUpdate(u, upd *types.User) (ff []string) {
	if upd.Email != "" && upd.Email != u.Email {
		ff = append(ff, "email")
	}

	if upd.Username != "" && upd.Username != u.Username {
		ff = append(ff, "username")
	}

	if upd.UserGroupID != 0 && upd.UserGroupID != u.UserGroupID {
		ff = append(ff, "userGroupID")
	}

	if upd.Kind != "" && upd.Kind != u.Kind {
		ff = append(ff, "kind")
	}

	if len(upd.Labels) > 0 && label.Changed(u.Labels, upd.Labels) {
		ff = append(ff, "labels")
	}

	if upd.Meta != nil {
		stored := types.UserMeta{}.SecurityPolicy
		if u.Meta != nil {
			stored = u.Meta.SecurityPolicy
		}

		if upd.Meta.SecurityPolicy != stored {
			ff = append(ff, "meta.securityPolicy")
		}
	}

	return
}

// placeInDefaultGroup gives a new user that arrives without a group the
// default one, and refuses when there is none.
func placeInDefaultGroup(ctx context.Context, dg userDefaultGroup, u *types.User) error {
	if u.UserGroupID != 0 {
		return nil
	}

	groupID, err := dg.DefaultUserGroupID(ctx)
	if err != nil {
		return err
	}
	if groupID == 0 {
		return UserErrNoDefaultUserGroup()
	}

	u.UserGroupID = groupID
	return nil
}

// checkUserGroup refuses a group that does not exist or is deleted; 0 is no group.
func (svc *user) checkUserGroup(ctx context.Context, userGroupID uint64) error {
	if userGroupID == 0 {
		return nil
	}

	g, err := store.LookupUserGroupByID(ctx, svc.store, userGroupID)
	if errors.IsNotFound(err) || (err == nil && g.DeletedAt != nil) {
		return UserGroupErrNotFound()
	}

	return err
}

// checkGroupChange decides whether the caller may move u, still in the group
// they are in, to the group with groupID, by the rules adding them to it as a
// member takes (checkGroupMove); 0 takes them out of their group, which needs
// members.manage on it unless it is the default group
func (svc *user) checkGroupChange(ctx context.Context, u *types.User, groupID uint64) error {
	if groupID == 0 {
		if u.UserGroupID == 0 {
			return nil
		}

		if dg := svc.services.defaultGroup; dg != nil {
			def, err := dg.DefaultUserGroupID(ctx)
			if err != nil || u.UserGroupID == def {
				return err
			}
		}

		cur, err := store.LookupUserGroupByID(ctx, svc.store, u.UserGroupID)
		if errors.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}

		if !svc.ac.CanManageMembersOnUserGroup(ctx, cur) {
			return UserGroupErrNotAllowedToManageMembers()
		}

		return nil
	}

	if err := svc.checkUserGroup(ctx, groupID); err != nil {
		return err
	}

	g, err := store.LookupUserGroupByID(ctx, svc.store, groupID)
	if err != nil {
		return err
	}

	return checkGroupMove(ctx, svc.store, svc.ac, svc.services.defaultGroup, g, u)
}

// placeInGroup moves the user between groups in the live org tree once the
// write is committed.
func placeInGroup(ctx context.Context, tree userGroupTree, userID, from, to uint64) {
	store.AfterCommit(ctx, func() {
		var err error
		switch {
		case to > 0:
			err = tree.AssignGroupMembers(id.MustNumID(to), id.MustNumID(userID))
		case from > 0:
			err = tree.RemoveGroupMembers(id.MustNumID(from), id.MustNumID(userID))
		}

		if err != nil {
			logger.Default().Warn("could not place user in org tree", zap.Uint64("userID", userID), zap.Error(err))
		}
	})
}

func (svc *user) onDelete(ctx context.Context, s store.Storer, res *types.User, aProps *userActionProps) error {
	defer invalidateRbacUser(res.ID)

	if res.Kind == types.SystemUser {
		return UserErrNotAllowedToDelete()
	}

	if !svc.ac.CanDeleteUser(ctx, res) {
		return UserErrNotAllowedToDelete()
	}

	if err := svc.services.eventbus.WaitFor(ctx, event.UserBeforeDelete(nil, res)); err != nil {
		return err
	}

	res.DeletedAt = now()
	if err := store.UpdateUser(ctx, s, res); err != nil {
		return err
	}

	if err := svc.services.auth.RemoveAccessTokens(ctx, res); err != nil {
		return err
	}

	if err := store.DeleteAuthSessionsByUserID(ctx, s, res.ID); err != nil {
		return err
	}

	placeInGroup(ctx, svc.services.groups, res.ID, res.UserGroupID, 0)

	_ = svc.services.eventbus.WaitForEach(ctx, event.UserAfterDelete(nil, res))
	userID := res.ID
	store.AfterCommit(ctx, func() { handOverChatRooms(context.WithoutCancel(ctx), userID) })
	return nil
}

// handOverChatRooms gives the Messaging rooms userID owned alone to someone
// still there; a failure is logged and leaves the person's own change done.
func handOverChatRooms(ctx context.Context, userID uint64) {
	if DefaultChat == nil {
		return
	}
	if err := DefaultChat.HandOver(ctx, userID); err != nil && DefaultLogger != nil {
		DefaultLogger.Named("chat").Warn("could not hand over the rooms of a person who left",
			zap.Uint64("userID", userID), zap.Error(err))
	}
}

func (svc *user) onUndelete(ctx context.Context, s store.Storer, res *types.User, aProps *userActionProps) error {
	defer invalidateRbacUser(res.ID)

	if err := uniqueUserCheck(ctx, svc.store, res); err != nil {
		return err
	}

	if res.Kind == types.SystemUser {
		return UserErrNotAllowedToDelete()
	}

	if err := svc.checkLimits(ctx); err != nil {
		return err
	}

	if !svc.ac.CanDeleteUser(ctx, res) {
		return UserErrNotAllowedToDelete()
	}

	res.DeletedAt = nil
	if err := store.UpdateUser(ctx, s, res); err != nil {
		return err
	}

	placeInGroup(ctx, svc.services.groups, res.ID, 0, res.UserGroupID)
	return nil
}

func (svc *user) onFindByEmail(ctx context.Context, aProps *userActionProps, email string) (*types.User, error) {
	u, err := store.LookupUserByEmail(ctx, svc.store, email)
	if u, err = svc.proc(ctx, u, err); err != nil {
		return nil, err
	}

	aProps.setUser(u)

	if !svc.canReadUser(ctx, u) {
		return nil, UserErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, u); err != nil {
		return nil, err
	}

	return u, nil
}

func (svc *user) onFindByHandle(ctx context.Context, aProps *userActionProps, h string) (*types.User, error) {
	u, err := store.LookupUserByHandle(ctx, svc.store, h)
	if u, err = svc.proc(ctx, u, err); err != nil {
		return nil, err
	}

	aProps.setUser(u)

	if !svc.canReadUser(ctx, u) {
		return nil, UserErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, u); err != nil {
		return nil, err
	}

	return u, nil
}

func (svc *user) onToggleEmailConfirmation(ctx context.Context, aProps *userActionProps, userID uint64, confirmed bool) error {
	defer invalidateRbacUser(userID)

	u, err := loadUser(ctx, svc.store, userID)
	if err != nil {
		return err
	}

	aProps.setUser(u)

	// a person confirms their own email through the link sent to it; marking
	// one confirmed by hand, one's own included, takes update on the person
	self := userID == internalAuth.GetIdentityFromContext(ctx).Identity()
	if (confirmed || !self) && !svc.ac.CanUpdateUser(ctx, u) {
		return UserErrNotAllowedToUpdate()
	}

	u.EmailConfirmed = confirmed
	return store.UpdateUser(ctx, svc.store, u)
}

func (svc *user) onSuspend(ctx context.Context, aProps *userActionProps, userID uint64) error {
	defer invalidateRbacUser(userID)

	u, err := loadUser(ctx, svc.store, userID)
	if err != nil {
		return err
	}

	aProps.setUser(u)

	if u.Kind == types.SystemUser {
		return UserErrNotAllowedToSuspend()
	}

	if !svc.ac.CanSuspendUser(ctx, u) {
		return UserErrNotAllowedToSuspend()
	}

	oldUser := *u
	u.SuspendedAt = now()

	if err = svc.services.eventbus.WaitFor(ctx, event.UserBeforeSuspend(u, &oldUser)); err != nil {
		return err
	}

	if err = store.UpdateUser(ctx, svc.store, u); err != nil {
		return err
	}

	if err = svc.services.auth.RemoveAccessTokens(ctx, u); err != nil {
		return err
	}

	if err = store.DeleteAuthSessionsByUserID(ctx, svc.store, u.ID); err != nil {
		return err
	}

	_ = svc.services.eventbus.WaitForEach(ctx, event.UserAfterSuspend(u, &oldUser))
	handOverChatRooms(context.WithoutCancel(ctx), u.ID)
	return nil
}

func (svc *user) onUnsuspend(ctx context.Context, aProps *userActionProps, userID uint64) error {
	defer invalidateRbacUser(userID)

	u, err := loadUser(ctx, svc.store, userID)
	if err != nil {
		return err
	}

	aProps.setUser(u)

	if u.Kind == types.SystemUser {
		return UserErrNotAllowedToUnsuspend()
	}

	if !svc.ac.CanUnsuspendUser(ctx, u) {
		return UserErrNotAllowedToUnsuspend()
	}

	if err = svc.checkLimits(ctx); err != nil {
		return err
	}

	u.SuspendedAt = nil
	return store.UpdateUser(ctx, svc.store, u)
}

// onSetUsername sets the username, which a generic update leaves as stored:
// it is the login identity a provisioning system (SCIM) manages.
func (svc *user) onSetUsername(ctx context.Context, aProps *userActionProps, userID uint64, username string) error {
	defer invalidateRbacUser(userID)

	u, err := loadUser(ctx, svc.store, userID)
	if err != nil {
		return err
	}

	aProps.setUser(u)

	if !svc.ac.CanUpdateUser(ctx, u) {
		return UserErrNotAllowedToUpdate()
	}

	if u.Username == username {
		return nil
	}

	u.Username = username
	if err = uniqueUserCheck(ctx, svc.store, u); err != nil {
		return err
	}

	u.UpdatedAt = now()
	return store.UpdateUser(ctx, svc.store, u)
}

func (svc *user) onSetPassword(ctx context.Context, aProps *userActionProps, userID uint64, newPassword string) error {
	if err := DenyWhileImpersonating(ctx); err != nil {
		return err
	}

	u, err := loadUser(ctx, svc.store, userID)
	if err != nil {
		return err
	}

	aProps.setUser(u)

	if !svc.ac.CanUpdateUser(ctx, u) {
		return UserErrNotAllowedToUpdate()
	}

	if u.Kind == types.SystemUser {
		return UserErrNotAllowedToUpdateSystem()
	}

	self := internalAuth.GetIdentityFromContext(ctx).Identity() == userID
	if !self {
		if err = svc.services.auth.RemoveAccessTokens(ctx, u); err != nil {
			return err
		}
	}

	if newPassword == "" {
		return svc.services.auth.RemovePasswordCredentials(ctx, userID)
	}

	if !svc.services.auth.CheckPasswordStrength(newPassword) {
		return UserErrPasswordNotSecure()
	}

	return svc.services.auth.SetPasswordCredentials(ctx, userID, newPassword)
}

// canManageSessionsOf gates the two "sign this user out" operations below.
//
// Neither checked anything but userID != 0, so any caller with write capability
// could revoke any user's tokens or sessions — a denial-of-service against an
// arbitrary account, including an administrator's. Revoking is a write against
// the user, so CanUpdateUser is the right bar; a caller signing themselves out
// is always permitted.
func (svc *user) canManageSessionsOf(ctx context.Context, userID uint64) error {
	if userID == 0 {
		return UserErrInvalidID()
	}

	if userID == internalAuth.GetIdentityFromContext(ctx).Identity() {
		return nil
	}

	u, err := store.LookupUserByID(ctx, svc.store, userID)
	if err != nil {
		return err
	}

	if !svc.ac.CanUpdateUser(ctx, u) {
		return UserErrNotAllowedToUpdate()
	}

	return nil
}

func (svc *user) onDeleteAuthTokensByUserID(ctx context.Context, aProps *userActionProps, userID uint64) error {
	if err := DenyWhileImpersonating(ctx); err != nil {
		return err
	}

	if err := svc.canManageSessionsOf(ctx, userID); err != nil {
		return err
	}

	return store.DeleteAuthOA2TokenByUserID(ctx, svc.store, userID)
}

func (svc *user) onDeleteAuthSessionsByUserID(ctx context.Context, aProps *userActionProps, userID uint64) error {
	if err := DenyWhileImpersonating(ctx); err != nil {
		return err
	}

	if err := svc.canManageSessionsOf(ctx, userID); err != nil {
		return err
	}

	return store.DeleteAuthSessionsByUserID(ctx, svc.store, userID)
}

func (svc *user) onCreateSynthetic(ctx context.Context, aProps *userActionProps, src synteticUserDataGen, total uint) error {
	const maxRetries = 10

	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		var retry uint
		for total > 0 || maxRetries < retry {
			err = store.CreateUser(ctx, s, syntheticUser(src))
			if errors.IsDuplicateData(err) {
				retry++
				continue
			}

			if err != nil {
				return
			}

			retry = 0
			total--
		}

		return
	})
}

func (svc *user) onRemoveSynthetic(ctx context.Context, aProps *userActionProps) error {
	var (
		f  = types.UserFilter{Query: "@synthetic.tld"}
		uu types.UserSet
	)

	f.Limit = 1000

	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		for {
			uu, _, err = store.SearchUsers(ctx, s, f)
			if len(uu) == 0 || err != nil {
				return
			}

			for _, u := range uu {
				if !strings.HasPrefix(u.Handle, "synthetic_") {
					continue
				}

				if !strings.HasSuffix(u.Email, "@synthetic.tld") {
					continue
				}

				if err = store.DeleteUser(ctx, s, u); err != nil {
					return
				}
			}
		}
	})
}

func (svc *user) onUploadAvatar(ctx context.Context, aProps *userActionProps, userID uint64, upload *multipart.FileHeader) error {
	u, err := loadUser(ctx, svc.store, userID)
	if err != nil {
		return err
	}
	aProps.setUser(u)

	if userID != internalAuth.GetIdentityFromContext(ctx).Identity() {
		if !svc.ac.CanUpdateUser(ctx, u) {
			return UserErrNotAllowedToUpdate()
		}
	} else if !svc.services.settings.Auth.Internal.ProfileAvatar.Enabled {
		return UserErrOwnAvatarUploadDisabled()
	}

	if u.Meta.AvatarID != 0 {
		if err = svc.services.att.DeleteByID(ctx, u.Meta.AvatarID); err != nil {
			return err
		}
	}

	file, err := upload.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	att, err := svc.services.att.CreateAuthAttachment(
		ctx,
		upload.Filename,
		upload.Size,
		file,
		map[string]string{"key": types.AttachmentKindAvatar},
	)
	if err != nil {
		return err
	}

	u.Meta.AvatarID = att.ID
	u.Meta.AvatarKind = types.AttachmentKindAvatar

	return store.UpdateUser(ctx, svc.store, u)
}

func (svc *user) onDeleteAvatar(ctx context.Context, aProps *userActionProps, userID uint64) error {
	u, err := svc.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	aProps.setUser(u)

	if u.Kind == types.SystemUser {
		return UserErrNotAllowedToDeleteAvatar()
	}

	att, err := svc.services.att.FindByID(ctx, u.Meta.AvatarID)
	if err != nil {
		return err
	}

	if att.Meta.Labels["key"] != types.AttachmentKindAvatar {
		return nil
	}

	if !svc.ac.CanUpdateUser(ctx, u) {
		return UserErrNotAllowedToDeleteAvatar()
	}

	if err = svc.services.att.DeleteByID(ctx, u.Meta.AvatarID); err != nil {
		return err
	}

	u.Meta.AvatarID = 0
	u.Meta.AvatarKind = ""

	return store.UpdateUser(ctx, svc.store, u)
}

func (svc *user) onGenerateAvatar(ctx context.Context, aProps *userActionProps, userID uint64, bgColor string, initialColor string) error {
	u, err := loadUser(ctx, svc.store, userID)
	if err != nil {
		return err
	}

	if userID != internalAuth.GetIdentityFromContext(ctx).Identity() {
		if !svc.ac.CanUpdateUser(ctx, u) {
			return UserErrNotAllowedToUpdate()
		}
	}

	u.Meta.AvatarColor = initialColor
	u.Meta.AvatarBgColor = bgColor

	return store.UpdateUser(ctx, svc.store, u)
}

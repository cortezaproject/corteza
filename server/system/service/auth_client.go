package service

import (
	"context"
	internalAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/payload"
	"github.com/crusttech/human/server/pkg/slice"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
	oauth2def "github.com/go-oauth2/oauth2/v4"
)

type (
	authClientServices struct {
		eventbus eventDispatcher
		opt      options.AuthOpt
	}

	authClientAccessController interface {
		CanSearchAuthClients(context.Context) bool
		CanCreateAuthClient(context.Context) bool
		CanReadAuthClient(context.Context, *types.AuthClient) bool
		CanUpdateAuthClient(context.Context, *types.AuthClient) bool
		CanImpersonateUser(context.Context, *types.User) bool
		CanManageMembersOnRole(context.Context, *types.Role) bool
		CanDeleteAuthClient(context.Context, *types.AuthClient) bool
		CanEditChainSection(context.Context, uint64, ...string) bool
		CanReadInProject(context.Context, uint64) bool
	}
)

// AuthClient is a default authClient service initializer
func AuthClient(s store.Storer, ac authClientAccessController, al actionlog.Recorder, eb eventDispatcher, opt options.AuthOpt) *authClient {
	return &authClient{
		store:     s,
		ac:        ac,
		actionlog: al,
		services: &authClientServices{
			eventbus: eb,
			opt:      opt,
		},
	}
}

// validate also puts a project's client on its chain's root, which the whole
// chain shares it from.
func (svc *authClient) validate(ctx context.Context, new *types.AuthClient) error {
	new.ProjectID = rootProjectID(ctx, svc.store, new.ProjectID)

	if new.Meta == nil || new.Meta.Name == "" {
		return AuthClientErrMissingName()
	}

	if new.ValidGrant == oauth2def.ClientCredentials.String() {
		if new.Security == nil || new.Security.ImpersonateUser == 0 {
			return errors.Internal("auth client security configuration invalid")
		}
	}

	return nil
}

func (svc *authClient) beforeCreate(ctx context.Context, new *types.AuthClient) error {
	if err := svc.services.eventbus.WaitFor(ctx, event.AuthClientBeforeCreate(new, nil)); err != nil {
		return err
	}

	new.Secret = string(rand.Bytes(64))

	if new.Security == nil {
		new.Security = &types.AuthClientSecurity{}
	}

	if err := svc.checkSecurity(ctx, nil, new.Security); err != nil {
		return err
	}

	if err := svc.checkProject(ctx, new); err != nil {
		return err
	}

	if new.Meta == nil {
		new.Meta = &types.AuthClientMeta{}
	}

	return nil
}

func (svc *authClient) onRegenerateSecret(ctx context.Context, aProps *authClientActionProps, ID uint64) (secret string, err error) {
	if err = DenyWhileImpersonating(ctx); err != nil {
		return
	}

	var client *types.AuthClient

	if client, err = svc.lookupByID(ctx, ID); err != nil {
		return "", err
	}

	if !svc.ac.CanUpdateAuthClient(ctx, client) {
		return "", AuthClientErrNotAllowedToUpdate()
	}

	// a new secret is a way in as the client's user, with its forced roles
	if err = svc.checkSecurity(ctx, nil, client.Security); err != nil {
		return "", err
	}

	aProps.setAuthClient(client)

	secret = string(rand.Bytes(64))
	client.Secret = secret

	if err = store.UpdateAuthClient(ctx, svc.store, client); err != nil {
		return "", err
	}

	return secret, nil
}

func (svc *authClient) FindByID(ctx context.Context, ID uint64) (*types.AuthClient, error) {
	return svc.LookupByID(ctx, ID)
}

func (svc *authClient) LookupByID(ctx context.Context, ID uint64) (client *types.AuthClient, err error) {
	var (
		aaProps = &authClientActionProps{authClient: &types.AuthClient{ID: ID}}
	)

	client, err = svc.lookupByID(ctx, ID)

	if client != nil {
		client.Secret = ""
	}

	return client, svc.recordAction(ctx, aaProps, AuthClientActionLookup, err)
}

func (svc *authClient) ExposeSecret(ctx context.Context, ID uint64) (secret string, err error) {
	if err = DenyWhileImpersonating(ctx); err != nil {
		return
	}

	var (
		client  *types.AuthClient
		aaProps = &authClientActionProps{authClient: &types.AuthClient{ID: ID}}
	)

	// secret is as good as the client itself, reading the client is not enough
	client, err = svc.lookupByID(ctx, ID)
	if err == nil && !svc.ac.CanUpdateAuthClient(ctx, client) {
		client, err = nil, AuthClientErrNotAllowedToUpdate()
	}

	// holding the secret of a client that impersonates someone is acting as them
	if err == nil && !svc.canActAsClient(ctx, client) {
		client, err = nil, AuthClientErrNotAllowedToImpersonate()
	}

	if client != nil {
		secret = client.Secret
	}

	return secret, svc.recordAction(ctx, aaProps, AuthClientActionExposeSecret, err)
}

func (svc *authClient) IsDefaultClient(c *types.AuthClient) bool {
	if c == nil {
		return false
	}

	return c.Handle == svc.services.opt.DefaultClient
}

func (svc *authClient) lookupByID(ctx context.Context, ID uint64) (client *types.AuthClient, err error) {
	err = func() error {
		if client, err = loadAuthClient(ctx, svc.store, ID); err != nil {
			return AuthClientErrInvalidID().Wrap(err)
		}

		if !svc.ac.CanReadAuthClient(ctx, client) {
			return AuthClientErrNotAllowedToRead()
		}

		return label.Load(ctx, svc.store, client)
	}()

	return client, err
}

func (svc *authClient) Search(ctx context.Context, af types.AuthClientFilter) (aa types.AuthClientSet, f types.AuthClientFilter, err error) {
	var (
		aaProps = &authClientActionProps{filter: &af}
	)

	af.Check = func(res *types.AuthClient) (bool, error) {
		if !svc.ac.CanReadAuthClient(ctx, res) {
			return false, nil
		}

		return true, nil
	}

	err = func() error {
		// A project's clients are listed to whoever reads the project; each
		// is still checked on its own.
		af.ProjectID = rootProjectID(ctx, svc.store, af.ProjectID)
		if !svc.ac.CanSearchAuthClients(ctx) && !svc.ac.CanReadInProject(ctx, af.ProjectID) {
			return AuthClientErrNotAllowedToSearch()
		}

		if af.Deleted > filter.StateExcluded {
			// deleted auth clients visible only to admins; placeholder for future RBAC check
		}

		if len(af.Labels) > 0 {
			af.LabeledIDs, err = label.Search(
				ctx,
				svc.store,
				types.AuthClient{}.LabelResourceKind(),
				af.Labels,
			)

			if err != nil {
				return err
			}

			if len(af.LabeledIDs) == 0 {
				return nil
			}
		}

		if aa, f, err = store.SearchAuthClients(ctx, svc.store, af); err != nil {
			return err
		}

		if err = label.Load(ctx, svc.store, toLabeledAuthClients(aa)...); err != nil {
			return err
		}

		_ = aa.Walk(func(a *types.AuthClient) error {
			a.Secret = ""
			return nil
		})

		return nil
	}()

	return aa, f, svc.recordAction(ctx, aaProps, AuthClientActionSearch, err)
}

func (svc *authClient) Update(ctx context.Context, upd *types.AuthClient) (res *types.AuthClient, err error) {
	var (
		aaProps                = &authClientActionProps{update: upd}
		defaultClientValidator = func(old, upd *types.AuthClient) error {
			if old.Handle != svc.services.opt.DefaultClient {
				return nil
			}

			if old.Handle != upd.Handle {
				return AuthClientErrUnableToChangeDefaultClientHandle()
			}

			if !upd.Enabled {
				return AuthClientErrUnableToDisableDefaultClient()
			}

			return nil
		}
	)

	err = func() (err error) {
		if upd.ID == 0 {
			return AuthClientErrInvalidID()
		}
		if upd.Meta == nil || upd.Meta.Name == "" {
			return AuthClientErrMissingName()
		}

		if res, err = loadAuthClient(ctx, svc.store, upd.ID); err != nil {
			return
		}

		// The stored labels, for the update to be compared against: an update
		// that carries labels replaces them, one that carries none leaves them.
		if upd.Labels != nil {
			if err = label.Load(ctx, svc.store, res); err != nil {
				return
			}
		}

		aaProps.setAuthClient(res)

		if !svc.ac.CanUpdateAuthClient(ctx, res) {
			return AuthClientErrNotAllowedToUpdate()
		}

		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return AuthClientErrStaleData()
		}

		if err = defaultClientValidator(res, upd); err != nil {
			return err
		}

		if upd.ValidGrant == oauth2def.ClientCredentials.String() {
			if upd.Security == nil || upd.Security.ImpersonateUser == 0 {
				return errors.Internal("auth client security configuration invalid")
			}
		}

		// a client that already impersonates someone is as good as that
		// user; changing it takes the same permission as setting it up
		if !svc.canActAsClient(ctx, res) {
			return AuthClientErrNotAllowedToImpersonate()
		}

		if err = svc.checkSecurity(ctx, res.Security, upd.Security); err != nil {
			return
		}

		if err = svc.checkProject(ctx, &types.AuthClient{ProjectID: res.ProjectID, Security: upd.Security}); err != nil {
			return
		}

		if err = svc.services.eventbus.WaitFor(ctx, event.AuthClientBeforeUpdate(upd, res)); err != nil {
			return
		}

		if err = defaultClientValidator(res, upd); err != nil {
			return err
		}

		res.Handle = upd.Handle
		res.ValidGrant = upd.ValidGrant
		res.RedirectURI = upd.RedirectURI
		res.Scope = upd.Scope
		res.Enabled = upd.Enabled
		res.Trusted = upd.Trusted
		res.ValidFrom = upd.ValidFrom
		res.ExpiresAt = upd.ExpiresAt
		res.UpdatedAt = now()

		if upd.Meta != nil {
			res.Meta = upd.Meta
		}

		if upd.Security != nil {
			res.Security = upd.Security
		}

		if err = store.UpdateAuthClient(ctx, svc.store, res); err != nil {
			return err
		}

		if label.Changed(res.Labels, upd.Labels) {
			if err = label.Update(ctx, svc.store, upd); err != nil {
				return
			}
			res.Labels = upd.Labels
		}

		_ = svc.services.eventbus.WaitForEach(ctx, event.AuthClientAfterUpdate(upd, res))
		return nil
	}()

	return res, svc.recordAction(ctx, aaProps, AuthClientActionUpdate, err)
}

func (svc *authClient) DeleteByID(ctx context.Context, ID uint64) (err error) {
	var (
		aaProps = &authClientActionProps{}
		res     *types.AuthClient
	)

	err = func() (err error) {
		if res, err = loadAuthClient(ctx, svc.store, ID); err != nil {
			return
		}

		aaProps.setAuthClient(res)

		if !svc.ac.CanDeleteAuthClient(ctx, res) {
			return AuthClientErrNotAllowedToDelete()
		}

		if res.Handle == svc.services.opt.DefaultClient {
			return AuthClientErrUnableToDeleteDefaultClient()
		}

		if err = svc.services.eventbus.WaitFor(ctx, event.AuthClientBeforeDelete(nil, res)); err != nil {
			return
		}

		res.DeletedAt = now()
		if err = store.UpdateAuthClient(ctx, svc.store, res); err != nil {
			return
		}

		_ = svc.services.eventbus.WaitForEach(ctx, event.AuthClientAfterDelete(nil, res))
		return nil
	}()

	return svc.recordAction(ctx, aaProps, AuthClientActionDelete, err)
}

// checkSecurity makes sure current user is allowed to impersonate the user and to force the roles set on the client
//
// Client acts as the impersonated user and forces roles on everyone that signs in with it;
// only changed values are checked so that existing clients can still be updated
// canActAsClient tells whether the current user may take over a client that
// impersonates another user: holding its secret or changing it means acting
// as that user, so it takes the impersonate permission on them
func (svc *authClient) canActAsClient(ctx context.Context, c *types.AuthClient) bool {
	if c == nil || c.Security == nil || c.Security.ImpersonateUser == 0 {
		return true
	}

	if c.Security.ImpersonateUser == internalAuth.GetIdentityFromContext(ctx).Identity() {
		return true
	}

	return svc.ac.CanImpersonateUser(ctx, &types.User{ID: c.Security.ImpersonateUser})
}

func (svc *authClient) checkSecurity(ctx context.Context, old, upd *types.AuthClientSecurity) error {
	if upd == nil {
		return nil
	}

	if old == nil {
		old = &types.AuthClientSecurity{}
	}

	if upd.ImpersonateUser != 0 && upd.ImpersonateUser != old.ImpersonateUser && upd.ImpersonateUser != internalAuth.GetIdentityFromContext(ctx).Identity() {
		if !svc.ac.CanImpersonateUser(ctx, &types.User{ID: upd.ImpersonateUser}) {
			return AuthClientErrNotAllowedToImpersonate()
		}
	}

	forced := slice.ToUint64BoolMap(payload.ParseUint64s(old.ForcedRoles))
	for _, roleID := range payload.ParseUint64s(upd.ForcedRoles) {
		if roleID == 0 || forced[roleID] {
			continue
		}

		if !svc.ac.CanManageMembersOnRole(ctx, &types.Role{ID: roleID}) {
			return AuthClientErrNotAllowedToForceRoles()
		}
	}

	return nil
}

// DefaultUserGroupID is the user group a new user is placed in.
func (svc *authClient) DefaultUserGroupID(ctx context.Context) (uint64, error) {
	return DefaultUserGroupID(ctx, svc.store, svc.services.opt)
}

// DefaultUserGroupID is the user group a new user is placed in: the group the
// default auth client puts people who sign up through it in, else the
// AUTH_DEFAULT_SUB_USER_GROUP group, else the AUTH_DEFAULT_USER_GROUP one;
// 0 when none of them exists.
func DefaultUserGroupID(ctx context.Context, s store.Storer, opt options.AuthOpt) (uint64, error) {
	c, err := store.LookupAuthClientByHandle(ctx, s, opt.DefaultClient)
	if err != nil && !errors.IsNotFound(err) {
		return 0, err
	}

	if c != nil && c.DeletedAt == nil && c.Security != nil && c.Security.UserGroup != 0 {
		g, err := store.LookupUserGroupByID(ctx, s, c.Security.UserGroup)
		if err != nil && !errors.IsNotFound(err) {
			return 0, err
		}
		if g != nil && g.DeletedAt == nil {
			return g.ID, nil
		}
	}

	for _, h := range []string{opt.DefaultSubUserGroup, opt.DefaultUserGroup} {
		if h == "" {
			continue
		}

		g, err := store.LookupUserGroupByHandle(ctx, s, h)
		if errors.IsNotFound(err) {
			continue
		}
		if err != nil {
			return 0, err
		}

		return g.ID, nil
	}

	return 0, nil
}

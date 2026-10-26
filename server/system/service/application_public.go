package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

const (
	// The limits a public application gets when its settings name none.
	ApplicationPublicCallsPerMinute  = 30
	ApplicationPublicWritesPerMinute = 10

	applicationPublicMaxCallsPerMinute = 600
)

// publicAccessController is what changing the public settings asks of access
// control beyond applicationAccessController.
type publicAccessController interface {
	CanManagePublicOnApplication(context.Context, *types.Application) bool
	CanImpersonateUser(context.Context, *types.User) bool
}

// onSetPublic opens a custom application to anyone with its link, or closes
// it, and sets who every visitor runs as.
//
// Whoever changes the settings must be allowed to impersonate the run-as user
// (or be them), on every change: a visitor gets that user's rights within what
// the page declares, so turning on an app that runs as somebody else is
// handing those rights out.
func (svc *application) onSetPublic(ctx context.Context, aProps *applicationActionProps, app *types.Application, settings *types.ApplicationPublic, regenerate bool) (_ *types.Application, err error) {
	if app == nil || app.ID == 0 {
		return nil, ApplicationErrInvalidID()
	}

	if app, err = loadApplication(ctx, svc.store, app.ID); err != nil {
		return nil, err
	}

	aProps.setApplication(app)

	if ac, ok := svc.ac.(publicAccessController); !ok || !ac.CanManagePublicOnApplication(ctx, app) {
		return nil, ApplicationErrNotAllowedToManagePublic()
	}

	if app.Unify == nil || app.Unify.Kind != ApplicationKindCustom {
		return nil, ApplicationErrNotCustom()
	}

	next := types.ApplicationPublic{}
	if settings != nil {
		next = *settings
	}

	if next.CallsPerMinute == 0 {
		next.CallsPerMinute = ApplicationPublicCallsPerMinute
	}
	if next.WritesPerMinute == 0 {
		next.WritesPerMinute = min(ApplicationPublicWritesPerMinute, next.CallsPerMinute)
	}
	if next.CallsPerMinute < 1 || next.CallsPerMinute > applicationPublicMaxCallsPerMinute ||
		next.WritesPerMinute < 1 || next.WritesPerMinute > next.CallsPerMinute {
		return nil, ApplicationErrPublicLimitsInvalid()
	}

	if next.Enabled && next.RunAs == 0 {
		return nil, ApplicationErrPublicRunAsMissing()
	}

	// Operating a live app — switching its link off or on again, replacing
	// the key, changing the limits — works on a published project version
	// too; who visitors run as was approved with the version, and changing it
	// is for a draft.
	if !operatingOnly(app.Public, next) {
		if err = svc.guard(ctx, app); err != nil {
			return nil, err
		}
	}

	if next.RunAs != 0 {
		if err = svc.checkPublicRunAs(ctx, next.RunAs); err != nil {
			return nil, err
		}
	}

	if regenerate || (next.Enabled && app.PublicKey == "") {
		if app.PublicKey, err = newApplicationPublicKey(); err != nil {
			return nil, err
		}
	}

	next.UpdatedAt = now()
	next.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()

	app.Public = &next
	app.UpdatedAt = now()

	if err = store.UpdateApplication(ctx, svc.store, app); err != nil {
		return nil, err
	}

	return app, nil
}

// operatingOnly tells whether a change keeps who visitors run as.
func operatingOnly(current *types.ApplicationPublic, next types.ApplicationPublic) bool {
	return current != nil && current.RunAs != 0 && next.RunAs == current.RunAs
}

// checkPublicRunAs refuses a run-as user who cannot sign in, and one the
// caller may not impersonate.
func (svc *application) checkPublicRunAs(ctx context.Context, userID uint64) error {
	u, err := store.LookupUserByID(ctx, svc.store, userID)
	if err != nil || u == nil || u.DeletedAt != nil || u.SuspendedAt != nil {
		return ApplicationErrPublicRunAsInvalid()
	}

	if userID == a.GetIdentityFromContext(ctx).Identity() {
		return nil
	}

	if ac, ok := svc.ac.(publicAccessController); !ok || !ac.CanImpersonateUser(ctx, u) {
		return ApplicationErrNotAllowedToSetPublicRunAs()
	}

	return nil
}

// mayActAs tells whether the caller is the user or may impersonate them; a
// public page's code acts as its run-as user for every visitor.
func (svc *application) mayActAs(ctx context.Context, userID uint64) bool {
	if userID == a.GetIdentityFromContext(ctx).Identity() {
		return true
	}

	u, err := store.LookupUserByID(ctx, svc.store, userID)
	if err != nil || u == nil {
		return false
	}

	ac, ok := svc.ac.(publicAccessController)
	return ok && ac.CanImpersonateUser(ctx, u)
}

func newApplicationPublicKey() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

package rest

import (
	"context"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/system/promotion"
	"github.com/crusttech/human/server/system/rest/request"
)

type (
	// BundleImport is the import of anything an export wrote, as a session:
	// upload or fetch, plan, apply
	BundleImport struct{}

	bundleImportSessionPayload struct {
		SessionID uint64          `json:"sessionID,string"`
		Name      string          `json:"name"`
		Manifest  bundle.Manifest `json:"manifest"`
	}
)

func (BundleImport) New() *BundleImport {
	return &BundleImport{}
}

func (ctrl *BundleImport) Upload(ctx context.Context, r *request.BundleImportUpload) (interface{}, error) {
	if err := signedInTo(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	if r.Upload == nil {
		return nil, errors.InvalidData("no file given")
	}
	if !promotion.Importable(r.Upload.Filename) {
		return nil, errors.InvalidData("an import is a .zip, .json or .yaml file")
	}

	src, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	return sessionPayload(promotion.Open(ctx, r.Upload.Filename, src))
}

// Fetch opens an import session on an export link of another instance
func (ctrl *BundleImport) Fetch(ctx context.Context, r *request.BundleImportFetch) (interface{}, error) {
	if err := signedInTo(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	return sessionPayload(promotion.Fetch(ctx, r.Url))
}

func (ctrl *BundleImport) Plan(ctx context.Context, r *request.BundleImportPlan) (interface{}, error) {
	if err := signedInTo(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	ses, err := promotion.SessionOf(ctx, r.SessionID)
	if err != nil {
		return nil, err
	}
	return ses.Plan(ctx, promotion.Choices{
		OnExisting:      r.OnExisting,
		Prune:           r.Prune,
		AllowUnresolved: r.AllowUnresolved,
		Diff:            r.Diff,
		NameMatches:     r.NameMatches,
		LLMProviders:    r.LlmProviders,
	})
}

func (ctrl *BundleImport) Apply(ctx context.Context, r *request.BundleImportApply) (interface{}, error) {
	if err := signedInTo(ctx, scope.CapWrite); err != nil {
		return nil, err
	}
	ses, err := promotion.SessionOf(ctx, r.SessionID)
	if err != nil {
		return nil, err
	}
	return ses.Apply(ctx, promotion.Choices{
		OnExisting:      r.OnExisting,
		Prune:           r.Prune,
		AllowUnresolved: r.AllowUnresolved,
		Diff:            r.Diff,
		NameMatches:     r.NameMatches,
		LLMProviders:    r.LlmProviders,
	})
}

func (ctrl *BundleImport) Discard(ctx context.Context, r *request.BundleImportDiscard) (interface{}, error) {
	ses, err := promotion.SessionOf(ctx, r.SessionID)
	if err != nil {
		return nil, err
	}
	ses.Close()
	return api.OK(), nil
}

func sessionPayload(ses *promotion.Session, err error) (interface{}, error) {
	if err != nil {
		return nil, err
	}
	return &bundleImportSessionPayload{SessionID: ses.ID, Name: ses.Name, Manifest: ses.Manifest}, nil
}

// signedInTo refuses a caller who is not signed in, or whose token does not
// allow the capability
func signedInTo(ctx context.Context, c scope.Capability) error {
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return errors.Unauthorized("sign in first")
	}
	return scope.RequireCapability(ctx, c)
}

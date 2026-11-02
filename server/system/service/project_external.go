package service

import (
	"context"
	"net/url"
	"strings"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// Checks External Forms and Progressive web apps share. Each kind turns a
// problem found here into its own error.

const (
	externalMaintainerInvalid   = "invalid"
	externalMaintainerNotMember = "notMember"
)

// isWebURL reports whether raw is an absolute http or https address.
func isWebURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// normalizeExternalMaintainer trims the maintainer and keeps only what its
// type uses: a person is named by their account, which has to be one of the
// project's members, an AI or an organisation by name. It returns the
// problem, if any.
func normalizeExternalMaintainer(ctx context.Context, s store.Storer, p *types.Project, mt *types.ProjectExternalMaintainer) (string, error) {
	mt.Name, mt.Contact = strings.TrimSpace(mt.Name), strings.TrimSpace(mt.Contact)
	switch mt.Type {
	case "":
		*mt = types.ProjectExternalMaintainer{}
	case types.ExternalMaintainerPerson:
		mt.Name = ""
		if mt.UserID != 0 {
			ok, err := isProjectMember(ctx, s, p, mt.UserID)
			if err != nil {
				return "", err
			}
			if !ok {
				return externalMaintainerNotMember, nil
			}
		}
	case types.ExternalMaintainerAI, types.ExternalMaintainerOrg:
		mt.UserID = 0
	default:
		return externalMaintainerInvalid, nil
	}
	return "", nil
}

func trimExternalSource(src *types.ProjectExternalSource) {
	src.Version, src.Repo = strings.TrimSpace(src.Version), strings.TrimSpace(src.Repo)
	src.Ref, src.Note = strings.TrimSpace(src.Ref), strings.TrimSpace(src.Note)
}

// liveAuthClient is the auth client id names, or nil when there is none or it
// was deleted.
func liveAuthClient(ctx context.Context, s store.Storer, id uint64) (*types.AuthClient, error) {
	if id == 0 {
		return nil, nil
	}
	c, err := store.LookupAuthClientByID(ctx, s, id)
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}
	if c == nil || c.DeletedAt != nil {
		return nil, nil
	}
	return c, nil
}

// projectAuthClient is the live auth client id names when it is one of the
// project chain's own, else nil.
func projectAuthClient(ctx context.Context, s store.Storer, p *types.Project, id uint64) (*types.AuthClient, error) {
	c, err := liveAuthClient(ctx, s, id)
	if err != nil || c == nil || c.ProjectID != p.RootProjectID() {
		return nil, err
	}
	return c, nil
}

package service

import (
	"context"
	"slices"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_pwa.gen.go from system/project_pwa.cue; this file holds the
// constructor, the service contract and the hooks the generated CRUD calls.

type (
	ProjectPwaService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectPwa, error)
		Search(ctx context.Context, f types.ProjectPwaFilter) (types.ProjectPwaSet, types.ProjectPwaFilter, error)
		Create(ctx context.Context, p *types.ProjectPwa) (*types.ProjectPwa, error)
		Update(ctx context.Context, p *types.ProjectPwa) (*types.ProjectPwa, error)
		DeleteByID(ctx context.Context, id uint64) error
		Requirements(ctx context.Context, p *types.ProjectPwa) ([]types.ProjectExternalRequirement, error)
	}
)

func ProjectPwa() *projectPwa {
	return &projectPwa{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's PWAs as they were published.
func (svc *projectPwa) guard(ctx context.Context, res *types.ProjectPwa) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate validates the PWA against its project and resolves the owning
// tenant from it.
func (svc *projectPwa) beforeCreate(ctx context.Context, new *types.ProjectPwa) error {
	if new.ProjectID == 0 {
		return ProjectPwaErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	if err = svc.normalize(ctx, p, new); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate validates the PWA and takes the meta as sent, so an emptied
// field is cleared. The generated Update copies the plain columns afterwards.
func (svc *projectPwa) beforeUpdate(ctx context.Context, upd, existing *types.ProjectPwa) error {
	p, err := loadProject(ctx, svc.store, existing.ProjectID)
	if err != nil {
		return err
	}

	if err = svc.normalize(ctx, p, upd); err != nil {
		return err
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectPwa) beforeDelete(ctx context.Context, res *types.ProjectPwa) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// normalize trims what was sent and checks it: a name; an absolute http(s)
// start URL when there is one; sign-in or public access, sign-in when unset;
// known controls, each once; stores of a known kind and encryption, each
// named; a maintainer of a known kind, a person among the project's members;
// and an auth client of the project's own chain that people sign in through.
func (svc *projectPwa) normalize(ctx context.Context, p *types.Project, w *types.ProjectPwa) error {
	if w.Name = strings.TrimSpace(w.Name); w.Name == "" {
		return ProjectPwaErrMissingName()
	}

	if w.URL = strings.TrimSpace(w.URL); w.URL != "" && !isWebURL(w.URL) {
		return ProjectPwaErrInvalidURL()
	}

	switch w.Access {
	case "":
		w.Access = types.ExternalAccessSignIn
	case types.ExternalAccessPublic, types.ExternalAccessSignIn:
	default:
		return ProjectPwaErrInvalidAccess()
	}

	m := &w.Meta
	m.Description = strings.TrimSpace(m.Description)

	controls := make([]string, 0, len(m.Controls))
	for _, k := range m.Controls {
		if !types.IsPwaControl(k) {
			return ProjectPwaErrInvalidControl()
		}
		if !slices.Contains(controls, k) {
			controls = append(controls, k)
		}
	}
	m.Controls = controls

	stores := make([]types.ProjectPwaStore, 0, len(m.Stores))
	for _, st := range m.Stores {
		st.Name = strings.TrimSpace(st.Name)
		if st.Name == "" || !slices.Contains(types.PwaStoreKinds, st.Kind) || !slices.Contains(types.PwaEncryptions, st.Encryption) {
			return ProjectPwaErrInvalidStore()
		}
		stores = append(stores, st)
	}
	m.Stores = stores

	switch problem, err := normalizeExternalMaintainer(ctx, svc.store, p, &m.Maintainer); {
	case err != nil:
		return err
	case problem == externalMaintainerNotMember:
		return ProjectPwaErrMaintainerNotMember()
	case problem == externalMaintainerInvalid:
		return ProjectPwaErrInvalidMaintainer()
	}

	trimExternalSource(&m.Source)

	if w.ClientID != 0 {
		c, err := projectAuthClient(ctx, svc.store, p, w.ClientID)
		if err != nil {
			return err
		}
		if c == nil {
			return ProjectPwaErrClientNotInProject()
		}
		if c.ValidGrant != "authorization_code" {
			return ProjectPwaErrClientNotSignIn()
		}
	}

	return nil
}

// Requirements are the PWA's four go-live requirements; a client that was
// deleted since it was linked counts as none.
func (svc *projectPwa) Requirements(ctx context.Context, w *types.ProjectPwa) ([]types.ProjectExternalRequirement, error) {
	client, err := liveAuthClient(ctx, svc.store, w.ClientID)
	if err != nil {
		return nil, err
	}
	return w.Requirements(client), nil
}

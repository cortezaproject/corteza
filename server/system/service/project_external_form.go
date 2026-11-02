package service

import (
	"context"
	"net/url"
	"slices"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_external_form.gen.go from system/project_external_form.cue; this file
// holds the constructor, the service contract and the hooks the generated
// CRUD calls.

type (
	ProjectExternalFormService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectExternalForm, error)
		Search(ctx context.Context, f types.ProjectExternalFormFilter) (types.ProjectExternalFormSet, types.ProjectExternalFormFilter, error)
		Create(ctx context.Context, f *types.ProjectExternalForm) (*types.ProjectExternalForm, error)
		Update(ctx context.Context, f *types.ProjectExternalForm) (*types.ProjectExternalForm, error)
		DeleteByID(ctx context.Context, id uint64) error
		Requirements(ctx context.Context, f *types.ProjectExternalForm) ([]types.ProjectExternalFormRequirement, error)
	}
)

func ProjectExternalForm() *projectExternalForm {
	return &projectExternalForm{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's forms as they were published.
func (svc *projectExternalForm) guard(ctx context.Context, res *types.ProjectExternalForm) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate validates the form against its project and resolves the
// owning tenant from it.
func (svc *projectExternalForm) beforeCreate(ctx context.Context, new *types.ProjectExternalForm) error {
	if new.ProjectID == 0 {
		return ProjectExternalFormErrMissingProject()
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

// beforeUpdate validates the form and takes the meta as sent, so an emptied
// field is cleared. The generated Update copies the plain columns afterwards.
func (svc *projectExternalForm) beforeUpdate(ctx context.Context, upd, existing *types.ProjectExternalForm) error {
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

func (svc *projectExternalForm) beforeDelete(ctx context.Context, res *types.ProjectExternalForm) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// normalize trims what was sent and checks it: a name; an absolute http(s)
// URL when there is one; public or sign-in access, public when unset; known
// controls, each once; a maintainer of a known kind, a person among the
// project's members; and an auth client of the project's own chain.
func (svc *projectExternalForm) normalize(ctx context.Context, p *types.Project, f *types.ProjectExternalForm) error {
	if f.Name = strings.TrimSpace(f.Name); f.Name == "" {
		return ProjectExternalFormErrMissingName()
	}

	if f.URL = strings.TrimSpace(f.URL); f.URL != "" {
		u, err := url.Parse(f.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return ProjectExternalFormErrInvalidURL()
		}
	}

	switch f.Access {
	case "":
		f.Access = types.ExternalFormAccessPublic
	case types.ExternalFormAccessPublic, types.ExternalFormAccessSignIn:
	default:
		return ProjectExternalFormErrInvalidAccess()
	}

	m := &f.Meta
	m.Description = strings.TrimSpace(m.Description)

	controls := make([]string, 0, len(m.Controls))
	for _, k := range m.Controls {
		if !types.IsExternalFormControl(k) {
			return ProjectExternalFormErrInvalidControl()
		}
		if !slices.Contains(controls, k) {
			controls = append(controls, k)
		}
	}
	m.Controls = controls

	mt := &m.Maintainer
	mt.Name, mt.Contact = strings.TrimSpace(mt.Name), strings.TrimSpace(mt.Contact)
	switch mt.Type {
	case "":
		*mt = types.ProjectExternalFormMaintainer{}
	case types.ExternalFormMaintainerPerson:
		mt.Name = ""
		if mt.UserID != 0 {
			ok, err := isProjectMember(ctx, svc.store, p, mt.UserID)
			if err != nil {
				return err
			}
			if !ok {
				return ProjectExternalFormErrMaintainerNotMember()
			}
		}
	case types.ExternalFormMaintainerAI, types.ExternalFormMaintainerOrg:
		mt.UserID = 0
	default:
		return ProjectExternalFormErrInvalidMaintainer()
	}

	src := &m.Source
	src.Version, src.Repo = strings.TrimSpace(src.Version), strings.TrimSpace(src.Repo)
	src.Ref, src.Note = strings.TrimSpace(src.Ref), strings.TrimSpace(src.Note)

	if f.ClientID != 0 {
		c, err := store.LookupAuthClientByID(ctx, svc.store, f.ClientID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if c == nil || c.DeletedAt != nil || c.ProjectID != p.RootProjectID() {
			return ProjectExternalFormErrClientNotInProject()
		}
	}

	return nil
}

// Requirements are the form's four go-live requirements; a client that was
// deleted since it was linked counts as none.
func (svc *projectExternalForm) Requirements(ctx context.Context, f *types.ProjectExternalForm) ([]types.ProjectExternalFormRequirement, error) {
	var client *types.AuthClient
	if f.ClientID != 0 {
		c, err := store.LookupAuthClientByID(ctx, svc.store, f.ClientID)
		if err != nil && !errors.IsNotFound(err) {
			return nil, err
		}
		if c != nil && c.DeletedAt == nil {
			client = c
		}
	}
	return f.Requirements(client), nil
}

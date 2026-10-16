package service

import (
	"context"
	"slices"
	"strconv"
	"strings"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_dpia.gen.go from system/project_dpia.cue; this file holds the
// constructor, the service contract and the hooks the generated CRUD calls.

type (
	ProjectDpiaService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectDpia, error)
		Search(ctx context.Context, f types.ProjectDpiaFilter) (types.ProjectDpiaSet, types.ProjectDpiaFilter, error)
		Create(ctx context.Context, d *types.ProjectDpia) (*types.ProjectDpia, error)
		Update(ctx context.Context, d *types.ProjectDpia) (*types.ProjectDpia, error)
		DeleteByID(ctx context.Context, id uint64) error
	}
)

func ProjectDpia() *projectDpia {
	return &projectDpia{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's DPIA processes as they were published.
func (svc *projectDpia) guard(ctx context.Context, res *types.ProjectDpia) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate validates the process, works out its result from the answers
// and resolves the owning tenant from the project.
func (svc *projectDpia) beforeCreate(ctx context.Context, new *types.ProjectDpia) error {
	if new.ProjectID == 0 {
		return ProjectDpiaErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	if err := svc.normalize(new); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate validates the process and takes the meta as sent, so an
// emptied field is cleared. The generated Update copies the plain columns,
// the derived result among them, afterwards.
func (svc *projectDpia) beforeUpdate(ctx context.Context, upd, existing *types.ProjectDpia) error {
	if err := svc.normalize(upd); err != nil {
		return err
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectDpia) beforeDelete(ctx context.Context, res *types.ProjectDpia) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// normalize trims the name and requires it, checks the lawful basis, the
// answers and the resource refs, and sets the result the answers reach; a
// result sent with the process is ignored.
func (svc *projectDpia) normalize(d *types.ProjectDpia) error {
	if d.Name = strings.TrimSpace(d.Name); d.Name == "" {
		return ProjectDpiaErrMissingName()
	}

	if !slices.Contains(types.DpiaLawfulBases, d.Basis) {
		return ProjectDpiaErrInvalidBasis()
	}

	if !d.Meta.Classification.Valid() {
		return ProjectDpiaErrInvalidClassification()
	}

	rr := make([]string, 0, len(d.Meta.Resources))
	for _, ref := range d.Meta.Resources {
		if !validDpiaResourceRef(ref) {
			return ProjectDpiaErrInvalidResourceRef()
		}
		if !slices.Contains(rr, ref) {
			rr = append(rr, ref)
		}
	}
	d.Meta.Resources = rr

	d.Result = d.Meta.Classification.Result()
	return nil
}

// validDpiaResourceRef accepts "<kind>/<id>" naming a resource of a kind an
// AI system may be built from.
func validDpiaResourceRef(ref string) bool {
	kind, idStr, ok := strings.Cut(ref, "/")
	if !ok || !projectAiSystemEntryKinds[kind] {
		return false
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	return err == nil && id > 0
}

package service

import (
	"context"
	"encoding/json"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/revisions"
)

type (
	// wrapper around revision.service
	//
	// handles all module-to-model conversion
	recordRevisions struct {
		r interface {
			Search(ctx context.Context, mf dal.ModelRef, f filter.Filter) (_ dal.Iterator, err error)
			Create(ctx context.Context, mf dal.ModelRef, revision *revisions.Revision) ([]map[string]any, error)
		}
	}
)

// constructs DAL model-ref from module
//
// Since we're using revisions model resource type needs to be altered.
func (svc *recordRevisions) modelRef(mod *types.Module) (mf dal.ModelRef) {
	mf = mod.ModelRef()

	// removing resource ID from model filter
	// this will force DAL service to use FindModelByResourceIdent
	// to find model with same Resource value and RevisionResourceType
	// for ResourceType
	mf.ResourceID = 0
	mf.ResourceType = revisions.RevisionResourceType
	return
}

func (svc *recordRevisions) search(ctx context.Context, rec *types.Record, sorting filter.Sorting) (_ dal.Iterator, err error) {
	var (
		revModRef = svc.modelRef(rec.GetModule())
		sortExpr  = sorting.OrderBy()
	)

	if len(sortExpr) == 0 {
		sortExpr = filter.SortExprSet{
			&filter.SortExpr{Column: "revision", Descending: true},
		}
	}

	revFilter := filter.Generic(
		filter.WithConstraint("rel_resource", rec.ID),
		filter.WithOrderBy(sortExpr),
	)

	return svc.r.Search(ctx, revModRef, revFilter)
}

func (svc *recordRevisions) created(ctx context.Context, new *types.Record) (err error) {
	var (
		skipList  = svc.skippedField(new.GetModule())
		invokerID = auth.GetIdentityFromContext(ctx).Identity()
		rev       *revisions.Revision
	)

	rev = revisions.Make(revisions.Created, new.Revision, new.ID, invokerID)
	err = rev.CollectChanges(new, nil, skipList...)
	if err != nil {
		return
	}

	_, err = svc.r.Create(ctx, svc.modelRef(new.GetModule()), rev)
	return err
}

func (svc *recordRevisions) updated(ctx context.Context, upd, old *types.Record) (err error) {
	var (
		skipList  = svc.skippedField(old.GetModule())
		invokerID = auth.GetIdentityFromContext(ctx).Identity()
		rev       *revisions.Revision
	)

	rev = revisions.Make(revisions.Updated, upd.Revision, upd.ID, invokerID)
	err = rev.CollectChanges(upd, old, skipList...)
	if err != nil {
		return
	}

	_, err = svc.r.Create(ctx, svc.modelRef(upd.GetModule()), rev)
	return err
}

func (svc *recordRevisions) softDeleted(ctx context.Context, del *types.Record) (err error) {
	var (
		invokerID = auth.GetIdentityFromContext(ctx).Identity()
		rev       *revisions.Revision
	)

	rev = revisions.Make(revisions.SoftDeleted, del.Revision, del.ID, invokerID)
	if err != nil {
		return
	}

	_, err = svc.r.Create(ctx, svc.modelRef(del.GetModule()), rev)
	return err
}

func (svc *recordRevisions) undeleted(ctx context.Context, undel *types.Record) (err error) {
	var (
		invokerID = auth.GetIdentityFromContext(ctx).Identity()
		rev       *revisions.Revision
	)

	rev = revisions.Make(revisions.Undeleted, undel.Revision, undel.ID, invokerID)
	if err != nil {
		return
	}

	_, err = svc.r.Create(ctx, svc.modelRef(undel.GetModule()), rev)
	return err
}

func (svc *recordRevisions) skippedField(mod *types.Module) []string {
	list := []string{
		"ID",
		"namespaceID",
		"moduleID",
		"revision",
		"meta",
		"createdBy",
		"createdAt",
		"updatedBy",
		"updatedAt",
		"deletedBy",
		"deletedAt",
	}

	for _, f := range mod.Fields {
		if f.Config.RecordRevisions.Skip {
			list = append(list, f.Name)
		}
	}

	return list
}

// @todo uncomment when supported
//func (svc *recordRevisions) hardDeleted(ctx context.Context, del *types.Record) (err error) {
//	var (
//		invokerID = auth.GetIdentityFromContext(ctx).Identity()
//		rev       *revisions.Revision
//	)
//
//	rev, err = revisions.Make(revisions.HardDeleted, del.Revision, del.ID, invokerID, nil, nil)
//	if err != nil {
//		return
//	}
//
//	return svc.r.Create(ctx, svc.modelRef(del.GetModule()), rev)
//}

// readableRevisions keeps the changes of fields whose values the user may read
type readableRevisions struct {
	dal.Iterator
	readable func(field string) bool
}

func (i readableRevisions) Scan(t dal.ValueSetter) (err error) {
	rev := &revisions.Revision{}
	if err = i.Iterator.Scan(rev); err != nil {
		return
	}

	kept := rev.Changes[:0]
	for _, c := range rev.Changes {
		if i.readable(c.Key) {
			kept = append(kept, c)
		}
	}
	rev.Changes = kept

	if r, ok := t.(*revisions.Revision); ok {
		*r = *rev
		return nil
	}

	for _, ident := range []string{"id", "ts", "rel_resource", "revision", "operation", "rel_user", "comment"} {
		v, _ := rev.GetValue(ident, 0)
		if err = t.SetValue(ident, 0, v); err != nil {
			return
		}
	}

	delta, err := json.Marshal(rev.Changes)
	if err != nil {
		return
	}

	return t.SetValue("delta", 0, delta)
}

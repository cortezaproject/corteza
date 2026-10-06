package service

import (
	"context"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/store"
	systemTypes "github.com/crusttech/human/server/system/types"
)

// guardProjectWritable blocks writes (update/delete/undelete) to a resource
// owned by a non-draft project. Only draft projects (including draft revisions)
// are editable; a zero projectID means the resource is not project-scoped and
// is always writable. See compose/service/guard.go for the compose counterpart.
func guardProjectWritable(ctx context.Context, s store.Storer, projectID uint64) error {
	if projectID == 0 {
		return nil
	}

	p, err := store.LookupProjectByID(ctx, s, projectID)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return err
	}

	if p.Status != systemTypes.ProjectStatusDraft {
		return errors.New(
			errors.KindInternal,
			"the project is read-only — only draft projects can be modified",
			errors.Meta("type", "projectLocked"),
			errors.Meta("resource", "automation:project"),
			errors.Meta(locale.ErrorMetaNamespace{}, "automation"),
			errors.Meta(locale.ErrorMetaKey{}, "project.errors.locked"),
		)
	}

	return nil
}

// projectScope is where a project revision's automations fire: nowhere once
// the revision is retired or deleted, and for a compose event only from the revision's
// own namespace. A zero projectID is outside any project and is not limited.
type projectScope struct {
	projectID   uint64
	retired     bool
	namespaceID uint64
}

// namespacedEvent is a compose event carrying its namespace.
type namespacedEvent interface {
	Namespace() *composeTypes.Namespace
}

// loadProjectScope reads the scope of a project's automations. A project that
// is gone is not retired and has no namespace of its own.
func loadProjectScope(ctx context.Context, s store.Storer, projectID uint64) (sc projectScope, err error) {
	sc.projectID = projectID
	if projectID == 0 {
		return sc, nil
	}

	p, err := store.LookupProjectByID(ctx, s, projectID)
	if err != nil {
		if errors.IsNotFound(err) {
			return sc, nil
		}
		return sc, err
	}

	sc.namespaceID = p.Config.NamespaceID
	sc.retired = p.DeletedAt != nil ||
		p.ArchivedAt != nil ||
		p.Status == systemTypes.ProjectStatusDeprecated ||
		p.Status == systemTypes.ProjectStatusArchived

	return sc, nil
}

// matches reports whether an event may reach the project's automations: an
// event carrying a compose namespace only from the revision's own, any other
// event always.
func (sc projectScope) matches(ev eventbus.Event) bool {
	if sc.projectID == 0 {
		return true
	}

	nse, ok := ev.(namespacedEvent)
	if !ok {
		return true
	}

	ns := nse.Namespace()
	return ns != nil && ns.ID == sc.namespaceID
}

// handlerOps are the eventbus registration ops that hold a trigger to the
// scope; none outside a project.
func (sc projectScope) handlerOps() []eventbus.HandlerRegOp {
	if sc.projectID == 0 {
		return nil
	}

	return []eventbus.HandlerRegOp{eventbus.Filter(sc.matches)}
}

// projectRetired reports whether a project is a retired revision (deprecated,
// archived, shelved or deleted), whose automations never fire. A resource outside any
// project, or one whose project is gone, is not retired.
func projectRetired(ctx context.Context, s store.Storer, projectID uint64) (bool, error) {
	sc, err := loadProjectScope(ctx, s, projectID)
	return sc.retired, err
}

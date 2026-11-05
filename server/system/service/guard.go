package service

import (
	"context"
	"fmt"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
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

	if p.Status != types.ProjectStatusDraft {
		return ProjectLockedErr(ctx, s, p, "system:project", "system")
	}

	return nil
}

// ProjectLockedErr refuses a write to a project that is not a draft, naming the
// open draft of its revision chain, where the change is made, or saying there
// is none. resource and localeNS are the refusing component's.
func ProjectLockedErr(ctx context.Context, s store.Storer, p *types.Project, resource, localeNS string) error {
	const locked = "the project is read-only — only draft projects can be modified"

	drafts, _, err := store.SearchProjects(ctx, s, types.ProjectFilter{
		RootProjectID: p.RootProjectID(),
		Status:        types.ProjectStatusDraft,
		Archived:      filter.StateInclusive,
	})
	if err != nil || len(drafts) == 0 {
		return errors.New(errors.KindInternal,
			locked+"; it has no open draft: the project owner creates a new revision in the console, and the change is made there",
		).Apply(
			errors.Meta("type", "projectLocked"),
			errors.Meta("resource", resource),
			errors.Meta(locale.ErrorMetaNamespace{}, localeNS),
			errors.Meta(locale.ErrorMetaKey{}, "project.errors.locked"),
		)
	}

	draft, ns := drafts[0], ""
	if n, err := store.LookupComposeNamespaceByID(ctx, s, draft.Config.NamespaceID); err == nil {
		ns = n.Slug
	}

	return errors.New(errors.KindInternal,
		fmt.Sprintf("%s; its open draft is revision %d (projectID %d) with namespace %s (namespaceID %d): make the change there",
			locked, draft.Revision, draft.ID, ns, draft.Config.NamespaceID),
	).Apply(
		errors.Meta("type", "projectLocked"),
		errors.Meta("resource", resource),
		errors.Meta("revision", fmt.Sprint(draft.Revision)),
		errors.Meta("namespace", ns),
		errors.Meta(locale.ErrorMetaNamespace{}, localeNS),
		errors.Meta(locale.ErrorMetaKey{}, "project.errors.lockedHasDraft"),
	)
}

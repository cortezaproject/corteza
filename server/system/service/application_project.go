package service

import (
	"context"
	"strconv"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// A custom application can belong to one project version (ProjectID). It is
// read on any version and written only while that version is a draft; its
// source declares no namespace but the version's own.

func (svc *application) onLookup(ctx context.Context, ID uint64, aProps *applicationActionProps) (res *types.Application, err error) {
	if res, err = loadApplication(ctx, svc.store, ID); err != nil {
		return nil, ApplicationErrInvalidID().Wrap(err)
	}

	aProps.setApplication(res)

	if !svc.ac.CanReadApplication(ctx, res) {
		return nil, ApplicationErrNotAllowedToRead()
	}

	if err = label.Load(ctx, svc.store, res); err != nil {
		return nil, err
	}

	return res, nil
}

func (svc *application) guard(ctx context.Context, res *types.Application) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// draftProjectFor loads the project version an application joins, refusing
// one that does not exist or is not a draft.
func (svc *application) draftProjectFor(ctx context.Context, projectID uint64) (*types.Project, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	if p.DeletedAt != nil {
		return nil, ProjectErrNotFound()
	}

	if err = guardProjectWritable(ctx, svc.store, p.ID); err != nil {
		return nil, err
	}

	return p, nil
}

// checkProjectApplication refuses what a project version cannot hold: an
// application that is not custom.
func checkProjectApplication(app *types.Application) error {
	if app.Unify == nil || app.Unify.Kind != ApplicationKindCustom {
		return ApplicationErrNotLinkable()
	}
	return nil
}

// checkSourceInProject refuses a declaration naming a namespace other than
// the application's project version's.
func (svc *application) checkSourceInProject(ctx context.Context, app *types.Application, meta *types.ApplicationSourceMeta) error {
	if app.ProjectID == 0 || meta == nil || meta.NamespaceID == 0 {
		return nil
	}

	p, err := loadProject(ctx, svc.store, app.ProjectID)
	if err != nil {
		return err
	}

	if meta.NamespaceID != p.Config.NamespaceID {
		return ApplicationErrNamespaceOutsideProject()
	}

	return nil
}

func (svc *application) onLink(ctx context.Context, aProps *applicationActionProps, ID, projectID uint64) (app *types.Application, err error) {
	if app, err = loadApplication(ctx, svc.store, ID); err != nil {
		return nil, err
	}

	aProps.setApplication(app)

	if !svc.ac.CanUpdateApplication(ctx, app) {
		return nil, ApplicationErrNotAllowedToUpdate()
	}

	if app.DeletedAt != nil {
		return nil, ApplicationErrNotFound()
	}

	if err = checkProjectApplication(app); err != nil {
		return nil, err
	}

	if app.ProjectID == projectID {
		return app, nil
	}

	if app.ProjectID != 0 {
		return nil, ApplicationErrLinkedElsewhere()
	}

	p, err := svc.draftProjectFor(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if !svc.ac.CanUpdateProject(ctx, p) && !svc.ac.CanBuildInProject(ctx, p.ID) {
		return nil, ProjectErrNotAllowedToUpdate()
	}

	if err = svc.retargetToProject(ctx, app, p); err != nil {
		return nil, err
	}

	app.ProjectID = p.ID
	app.UpdatedAt = now()

	if err = store.UpdateApplication(ctx, svc.store, app); err != nil {
		return nil, err
	}

	return app, nil
}

// retargetToProject points a declaration made against any version of the
// project's chain at the version's own namespace, matching modules by handle.
// A declaration naming a namespace outside the chain is refused.
func (svc *application) retargetToProject(ctx context.Context, app *types.Application, p *types.Project) error {
	meta := app.SourceMeta
	if meta == nil || meta.NamespaceID == 0 || meta.NamespaceID == p.Config.NamespaceID {
		return nil
	}

	versions, err := chainVersions(ctx, svc.store, p.RootProjectID())
	if err != nil {
		return err
	}

	inChain := false
	for _, v := range versions {
		if v.Config.NamespaceID == meta.NamespaceID {
			inChain = true
			break
		}
	}
	if !inChain {
		return ApplicationErrNamespaceOutsideProject()
	}

	ns, err := store.LookupComposeNamespaceByID(ctx, svc.store, p.Config.NamespaceID)
	if err != nil {
		return err
	}

	out := meta.Clone()
	out.NamespaceID = ns.ID
	out.Namespace = ns.Slug
	out.ModuleIDs = make(map[string]string, len(meta.Modules))

	for _, handle := range meta.Modules {
		m, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, svc.store, ns.ID, handle)
		if errors.IsNotFound(err) || (err == nil && m.DeletedAt != nil) {
			return ApplicationErrUnknownModule()
		}
		if err != nil {
			return err
		}
		out.ModuleIDs[handle] = strconv.FormatUint(m.ID, 10)
	}

	app.SourceMeta = out
	return nil
}

func (svc *application) onUnlink(ctx context.Context, aProps *applicationActionProps, ID uint64) (app *types.Application, err error) {
	if app, err = loadApplication(ctx, svc.store, ID); err != nil {
		return nil, err
	}

	aProps.setApplication(app)

	if !svc.ac.CanUpdateApplication(ctx, app) {
		return nil, ApplicationErrNotAllowedToUpdate()
	}

	if app.ProjectID == 0 {
		return app, nil
	}

	if err = svc.guard(ctx, app); err != nil {
		return nil, err
	}

	app.ProjectID = 0
	app.UpdatedAt = now()

	if err = store.UpdateApplication(ctx, svc.store, app); err != nil {
		return nil, err
	}

	return app, nil
}

// remapApplicationSource points a copied application's declaration at the
// draft's namespace and module copies. A module with no copy is dropped from
// the declaration.
func (c *projectClone) remapApplicationSource(cp *types.Application) (dropped []droppedRef) {
	meta := cp.SourceMeta
	if meta == nil || meta.NamespaceID == 0 {
		return nil
	}

	nsID, ok := c.ids.get(resourceref.KindComposeNamespace, meta.NamespaceID)
	if !ok {
		return nil
	}

	meta.NamespaceID = nsID
	meta.Namespace = c.draftNsSlug

	var (
		modules = make([]string, 0, len(meta.Modules))
		ids     = make(map[string]string, len(meta.Modules))
		kept    = make(map[string]bool, len(meta.Modules))
	)

	for _, handle := range meta.Modules {
		old, _ := strconv.ParseUint(meta.ModuleIDs[handle], 10, 64)
		id, ok := c.ids.get(resourceref.KindComposeModule, old)
		if !ok {
			dropped = append(dropped, droppedRef{kind: resourceref.KindComposeModule, id: old})
			continue
		}
		modules = append(modules, handle)
		ids[handle] = strconv.FormatUint(id, 10)
		kept[handle] = true
	}

	writes := make([]string, 0, len(meta.Writes))
	for _, w := range meta.Writes {
		if kept[w] {
			writes = append(writes, w)
		}
	}

	meta.Modules, meta.ModuleIDs, meta.Writes = modules, ids, writes
	return dropped
}

// cloneProjectApplications copies the parent's custom applications into the
// draft. A copy starts disabled and never holds the instance home: the
// parent's stays the one people open until the draft is published.
func (svc *project) cloneProjectApplications(ctx context.Context, s store.Storer, c *projectClone) (err error) {
	aa, _, err := store.SearchApplications(ctx, c.src, types.ApplicationFilter{
		ProjectID: c.parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	if err = label.Load(ctx, c.src, toLabeledApplications(aa)...); err != nil {
		return err
	}

	for _, src := range aa {
		cp := *src.Clone()

		cp.ID = nextID()
		cp.ProjectID = c.draft.ID
		cp.Enabled = false
		cp.CreatedAt = *now()
		cp.UpdatedAt, cp.DeletedAt = nil, nil
		cp.Flags = nil
		// A key names one application; the copy takes the outgoing one's
		// when it goes live (swapApplications).
		cp.PublicKey = ""

		if cp.Unify != nil {
			cp.Unify.Home = false
			if cp.Unify.Kind == ApplicationKindCustom {
				cp.Unify.Url = CustomApplicationPath(cp.ID)
			}
		}

		dropped := c.remapApplicationSource(&cp)

		if err = store.CreateApplication(ctx, s, &cp); err != nil {
			return err
		}
		if err = label.Create(ctx, s, &cp); err != nil {
			return err
		}

		c.reportDroppedRefs("application", cp.ID, cp.Name, dropped)

		c.ids.set(resourceref.KindApplication, src.ID, cp.ID)
	}

	return
}

// swapApplications hands the live custom applications over to the revision
// going live: each incoming application's declaration takes the live slug,
// and one matched by name to an outgoing application takes its enabled state,
// order, home flag and public link key. Every outgoing application is
// disabled and closes its public link, matched or not.
func (svc *project) swapApplications(ctx context.Context, s store.Storer, parent, draft *types.Project, live *composeTypes.Namespace) error {
	outgoing, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{
		ProjectID: parent.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	incoming, _, err := store.SearchApplications(ctx, s, types.ApplicationFilter{
		ProjectID: draft.ID,
		Deleted:   filter.StateExcluded,
	})
	if err != nil {
		return err
	}

	byName := make(map[string]*types.Application, len(outgoing))
	for _, o := range outgoing {
		byName[o.Name] = o
	}

	for _, in := range incoming {
		if m := in.SourceMeta; m != nil && m.NamespaceID == live.ID {
			m.Namespace = live.Slug
		}

		if out, ok := byName[in.Name]; ok {
			in.Enabled, in.Weight = out.Enabled, out.Weight
			if in.Unify != nil && out.Unify != nil {
				in.Unify.Home = out.Unify.Home
				out.Unify.Home = false
			}

			// The public link follows the application going live. The
			// outgoing one lets go of the key first: it is unique.
			if out.PublicKey != "" {
				in.PublicKey, out.PublicKey = out.PublicKey, ""
			}

			out.Enabled = false
			out.UpdatedAt = now()
			if err = store.UpdateApplication(ctx, s, out); err != nil {
				return err
			}
		}

		in.UpdatedAt = now()
		if err = store.UpdateApplication(ctx, s, in); err != nil {
			return err
		}
	}

	// An outgoing application the draft renamed or removed has no match above.
	for _, out := range outgoing {
		if !out.Enabled && out.PublicKey == "" {
			continue
		}
		out.Enabled, out.PublicKey = false, ""
		out.UpdatedAt = now()
		if err = store.UpdateApplication(ctx, s, out); err != nil {
			return err
		}
	}

	return nil
}

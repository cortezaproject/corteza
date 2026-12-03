package service

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"strconv"
	"time"

	automationService "github.com/crusttech/human/server/automation/service"
	"github.com/crusttech/human/server/compose/service/event"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/handle"
	"github.com/crusttech/human/server/pkg/label"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/gabriel-vasile/mimetype"
)

// governedOnly reports whether the instance only allows governed projects.
// While it does, no namespace is created, cloned or imported on its own: a
// project makes its namespace, and branches a version's, without passing here.
var governedOnly = func() bool { return systemService.CurrentSettings.Compose.Namespace.GovernedOnly }

func refuseUngoverned() error {
	if governedOnly() {
		return NamespaceErrGovernedOnly()
	}
	return nil
}

type (
	namespaceServices struct {
		locale   ResourceTranslationsManagerService
		modAc    moduleAccessController
		pageAc   pageAccessController
		chartAc  chartAccessController
		envoy    *envoyx.Service
		eventbus eventDispatcher
	}

	namespaceImportSession struct {
		Name        string `json:"name"`
		Slug        string `json:"handle"`
		NamespaceID uint64 `json:"namespaceID,string"`
		SessionID   uint64 `json:"sessionID,string"`
		UserID      uint64 `json:"userID,string"`

		CreatedAt time.Time `json:"createdAt"`
		UpdatedAt time.Time `json:"updatedAt"`

		Nodes envoyx.NodeSet `json:"-"`

		// files are the archive's documents, decoded again for every review
		// and run: both rewrite the nodes they are given
		files [][]byte
	}

	// NamespaceImportReview is what an import would do to this instance
	NamespaceImportReview struct {
		// Exists tells the slug names a namespace here, which the import
		// would update
		Exists      bool   `json:"exists"`
		NamespaceID uint64 `json:"namespaceID,string"`

		Creates    []string `json:"creates"`
		Updates    []string `json:"updates"`
		Leftovers  []string `json:"leftovers"`
		Unresolved []string `json:"unresolved"`
	}

	// NamespaceImportInspector matches a baked import against the store
	// without writing. It returns what the import would do and a function
	// that removes the leftovers it found.
	NamespaceImportInspector func(ctx context.Context, s store.Storer, gg *envoyx.DepGraph, nodes envoyx.NodeSet) (NamespaceImportReview, func(context.Context, store.Storer) error, error)

	NamespaceImportOptions struct {
		// Update imports into the namespace the slug names, when there is one
		Update bool
		// Prune removes what that namespace holds beyond the import
		Prune bool
		// AllowUnresolved imports references this instance does not hold as
		// they are
		AllowUnresolved bool

		Inspect NamespaceImportInspector
	}

	// envoyRunHooks let an import look at what it is about to write
	envoyRunHooks struct {
		// baked runs before anything is written; the run stops there when it
		// returns false
		baked func(gg *envoyx.DepGraph, nodes envoyx.NodeSet) (bool, error)
		// encoded runs once the import is written
		encoded func() error
	}

	namespaceAccessController interface {
		CanManageResourceTranslations(ctx context.Context) bool
		CanSearchNamespaces(context.Context) bool
		CanCreateNamespace(context.Context) bool
		CanImportNamespaces(context.Context) bool
		CanReadNamespace(context.Context, *types.Namespace) bool
		CanUpdateNamespace(context.Context, *types.Namespace) bool
		CanDeleteNamespace(context.Context, *types.Namespace) bool
		CanGrant(context.Context) bool

		Grant(ctx context.Context, rr ...*rbac.Rule) error
	}

	NamespaceService interface {
		FindByID(ctx context.Context, namespaceID uint64) (*types.Namespace, error)
		FindByHandle(ctx context.Context, handle string) (*types.Namespace, error)
		Search(ctx context.Context, filter types.NamespaceFilter) (set types.NamespaceSet, f types.NamespaceFilter, err error)
		Find(context.Context, types.NamespaceFilter) (types.NamespaceSet, types.NamespaceFilter, error)
		FindByAny(context.Context, interface{}) (*types.Namespace, error)

		Create(ctx context.Context, namespace *types.Namespace) (*types.Namespace, error)
		Update(ctx context.Context, namespace *types.Namespace) (*types.Namespace, error)
		Clone(ctx context.Context, namespaceID uint64, dup *types.Namespace, decoder func() (envoyx.NodeSet, error)) (ns *types.Namespace, err error)
		CloneFromStore(ctx context.Context, sourceNsID uint64, dup *types.Namespace) (*types.Namespace, error)
		CloneFromStoreWithIDs(ctx context.Context, sourceNsID uint64, dup *types.Namespace) (*types.Namespace, types.NamespaceCloneIDs, error)
		AuthorizeImport(ctx context.Context, nodes envoyx.NodeSet, prune bool) error
		MayImport(ctx context.Context) (bool, error)
		ImportInit(ctx context.Context, f multipart.File, size int64) (namespaceImportSession, error)
		ImportCheck(ctx context.Context, sessionID uint64, dup *types.Namespace, opt NamespaceImportOptions) (NamespaceImportReview, error)
		ImportRun(ctx context.Context, sessionID uint64, dup *types.Namespace, opt NamespaceImportOptions) (ns *types.Namespace, err error)
		DeleteByID(ctx context.Context, namespaceID uint64) error
		UndeleteByID(ctx context.Context, namespaceID uint64) error
	}
)

var (
	// @todo this is a temporary implementation; we will rework resource import/export
	//       in the following versions
	namespaceSessionStore = make(map[uint64]namespaceImportSession)
)

func Namespace() *namespace {
	return &namespace{
		ac:        DefaultAccessControl,
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		services: &namespaceServices{
			locale:   DefaultResourceTranslation,
			modAc:    DefaultAccessControl,
			pageAc:   DefaultAccessControl,
			chartAc:  DefaultAccessControl,
			envoy:    envoyx.Global(),
			eventbus: eventbus.Service(),
		},
	}
}

func (svc *namespace) guard(ctx context.Context, res *types.Namespace) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

func (svc *namespace) onLookup(ctx context.Context, ID uint64, aProps *namespaceActionProps) (*types.Namespace, error) {
	return svc.lookup(ctx, func(p *namespaceActionProps) (*types.Namespace, error) {
		if ID == 0 {
			return nil, NamespaceErrInvalidID()
		}
		p.namespace.ID = ID
		return store.LookupComposeNamespaceByID(ctx, svc.store, ID)
	})
}

func (svc *namespace) onSearch(ctx context.Context, filter types.NamespaceFilter, aProps *namespaceActionProps) (types.NamespaceSet, types.NamespaceFilter, error) {
	return svc.Find(ctx, filter)
}

func (svc *namespace) onCreate(ctx context.Context, new *types.Namespace) error {
	// NOTE: must NOT call svc.Create here — the generated Create wrapper invokes
	// onCreate, so delegating back to Create is unbounded recursion. This holds
	// the actual create logic (mirrors module's createModule).
	if err := refuseUngoverned(); err != nil {
		return err
	}

	return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
		if !handle.IsValid(new.Slug) {
			return NamespaceErrInvalidHandle()
		}

		if !svc.ac.CanCreateNamespace(ctx) {
			return NamespaceErrNotAllowedToCreate()
		}

		if err = svc.uniqueCheck(ctx, new); err != nil {
			return err
		}

		if err = svc.services.eventbus.WaitFor(ctx, event.NamespaceBeforeCreate(new, nil)); err != nil {
			return err
		}

		new.ID = nextID()
		new.CreatedAt = *now()
		new.CreatedBy = auth.GetIdentityFromContext(ctx).Identity()
		new.UpdatedAt = nil
		new.DeletedAt = nil

		if err = store.CreateComposeNamespace(ctx, s, new); err != nil {
			return err
		}

		if err = updateTranslations(ctx, svc.ac, svc.services.locale, new.EncodeTranslations()...); err != nil {
			return err
		}

		if err = label.Create(ctx, s, new); err != nil {
			return err
		}

		_ = svc.services.eventbus.WaitForEach(ctx, event.NamespaceAfterCreate(new, nil))
		return nil
	})
}

func (svc *namespace) onUpdate(ctx context.Context, s store.Storer, upd, res *types.Namespace, aProps *namespaceActionProps, before, after func() error) error {
	if !svc.ac.CanUpdateNamespace(ctx, res) {
		return NamespaceErrNotAllowedToUpdate()
	}

	if err := svc.uniqueCheck(ctx, upd); err != nil {
		return err
	}

	old := res.Clone()

	res.Name = upd.Name
	res.Slug = upd.Slug
	res.Enabled = upd.Enabled
	res.Meta = upd.Meta

	if err := svc.services.eventbus.WaitFor(ctx, event.NamespaceBeforeUpdate(res, old)); err != nil {
		return err
	}

	if err := updateTranslations(ctx, svc.ac, svc.services.locale, res.EncodeTranslations()...); err != nil {
		return err
	}

	_ = svc.services.eventbus.WaitForEach(ctx, event.NamespaceAfterUpdate(res, old))
	return nil
}

func (svc *namespace) onDelete(ctx context.Context, s store.Storer, res *types.Namespace, aProps *namespaceActionProps) error {
	if !svc.ac.CanDeleteNamespace(ctx, res) {
		return NamespaceErrNotAllowedToDelete()
	}

	old := res.Clone()

	if err := svc.services.eventbus.WaitFor(ctx, event.NamespaceBeforeDelete(res, old)); err != nil {
		return err
	}

	res.DeletedAt = now()
	if err := store.UpdateComposeNamespace(ctx, s, res); err != nil {
		return err
	}

	_ = svc.services.eventbus.WaitForEach(ctx, event.NamespaceAfterDelete(nil, old))
	return nil
}

// matchesDisabled applies a namespace filter's Disabled state; nil keeps all.
func matchesDisabled(state *filter.State, ns *types.Namespace) bool {
	if state == nil {
		return true
	}

	switch *state {
	case filter.StateExcluded:
		return ns.Enabled
	case filter.StateExclusive:
		return !ns.Enabled
	default:
		return true
	}
}

// search fn() orchestrates pages search, namespace preload and check
func (svc namespace) Find(ctx context.Context, filter types.NamespaceFilter) (set types.NamespaceSet, f types.NamespaceFilter, err error) {
	var (
		aProps = &namespaceActionProps{filter: &filter}
	)

	// For each fetched item, store backend will check if it is valid or not
	filter.Check = func(res *types.Namespace) (bool, error) {
		if !svc.ac.CanReadNamespace(ctx, res) {
			return false, nil
		}

		return matchesDisabled(filter.Disabled, res), nil
	}

	err = func() error {
		if !svc.ac.CanSearchNamespaces(ctx) {
			return NamespaceErrNotAllowedToSearch()
		}

		if len(filter.Labels) > 0 {
			filter.LabeledIDs, err = label.Search(
				ctx,
				svc.store,
				types.Namespace{}.LabelResourceKind(),
				filter.Labels,
			)

			if err != nil {
				return err
			}

			// labels specified but no labeled resources found
			if len(filter.LabeledIDs) == 0 {
				return nil
			}
		}

		if set, f, err = store.SearchComposeNamespaces(ctx, svc.store, filter); err != nil {
			return err
		}

		// i18n
		tag := locale.GetAcceptLanguageFromContext(ctx)
		set.Walk(func(n *types.Namespace) error {
			n.DecodeTranslations(svc.services.locale.Locale().ResourceTranslations(tag, n.ResourceTranslation()))
			return nil
		})

		if err = label.Load(ctx, svc.store, toLabeledNamespaces(set)...); err != nil {
			return err
		}

		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, NamespaceActionSearch, err)
}

// FindByHandle is an alias for FindBySlug
func (svc namespace) FindByHandle(ctx context.Context, handle string) (ns *types.Namespace, err error) {
	return svc.FindBySlug(ctx, handle)
}

func (svc namespace) FindBySlug(ctx context.Context, slug string) (ns *types.Namespace, err error) {
	return svc.lookup(ctx, func(aProps *namespaceActionProps) (*types.Namespace, error) {
		if !handle.IsValid(slug) {
			return nil, NamespaceErrInvalidHandle()
		}

		aProps.namespace.Slug = slug
		return store.LookupComposeNamespaceBySlug(ctx, svc.store, slug)
	})
}

// FindByAny tries to find namespace by id, handle or slug
func (svc namespace) FindByAny(ctx context.Context, identifier interface{}) (r *types.Namespace, err error) {
	if ID, ok := identifier.(uint64); ok {
		r, err = svc.FindByID(ctx, ID)
	} else if strIdentifier, ok := identifier.(string); ok {
		if ID, _ := strconv.ParseUint(strIdentifier, 10, 64); ID > 0 {
			r, err = svc.FindByID(ctx, ID)
		} else {
			r, err = svc.FindByHandle(ctx, strIdentifier)
			if err == nil && r.ID == 0 {
				r, err = svc.FindBySlug(ctx, strIdentifier)
			}
		}
	} else {
		err = NamespaceErrInvalidID()
	}

	if err != nil {
		return
	}

	return
}

func (svc namespace) Clone(ctx context.Context, namespaceID uint64, dup *types.Namespace, decoder func() (envoyx.NodeSet, error)) (ns *types.Namespace, err error) {
	if err = refuseUngoverned(); err != nil {
		return nil, err
	}
	ns, _, err = svc.clone(ctx, namespaceID, dup, decoder)
	return
}

// clone copies a namespace and reports, per resource type, the ID each copied
// module, module field, page, page layout and chart was given.
func (svc namespace) clone(ctx context.Context, namespaceID uint64, dup *types.Namespace, decoder func() (envoyx.NodeSet, error)) (ns *types.Namespace, ids types.NamespaceCloneIDs, err error) {
	return svc.cloneFrom(ctx, nil, namespaceID, dup, decoder)
}

// cloneFrom is clone with the source namespace read from src; nil reads it
// from the service's own store, and checks that it may be exported
func (svc namespace) cloneFrom(ctx context.Context, src store.Storer, namespaceID uint64, dup *types.Namespace, decoder func() (envoyx.NodeSet, error)) (ns *types.Namespace, ids types.NamespaceCloneIDs, err error) {
	var (
		aProps = &namespaceActionProps{namespace: dup}
	)

	err = func() error {
		err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			// Preparation
			// - target namespace
			from := src
			if from == nil {
				from = s
			}
			targetNs, err := loadNamespace(ctx, from, namespaceID)
			if errors.IsNotFound(err) {
				return NamespaceErrNotFound()
			} else if err != nil {
				return err
			}
			aProps.setNamespace(targetNs)

			// - destination namespace
			if dup.Slug != "" {
				dstNs, err := store.LookupComposeNamespaceBySlug(ctx, s, dup.Slug)
				if err != nil && err != store.ErrNotFound {
					return err
				}
				if dstNs != nil {
					return NamespaceErrHandleNotUnique()
				}
			}

			// Access control: reading everything copied, and creating the copy
			if src == nil {
				if err = svc.canExport(ctx, targetNs); err != nil {
					return err
				}
			}
			if err = svc.canImport(ctx); err != nil {
				return err
			}

			// get namespace resources
			nn, err := decoder()
			if err != nil {
				return err
			}

			aProps.setNamespace(dup)
			dup, ids, err = svc.envoyRun(ctx, s, nn, targetNs, dup, envoyRunHooks{})
			if err != nil {
				return err
			}

			dup, err = store.LookupComposeNamespaceBySlug(ctx, s, dup.Slug)
			if err != nil {
				return err
			}
			tag := locale.GetAcceptLanguageFromContext(ctx)
			dup.DecodeTranslations(svc.services.locale.Locale().ResourceTranslations(tag, dup.ResourceTranslation()))

			aProps.setNamespace(dup)

			return nil
		})
		if err != nil {
			return err
		}

		err = svc.reloadServices(ctx, dup)
		return err
	}()

	return dup, ids, svc.recordAction(ctx, aProps, NamespaceActionClone, err)
}

func (svc namespace) ImportInit(ctx context.Context, f multipart.File, size int64) (namespaceImportSession, error) {
	if err := refuseUngoverned(); err != nil {
		return namespaceImportSession{}, err
	}

	var (
		aProps  = &namespaceActionProps{}
		err     error
		ns      *types.Namespace
		session namespaceImportSession
		nodes   envoyx.NodeSet

		esvc  = envoyx.Global()
		files [][]byte
	)

	err = func() error {
		// access control
		if err := svc.canImportNamespaces(ctx); err != nil {
			return err
		}

		// archive type check
		mt, err := mimetype.DetectReader(f)
		if err != nil {
			return err
		}
		aProps.setArchiveFormat(mt.Extension())
		if !mt.Is("application/zip") {
			return NamespaceErrUnsupportedImportFormat()
		}

		_, err = f.Seek(0, 0)
		if err != nil {
			return err
		}

		// un-archive
		archive, err := zip.NewReader(f, size)
		if err != nil {
			return err
		}

		for _, zf := range archive.File {
			if zf.FileInfo().IsDir() {
				continue
			}

			f, err := zf.Open()
			if err != nil {
				return err
			}
			defer f.Close()

			doc, err := io.ReadAll(f)
			if err != nil {
				return err
			}
			files = append(files, doc)
		}

		if nodes, err = decodeNamespaceImport(ctx, esvc, files); err != nil {
			return err
		}

		// store a session for later
		session = namespaceImportSession{
			SessionID: nextID(),
			UserID:    auth.GetIdentityFromContext(ctx).Identity(),

			CreatedAt: *now(),
			Nodes:     nodes,
			files:     files,
		}

		// find the ns node
		for _, n := range nodes {
			if n.ResourceType == types.NamespaceResourceType {
				ns = n.Resource.(*types.Namespace)
			}
		}
		if ns == nil {
			return NamespaceErrImportMissingNamespace()
		}

		// session needs to have namespaceID if ns Handle is not provided
		session.NamespaceID = ns.ID
		session.Name = ns.Name
		session.Slug = ns.Slug
		namespaceSessionStore[session.SessionID] = session

		aProps.setNamespace(ns)
		return nil
	}()

	return session, svc.recordAction(ctx, aProps, NamespaceActionImportInit, err)
}

// decodeNamespaceImport decodes the documents of an import archive
func decodeNamespaceImport(ctx context.Context, esvc *envoyx.Service, files [][]byte) (nodes envoyx.NodeSet, err error) {
	for _, doc := range files {
		nn, _, err := esvc.Decode(ctx, envoyx.DecodeParams{
			Type: envoyx.DecodeTypeIO,
			Params: map[string]any{
				"reader": bytes.NewReader(doc),
				"mime":   "text/yaml",
			},
		})
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, nn...)
	}
	return
}

// importSession returns the caller's import session with freshly decoded nodes
func (svc namespace) importSession(ctx context.Context, sessionID uint64) (session namespaceImportSession, err error) {
	session, ok := namespaceSessionStore[sessionID]
	if !ok || session.UserID != auth.GetIdentityFromContext(ctx).Identity() {
		// sessions of other users are out of reach
		return session, NamespaceErrImportSessionNotFound()
	}

	if session.files != nil {
		session.Nodes, err = decodeNamespaceImport(ctx, envoyx.Global(), session.files)
	}
	return
}

// importTarget returns the namespace the slug names here, which the import
// would update, and nil when it makes a new one
func (svc namespace) importTarget(ctx context.Context, s store.Storer, dup *types.Namespace, opt NamespaceImportOptions) (dst *types.Namespace, err error) {
	if !handle.IsValid(dup.Slug) {
		return nil, NamespaceErrInvalidHandle()
	}
	if dup.Slug == "" {
		return nil, nil
	}

	dst, err = store.LookupComposeNamespaceBySlug(ctx, s, dup.Slug)
	if err == store.ErrNotFound {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	if !opt.Update {
		return nil, NamespaceErrHandleNotUnique()
	}
	if dst.ProjectID != 0 {
		return nil, NamespaceErrImportIntoProject()
	}
	if !svc.ac.CanUpdateNamespace(ctx, dst) {
		return nil, NamespaceErrNotAllowedToUpdate()
	}
	if opt.Prune && !svc.ac.CanDeleteNamespace(ctx, dst) {
		return nil, NamespaceErrNotAllowedToDelete()
	}
	return dst, nil
}

// ImportCheck reports what running the import session under the given name
// and slug would do, and writes nothing
func (svc namespace) ImportCheck(ctx context.Context, sessionID uint64, dup *types.Namespace, opt NamespaceImportOptions) (review NamespaceImportReview, err error) {
	if err = refuseUngoverned(); err != nil {
		return
	}
	if err = svc.canImportNamespaces(ctx); err != nil {
		return
	}

	session, err := svc.importSession(ctx, sessionID)
	if err != nil {
		return
	}

	opt.Update = true
	opt.Prune = false
	dst, err := svc.importTarget(ctx, svc.store, dup, opt)
	if err != nil {
		return
	}

	_, _, err = svc.envoyRun(ctx, svc.store, session.Nodes, &types.Namespace{ID: session.NamespaceID, Slug: session.Slug, Name: session.Name}, dup, envoyRunHooks{
		baked: func(gg *envoyx.DepGraph, nodes envoyx.NodeSet) (bool, error) {
			if err := svc.importDenied(ctx, svc.store, nodes, nil); err != nil {
				return false, err
			}
			if err := svc.checkImportRights(ctx, svc.store, nodes); err != nil {
				return false, err
			}
			review, _, err = opt.Inspect(ctx, svc.store, gg, nodes)
			return false, err
		},
	})
	if err != nil {
		return
	}

	if dst != nil {
		review.Exists = true
		review.NamespaceID = dst.ID
	}

	// lists, never null, for whoever reads the review as JSON
	for _, l := range []*[]string{&review.Creates, &review.Updates, &review.Leftovers, &review.Unresolved} {
		if *l == nil {
			*l = []string{}
		}
	}
	return
}

func (svc namespace) ImportRun(ctx context.Context, sessionID uint64, dup *types.Namespace, opt NamespaceImportOptions) (ns *types.Namespace, err error) {
	if err = refuseUngoverned(); err != nil {
		return nil, err
	}

	var (
		aProps = &namespaceActionProps{namespace: dup}
	)

	err = func() error {
		var (
			newNS *types.Namespace
		)

		err = store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) error {
			// access control
			if err = svc.canImportNamespaces(ctx); err != nil {
				return err
			}

			if _, err = svc.importTarget(ctx, s, dup, opt); err != nil {
				return err
			}

			session, err := svc.importSession(ctx, sessionID)
			if err != nil {
				return err
			}
			defer func() {
				delete(namespaceSessionStore, sessionID)
			}()

			aProps.setNamespace(dup)

			var (
				hooks envoyRunHooks
				prune func(context.Context, store.Storer) error
			)
			hooks.baked = func(gg *envoyx.DepGraph, nodes envoyx.NodeSet) (bool, error) {
				if err := svc.importDenied(ctx, s, nodes, nil); err != nil {
					return false, err
				}
				return true, svc.checkImportRights(ctx, s, nodes)
			}
			if opt.Inspect != nil {
				hooks.baked = func(gg *envoyx.DepGraph, nodes envoyx.NodeSet) (bool, error) {
					if err := svc.importDenied(ctx, s, nodes, nil); err != nil {
						return false, err
					}
					if err := svc.checkImportRights(ctx, s, nodes); err != nil {
						return false, err
					}
					var review NamespaceImportReview
					review, prune, err = opt.Inspect(ctx, s, gg, nodes)
					if err != nil {
						return false, err
					}
					if len(review.Unresolved) > 0 && !opt.AllowUnresolved {
						return false, NamespaceErrImportUnresolved()
					}
					return true, nil
				}
				hooks.encoded = func() error {
					if !opt.Prune || prune == nil {
						return nil
					}
					return prune(ctx, s)
				}
			}

			newNS, _, err = svc.envoyRun(ctx, s, session.Nodes, &types.Namespace{ID: session.NamespaceID, Slug: session.Slug, Name: session.Name}, dup, hooks)
			if err != nil {
				return err
			}

			newNS, err = store.LookupComposeNamespaceBySlug(ctx, s, newNS.Slug)
			if err != nil {
				return err
			}

			aProps.setNamespace(newNS)
			return nil
		})
		if err != nil {
			return err
		}

		err = svc.reloadServices(ctx, newNS)
		dup = newNS
		return err
	}()

	return dup, svc.recordAction(ctx, aProps, NamespaceActionImportRun, err)
}

// lookup fn() orchestrates namespace lookup, and check
func (svc namespace) lookup(ctx context.Context, lookup func(*namespaceActionProps) (*types.Namespace, error)) (ns *types.Namespace, err error) {
	var aProps = &namespaceActionProps{namespace: &types.Namespace{}}

	err = func() error {
		if ns, err = lookup(aProps); errors.IsNotFound(err) {
			return NamespaceErrNotFound()
		} else if err != nil {
			return err
		}

		aProps.setNamespace(ns)

		// Soft-deleted namespaces are excluded from every search path;
		// returning them from direct lookups made by-ID reads disagree
		// with lists (a deleted namespace stayed reachable by ID but was
		// invisible by slug/handle). Undelete does not pass through here
		// (updater uses loadNamespace directly).
		if ns.DeletedAt != nil {
			return NamespaceErrNotFound()
		}

		if !svc.ac.CanReadNamespace(ctx, ns) {
			return NamespaceErrNotAllowedToRead()
		}

		if err = label.Load(ctx, svc.store, ns); err != nil {
			return err
		}

		return nil
	}()

	return ns, svc.recordAction(ctx, aProps, NamespaceActionLookup, err)
}

func (svc namespace) uniqueCheck(ctx context.Context, ns *types.Namespace) (err error) {
	if ns.Slug != "" {
		if e, _ := store.LookupComposeNamespaceBySlug(ctx, svc.store, ns.Slug); e != nil && e.ID != ns.ID {
			return NamespaceErrHandleNotUnique()
		}
	}

	return nil
}

// onUndelete clears the delete marker. A deleted namespace is unreachable by
// slug, so the caller arrives with its ID; nothing inside it was touched by the
// delete, so nothing else needs restoring.
func (svc *namespace) onUndelete(ctx context.Context, s store.Storer, res *types.Namespace, aProps *namespaceActionProps) error {
	if !svc.ac.CanDeleteNamespace(ctx, res) {
		return NamespaceErrNotAllowedToUndelete()
	}
	res.DeletedAt = nil
	return store.UpdateComposeNamespace(ctx, s, res)
}

func (svc namespace) canExport(ctx context.Context, namespace *types.Namespace) error {
	// Preload all of the relevant stuff for access control
	// - modules
	//   no need to load fields
	mm, _, err := store.SearchComposeModules(ctx, svc.store, types.ModuleFilter{NamespaceID: namespace.ID})
	if err != nil {
		return err
	}
	// - pages
	pp, _, err := store.SearchComposePages(ctx, svc.store, types.PageFilter{NamespaceID: namespace.ID})
	if err != nil {
		return err
	}
	// - charts
	cc, _, err := store.SearchComposeCharts(ctx, svc.store, types.ChartFilter{NamespaceID: namespace.ID})
	if err != nil {
		return err
	}

	// access control
	// - namespace
	if !svc.ac.CanReadNamespace(ctx, namespace) {
		return NamespaceErrNotAllowedToRead()
	}
	// - modules
	for _, m := range mm {
		if !svc.services.modAc.CanReadModule(ctx, m) {
			return ModuleErrNotAllowedToRead()
		}
	}
	// - pages
	for _, p := range pp {
		if !svc.services.pageAc.CanReadPage(ctx, p) {
			return PageErrNotAllowedToRead()
		}
	}
	// - charts
	for _, c := range cc {
		if !svc.services.chartAc.CanReadChart(ctx, c) {
			return ChartErrNotAllowedToRead()
		}
	}
	return nil
}

func (svc namespace) canImport(ctx context.Context) error {

	// If a user is allowed to create a namespace, they are considered to be allowed
	// to create any underlying resource when it comes to importing.
	//
	// This was agreed upon internally and may change in the future.

	if !svc.ac.CanCreateNamespace(ctx) {
		return NamespaceErrNotAllowedToCreate()
	}
	return nil
}

// canImportNamespaces refuses a namespace import to a caller who may not
// create namespaces or may not import them
func (svc namespace) canImportNamespaces(ctx context.Context) error {
	if err := svc.canImport(ctx); err != nil {
		return err
	}
	if !svc.ac.CanImportNamespaces(ctx) {
		return NamespaceErrImportNotPermitted(&namespaceActionProps{refused: "namespaces (namespaces.import)"})
	}
	return nil
}

func (svc namespace) envoyRun(ctx context.Context, s store.Storer, nodes envoyx.NodeSet, oldNS, newNS *types.Namespace, hooks envoyRunHooks) (ns *types.Namespace, ids types.NamespaceCloneIDs, err error) {
	// Get the NS node
	oldRef := envoyx.Ref{
		ResourceType: types.NamespaceResourceType,
		Identifiers:  envoyx.MakeIdentifiers(oldNS.Slug, oldNS.ID),
		Scope: envoyx.Scope{
			ResourceType: types.NamespaceResourceType,
			Identifiers:  envoyx.MakeIdentifiers(oldNS.Slug, oldNS.ID),
		},
	}
	nsNode := envoyx.NodeForRef(oldRef, nodes...)
	if nsNode == nil {
		return nil, nil, NamespaceErrImportMissingNamespace()
	}
	auxNs := nsNode.Resource.(*types.Namespace)

	// Handle renames and references
	auxNs.ID = 0
	auxNs.Name = newNS.Name
	auxNs.Slug = newNS.Slug
	newNS = auxNs
	ns = newNS

	// Change the identifiers and references
	// - identifiers of the NS node
	nsNode.Identifiers = envoyx.MakeIdentifiers(newNS.Slug)
	nsNode.Scope.Identifiers = nsNode.Identifiers

	// - all the child refs
	for _, n := range nodes {
		nr := make(map[string]envoyx.Ref)
		for k, r := range n.References {
			if r.ResourceType == types.NamespaceResourceType {
				r.Identifiers = nsNode.Identifiers
			}
			if r.Scope.ResourceType == types.NamespaceResourceType {
				r.Scope = nsNode.Scope
			}
			nr[k] = r
		}
		n.References = nr
		if n.Scope.ResourceType == nsNode.Scope.ResourceType {
			n.Scope = nsNode.Scope
		}
	}

	// The source ID of every copied child, read back after the encode gives
	// each one its new ID.
	srcIDs := make(map[*envoyx.Node]uint64, len(nodes))
	for _, n := range nodes {
		if _, copied := namespaceCloneIDTypes[n.ResourceType]; copied && n.Resource != nil {
			srcIDs[n] = n.Resource.GetID()
		}
	}

	// Get expected placeholder refs
	// - roles
	roles, _, err := svc.services.envoy.Decode(ctx, envoyx.DecodeParams{
		Type: envoyx.DecodeTypeStore,
		Params: map[string]any{
			"storer": s,
			"dal":    dal.Service(),
		},
		Filter: map[string]envoyx.ResourceFilter{
			systemTypes.RoleResourceType: {},
		},
	})
	if err != nil {
		return
	}
	for _, r := range roles {
		r.Placeholder = true
	}
	nodes = append(nodes, roles...)

	// run the import
	gg, err := svc.services.envoy.Bake(ctx, envoyx.EncodeParams{
		Type: envoyx.EncodeTypeStore,
		Params: map[string]any{
			"storer": s,
			"dal":    dal.Service(),
		},
	}, nil, nodes...)
	if err != nil {
		return
	}

	if hooks.baked != nil {
		var write bool
		if write, err = hooks.baked(gg, nodes); err != nil || !write {
			return
		}
	}

	err = svc.services.envoy.Encode(ctx, envoyx.EncodeParams{
		Type: envoyx.EncodeTypeStore,
		Params: map[string]any{
			"storer": s,
			"dal":    dal.Service(),
		},
	}, gg)
	if err != nil {
		return
	}

	if hooks.encoded != nil {
		if err = hooks.encoded(); err != nil {
			return
		}
	}

	ids = make(types.NamespaceCloneIDs)
	for n, src := range srcIDs {
		dst := n.Resource.GetID()
		if src == 0 || dst == 0 || src == dst {
			continue
		}
		if ids[n.ResourceType] == nil {
			ids[n.ResourceType] = make(map[uint64]uint64)
		}
		ids[n.ResourceType][src] = dst
	}

	return
}

// namespaceCloneIDTypes are the child resource types whose IDs a clone reports.
var namespaceCloneIDTypes = map[string]struct{}{
	types.ModuleResourceType:      {},
	types.ModuleFieldResourceType: {},
	types.PageResourceType:        {},
	types.PageLayoutResourceType:  {},
	types.ChartResourceType:       {},
}

func (svc namespace) reloadServices(ctx context.Context, ns *types.Namespace) (err error) {
	// Adjust name res. tr. since we're changing it
	if err = updateTranslations(ctx, svc.ac, svc.services.locale, &locale.ResourceTranslation{
		Resource: ns.ResourceTranslation(),
		Key:      types.LocaleKeyNamespaceName.Path,
		Msg:      locale.SanitizeMessage(ns.Name),
	}); err != nil {
		return
	}

	// Reload RBAC rules (in case import brought in something new)
	rbac.Global().Reload(ctx)
	if err = locale.Global().ReloadResourceTranslations(ctx); err != nil {
		return
	}

	// Reload workflow-triggers (in case import brought in something new)
	if err = automationService.DefaultWorkflow.Load(ctx); err != nil {
		// should not be a fatal error
		err = nil
	}

	return
}

func (svc namespace) CloneFromStore(ctx context.Context, sourceNsID uint64, dup *types.Namespace) (*types.Namespace, error) {
	ns, _, err := svc.CloneFromStoreWithIDs(ctx, sourceNsID, dup)
	return ns, err
}

// CloneFromStoreWithIDs is CloneFromStore that also reports the ID each copied
// child resource was given, per resource type.
func (svc namespace) CloneFromStoreWithIDs(ctx context.Context, sourceNsID uint64, dup *types.Namespace) (*types.Namespace, types.NamespaceCloneIDs, error) {
	return svc.cloneFromStore(ctx, nil, sourceNsID, dup)
}

// CloneFromSourceWithIDs is CloneFromStoreWithIDs with the source namespace
// read from src, a store other than the one the copy is written to.
func (svc namespace) CloneFromSourceWithIDs(ctx context.Context, src store.Storer, sourceNsID uint64, dup *types.Namespace) (*types.Namespace, types.NamespaceCloneIDs, error) {
	return svc.cloneFromStore(ctx, src, sourceNsID, dup)
}

func (svc namespace) cloneFromStore(ctx context.Context, src store.Storer, sourceNsID uint64, dup *types.Namespace) (*types.Namespace, types.NamespaceCloneIDs, error) {
	var from store.Storer = svc.store
	if src != nil {
		from = src
	}

	srcNs, err := store.LookupComposeNamespaceByID(ctx, from, sourceNsID)
	if err != nil {
		return nil, nil, err
	}

	// Scope every child resource type to the source namespace, otherwise the
	// decode returns only the namespace shell and the clone (used by project
	// revision/publish) loses all modules, pages, layouts and charts.
	//
	// ModuleField is deliberately NOT listed here. StoreDecoder already
	// attaches each module's fields as nested children when it decodes
	// ModuleResourceType (see extendedModuleDecoder in
	// compose/envoy/store_decode.go), properly scoped by ModuleID. Adding
	// ModuleFieldResourceType as its own top-level entry decodes it a
	// second time via makeModuleFieldFilter, which — unlike its sibling
	// filter builders — ignores the scope it's given and so returns every
	// module field in the store. Those duplicate/foreign field nodes ride
	// along through Bake/Encode and, since the destination namespace does
	// not exist yet when Prepare runs (so matchupModuleFields never matches
	// them against an existing row), each duplicate gets its own fresh ID
	// and is upserted alongside the correctly-scoped copy — tripping the
	// (name, module_id) unique index on module_field. See
	// TestCloneNamespace_WithModuleField in tests/envoy for a regression
	// test. The working import/export filter (tests/envoy/import_export_test.go)
	// has never listed ModuleFieldResourceType for this same reason.
	nsScope := envoyx.ResourceFilter{
		Scope: envoyx.Scope{
			ResourceType: types.NamespaceResourceType,
			Identifiers:  envoyx.MakeIdentifiers(srcNs.Slug, sourceNsID),
		},
	}

	return svc.cloneFrom(ctx, src, sourceNsID, dup, func() (envoyx.NodeSet, error) {
		nn, _, err := svc.services.envoy.Decode(ctx, envoyx.DecodeParams{
			Type: envoyx.DecodeTypeStore,
			Params: map[string]any{
				"storer": from,
				"dal":    dal.Service(),
			},
			Filter: map[string]envoyx.ResourceFilter{
				types.NamespaceResourceType:  {Identifiers: envoyx.MakeIdentifiers(srcNs.Slug, sourceNsID)},
				types.ModuleResourceType:     nsScope,
				types.PageResourceType:       nsScope,
				types.PageLayoutResourceType: nsScope,
				types.ChartResourceType:      nsScope,
			},
		})
		return nn, err
	})
}

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service/appstore"
	"github.com/crusttech/human/server/system/types"
)

type (
	connectionAccessController interface {
		CanSearchConnections(ctx context.Context) bool

		CanCreateConnection(context.Context) bool
		CanReadConnection(context.Context, *types.Connection) bool
		CanUpdateConnection(context.Context, *types.Connection) bool
		CanDeleteConnection(context.Context, *types.Connection) bool
	}

	ConnectionService interface {
		FindByID(ctx context.Context, ID uint64) (*types.Connection, error)
		Create(ctx context.Context, new *types.Connection) (*types.Connection, error)
		Update(ctx context.Context, upd *types.Connection) (*types.Connection, error)
		DeleteByID(ctx context.Context, ID uint64) error
		UndeleteByID(ctx context.Context, ID uint64) error
		Search(ctx context.Context, filter types.ConnectionFilter) (types.ConnectionSet, types.ConnectionFilter, error)
		Import(ctx context.Context, catalogID string) (*types.Connection, error)
		Enable(ctx context.Context, ID uint64) (*types.Connection, error)
	}

	ConfiguredConnectionService interface {
		FindByID(ctx context.Context, ID uint64) (*types.ConfiguredConnection, error)
		Search(ctx context.Context, filter types.ConfiguredConnectionFilter) (types.ConfiguredConnectionSet, types.ConfiguredConnectionFilter, error)
		DeleteByID(ctx context.Context, ID uint64) error
		Enable(ctx context.Context, ID uint64) (*types.ConfiguredConnection, error)
	}

	dispatchRsp struct {
		dalConnection *types.DalConnection
	}

	connectionServices struct {
		configuredConnection *configuredConnection
		catalog              appstore.Client
		logger               *zap.Logger

		// catalogUpdates holds, per catalog connection, what its newer catalog
		// definition would change. Populated by the detection loop and
		// surfaced as Connection.UpdateAvailable and UpdateChanges; derived
		// state, not persisted.
		catalogUpdates   map[uint64][]types.ConnectionUpdateChange
		catalogUpdatesMu sync.RWMutex
	}
)

// catalogIDToSyntheticID converts a catalog string ID to a stable uint64
// by hashing with FNV-64a and setting bit 63 to avoid collision with DB IDs.
func catalogIDToSyntheticID(catalogID string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(catalogID))
	return h.Sum64() | (1 << 63)
}

// stringifySelectorIndices walks a decoded catalog structure and turns numeric
// selector segments (e.g. messages.0.id, where 0 is a JSON number) into strings.
// The typed selector is []string, so a bare number would otherwise land as ""
// and break array indexing at extraction time.
func stringifySelectorIndices(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			if k == "selector" {
				if arr, ok := val.([]any); ok {
					for i, e := range arr {
						if f, ok := e.(float64); ok {
							arr[i] = strconv.FormatInt(int64(f), 10)
						}
					}
				}
				continue
			}
			stringifySelectorIndices(val)
		}
	case []any:
		for _, e := range t {
			stringifySelectorIndices(e)
		}
	}
}

// copyCatalogJSON copies a catalog sub-struct into a typed destination, healing
// numeric selector indices on the way (see stringifySelectorIndices).
func copyCatalogJSON(src, dst any) {
	raw, err := json.Marshal(src)
	if err != nil {
		return
	}
	var generic any
	if json.Unmarshal(raw, &generic) == nil {
		stringifySelectorIndices(generic)
		if fixed, err := json.Marshal(generic); err == nil {
			raw = fixed
		}
	}
	_ = json.Unmarshal(raw, dst)
}

// catalogConnectionToLocal converts a full appstore connection to a local Connection struct
// with a synthetic ID, source=catalog, and full config populated.
func catalogConnectionToLocal(conn *appstore.Connection) *types.Connection {
	c := &types.Connection{
		ID:        catalogIDToSyntheticID(conn.ID),
		Handle:    conn.Handle,
		CatalogID: conn.ID,
		Source:    "catalog",
		Status:    "draft",
		Meta: types.ConnectionMeta{
			Short:       conn.Meta.Short,
			Description: conn.Meta.Description,
			Icon:        conn.Meta.Icon,
			Tags:        conn.Meta.Tags,
			Setup:       catalogSetup(conn.Setup),
		},
	}
	if conn.Service != nil {
		raw, _ := json.Marshal(conn.Service)
		_ = json.Unmarshal(raw, &c.Service)
	}
	if conn.Operations != nil {
		copyCatalogJSON(conn.Operations, &c.Operations)
	}
	if conn.Resources != nil {
		copyCatalogJSON(conn.Resources, &c.Resources)
	}
	return c
}

// catalogSetup is the app store's setup guidance as a connector keeps it; nil
// when the app store sends none.
func catalogSetup(s *appstore.Setup) *types.ConnectionSetup {
	if s == nil || (s.Credentials == "" && s.Webhooks == "") {
		return nil
	}
	return &types.ConnectionSetup{Credentials: s.Credentials, Webhooks: s.Webhooks}
}

func Connection() *connection {
	return &connection{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
		services: &connectionServices{
			logger:         DefaultLogger.Named("connection"),
			catalogUpdates: make(map[uint64][]types.ConnectionUpdateChange),
		},
	}
}

func (svc *connection) WithConfiguredConnection(cc *configuredConnection) *connection {
	svc.services.configuredConnection = cc
	return svc
}

func (svc *connection) WithCatalog(c appstore.Client) *connection {
	svc.services.catalog = c
	return svc
}

func (svc *connection) FindByID(ctx context.Context, ID uint64) (res *types.Connection, err error) {
	var (
		aProps = &connectionActionProps{connection: &types.Connection{ID: ID}}
	)

	err = func() error {
		res, err = loadConnection(ctx, svc.store, ID)
		if err != nil {
			// High bit set → synthetic catalog ID. Try catalog lookup.
			if svc.services.catalog != nil && ID&(1<<63) != 0 {
				res, err = svc.findByCatalogSyntheticID(ctx, ID)
				if err != nil {
					return err
				}
				aProps.setConnection(res)
				svc.deriveParams(res)
				return nil
			}
			return err
		}

		aProps.setConnection(res)

		if !svc.ac.CanReadConnection(ctx, res) {
			return ConnectionErrNotAllowedToRead()
		}

		if err = label.Load(ctx, svc.store, res); err != nil {
			return err
		}

		if res.Source == "catalog" {
			res.Status = "active"
			svc.markCatalogUpdate(res)
		}

		svc.deriveParams(res)

		if counts, countErr := svc.countConfiguredByIDs(ctx, []uint64{res.ID}); countErr != nil {
			svc.services.logger.Warn("could not count configured connections", zap.Error(countErr))
		} else {
			res.InstalledCount = counts[res.ID]
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ConnectionActionLookup, err)
}

// findByCatalogSyntheticID pages through the catalog until it finds the entry
// whose catalogIDToSyntheticID hash matches id, then fetches the full config.
func (svc *connection) findByCatalogSyntheticID(ctx context.Context, id uint64) (*types.Connection, error) {
	const pageSize = 50
	for page := 1; ; page++ {
		summaries, err := svc.services.catalog.ListPage(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		for _, s := range summaries {
			if catalogIDToSyntheticID(s.ID) == id {
				conn, err := svc.services.catalog.GetConnection(ctx, s.ID)
				if err != nil {
					return nil, err
				}
				return catalogConnectionToLocal(conn), nil
			}
		}
		if len(summaries) < pageSize {
			break
		}
	}
	return nil, ConnectionErrNotFound()
}

// beforeCreate runs after the create RBAC check and before id/timestamps are
// assigned. It normalises + validates the incoming connection, enforces handle
// uniqueness and fills in the audit/default fields the generated body does not.
func (svc *connection) beforeCreate(ctx context.Context, new *types.Connection) (err error) {
	svc.preprocess(new)

	if err = svc.validateConnection(new); err != nil {
		return err
	}

	if err = svc.uniqueHandleCheck(ctx, new.Handle, 0); err != nil {
		return err
	}

	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	new.Revision = 1

	if new.Status == "" {
		new.Status = "draft"
	}

	if new.Source == "" {
		new.Source = "local"
	}

	return nil
}

// afterCreate derives the read-only DerivedParams on the freshly stored record.
func (svc *connection) afterCreate(ctx context.Context, res *types.Connection) error {
	svc.deriveParams(res)
	return nil
}

// beforeDelete rejects deletion while active ConfiguredConnections reference the
// connection.
func (svc *connection) beforeDelete(ctx context.Context, res *types.Connection) error {
	cc, _, err := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{
		ConnectionID: res.ID,
	})
	if err != nil {
		return err
	}
	if len(cc) > 0 {
		return ConnectionErrHasActiveConnections()
	}

	names, err := svc.permittingProjects(ctx, res.ID)
	if err != nil {
		return err
	}
	if len(names) > 0 {
		return ConnectionErrPermittedByProjects(&connectionActionProps{projects: strings.Join(names, ", ")})
	}

	// stamp the deleter (the generated soft-delete only sets DeletedAt)
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()

	return nil
}

// permittingProjects names, once each, the projects whose live version or
// newest version permits the connector.
func (svc *connection) permittingProjects(ctx context.Context, connectionID uint64) ([]string, error) {
	live, _, err := store.SearchProjects(ctx, svc.store, types.ProjectFilter{LiveOrHead: true, Deleted: filter.StateExcluded})
	if err != nil {
		return nil, err
	}
	heads, _, err := store.SearchProjects(ctx, svc.store, types.ProjectFilter{HeadsOnly: true, Deleted: filter.StateExcluded})
	if err != nil {
		return nil, err
	}

	byChain := map[uint64]string{}
	for _, p := range append(live, heads...) {
		if permittedConnectors(p)[connectionID] == nil {
			continue
		}
		if _, ok := byChain[p.RootProjectID()]; ok {
			continue
		}
		name := p.Meta.Short
		if name == "" {
			name = p.Handle
		}
		byChain[p.RootProjectID()] = name
	}

	names := slices.Collect(maps.Values(byChain))
	sort.Strings(names)
	return names, nil
}

// beforeUndelete clears the deleter; the generated undelete only resets DeletedAt.
func (svc *connection) beforeUndelete(ctx context.Context, res *types.Connection) error {
	res.DeletedBy = 0
	return nil
}

func (svc *connection) Update(ctx context.Context, upd *types.Connection) (res *types.Connection, err error) {
	var (
		aProps = &connectionActionProps{update: upd}
		old    *types.Connection
	)

	err = func() (err error) {
		if res, err = loadConnection(ctx, svc.store, upd.ID); err != nil {
			return err
		}
		old = res.Clone()

		aProps.setConnection(res)

		if !svc.ac.CanUpdateConnection(ctx, res) {
			return ConnectionErrNotAllowedToUpdate()
		}

		svc.preprocess(upd)

		if err = svc.validateConnection(upd); err != nil {
			return err
		}

		if upd.Handle != res.Handle {
			if err = svc.uniqueHandleCheck(ctx, upd.Handle, upd.ID); err != nil {
				return err
			}
		}

		res.Handle = upd.Handle
		res.Meta = upd.Meta
		res.Service = upd.Service
		res.Resources = upd.Resources
		res.Operations = upd.Operations
		res.Revision++

		n := now()
		res.UpdatedAt = n
		res.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()

		if err = store.UpdateConnection(ctx, svc.store, res); err != nil {
			return err
		}

		if label.Changed(res.Labels, upd.Labels) {
			if err = label.Update(ctx, svc.store, upd); err != nil {
				return err
			}
			res.Labels = upd.Labels
		}

		svc.deriveParams(res)

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ConnectionActionUpdate, err, old, res)
}

func (svc *connection) Enable(ctx context.Context, ID uint64) (res *types.Connection, err error) {
	var (
		aProps = &connectionActionProps{connection: &types.Connection{ID: ID}}
		old    *types.Connection
	)

	err = func() (err error) {
		if res, err = loadConnection(ctx, svc.store, ID); err != nil {
			return err
		}
		old = res.Clone()

		aProps.setConnection(res)

		if !svc.ac.CanUpdateConnection(ctx, res) {
			return ConnectionErrNotAllowedToUpdate()
		}

		if err = svc.validateConnectionEnable(res); err != nil {
			return err
		}

		res.Status = "active"
		n := now()
		res.UpdatedAt = n
		res.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()

		if err = store.UpdateConnection(ctx, svc.store, res); err != nil {
			return err
		}

		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ConnectionActionUpdate, err, old, res)
}

// matchesQuery checks if name matches query (case-insensitive substring).
func matchesQuery(query, name string) bool {
	return strings.Contains(strings.ToLower(name), strings.ToLower(query))
}

func (svc *connection) Search(ctx context.Context, filter types.ConnectionFilter) (set types.ConnectionSet, f types.ConnectionFilter, err error) {
	var (
		aProps = &connectionActionProps{filter: &filter}
	)

	filter.Check = func(res *types.Connection) (bool, error) {
		return svc.ac.CanReadConnection(ctx, res), nil
	}

	err = func() error {
		if !svc.ac.CanSearchConnections(ctx) {
			return ConnectionErrNotAllowedToSearch()
		}

		set, f, err = store.SearchConnections(ctx, svc.store, filter)
		if err != nil {
			return err
		}

		// Merge with appstore catalog when configured.
		// DB records keep their stored Source value ("catalog" or "local").
		// Catalog-only entries (not yet imported) are added to the first page.
		var catalogOnly []*types.Connection
		if svc.services.catalog != nil {
			// Fetch ALL catalog summaries (bounded to 1000 entries).
			const maxPages = 20
			const pageSize = 50
			var allSummaries []appstore.ConnectionSummary
			catFetchOK := true
			for page := 1; page <= maxPages; page++ {
				summaries, catErr := svc.services.catalog.ListPage(ctx, page, pageSize)
				if catErr != nil {
					svc.services.logger.Warn("appstore unavailable, serving DB-only results", zap.Error(catErr))
					catFetchOK = false
					break
				}
				allSummaries = append(allSummaries, summaries...)
				if len(summaries) < pageSize {
					break
				}
			}

			if catFetchOK {
				// Index DB records by handle; link catalog IDs for matching DB entries.
				dbByHandle := make(map[string]*types.Connection, len(set))
				for _, c := range set {
					dbByHandle[c.Handle] = c
				}
				for _, s := range allSummaries {
					if dbConn, ok := dbByHandle[s.Handle]; ok {
						dbConn.CatalogID = s.ID
						// Keep brand icon/tags live from the catalog so source
						// edits show up without a re-import (display only).
						dbConn.Meta.Icon = s.Icon
						dbConn.Meta.Tags = s.Tags
					}
				}

				// A connector installed on another page is not catalog-only.
				installed, _, err := store.SearchConnections(ctx, svc.store, types.ConnectionFilter{Deleted: filter.Deleted})
				if err != nil {
					return err
				}
				installedHandles := make(map[string]bool, len(installed))
				for _, c := range installed {
					installedHandles[c.Handle] = true
				}

				// Build catalog-only entries (handle not in DB).
				for _, s := range allSummaries {
					if !installedHandles[s.Handle] {
						// Catalog-only entries are not in the DB, so the
						// store's query filter never saw them. Match the same
						// two fields it does.
						if filter.Query != "" && !matchesQuery(filter.Query, s.Short) && !matchesQuery(filter.Query, s.Handle) {
							continue
						}
						catalogOnly = append(catalogOnly, &types.Connection{
							ID:     catalogIDToSyntheticID(s.ID),
							Handle: s.Handle,
							Status: "draft",
							Meta: types.ConnectionMeta{
								Short:       s.Short,
								Description: s.Description,
								Icon:        s.Icon,
								Tags:        s.Tags,
							},
							Source:    "catalog",
							CatalogID: s.ID,
						})
					}
				}

				// Catalog-only entries are not rows the store pages through:
				// they all go on the first page, so a walk shows each once
				// whatever the list is sorted by.
				if filter.PageCursor == nil {
					set = append(set, catalogOnly...)
				}
			}
		}

		// Apply source filter after merge.
		if filter.Source != "" {
			filtered := set[:0]
			for _, c := range set {
				if c.Source == filter.Source {
					filtered = append(filtered, c)
				}
			}
			set = filtered
		}

		// Adjust total to include catalog-only entries not yet imported into DB.
		// The store counts only DB records; catalog-only entries must be added.
		// When filtering by source="local", catalog entries are excluded so no adjustment needed.
		if filter.IncTotal && svc.services.catalog != nil && filter.Source != "local" {
			f.Total += uint(len(catalogOnly))
		}

		// Re-sort the merged set so catalog-appended entries land in the right position.
		if svc.services.catalog != nil {
			sortConnectionSet(set, filter.Sort)
		}

		// Count installed ConfiguredConnections per DB record.
		var dbIDs []uint64
		for _, c := range set {
			if c.ID != 0 && c.ID&(1<<63) == 0 {
				dbIDs = append(dbIDs, c.ID)
			}
		}
		if len(dbIDs) > 0 {
			counts, countErr := svc.countConfiguredByIDs(ctx, dbIDs)
			if countErr != nil {
				svc.services.logger.Warn("could not count configured connections", zap.Error(countErr))
			} else {
				for _, c := range set {
					c.InstalledCount = counts[c.ID]
				}
			}
		}

		// Load labels only for records that exist in DB.
		if err = label.Load(ctx, svc.store, toLabeledConnections(filterDBConnections(set))...); err != nil {
			return err
		}

		for _, c := range set {
			svc.deriveParams(c)
			if c.Source == "catalog" {
				svc.markCatalogUpdate(c)
			}
		}
		return nil
	}()

	return set, f, svc.recordAction(ctx, aProps, ConnectionActionSearch, err)
}

// Import fetches a connection definition from the appstore by its catalog ID and
// creates it locally. If a connection with the same handle already exists the
// existing record is returned without error.
// ListOAuthApps returns the provider blueprints from the catalog (public
// endpoints, no secrets) so the admin can pick a provider to register. Returns
// an empty list when the catalog is not configured.
func (svc *connection) ListOAuthApps(ctx context.Context) ([]appstore.OAuthApp, error) {
	if svc.services.catalog == nil {
		return nil, nil
	}
	return svc.services.catalog.ListOAuthApps(ctx)
}

func (svc *connection) Import(ctx context.Context, catalogID string) (res *types.Connection, err error) {
	if svc.services.catalog == nil {
		return nil, fmt.Errorf("appstore catalog is not configured")
	}

	catalogConn, err := svc.services.catalog.GetConnection(ctx, catalogID)
	if err != nil {
		return nil, err
	}

	// Check for an existing record with the same handle — idempotent. Include
	// soft-deleted records: automation steps call a connector's functions by
	// connection id (conn_<id>_<op>), so re-importing a deleted connector must
	// revive the original record rather than mint a new id and orphan every
	// automation built against it.
	existing, _, lookupErr := store.SearchConnections(ctx, svc.store, types.ConnectionFilter{
		Handle:  catalogConn.Handle,
		Deleted: filter.StateInclusive,
	})
	if lookupErr != nil {
		return nil, lookupErr
	}
	if len(existing) > 0 {
		// Prefer a live record; fall back to a soft-deleted one to revive it.
		conn := existing[0]
		for _, c := range existing {
			if c.DeletedAt == nil {
				conn = c
				break
			}
		}

		if conn.Source == "catalog" {
			fresh := catalogConnectionToLocal(catalogConn)
			changed := applyCatalogRefresh(conn, fresh)

			if conn.DeletedAt != nil {
				if !svc.ac.CanCreateConnection(ctx) {
					return nil, ConnectionErrNotAllowedToCreate()
				}
				// Update() does not clear deletion, so persist the revived
				// record directly, then re-register its functions.
				conn.DeletedAt = nil
				conn.DeletedBy = 0
				conn.UpdatedAt = now()
				conn.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
				if err = store.UpdateConnection(ctx, svc.store, conn); err != nil {
					return nil, err
				}
				svc.deriveParams(conn)
				if svc.services.configuredConnection != nil {
					svc.services.configuredConnection.ReRegisterConnection(ctx, conn.ID)
				}
				return conn, nil
			}

			if changed {
				return svc.Update(ctx, conn)
			}
		}

		return conn, nil
	}

	return svc.createImported(ctx, catalogConn)
}

// applyCatalogRefresh overlays the catalog-owned definition onto conn and returns
// whether anything changed. Operations, resources, the service's address,
// headers, params, auth options and check probe, and the connector's name,
// description, icon, tags and setup text carry no user data (credentials and
// config live on the ConfiguredConnection), so they are re-synced wholesale to
// pick up connector fixes. Auth params are healed surgically: a stored empty
// value is restored, a user-set value never overwritten.
func applyCatalogRefresh(conn, fresh *types.Connection) bool {
	changed := healCatalogAuthParams(conn, fresh)
	if len(catalogChanges(conn, fresh)) > 0 {
		changed = true
	}
	conn.Service.BaseURL = fresh.Service.BaseURL
	conn.Service.Protocol = fresh.Service.Protocol
	conn.Service.ContentType = fresh.Service.ContentType
	conn.Service.Headers = fresh.Service.Headers
	conn.Service.Params = fresh.Service.Params
	conn.Meta.Short = fresh.Meta.Short
	conn.Meta.Description = fresh.Meta.Description
	conn.Meta.Icon = fresh.Meta.Icon
	conn.Meta.Tags = fresh.Meta.Tags
	if jsonDiffers(conn.Operations, fresh.Operations) {
		conn.Operations = fresh.Operations
		changed = true
	}
	if jsonDiffers(conn.Resources, fresh.Resources) {
		conn.Resources = fresh.Resources
		changed = true
	}
	if jsonDiffers(conn.Service.AuthOptions, fresh.Service.AuthOptions) {
		conn.Service.AuthOptions = fresh.Service.AuthOptions
		changed = true
	}
	if jsonDiffers(conn.Service.Probe, fresh.Service.Probe) {
		conn.Service.Probe = fresh.Service.Probe
		changed = true
	}
	if jsonDiffers(conn.Meta.Setup, fresh.Meta.Setup) {
		conn.Meta.Setup = fresh.Meta.Setup
		changed = true
	}
	return changed
}

// catalogDiffers reports whether the catalog definition differs from the stored
// one, without mutating conn.
func catalogDiffers(conn, fresh *types.Connection) bool {
	return len(catalogChanges(conn, fresh)) > 0
}

// jsonDiffers reports whether a and b differ by their JSON encoding. Unlike
// reflect.DeepEqual, nil and empty map/slice encode identically — so catalog
// definitions the store round-trips through omitempty (e.g. an empty "headers"
// map dropped on save) do not produce spurious, perpetual diffs.
func jsonDiffers(a, b any) bool {
	aj, errA := json.Marshal(a)
	bj, errB := json.Marshal(b)
	if errA != nil || errB != nil {
		return true
	}
	return emptyJSON(aj) != emptyJSON(bj)
}

// emptyJSON is an encoding with null, [] and {} read as one empty value.
func emptyJSON(j []byte) string {
	switch s := string(j); s {
	case "null", "[]", "{}", `""`:
		return ""
	default:
		return s
	}
}

// isEmptyJSON is whether v encodes as nothing: nil, empty or zero text.
func isEmptyJSON(v any) bool {
	j, err := json.Marshal(v)
	return err == nil && emptyJSON(j) == ""
}

func (svc *connection) setCatalogUpdate(id uint64, changes []types.ConnectionUpdateChange) {
	svc.services.catalogUpdatesMu.Lock()
	if len(changes) == 0 {
		delete(svc.services.catalogUpdates, id)
	} else {
		svc.services.catalogUpdates[id] = changes
	}
	svc.services.catalogUpdatesMu.Unlock()
}

func (svc *connection) catalogUpdate(id uint64) []types.ConnectionUpdateChange {
	svc.services.catalogUpdatesMu.RLock()
	defer svc.services.catalogUpdatesMu.RUnlock()
	return svc.services.catalogUpdates[id]
}

// markCatalogUpdate sets whether c has a newer catalog definition, and what
// it would change.
func (svc *connection) markCatalogUpdate(c *types.Connection) {
	c.UpdateChanges = svc.catalogUpdate(c.ID)
	c.UpdateAvailable = len(c.UpdateChanges) > 0
}

// checkCatalogUpdates flags catalog connections whose catalog definition has
// drifted from the stored one, without applying anything. The user applies an
// update explicitly via Resync. Results surface as Connection.UpdateAvailable.
func (svc *connection) CheckCatalogUpdates(ctx context.Context) {
	if svc.services.catalog == nil {
		return
	}
	set, _, err := store.SearchConnections(ctx, svc.store, types.ConnectionFilter{})
	if err != nil {
		return
	}
	for _, conn := range set {
		if conn.Source != "catalog" {
			continue
		}
		catalogID := conn.CatalogID
		if catalogID == "" {
			catalogID = svc.catalogIDForHandle(ctx, conn.Handle)
		}
		if catalogID == "" {
			continue
		}
		catalogConn, err := svc.services.catalog.GetConnection(ctx, catalogID)
		if err != nil {
			// appstore unavailable — leave the existing flag untouched
			continue
		}
		svc.setCatalogUpdate(conn.ID, catalogChanges(conn, catalogConnectionToLocal(catalogConn)))
	}
}

// StartCatalogCheckLoop periodically re-evaluates which catalog connectors have
// a newer definition, flagging them for the user instead of auto-applying.
func (svc *connection) StartCatalogCheckLoop(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				svc.CheckCatalogUpdates(ctx)
			}
		}
	}()
}

// Resync re-imports a catalog connection's definition (operations, resources,
// auth options) from the catalog and refreshes its automation functions live,
// so blueprint changes take effect without a re-install or restart.
func (svc *connection) Resync(ctx context.Context, connectionID uint64) (*types.Connection, error) {
	conn, err := loadConnection(ctx, svc.store, connectionID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanUpdateConnection(ctx, conn) {
		return nil, ConnectionErrNotAllowedToUpdate()
	}
	if conn.Source != "catalog" {
		return nil, errors.InvalidData("only catalog connections can be resynced")
	}

	catalogID := conn.CatalogID
	if catalogID == "" {
		catalogID = svc.catalogIDForHandle(ctx, conn.Handle)
	}
	if catalogID == "" {
		return nil, errors.InvalidData("connection is not in the catalog")
	}

	if svc.services.catalog == nil {
		return nil, fmt.Errorf("appstore catalog is not configured")
	}
	catalogConn, err := svc.services.catalog.GetConnection(ctx, catalogID)
	if err != nil {
		return nil, err
	}

	// Refresh this exact connection — not a handle-based lookup, since several
	// connections can share one catalog handle and Import would pick the wrong one.
	fresh := catalogConnectionToLocal(catalogConn)
	applyCatalogRefresh(conn, fresh)

	updated, err := svc.Update(ctx, conn)
	if err != nil {
		return nil, err
	}

	if svc.services.configuredConnection != nil {
		svc.services.configuredConnection.ReRegisterConnection(ctx, updated.ID)
	}

	// The stored definition now matches the catalog — clear the update flag.
	svc.setCatalogUpdate(updated.ID, nil)

	return updated, nil
}

// catalogIDForHandle looks up a connector's catalog ID by its handle, for
// connections whose stored CatalogID was never populated. Returns "" when the
// catalog has no match.
func (svc *connection) catalogIDForHandle(ctx context.Context, handle string) string {
	if svc.services.catalog == nil || handle == "" {
		return ""
	}
	const maxPages, pageSize = 20, 50
	for page := 1; page <= maxPages; page++ {
		summaries, err := svc.services.catalog.ListPage(ctx, page, pageSize)
		if err != nil {
			return ""
		}
		for _, s := range summaries {
			if s.Handle == handle {
				return s.ID
			}
		}
		if len(summaries) < pageSize {
			break
		}
	}
	return ""
}

// catalogConnectors are the app store's connectors as summaries, each under
// its synthetic ID; none when no app store is configured.
func (svc *connection) catalogConnectors(ctx context.Context) ([]*types.Connection, error) {
	if svc.services.catalog == nil {
		return nil, nil
	}

	const maxPages, pageSize = 20, 50
	var out []*types.Connection
	for page := 1; page <= maxPages; page++ {
		summaries, err := svc.services.catalog.ListPage(ctx, page, pageSize)
		if err != nil {
			return nil, err
		}
		for _, s := range summaries {
			out = append(out, &types.Connection{
				ID:        catalogIDToSyntheticID(s.ID),
				Handle:    s.Handle,
				CatalogID: s.ID,
				Source:    "catalog",
				Status:    "draft",
				Meta: types.ConnectionMeta{
					Short:       s.Short,
					Description: s.Description,
					Icon:        s.Icon,
					Tags:        s.Tags,
				},
			})
		}
		if len(summaries) < pageSize {
			break
		}
	}
	return out, nil
}

// mayUpdate is whether the person may update an installed connector.
func (svc *connection) mayUpdate(ctx context.Context, c *types.Connection) bool {
	return svc.ac.CanUpdateConnection(ctx, c)
}

// mayInstall is whether the person may install an app-store connector.
func (svc *connection) mayInstall(ctx context.Context) bool {
	return svc.ac.CanCreateConnection(ctx)
}

// installForProject installs an app-store connector, as the person and with
// their right to create connectors, and labels it with the project it was
// installed for.
// One the app store has that an administrator uninstalled comes back as the
// same connector.
func (svc *connection) installForProject(ctx context.Context, catalogID string, projectID uint64) (*types.Connection, error) {
	if !svc.mayInstall(ctx) {
		return nil, ConnectionErrNotAllowedToCreate()
	}

	conn, err := svc.Import(ctx, catalogID)
	if err != nil {
		return nil, err
	}
	if conn.DeletedAt != nil || conn.Source != "catalog" {
		return nil, ConnectionErrNotFound()
	}

	if err = label.Load(ctx, svc.store, conn); err != nil {
		return nil, err
	}
	if conn.Labels == nil {
		conn.Labels = map[string]labelTypes.LabelValue{}
	}
	conn.Labels[connectorInstalledByProjectLabel] = labelTypes.LabelValue{Val: strconv.FormatUint(projectID, 10)}
	if err = label.Update(ctx, svc.store, conn); err != nil {
		return nil, err
	}

	return conn, nil
}

// createImported builds and stores a new catalog connection from a catalog entry.
func (svc *connection) createImported(ctx context.Context, catalogConn *appstore.Connection) (*types.Connection, error) {
	conn := &types.Connection{
		Handle:    catalogConn.Handle,
		CatalogID: catalogConn.ID,
		Source:    "catalog",
		Status:    "active",
		Meta: types.ConnectionMeta{
			Short:       catalogConn.Meta.Short,
			Description: catalogConn.Meta.Description,
			Icon:        catalogConn.Meta.Icon,
			Tags:        catalogConn.Meta.Tags,
			Setup:       catalogSetup(catalogConn.Setup),
		},
	}

	if catalogConn.Service != nil {
		raw, _ := json.Marshal(catalogConn.Service)
		_ = json.Unmarshal(raw, &conn.Service)
	}
	if catalogConn.Operations != nil {
		copyCatalogJSON(catalogConn.Operations, &conn.Operations)
	}
	if catalogConn.Resources != nil {
		copyCatalogJSON(catalogConn.Resources, &conn.Resources)
	}

	return svc.Create(ctx, conn)
}

// healAuthParams restores credential auth params on dst whose stored value was
// lost (e.g. imported before the parser understood the nested token/headerName
// shape), taking them from src. It only fills params that are missing or empty and
// never overwrites a value the user or a newer import already set. Returns true if
// it changed anything.
func healAuthParams(dst *types.ConnectionAuth, src types.ConnectionAuth) (healed bool) {
	for name, catTpl := range src.Params {
		if catTpl.Value == "" {
			continue
		}
		if cur, ok := dst.Params[name]; ok && cur.Value != "" {
			continue
		}
		if dst.Params == nil {
			dst.Params = make(map[string]types.ConnectionTemplate, len(src.Params))
		}
		dst.Params[name] = catTpl
		healed = true
	}
	return
}

// healCatalogAuthParams heals the connector's single auth and each of its auth
// options from the fresh catalog definition (options matched by method).
func healCatalogAuthParams(conn *types.Connection, fresh *types.Connection) (healed bool) {
	if healAuthParams(&conn.Service.Auth, fresh.Service.Auth) {
		healed = true
	}
	for i := range conn.Service.AuthOptions {
		for _, fo := range fresh.Service.AuthOptions {
			if fo.Method == conn.Service.AuthOptions[i].Method {
				if healAuthParams(&conn.Service.AuthOptions[i], fo) {
					healed = true
				}
				break
			}
		}
	}
	return
}

// countConfiguredByIDs returns a map of connectionID → count of ConfiguredConnections.
func (svc *connection) countConfiguredByIDs(ctx context.Context, ids []uint64) (map[uint64]int, error) {
	idSet := make(map[uint64]bool, len(ids))
	for _, id := range ids {
		idSet[id] = true
	}

	cc, _, err := store.SearchConfiguredConnections(ctx, svc.store, types.ConfiguredConnectionFilter{})
	if err != nil {
		return nil, err
	}

	counts := make(map[uint64]int, len(ids))
	for _, c := range cc {
		if idSet[c.ConnectionID] {
			counts[c.ConnectionID]++
		}
	}
	return counts, nil
}

// filterDBConnections returns only connections with a real DB record
// (ID != 0 and no synthetic high bit from catalog).
func filterDBConnections(set types.ConnectionSet) types.ConnectionSet {
	out := make(types.ConnectionSet, 0, len(set))
	for _, c := range set {
		if c.ID != 0 && c.ID&(1<<63) == 0 {
			out = append(out, c)
		}
	}
	return out
}

// Configure creates a new ConfiguredConnection in draft status.
// No provisioning is done yet; config can be freely edited.
func (svc *connection) Configure(ctx context.Context, new *types.ConfiguredConnection) (res *types.ConfiguredConnection, err error) {
	return svc.services.configuredConnection.Create(ctx, new)
}

func (svc *connection) UpdateConfiguration(ctx context.Context, upd *types.ConfiguredConnection) (res *types.ConfiguredConnection, err error) {
	res, err = svc.services.configuredConnection.Update(ctx, upd)
	if err != nil {
		return nil, err
	}

	return
}

// -- preprocessing -----------------------------------------------------------

func (svc *connection) preprocess(c *types.Connection) {
	svc.normaliseOperationTypes(c)
}

func (svc *connection) normaliseOperationTypes(c *types.Connection) {
	for i := range c.Operations {
		for j := range c.Operations[i].Input {
			if strings.EqualFold(c.Operations[i].Input[j].Type, "Object") {
				c.Operations[i].Input[j].Type = "Vars"
			}
		}

		for j := range c.Operations[i].Output {
			if strings.EqualFold(c.Operations[i].Output[j].Type, "Object") {
				c.Operations[i].Output[j].Type = "Vars"
			}
		}
	}
}

// -- validation ---------------------------------------------------------------

// activeAuth returns the auth method a configured connection uses: the option from
// Service.AuthOptions matching cc.Config.AuthMethod, else the connector's single
// Service.Auth (legacy / single-auth connectors, and the no-selection fallback).
func activeAuth(conn *types.Connection, cc *types.ConfiguredConnection) types.ConnectionAuth {
	if cc != nil && cc.Config.AuthMethod != "" {
		for _, opt := range conn.Service.AuthOptions {
			if opt.Method == cc.Config.AuthMethod {
				return opt
			}
		}
	}
	return conn.Service.Auth
}

func (svc *connection) validateConnection(c *types.Connection) error {
	if c.Meta.Short == "" {
		return ConnectionErrMissingShortName()
	}
	if c.Service.BaseURL.Value == "" {
		return ConnectionErrMissingBaseURL()
	}
	if c.Service.Auth.Method == "" && len(c.Service.AuthOptions) == 0 {
		return ConnectionErrMissingAuthMethod()
	}

	for _, op := range c.Operations {
		if len(op.Steps) == 0 {
			return fmt.Errorf("operation must have at least one step")
		}
	}

	return nil
}

func (svc *connection) validateConnectionEnable(c *types.Connection) error {
	if c.Source != "local" {
		return errors.InvalidData("only locally-built connections can be explicitly enabled")
	}
	if c.Status != "draft" {
		return errors.InvalidData("only draft connections can be enabled")
	}
	return nil
}

func (svc *connection) uniqueHandleCheck(ctx context.Context, handle string, excludeID uint64) error {
	if handle == "" {
		return nil
	}
	set, _, err := store.SearchConnections(ctx, svc.store, types.ConnectionFilter{Handle: handle})
	if err != nil {
		return err
	}
	for _, c := range set {
		if c.ID != excludeID {
			return ConnectionErrHandleNotUnique()
		}
	}
	return nil
}

// -- parameter derivation -----------------------------------------------------

var placeholderRe = regexp.MustCompile(`\{\{\s*(\w+)\s*\}\}`)

// deriveParams scans all Template fields in a Connection, extracts {{placeholder}}
// variables, and populates the read-only DerivedParams field.
func (svc *connection) deriveParams(c *types.Connection) {
	type scopedTemplate struct {
		scope []string
		tpl   types.ConnectionTemplate
	}

	var tt []scopedTemplate

	// Service-level templates
	tt = append(tt, scopedTemplate{[]string{"service", "baseURL"}, c.Service.BaseURL})
	for _, h := range c.Service.Headers {
		tt = append(tt, scopedTemplate{[]string{"service", "headers"}, h})
	}
	for _, p := range c.Service.Auth.Params {
		tt = append(tt, scopedTemplate{[]string{"service", "auth"}, p})
	}
	// Multi-auth connectors carry per-method params under authOptions; expose them
	// too (deduped by scope+name below) so the configure UI has metadata for
	// whichever method the user picks.
	for _, opt := range c.Service.AuthOptions {
		for _, p := range opt.Params {
			tt = append(tt, scopedTemplate{[]string{"service", "auth"}, p})
		}
	}

	// Extract unique params (keyed by scope+name)
	seen := make(map[string]bool)
	var params []types.ConnectionDerivedParam

	for _, st := range tt {
		// Build a lookup of inline placeholder metadata
		meta := make(map[string]types.ConnectionPlaceholder, len(st.tpl.Placeholders))
		for _, p := range st.tpl.Placeholders {
			meta[p.Name] = p
		}

		for _, match := range placeholderRe.FindAllStringSubmatch(st.tpl.Value, -1) {
			name := match[1]
			key := name + "|" + joinScope(st.scope)
			if seen[key] {
				continue
			}
			seen[key] = true

			p := types.ConnectionDerivedParam{
				Name:     name,
				Label:    labelFromName(name),
				Scope:    st.scope,
				Type:     "string",
				Required: true,
			}
			if m, ok := meta[name]; ok {
				if m.Type != "" {
					p.Type = m.Type
				}
				if m.Label != "" {
					p.Label = m.Label
				}
				p.Description = m.Description
				p.Required = m.Required
				p.Default = m.Default
				p.Options = m.Options
			}
			params = append(params, p)
		}
	}

	// service.params are explicit declarations (not template references).
	// Append them directly with scope ["service"] so the UI exposes them
	// as connection-level configuration inputs.
	svcScope := []string{"service"}
	for _, sp := range c.Service.Params {
		key := sp.Name + "|" + joinScope(svcScope)
		if seen[key] {
			continue
		}
		seen[key] = true
		dp := types.ConnectionDerivedParam{
			Name:        sp.Name,
			Label:       sp.Label,
			Scope:       svcScope,
			Type:        sp.Type,
			Description: sp.Description,
			Required:    sp.Required,
			Default:     sp.Default,
			Options:     sp.Options,
		}
		if dp.Label == "" {
			dp.Label = labelFromName(sp.Name)
		}
		params = append(params, dp)
	}

	c.DerivedParams = params
}

// DeriveConnectionParams fills c's derived params: the values its templates
// and service params take.
func DeriveConnectionParams(c *types.Connection) {
	(&connection{}).deriveParams(c)
}

func joinScope(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += "."
		}
		out += s
	}
	return out
}

// labelFromName converts any common identifier style into a human-friendly
// title-cased string. Supported input styles:
//
//	camelCase        → "Camel Case"
//	PascalCase       → "Pascal Case"
//	snake_case       → "Snake Case"
//	kebab-case       → "Kebab Case"
//	SCREAMING_SNAKE  → "Screaming Snake"
//	APIKey / apiID   → "API Key" / "Api ID"  (consecutive-uppercase runs kept as words)
func labelFromName(name string) string {
	runes := []rune(name)
	n := len(runes)
	if n == 0 {
		return ""
	}

	// Split into words first
	var words []string
	start := 0

	upper := func(r rune) bool { return r >= 'A' && r <= 'Z' }
	lower := func(r rune) bool { return r >= 'a' && r <= 'z' }
	sep := func(r rune) bool { return r == '_' || r == '-' }

	flush := func(end int) {
		if end > start {
			words = append(words, string(runes[start:end]))
		}
	}

	for i := 1; i < n; i++ {
		prev, cur := runes[i-1], runes[i]
		switch {
		case sep(cur):
			flush(i)
			start = i + 1
		case sep(prev):
			start = i
		case upper(cur) && lower(prev):
			// fooBar → foo | Bar
			flush(i)
			start = i
		case upper(cur) && i+1 < n && lower(runes[i+1]) && upper(prev):
			// APIKey → API | Key
			flush(i)
			start = i
		}
	}
	flush(n)

	// Title-case each word; preserve all-uppercase words (acronyms) as-is
	var b strings.Builder
	for i, w := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		rr := []rune(w)
		allUpper := true
		for _, r := range rr {
			if r >= 'a' && r <= 'z' {
				allUpper = false
				break
			}
		}
		if allUpper && len(rr) > 1 {
			// acronym — keep as-is (e.g. API, ID)
			b.WriteString(w)
		} else {
			// title-case: uppercase first, lowercase rest
			for j, r := range rr {
				if j == 0 && r >= 'a' && r <= 'z' {
					r -= 32
				} else if j > 0 && r >= 'A' && r <= 'Z' {
					r += 32
				}
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// sortConnectionSet sorts the merged set in-memory using the same columns as the
// DB query so catalog-appended entries land in the correct position.
// Only name, handle, status, source and the timestamps are supported; unknown
// columns are ignored. When no sort is specified it falls back to name ascending.
func sortConnectionSet(set types.ConnectionSet, ss filter.SortExprSet) {
	if len(ss) == 0 {
		ss = filter.SortExprSet{{Column: "name", Descending: false}}
	}

	sort.SliceStable(set, func(i, j int) bool {
		for _, s := range ss {
			va, vb := connectionSortValue(set[i], s), connectionSortValue(set[j], s)
			if va == vb {
				continue
			}
			if s.Descending {
				return va > vb
			}
			return va < vb
		}
		return false
	})
}

// connectionSortValue renders one sort expression into a comparable string.
// A coalesce expression takes the first of its columns that has a value, which
// is what the store's COALESCE does.
func connectionSortValue(c *types.Connection, s *filter.SortExpr) string {
	for _, col := range s.Columns() {
		if v := connectionSortColumn(c, col); v != "" {
			return v
		}
	}

	return ""
}

func connectionSortColumn(c *types.Connection, col string) string {
	switch strings.ToLower(col) {
	case "name":
		return strings.ToLower(c.Meta.Short)
	case "handle":
		return strings.ToLower(c.Handle)
	case "status":
		return c.Status
	case "source":
		return c.Source
	case "createdat", "created_at":
		return connectionTimeSortKey(&c.CreatedAt)
	case "updatedat", "updated_at":
		return connectionTimeSortKey(c.UpdatedAt)
	case "deletedat", "deleted_at":
		return connectionTimeSortKey(c.DeletedAt)
	}

	return ""
}

// connectionTimeSortKey renders a timestamp so that string comparison matches
// time comparison: fixed width, UTC, empty when there is no value.
func connectionTimeSortKey(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}

	return t.UTC().Format("2006-01-02T15:04:05.000000000")
}

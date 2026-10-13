package service

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// projectAccessIndex answers the pkg/projectaccess lookups — who works on a
// project, who works on some project, who works with a user — which RBAC asks
// on every check of a project's resource. Every answer comes from one snapshot
// of the memberships, read in a handful of queries and kept for a TTL;
// membership and matrix writes drop it at once.
type projectAccessIndex struct {
	s   store.Storer
	ttl time.Duration

	mu    sync.Mutex
	roots map[uint64]uint64 // version → chain root; a version's root never changes
	nss   map[uint64]uint64 // namespace → its project version, which does not change
	snap  *projectAccessSnapshot
}

// projectAccessSnapshot is every live chain's people, by chain root.
type projectAccessSnapshot struct {
	at       time.Time
	members  map[uint64][]uint64            // root → members
	builders map[uint64][]uint64            // root → members allowed to edit the build stage
	context  map[uint64][]uint64            // root → members allowed to edit Policies and Risk
	setup    map[uint64][]uint64            // root → members allowed to manage roles and members
	workOn   map[uint64]map[uint64]bool     // user → roots they are a member or an end-user of
	all      []uint64                       // everybody who is a member of some project
	building map[uint64]bool                // everybody who builds in some project
	status   map[uint64]types.ProjectStatus // version → its status
}

func newProjectAccessIndex(s store.Storer) *projectAccessIndex {
	return &projectAccessIndex{
		s:     s,
		ttl:   time.Minute,
		roots: make(map[uint64]uint64),
		nss:   make(map[uint64]uint64),
	}
}

// lookup is the projectaccess.Lookup. A failed read answers nobody: the
// contextual roles then grant nothing, which is the safe side.
func (x *projectAccessIndex) lookup(projectID uint64) projectaccess.Access {
	root, ok := x.root(context.Background(), projectID)
	if !ok {
		return projectaccess.Access{}
	}

	snap := x.snapshot()
	if snap == nil {
		return projectaccess.Access{}
	}
	return projectaccess.Access{
		Members:        snap.members[root],
		Builders:       snap.builders[root],
		ContextEditors: snap.context[root],
		SetupEditors:   snap.setup[root],
		Draft:          x.status(snap, projectID) == types.ProjectStatusDraft,
	}
}

// status is the version's status: from the snapshot, or read when the version
// is newer than it.
func (x *projectAccessIndex) status(snap *projectAccessSnapshot, projectID uint64) types.ProjectStatus {
	if st, ok := snap.status[projectID]; ok {
		return st
	}
	p, err := store.LookupProjectByID(context.Background(), x.s, projectID)
	if err != nil || p.DeletedAt != nil {
		return ""
	}
	return p.Status
}

// anyMembers is the projectaccess any-members lookup.
func (x *projectAccessIndex) anyMembers() []uint64 {
	if snap := x.snapshot(); snap != nil {
		return snap.all
	}
	return []uint64{}
}

// buildsAnywhere answers whether the user builds in some live project.
func (x *projectAccessIndex) buildsAnywhere(userID uint64) bool {
	if x == nil || userID == 0 {
		return false
	}
	snap := x.snapshot()
	return snap != nil && snap.building[userID]
}

// coWorkers is the projectaccess co-workers lookup: the members of every
// project the user is a member of, or holds one of its end-user roles in.
func (x *projectAccessIndex) coWorkers(userID uint64) []uint64 {
	snap := x.snapshot()
	if snap == nil {
		return []uint64{}
	}

	var (
		out  = []uint64{}
		seen = map[uint64]bool{}
	)
	for root := range snap.workOn[userID] {
		for _, m := range snap.members[root] {
			if !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
	}
	return out
}

// namespaceProject is the projectaccess namespace lookup: the project version
// a namespace belongs to, 0 for a standalone one.
func (x *projectAccessIndex) namespaceProject(namespaceID uint64) uint64 {
	x.mu.Lock()
	p, ok := x.nss[namespaceID]
	x.mu.Unlock()
	if ok {
		return p
	}

	ns, err := store.LookupComposeNamespaceByID(context.Background(), x.s, namespaceID)
	if err != nil {
		return 0
	}

	// A standalone namespace is asked again: one may join a project later.
	if ns.ProjectID != 0 {
		x.mu.Lock()
		x.nss[namespaceID] = ns.ProjectID
		x.mu.Unlock()
	}
	return ns.ProjectID
}

func (x *projectAccessIndex) root(ctx context.Context, projectID uint64) (uint64, bool) {
	if projectID == 0 {
		return 0, false
	}

	x.mu.Lock()
	root, ok := x.roots[projectID]
	x.mu.Unlock()
	if ok {
		return root, true
	}

	p, err := store.LookupProjectByID(ctx, x.s, projectID)
	if err != nil {
		return 0, false
	}

	root = p.RootProjectID()
	x.mu.Lock()
	x.roots[projectID] = root
	x.mu.Unlock()
	return root, true
}

// snapshot answers the current snapshot, reading a new one when there is none
// or it is older than the TTL; nil when it cannot be read.
func (x *projectAccessIndex) snapshot() *projectAccessSnapshot {
	x.mu.Lock()
	snap := x.snap
	x.mu.Unlock()
	if snap != nil && time.Since(snap.at) < x.ttl {
		return snap
	}

	snap, err := x.load(context.Background())
	if err != nil {
		return nil
	}

	x.mu.Lock()
	x.snap = snap
	x.mu.Unlock()
	return snap
}

// load reads every live chain's members — a builder being one whose role's
// matrix (the root's customised one when it has one) allows edit on the build
// stage — and who holds each project's end-user roles.
func (x *projectAccessIndex) load(ctx context.Context) (*projectAccessSnapshot, error) {
	snap := &projectAccessSnapshot{
		at:       time.Now(),
		members:  map[uint64][]uint64{},
		builders: map[uint64][]uint64{},
		context:  map[uint64][]uint64{},
		setup:    map[uint64][]uint64{},
		workOn:   map[uint64]map[uint64]bool{},
		all:      []uint64{},
		building: map[uint64]bool{},
		status:   map[uint64]types.ProjectStatus{},
	}

	rows, _, err := store.SearchProjectMembers(ctx, x.s, types.ProjectMemberFilter{})
	if err != nil {
		return nil, err
	}

	pp, _, err := store.SearchProjects(ctx, x.s, types.ProjectFilter{})
	if err != nil {
		return nil, err
	}
	for _, p := range pp {
		if p.DeletedAt == nil {
			snap.status[p.ID] = p.Status
		}
	}

	var (
		roots         = map[uint64]*types.Project{} // nil: deleted or unreadable
		member        = map[[2]uint64]bool{}
		builder       = map[[2]uint64]bool{}
		contextEditor = map[[2]uint64]bool{}
		setupEditor   = map[[2]uint64]bool{}
		anyone        = map[uint64]bool{}
	)

	for _, m := range rows {
		root, known := roots[m.ProjectID]
		if !known {
			if p, err := store.LookupProjectByID(ctx, x.s, m.ProjectID); err == nil && p.DeletedAt == nil {
				root = p
			}
			roots[m.ProjectID] = root
		}
		if root == nil {
			continue
		}

		k := [2]uint64{root.ID, m.UserID}
		if !member[k] {
			member[k] = true
			snap.members[root.ID] = append(snap.members[root.ID], m.UserID)
			snap.work(m.UserID, root.ID)
		}

		matrix, _ := root.Config.RoleMatrix(m.Role)
		if !builder[k] && matrix.Allows(types.ProjectStageBuild, types.ProjectCapabilityEdit) {
			builder[k] = true
			snap.builders[root.ID] = append(snap.builders[root.ID], m.UserID)
			snap.building[m.UserID] = true
		}
		if !contextEditor[k] && matrix.Allows(types.ProjectStageContext, types.ProjectCapabilityEdit) {
			contextEditor[k] = true
			snap.context[root.ID] = append(snap.context[root.ID], m.UserID)
		}
		if !setupEditor[k] && matrix.Allows(types.ProjectStageSetup+".members", types.ProjectCapabilityEdit) {
			setupEditor[k] = true
			snap.setup[root.ID] = append(snap.setup[root.ID], m.UserID)
		}

		if !anyone[m.UserID] {
			anyone[m.UserID] = true
			snap.all = append(snap.all, m.UserID)
		}
	}

	// End-users hold the project's end-user roles.
	roles, _, err := store.SearchRoles(ctx, x.s, types.RoleFilter{})
	if err != nil {
		return nil, err
	}
	for _, r := range roles {
		if r.ProjectID == 0 || r.DeletedAt != nil {
			continue
		}
		root, ok := x.root(ctx, r.ProjectID)
		if !ok {
			continue
		}
		held, _, err := store.SearchRoleMembers(ctx, x.s, types.RoleMemberFilter{RoleID: r.ID})
		if err != nil {
			return nil, err
		}
		for _, rm := range held {
			if userID, ok := userOfMember(rm.Resource); ok {
				snap.work(userID, root)
			}
		}
	}

	return snap, nil
}

func (snap *projectAccessSnapshot) work(userID, root uint64) {
	if snap.workOn[userID] == nil {
		snap.workOn[userID] = map[uint64]bool{}
	}
	snap.workOn[userID][root] = true
}

// userOfMember reads the user a role member row names.
func userOfMember(resource string) (uint64, bool) {
	const prefix = "corteza::system:user/"
	if !strings.HasPrefix(resource, prefix) {
		return 0, false
	}
	id, err := strconv.ParseUint(resource[len(prefix):], 10, 64)
	return id, err == nil && id != 0
}

// forget drops the snapshot, so the next check reads the memberships again.
func (x *projectAccessIndex) forget() {
	if x == nil {
		return
	}
	x.mu.Lock()
	x.snap = nil
	x.mu.Unlock()
}

// defaultProjectAccess is the index the project service keeps current.
var defaultProjectAccess *projectAccessIndex

// forgetProjectAccess drops the cached memberships after a membership write.
func forgetProjectAccess(uint64) {
	defaultProjectAccess.forget()
}

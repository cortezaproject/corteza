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
	roots map[uint64]uint64    // version → chain root; a version's root never changes
	nss   map[uint64]uint64    // namespace → its project version, which does not change
	alone map[uint64]time.Time // standalone namespace → when it was read as one
	snap  *projectAccessSnapshot
	gen   uint64 // how many times the snapshot was forgotten

	// read loads a snapshot; load, unless a test stands in for it.
	read func(context.Context) (*projectAccessSnapshot, error)
}

// projectAccessSnapshot is every live chain's people, by chain root, and every
// version, whose role matrices decide what those people may do on it.
type projectAccessSnapshot struct {
	at       time.Time
	members  map[uint64][]uint64                             // root → members
	roles    map[uint64]map[uint64][]types.ProjectMemberRole // root → member → the roles they hold
	versions map[uint64]*types.Project                       // version → itself
	workOn   map[uint64]map[uint64]bool                      // user → roots they are a member or an end-user of
	all      []uint64                                        // everybody who is a member of some project
	building map[uint64]bool                                 // everybody who builds in some live or draft version
	live     map[uint64]*types.Project                       // root → its active version, while it has one

	readers sync.Map // version → area → members who read it
}

// projectSectionAreas are the sections whose editors a resource's Dict names,
// for the contextual project-context-editor role.
var projectSectionAreas = []string{
	"context.policies",
	"context.sensitiveData",
	"context.riskScenarios",
	"govern.sensitiveData",
	"govern.riskScenarios",
	"govern.aiSystems",
	"govern.knowledgeBases",
	"govern.dpia",
	"govern.runtimeEnforcement",
	"govern.monitoringRules",
	"setup.cdn",
}

func newProjectAccessIndex(s store.Storer) *projectAccessIndex {
	return &projectAccessIndex{
		s:     s,
		ttl:   time.Minute,
		roots: make(map[uint64]uint64),
		nss:   make(map[uint64]uint64),
		alone: make(map[uint64]time.Time),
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

	a := projectaccess.Access{Members: snap.members[root]}
	v := x.version(snap, projectID)
	if v == nil {
		return a
	}
	a.Draft = v.Status == types.ProjectStatusDraft
	a.Builders = snap.editors(root, v, types.ProjectStageBuild)
	a.SetupEditors = snap.editors(root, v, types.ProjectStageSetup+".members")
	a.SectionEditors = make(map[string][]uint64, len(projectSectionAreas))
	for _, area := range projectSectionAreas {
		a.SectionEditors[area] = snap.editors(root, v, area)
	}
	a.SectionReaders = snap.readersOf(root, v)
	chain := snap.live[root]
	if chain == nil {
		chain = x.version(snap, root)
	}
	a.ChainReaders = snap.readersOf(root, chain)
	a.ChainEditors = make(map[string][]uint64, len(types.ProjectRequestTypes)+len(types.AuthClientSections)+len(types.ProjectPrivacyNoticeSections)+len(types.UserGroupEditSections)+len(types.EndUserEditSections))
	if chain != nil {
		for _, t := range types.ProjectRequestTypes {
			a.ChainEditors[t.Section] = snap.editors(root, chain, t.Section)
		}
		for _, area := range types.AuthClientSections {
			a.ChainEditors[area] = snap.editors(root, chain, area)
		}
		for _, area := range types.ProjectPrivacyNoticeSections {
			a.ChainEditors[area] = snap.editors(root, chain, area)
		}
		for _, area := range types.UserGroupEditSections {
			a.ChainEditors[area] = snap.editors(root, chain, area)
		}
		for _, area := range types.EndUserEditSections {
			a.ChainEditors[area] = snap.editors(root, chain, area)
		}
	}
	return a
}

// readersOf are, by every section of every stage, root's members whose roles,
// by version v's matrices, allow read on it; worked out once per snapshot.
func (snap *projectAccessSnapshot) readersOf(root uint64, v *types.Project) map[string][]uint64 {
	if v == nil {
		return map[string][]uint64{}
	}
	if got, ok := snap.readers.Load(v.ID); ok {
		return got.(map[string][]uint64)
	}

	areas := types.ProjectSectionAreas()
	out := make(map[string][]uint64, len(areas))
	matrices := map[types.ProjectMemberRole]types.ProjectRoleMatrix{}
	for _, area := range areas {
		out[area] = []uint64{}
	}
	for _, userID := range snap.members[root] {
		for _, area := range areas {
			for _, r := range snap.roles[root][userID] {
				m, ok := matrices[r]
				if !ok {
					m, _ = v.Config.RoleMatrix(r)
					matrices[r] = m
				}
				if m.Allows(area, types.ProjectCapabilityRead) {
					out[area] = append(out[area], userID)
					break
				}
			}
		}
	}
	snap.readers.Store(v.ID, out)
	return out
}

// version is the version: from the snapshot, or read when it is newer than
// it; nil when it is gone.
func (x *projectAccessIndex) version(snap *projectAccessSnapshot, projectID uint64) *types.Project {
	if v, ok := snap.versions[projectID]; ok {
		return v
	}
	p, err := store.LookupProjectByID(context.Background(), x.s, projectID)
	if err != nil || p.DeletedAt != nil {
		return nil
	}
	return p
}

// editors are root's members whose roles, by version v's matrices, allow edit
// on area.
func (snap *projectAccessSnapshot) editors(root uint64, v *types.Project, area string) []uint64 {
	out := []uint64{}
	for _, userID := range snap.members[root] {
		for _, r := range snap.roles[root][userID] {
			if m, _ := v.Config.RoleMatrix(r); m.Allows(area, types.ProjectCapabilityEdit) {
				out = append(out, userID)
				break
			}
		}
	}
	return out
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
// project the user is a member or an end-user of: added to its End users, or
// holding one of its end-user roles.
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

// versionsWorkedOn are the versions of every project the user is a member or
// an end-user of; nil when the memberships cannot be read.
func (x *projectAccessIndex) versionsWorkedOn(userID uint64) ([]uint64, bool) {
	if x == nil {
		return nil, false
	}
	snap := x.snapshot()
	if snap == nil {
		return nil, false
	}

	out := []uint64{}
	roots := snap.workOn[userID]
	for id, v := range snap.versions {
		if roots[v.RootProjectID()] {
			out = append(out, id)
		}
	}
	return out, true
}

// namespaceProject is the projectaccess namespace lookup: the project version
// a namespace belongs to, 0 for a standalone one.
func (x *projectAccessIndex) namespaceProject(namespaceID uint64) uint64 {
	x.mu.Lock()
	p, ok := x.nss[namespaceID]
	readAt, alone := x.alone[namespaceID]
	x.mu.Unlock()
	if ok {
		return p
	}

	// A standalone namespace is asked again once the TTL passes: one may join
	// a project later. Every permission check asks, so it is not asked on each.
	if alone && time.Since(readAt) < x.ttl {
		return 0
	}

	ns, err := store.LookupComposeNamespaceByID(context.Background(), x.s, namespaceID)
	if err != nil {
		return 0
	}

	x.mu.Lock()
	if ns.ProjectID != 0 {
		x.nss[namespaceID] = ns.ProjectID
		delete(x.alone, namespaceID)
	} else {
		x.alone[namespaceID] = time.Now()
	}
	x.mu.Unlock()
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
	read := x.read
	if read == nil {
		read = x.load
	}

	// A write that lands while the rows are being read forgets the snapshot,
	// and what was read may not hold it: such a read is done again rather
	// than kept, a few times at most.
	for attempt := 0; ; attempt++ {
		x.mu.Lock()
		snap, gen := x.snap, x.gen
		x.mu.Unlock()
		if snap != nil && time.Since(snap.at) < x.ttl {
			return snap
		}

		snap, err := read(context.Background())
		if err != nil {
			return nil
		}

		x.mu.Lock()
		current := x.gen == gen
		if current {
			x.snap = snap
		}
		x.mu.Unlock()
		if current || attempt == 2 {
			return snap
		}
	}
}

// load reads every live chain's members and the roles they hold, every
// version, and each project's end-users: its End users, who holds its
// end-user roles, and the members of its user groups.
func (x *projectAccessIndex) load(ctx context.Context) (*projectAccessSnapshot, error) {
	snap := &projectAccessSnapshot{
		at:       time.Now(),
		members:  map[uint64][]uint64{},
		roles:    map[uint64]map[uint64][]types.ProjectMemberRole{},
		versions: map[uint64]*types.Project{},
		workOn:   map[uint64]map[uint64]bool{},
		all:      []uint64{},
		building: map[uint64]bool{},
		live:     map[uint64]*types.Project{},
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
			snap.versions[p.ID] = p
			if p.Status == types.ProjectStatusActive {
				snap.live[p.RootProjectID()] = p
			}
		}
	}

	var (
		roots  = map[uint64]*types.Project{} // nil: deleted or unreadable
		member = map[[2]uint64]bool{}
		anyone = map[uint64]bool{}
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

		if snap.roles[root.ID] == nil {
			snap.roles[root.ID] = map[uint64][]types.ProjectMemberRole{}
		}
		snap.roles[root.ID][m.UserID] = append(snap.roles[root.ID][m.UserID], m.Role)

		if !anyone[m.UserID] {
			anyone[m.UserID] = true
			snap.all = append(snap.all, m.UserID)
		}
	}

	// Who builds somewhere: in a live or draft version of a chain they work on.
	for _, v := range snap.versions {
		if v.Status != types.ProjectStatusDraft && v.Status != types.ProjectStatusActive {
			continue
		}
		for _, userID := range snap.editors(v.RootProjectID(), v, types.ProjectStageBuild) {
			snap.building[userID] = true
		}
	}

	// End-users are the people added to a project's End users, those
	// holding its end-user roles and the members of its user groups.
	eus, _, err := store.SearchProjectEndUsers(ctx, x.s, types.ProjectEndUserFilter{})
	if err != nil {
		return nil, err
	}
	for _, eu := range eus {
		if root, ok := x.root(ctx, eu.ProjectID); ok {
			snap.work(eu.UserID, root)
		}
	}

	// And the members of its user groups.
	gg, _, err := store.SearchUserGroups(ctx, x.s, types.UserGroupFilter{})
	if err != nil {
		return nil, err
	}
	for _, g := range gg {
		if g.ProjectID == 0 || g.DeletedAt != nil {
			continue
		}
		root, ok := x.root(ctx, g.ProjectID)
		if !ok {
			continue
		}
		uu, _, err := store.SearchUsers(ctx, x.s, types.UserFilter{UserGroupID: g.ID})
		if err != nil {
			return nil, err
		}
		for _, u := range uu {
			snap.work(u.ID, root)
		}
	}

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
	x.gen++
	x.mu.Unlock()
}

// defaultProjectAccess is the index the project service keeps current.
var defaultProjectAccess *projectAccessIndex

// forgetProjectAccess drops the cached memberships after a membership write.
func forgetProjectAccess(uint64) {
	defaultProjectAccess.forget()
}

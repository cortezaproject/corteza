package service

import (
	"context"
	"sync"
	"time"

	"github.com/crusttech/human/server/pkg/projectaccess"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// projectAccessIndex answers projectaccess.Lookup: who works on a project, read
// on every RBAC check of a project's resource, so it is cached per chain root.
// Membership writes drop their root's entry; the TTL bounds what a write made
// past the service (an import, another process) can leave stale.
type projectAccessIndex struct {
	s   store.Storer
	ttl time.Duration

	mu    sync.Mutex
	roots map[uint64]uint64 // version → chain root; a version's root never changes
	nss   map[uint64]uint64 // namespace → its project version, which does not change
	byID  map[uint64]projectAccessEntry
	all   projectAccessEntry // everybody who is a member of some project
}

type projectAccessEntry struct {
	access projectaccess.Access
	at     time.Time
}

func newProjectAccessIndex(s store.Storer) *projectAccessIndex {
	return &projectAccessIndex{
		s:     s,
		ttl:   time.Minute,
		roots: make(map[uint64]uint64),
		nss:   make(map[uint64]uint64),
		byID:  make(map[uint64]projectAccessEntry),
	}
}

// lookup is the projectaccess.Lookup. A failed read answers no members: the
// contextual roles then grant nothing, which is the safe side.
func (x *projectAccessIndex) lookup(projectID uint64) projectaccess.Access {
	ctx := context.Background()

	root, ok := x.root(ctx, projectID)
	if !ok {
		return projectaccess.Access{}
	}

	x.mu.Lock()
	e, hit := x.byID[root]
	x.mu.Unlock()
	if hit && time.Since(e.at) < x.ttl {
		return e.access
	}

	a, err := x.load(ctx, root)
	if err != nil {
		return projectaccess.Access{}
	}

	x.mu.Lock()
	x.byID[root] = projectAccessEntry{access: a, at: time.Now()}
	x.mu.Unlock()
	return a
}

// anyMembers is the projectaccess any-members lookup: every user who is a
// member of some live project.
func (x *projectAccessIndex) anyMembers() []uint64 {
	x.mu.Lock()
	e := x.all
	x.mu.Unlock()
	if e.access.Members != nil && time.Since(e.at) < x.ttl {
		return e.access.Members
	}

	rows, _, err := store.SearchProjectMembers(context.Background(), x.s, types.ProjectMemberFilter{})
	if err != nil {
		return []uint64{}
	}

	var (
		out  = []uint64{}
		seen = map[uint64]bool{}
		live = map[uint64]bool{}
	)
	for _, m := range rows {
		if seen[m.UserID] {
			continue
		}
		alive, known := live[m.ProjectID]
		if !known {
			p, err := store.LookupProjectByID(context.Background(), x.s, m.ProjectID)
			alive = err == nil && p.DeletedAt == nil
			live[m.ProjectID] = alive
		}
		if alive {
			seen[m.UserID] = true
			out = append(out, m.UserID)
		}
	}

	x.mu.Lock()
	x.all = projectAccessEntry{access: projectaccess.Access{Members: out}, at: time.Now()}
	x.mu.Unlock()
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

// load reads the chain's live members; a builder holds a role whose matrix
// allows edit on the build stage, the root's customised matrix if it has one.
func (x *projectAccessIndex) load(ctx context.Context, rootID uint64) (projectaccess.Access, error) {
	root, err := store.LookupProjectByID(ctx, x.s, rootID)
	if err != nil {
		return projectaccess.Access{}, err
	}
	if root.DeletedAt != nil {
		return projectaccess.Access{}, nil
	}

	rows, _, err := store.SearchProjectMembers(ctx, x.s, types.ProjectMemberFilter{ProjectID: rootID})
	if err != nil {
		return projectaccess.Access{}, err
	}

	var (
		out     = projectaccess.Access{Members: []uint64{}, Builders: []uint64{}}
		member  = map[uint64]bool{}
		builder = map[uint64]bool{}
	)
	for _, m := range rows {
		if !member[m.UserID] {
			member[m.UserID] = true
			out.Members = append(out.Members, m.UserID)
		}
		matrix, _ := root.Config.RoleMatrix(m.Role)
		if !builder[m.UserID] && matrix.Allows(types.ProjectStageBuild, types.ProjectCapabilityEdit) {
			builder[m.UserID] = true
			out.Builders = append(out.Builders, m.UserID)
		}
	}
	return out, nil
}

// forget drops the cached access of the chain the project belongs to.
func (x *projectAccessIndex) forget(projectID uint64) {
	if x == nil {
		return
	}
	root, ok := x.root(context.Background(), projectID)
	x.mu.Lock()
	defer x.mu.Unlock()
	x.all = projectAccessEntry{}
	delete(x.byID, projectID)
	if ok {
		delete(x.byID, root)
	}
}

// defaultProjectAccess is the index the project service keeps current.
var defaultProjectAccess *projectAccessIndex

// forgetProjectAccess drops a chain's cached access after a membership write.
func forgetProjectAccess(projectID uint64) {
	defaultProjectAccess.forget(projectID)
}

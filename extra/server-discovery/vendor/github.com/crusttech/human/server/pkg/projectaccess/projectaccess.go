// Package projectaccess tells RBAC who works on a project.
//
// A project's members (system_project_member_*) reach its resources through
// provisioned contextual roles: project-member, whose expression is
// has(resource.projectMembers, userID), project-builder, with
// has(resource.projectBuilders, userID), project-context-editor, with
// has(resource.projectContextEditors, userID), and project-setup-editor, with
// has(resource.projectSetupEditors, userID). A resource that belongs to a
// project exposes every list in its Dict() through Dict here (DictOfSections
// for a kind edited in a section of its own); the lists come from the lookup
// the system service registers at boot.
//
// It lives apart from every component because system, compose and automation
// resources all need it, and none of them may import another.
package projectaccess

import (
	"slices"
	"sync/atomic"
)

type (
	// Access is who works on one project version's chain, as user IDs.
	Access struct {
		// Members hold any member role on the chain.
		Members []uint64
		// Builders hold a role whose matrix allows edit on the build stage.
		Builders []uint64
		// SectionEditors are, by area ("context.policies"), those holding a
		// role whose matrix allows edit on that section.
		SectionEditors map[string][]uint64
		// SetupEditors hold a role whose matrix allows edit on Setup › Project
		// roles and members.
		SetupEditors []uint64
		// SectionReaders are, by area, those holding a role whose matrix on
		// this version allows read on that section.
		SectionReaders map[string][]uint64
		// ChainReaders are SectionReaders by the matrix of the chain's live
		// version (its draft before the first publish), for what belongs to
		// the whole chain rather than one version.
		ChainReaders map[string][]uint64
		// ChainEditors are, by area, those holding a role whose matrix on the
		// chain's live version allows edit on that section, for what belongs
		// to the whole chain and is written on any version.
		ChainEditors map[string][]uint64
		// Draft is whether this version is a draft.
		Draft bool
	}

	// Lookup answers Access for a project version; a project with no members,
	// or 0, answers empty lists.
	Lookup func(projectID uint64) Access
)

var (
	lookup     atomic.Pointer[Lookup]
	nsProjects atomic.Pointer[func(namespaceID uint64) uint64]
	anyMembers atomic.Pointer[func() []uint64]
	coWorkers  atomic.Pointer[func(userID uint64) []uint64]
)

// SetCoWorkers registers how a user's co-workers are found: everybody who works
// on a project that user is a member or an end-user of.
func SetCoWorkers(fn func(userID uint64) []uint64) {
	if fn == nil {
		coWorkers.Store(nil)
		return
	}
	coWorkers.Store(&fn)
}

// DictOfUser adds the user's co-workers as the members a user resource opens
// to, and nobody as its builders: who works on a project reads the people
// working on it and using it.
func DictOfUser(userID uint64, d map[string]interface{}) map[string]interface{} {
	members := []uint64{}
	if fn := coWorkers.Load(); fn != nil && userID != 0 {
		if mm := (*fn)(userID); mm != nil {
			members = mm
		}
	}
	d["projectMembers"] = members
	d["projectBuilders"] = []uint64{}
	d["projectContextEditors"] = []uint64{}
	d["projectSetupEditors"] = []uint64{}
	return d
}

// SetAnyMembers registers how everybody who is a member of some project is
// found, for the one resource that belongs to no project and opens them all:
// the Projects application.
func SetAnyMembers(fn func() []uint64) {
	if fn == nil {
		anyMembers.Store(nil)
		return
	}
	anyMembers.Store(&fn)
}

// DictOfAll adds everybody who is a member of some project as the resource's
// members, and nobody as its builders.
func DictOfAll(d map[string]interface{}) map[string]interface{} {
	members := []uint64{}
	if fn := anyMembers.Load(); fn != nil {
		if mm := (*fn)(); mm != nil {
			members = mm
		}
	}
	d["projectMembers"] = members
	d["projectBuilders"] = []uint64{}
	d["projectContextEditors"] = []uint64{}
	d["projectSetupEditors"] = []uint64{}
	return d
}

// SetNamespaceLookup registers how a namespace's project is found, for the
// resources that know their namespace and not their project (records).
func SetNamespaceLookup(fn func(namespaceID uint64) uint64) {
	if fn == nil {
		nsProjects.Store(nil)
		return
	}
	nsProjects.Store(&fn)
}

// InNamespace is projectID, or the project namespaceID belongs to when it is 0.
func InNamespace(projectID, namespaceID uint64) uint64 {
	if projectID != 0 || namespaceID == 0 {
		return projectID
	}
	fn := nsProjects.Load()
	if fn == nil {
		return 0
	}
	return (*fn)(namespaceID)
}

// SetLookup registers the lookup; nil unregisters it.
func SetLookup(fn Lookup) {
	if fn == nil {
		lookup.Store(nil)
		return
	}
	lookup.Store(&fn)
}

// Of answers who works on the project; empty, never nil, lists when nothing is
// registered or the resource belongs to no project. The contextual roles'
// expressions fail on a nil list, and a failed expression denies.
func Of(projectID uint64) Access {
	out := Access{
		Members:        []uint64{},
		Builders:       []uint64{},
		SectionEditors: map[string][]uint64{},
		SetupEditors:   []uint64{},
		SectionReaders: map[string][]uint64{},
		ChainReaders:   map[string][]uint64{},
		ChainEditors:   map[string][]uint64{},
	}
	if projectID == 0 {
		return out
	}

	fn := lookup.Load()
	if fn == nil {
		return out
	}

	a := (*fn)(projectID)
	if a.Members != nil {
		out.Members = a.Members
	}
	if a.Builders != nil {
		out.Builders = a.Builders
	}
	if a.SectionEditors != nil {
		out.SectionEditors = a.SectionEditors
	}
	if a.SetupEditors != nil {
		out.SetupEditors = a.SetupEditors
	}
	if a.SectionReaders != nil {
		out.SectionReaders = a.SectionReaders
	}
	if a.ChainReaders != nil {
		out.ChainReaders = a.ChainReaders
	}
	if a.ChainEditors != nil {
		out.ChainEditors = a.ChainEditors
	}
	out.Draft = a.Draft
	return out
}

// Dict adds the project's member lists to a resource's Dict.
func Dict(projectID uint64, d map[string]interface{}) map[string]interface{} {
	a := Of(projectID)
	d["projectID"] = projectID
	d["projectMembers"] = a.Members
	d["projectBuilders"] = a.Builders
	d["projectContextEditors"] = []uint64{}
	d["projectSetupEditors"] = a.SetupEditors
	return d
}

// DictOfSections is Dict for a kind shown in sections of its own: its members
// are those who read any of areas ("context.policies"), its section editors
// those who edit any of them, and only on a draft.
func DictOfSections(projectID uint64, d map[string]interface{}, areas ...string) map[string]interface{} {
	d = Dict(projectID, d)
	a := Of(projectID)
	d["projectMembers"] = union(a.SectionReaders, areas)
	editors := []uint64{}
	if a.Draft {
		seen := map[uint64]bool{}
		for _, area := range areas {
			for _, id := range a.SectionEditors[area] {
				if !seen[id] {
					seen[id] = true
					editors = append(editors, id)
				}
			}
		}
	}
	d["projectContextEditors"] = editors
	return d
}

// DictOfChainSections is Dict for a kind that belongs to the whole chain and
// is shown in sections of its own: its members are those who read any of
// areas by the live version's matrix, its section editors those who edit any
// of them, on every version.
func DictOfChainSections(projectID uint64, d map[string]interface{}, areas ...string) map[string]interface{} {
	d = Dict(projectID, d)
	a := Of(projectID)
	d["projectMembers"] = union(a.ChainReaders, areas)
	d["projectContextEditors"] = union(a.ChainEditors, areas)
	return d
}

// DictOfBuildSections is Dict for a Build kind shown in sections of its own:
// its members are those who read any of areas, its builders the builders
// among them.
func DictOfBuildSections(projectID uint64, d map[string]interface{}, areas ...string) map[string]interface{} {
	d = Dict(projectID, d)
	a := Of(projectID)
	readers := union(a.SectionReaders, areas)
	builders := []uint64{}
	for _, id := range a.Builders {
		if slices.Contains(readers, id) {
			builders = append(builders, id)
		}
	}
	d["projectMembers"] = readers
	d["projectBuilders"] = builders
	return d
}

// union is everybody listed under any of areas, each once.
func union(by map[string][]uint64, areas []string) []uint64 {
	out := []uint64{}
	seen := map[uint64]bool{}
	for _, area := range areas {
		for _, id := range by[area] {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// DictOfData adds the member lists to a resource that holds or shapes the
// project's records (a module, a field, a record). Its builders are listed only
// while the version is a draft: they fill a draft with sample data, and the
// live version's records are the end-users'.
func DictOfData(projectID uint64, d map[string]interface{}) map[string]interface{} {
	a := Of(projectID)
	d["projectID"] = projectID
	d["projectMembers"] = a.Members
	if a.Draft {
		d["projectBuilders"] = a.Builders
	} else {
		d["projectBuilders"] = []uint64{}
	}
	d["projectContextEditors"] = []uint64{}
	d["projectSetupEditors"] = []uint64{}
	return d
}

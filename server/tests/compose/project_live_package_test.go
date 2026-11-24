package compose

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	sysService "github.com/crusttech/human/server/system/service"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// livePackageVersion stores a version of a project with a namespace holding
// one module of that name
func (h helper) livePackageVersion(ctx context.Context, p *sysTypes.Project, module string) {
	s := service.DefaultStore
	ns := &types.Namespace{ID: id.Next(), Name: p.Handle, Slug: p.Handle, Enabled: true, ProjectID: p.ID}
	h.noError(store.CreateComposeNamespace(ctx, s, ns))
	h.noError(store.CreateComposeModule(ctx, s, &types.Module{ID: id.Next(), NamespaceID: ns.ID, ProjectID: p.ID, Handle: module, Name: module}))
	p.Config.NamespaceID = ns.ID
	h.noError(store.CreateProject(ctx, s, p))
}

// The live version of a project chosen by its handle travels, whatever
// version came first or is drafted after it.
func TestProjectLivePackageIsTheLiveVersion(t *testing.T) {
	h := newHelper(t)
	ctx := auth.SetIdentityToContext(context.Background(), auth.ServiceUser())

	root := &sysTypes.Project{ID: id.Next(), Handle: "live_" + rs(), Status: sysTypes.ProjectStatusDeprecated}
	h.livePackageVersion(ctx, root, "first")
	live := &sysTypes.Project{ID: id.Next(), ProjectID: root.ID, ParentRevisionID: root.ID, Revision: 1, Handle: root.Handle + "_rev1", Status: sysTypes.ProjectStatusActive}
	h.livePackageVersion(ctx, live, "second")
	draft := &sysTypes.Project{ID: id.Next(), ProjectID: root.ID, ParentRevisionID: live.ID, Revision: 2, Handle: root.Handle + "_rev2", Status: sysTypes.ProjectStatusDraft}
	h.livePackageVersion(ctx, draft, "third")

	got, err := sysService.DefaultProject.ExportLivePackage(ctx, root.Handle)
	h.noError(err)
	h.a.Equal(root.Handle, got.Handle)
	h.a.Equal(root.ID, got.ProjectID)
	h.a.Equal(1, got.Revision)
	doc, err := json.Marshal(got.Package)
	h.noError(err)
	h.a.Contains(string(doc), `"second"`, "the live version's namespace travels")
	h.a.NotContains(string(doc), `"third"`, "a draft after it does not")

	_, err = sysService.DefaultProject.ExportLivePackage(ctx, live.Handle)
	h.a.ErrorContains(err, "is a version of project "+root.Handle)

	_, err = sysService.DefaultProject.ExportLivePackage(ctx, "no_such_"+rs())
	h.a.ErrorContains(err, "no project")

	drafted := &sysTypes.Project{ID: id.Next(), Handle: "drafted_" + rs(), Status: sysTypes.ProjectStatusDraft}
	h.livePackageVersion(ctx, drafted, "only")
	_, err = sysService.DefaultProject.ExportLivePackage(ctx, drafted.Handle)
	h.a.ErrorContains(err, "has no live version")
}

package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cast"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
)

// sourceCopyingCloner stands in for the compose namespace service where a
// namespace is cloned out of another store: it copies the namespace and its
// modules under new IDs and reports them, which is what the copy of a
// project's own resources is remapped against.
type sourceCopyingCloner struct {
	fakeProjectNamespaceCloner
}

func (c sourceCopyingCloner) CloneFromSourceWithIDs(ctx context.Context, src store.Storer, sourceNsID uint64, dup *composeTypes.Namespace) (*composeTypes.Namespace, composeTypes.NamespaceCloneIDs, error) {
	dup.ID = nextID()
	if err := store.CreateComposeNamespace(ctx, c.s, dup); err != nil {
		return nil, nil, err
	}

	mm, _, err := store.SearchComposeModules(ctx, src, composeTypes.ModuleFilter{NamespaceID: sourceNsID})
	if err != nil {
		return nil, nil, err
	}

	ids := composeTypes.NamespaceCloneIDs{composeTypes.ModuleResourceType: {}}
	for _, m := range mm {
		cp := *m
		cp.ID = nextID()
		cp.NamespaceID = dup.ID
		if err = store.CreateComposeModule(ctx, c.s, &cp); err != nil {
			return nil, nil, err
		}
		ids[composeTypes.ModuleResourceType][m.ID] = cp.ID
	}

	return dup, ids, nil
}

// newPackageTargetService is a project service on a store of its own: the
// instance a package is installed on.
func newPackageTargetService(t *testing.T) (*project, store.Storer) {
	t.Helper()

	s, closeStore, err := newPackageStore(context.Background())
	require.NoError(t, err)
	t.Cleanup(closeStore)

	return &project{
		store:    s,
		ac:       permissiveProjectAccess{},
		services: &projectServices{nsSvc: sourceCopyingCloner{fakeProjectNamespaceCloner{s: s}}},
	}, s
}

var (
	packageIDs = regexp.MustCompile(`\d{15,}`)
	// A step's ID names it inside its own automation, and a copy keeps it
	packageStepIDs = regexp.MustCompile(`"stepID":"\d+"`)
)

func idsIn(t *testing.T, v any) map[string]bool {
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	raw = packageStepIDs.ReplaceAll(raw, nil)
	out := map[string]bool{}
	for _, id := range packageIDs.FindAllString(string(raw), -1) {
		out[id] = true
	}
	return out
}

func packageCounts(pkg *ProjectPackage) map[string]int {
	out := map[string]int{}
	for key, raw := range pkg.Resources {
		var set []json.RawMessage
		_ = json.Unmarshal(raw, &set)
		out[key] = len(set)
	}
	return out
}

// seedPackageSource is a project with one of every kind, bound to what a
// package has to leave behind: a user, an LLM provider, a connector and a
// credential.
func seedPackageSource(t *testing.T, s store.Storer) (everyKindFixture, []byte) {
	t.Helper()
	ctx := context.Background()

	fx := seedEveryProjectKind(t, s, "package-source-"+strconv.FormatUint(nextID(), 10))

	owner := &types.User{ID: nextID(), Email: "owner@package.tld", Handle: "pkgowner" + strconv.FormatUint(nextID(), 10), CreatedAt: *now()}
	if _, err := store.LookupUserByEmail(ctx, s, owner.Email); err != nil {
		require.NoError(t, store.CreateUser(ctx, s, owner))
	} else {
		owner, _ = store.LookupUserByEmail(ctx, s, owner.Email)
	}
	pp, _, err := store.SearchProjectPolicys(ctx, s, types.ProjectPolicyFilter{ProjectID: fx.parent.ID})
	require.NoError(t, err)
	require.NotEmpty(t, pp)
	pp[0].OwnerID = owner.ID
	require.NoError(t, store.UpdateProjectPolicy(ctx, s, pp[0]))

	fx.conn.Connection = types.Connection{ID: connectorID, Handle: "warehouse-api", Meta: types.ConnectionMeta{Short: "Warehouse API"}}
	fx.conn.Config.Params = []types.ConfiguredConnectionParam{{Name: "token", Value: "package-secret-token"}}
	// Enabled and signed in on this instance
	fx.conn.Status = "active"
	fx.conn.Config.CredentialID = nextID()
	fx.conn.Config.DalConnectionID = nextID()
	fx.conn.Config.Discovery = map[string]json.RawMessage{"spreadsheets": json.RawMessage(`[{"id":"source-sheet"}]`)}
	require.NoError(t, store.UpdateConfiguredConnection(ctx, s, fx.conn))
	fx.conn.Labels["human/configured-connection-id"] = labelTypes.LabelValue{Val: strconv.FormatUint(fx.conn.ID, 10)}
	require.NoError(t, label.Update(ctx, s, fx.conn))

	provider := &types.LlmProvider{ID: nextID(), Handle: "pkg-llm-" + strconv.FormatUint(nextID(), 36), Provider: "anthropic", Status: "active", CreatedAt: *now()}
	provider.Meta.Short = "Package model"
	require.NoError(t, store.CreateLlmProvider(ctx, s, provider))
	t.Cleanup(func() { _ = store.DeleteLlmProviderByID(ctx, s, provider.ID) })
	fx.agent.Execution.Model.LLMProviderID = provider.ID
	require.NoError(t, store.UpdateAgent(ctx, s, fx.agent))

	require.NoError(t, store.CreateProjectPrivacyNoticeVersion(ctx, s, &types.ProjectPrivacyNoticeVersion{
		ID: nextID(), ProjectID: fx.parent.ID, Number: 1, Title: "How we use your data", Body: "We keep what you send us.", PublishedAt: now(), CreatedAt: *now(),
	}))

	wf := seedCloneWorkflow(t, s, fx.parent.ID, "package-workflow")
	require.NoError(t, store.CreateAutomationTrigger(ctx, s, &automationTypes.Trigger{
		ID: nextID(), ProjectID: fx.parent.ID, WorkflowID: wf.ID, ResourceType: "compose:record", EventType: "afterCreate", CreatedAt: *now(),
	}))
	kb := &types.KnowledgeBase{
		ID: nextID(), ProjectID: fx.parent.ID, Handle: "package-kb-" + strconv.FormatUint(nextID(), 36), Title: "Package knowledge", CreatedAt: *now(),
	}
	require.NoError(t, store.CreateKnowledgeBase(ctx, s, kb))
	att := &types.Attachment{ID: nextID(), Name: "refunds.md", Kind: types.AttachmentKindKnowledge, Url: "refunds-original", CreatedAt: *now()}
	att.Meta.Original.Size, att.Meta.Original.Mimetype = int64(len(packageFileText)), "text/markdown"
	require.NoError(t, store.CreateAttachment(ctx, s, att))
	fileSrc := &types.KnowledgeSource{
		ID: nextID(), ProjectID: fx.parent.ID, KnowledgeBaseID: kb.ID, Kind: types.KnowledgeSourceKindFile,
		Title: "Refunds", AttachmentID: att.ID, Status: types.KnowledgeSourceStatusReady, Passages: 1, CreatedAt: *now(),
	}
	pageSrc := &types.KnowledgeSource{
		ID: nextID(), ProjectID: fx.parent.ID, KnowledgeBaseID: kb.ID, Kind: types.KnowledgeSourceKindURL,
		Title: "Shipping", URL: "https://example.com/shipping", Status: types.KnowledgeSourceStatusReady, Passages: 1, CreatedAt: *now(),
	}
	require.NoError(t, store.CreateKnowledgeSource(ctx, s, fileSrc, pageSrc))
	require.NoError(t, store.CreateKnowledgePassage(ctx, s,
		&types.KnowledgePassage{ID: nextID(), KnowledgeBaseID: kb.ID, SourceID: fileSrc.ID, Ref: "Refunds", Text: "Refunds take 14 days."},
		&types.KnowledgePassage{ID: nextID(), KnowledgeBaseID: kb.ID, SourceID: pageSrc.ID, Ref: "Shipping", Text: "Orders ship in 2 days."},
	))
	require.NoError(t, store.CreateApplication(ctx, s, &types.Application{
		ID: nextID(), ProjectID: fx.parent.ID, Name: "Package app", CreatedAt: *now(),
	}))

	// The Orders module, translated
	orders, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, s, fx.parent.Config.NamespaceID, "orders")
	require.NoError(t, err)
	require.NoError(t, store.CreateResourceTranslation(ctx, s, &types.ResourceTranslation{
		ID: nextID(), Lang: types.Lang{Tag: locale.MakeTag("sl")}, K: "name", Message: "Naročila", CreatedAt: *now(),
		Resource: fmt.Sprintf("%s/%d/%d", composeTypes.ModuleResourceType, orders.NamespaceID, orders.ID),
	}))

	// A user group of the project, with a person in it, giving one of its roles
	roles, _, err := store.SearchRoles(ctx, s, types.RoleFilter{ProjectID: fx.parent.ID})
	require.NoError(t, err)
	require.NotEmpty(t, roles)
	group := &types.UserGroup{
		ID: nextID(), ProjectID: fx.parent.RootProjectID(), Handle: "package-staff-" + strconv.FormatUint(nextID(), 36), Meta: &types.UserGroupMeta{Short: "Package staff"},
		Config: &types.UserGroupConfig{Paths: []types.UserGroupPath{{SelfID: 777001}}}, CreatedAt: *now(),
	}
	require.NoError(t, store.CreateUserGroup(ctx, s, group))
	require.NoError(t, store.CreateRoleMember(ctx, s,
		&types.RoleMember{RoleID: roles[0].ID, Resource: userGroupResource(group.ID)},
		&types.RoleMember{RoleID: roles[0].ID, Resource: types.UserResourceType + "/" + strconv.FormatUint(owner.ID, 10)},
	))

	svc := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{}}
	exported, err := svc.ExportPackage(ctx, fx.parent.ID)
	require.NoError(t, err)
	doc, err := json.Marshal(exported)
	require.NoError(t, err)
	return fx, doc
}

// packageFileText is what the fixture's knowledge file holds
const packageFileText = "# Refunds\n\nRefunds take 14 days.\n"

// fakePackageAttachments stands in for the attachment service: every
// original reads as packageFileText, and what an install stores is kept
type fakePackageAttachments struct {
	s      store.Storer
	stored map[uint64]string
}

func (f *fakePackageAttachments) OpenOriginal(att *types.Attachment) (io.ReadSeekCloser, error) {
	if att.Url == "" {
		return nil, nil
	}
	return readSeekNopCloser{strings.NewReader(packageFileText)}, nil
}

func (f *fakePackageAttachments) CreateKnowledgeAttachment(ctx context.Context, knowledgeBaseID uint64, name string, size int64, fh io.ReadSeeker) (*types.Attachment, error) {
	data, err := io.ReadAll(fh)
	if err != nil {
		return nil, err
	}
	att := &types.Attachment{ID: nextID(), Name: name, Kind: types.AttachmentKindKnowledge, Url: "stored", CreatedAt: *now()}
	att.Meta.Original.Size = size
	if f.stored == nil {
		f.stored = map[uint64]string{}
	}
	f.stored[att.ID] = string(data)
	return att, store.CreateAttachment(ctx, f.s, att)
}

type readSeekNopCloser struct{ io.ReadSeeker }

func (readSeekNopCloser) Close() error { return nil }

// withPackageAttachments swaps the attachment service a package reads and
// stores its files through, for one test
func withPackageAttachments(t *testing.T, f packageAttachments) {
	t.Helper()
	prev := projectPackageAttachments
	projectPackageAttachments = func() packageAttachments { return f }
	t.Cleanup(func() { projectPackageAttachments = prev })
}

// seedPackageTarget gives the installing instance its own of what the
// package refers to.
func seedPackageTarget(t *testing.T, ts store.Storer, doc []byte) (owner *types.User, connector *types.Connection, provider *types.LlmProvider) {
	t.Helper()
	ctx := context.Background()

	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))

	owner = &types.User{ID: nextID(), Email: "owner@package.tld", Handle: "elsewhere", CreatedAt: *now()}
	require.NoError(t, store.CreateUser(ctx, ts, owner))
	connector = &types.Connection{ID: nextID(), Handle: "warehouse-api", Status: "active", CreatedAt: *now()}
	require.NoError(t, store.CreateConnection(ctx, ts, connector))
	provider = &types.LlmProvider{ID: nextID(), Handle: pkg.Requires.LLMProviders[0].Handle, Provider: "anthropic", Status: "active", CreatedAt: *now()}
	require.NoError(t, store.CreateLlmProvider(ctx, ts, provider))
	return
}

func TestProjectPackage_InstallsAsAProjectOfItsOwn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	fx, doc := seedPackageSource(t, s)
	exported := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, exported))

	require.NotContains(t, string(doc), "kinds-original-widget-key")
	require.NotContains(t, string(doc), "package-secret-token")
	require.Contains(t, string(doc), "owner@package.tld")
	require.Equal(t, []ProjectPackageConnection{{Name: "Warehouse", Credentials: []string{"token"}}}, exported.Requires.Connections)
	require.Len(t, exported.Requires.Connectors, 1)
	require.Len(t, exported.Requires.LLMProviders, 1)
	require.NotContains(t, string(doc), strconv.FormatUint(fx.formClient, 10), "the auth client stays with its instance")
	require.NotEmpty(t, exported.Requires.AuthClients)

	// The fixture holds every kind a package carries, but what the namespace
	// clone copies beside modules
	var (
		empty   []string
		compose = map[string]bool{"pages": true, "pageLayouts": true, "charts": true}
	)
	for _, k := range packageKinds {
		if !compose[k.key] && packageCounts(exported)[k.key] == 0 {
			empty = append(empty, k.key)
		}
	}
	require.Empty(t, empty, "kinds the package came out without")

	target, ts := newPackageTargetService(t)
	sameOwner, connector, provider := seedPackageTarget(t, ts, doc)
	installer := nextID()
	tctx := a.SetIdentityToContext(ctx, a.Authenticated(installer))

	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))

	res, err := target.InstallPackage(tctx, ProjectPackageInstall{Package: pkg, Name: "Installed"})
	require.NoError(t, err)

	got := res.Project
	require.Equal(t, types.ProjectStatusDraft, got.Status)
	require.Equal(t, "Installed", got.Meta.Short)
	require.Zero(t, got.ParentRevisionID)
	require.NotEqual(t, fx.parent.ID, got.ID)

	mm, _, err := store.SearchProjectMembers(ctx, ts, types.ProjectMemberFilter{ProjectID: got.ID})
	require.NoError(t, err)
	require.Len(t, mm, 1)
	require.Equal(t, installer, mm[0].UserID)

	notices, _, err := store.SearchProjectPrivacyNoticeVersions(ctx, ts, types.ProjectPrivacyNoticeVersionFilter{ProjectID: got.ID})
	require.NoError(t, err)
	require.Len(t, notices, 1)
	require.Equal(t, "How we use your data", notices[0].Title)
	require.Equal(t, "We keep what you send us.", notices[0].Body)
	require.Nil(t, notices[0].PublishedAt, "the notice is the owner's to publish")

	// The installed project holds one of everything the source did
	installed, err := exportProjectPackage(ctx, ts, got)
	require.NoError(t, err)
	require.Equal(t, packageCounts(exported), packageCounts(installed))

	// and nothing in it names a resource of the instance it came from
	theirs := idsIn(t, exported)
	instDoc, _ := json.Marshal(installed)
	for id := range idsIn(t, installed) {
		if theirs[id] {
			at := regexp.MustCompile(`.{0,90}` + id + `.{0,30}`)
			t.Errorf("installed project still names %s of the source instance\n  there: %s\n  here:  %s", id, at.FindString(string(doc)), at.FindString(string(instDoc)))
		}
	}

	policies, _, err := store.SearchProjectPolicys(ctx, ts, types.ProjectPolicyFilter{ProjectID: got.ID})
	require.NoError(t, err)
	require.Len(t, policies, 1)
	require.Equal(t, sameOwner.ID, policies[0].OwnerID, "an owner is found by email")

	agents, _, err := store.SearchAgents(ctx, ts, types.AgentFilter{ProjectID: got.ID})
	require.NoError(t, err)
	require.Len(t, agents, 1)
	require.Equal(t, provider.ID, agents[0].Execution.Model.LLMProviderID, "an LLM provider is found by handle")

	conns, _, err := store.SearchConfiguredConnections(ctx, ts, types.ConfiguredConnectionFilter{ProjectID: got.ID})
	require.NoError(t, err)
	require.Len(t, conns, 1)
	require.Equal(t, connector.ID, conns[0].ConnectionID, "a connector is found by handle")
	require.Equal(t, "", conns[0].Config.Params[0].Value)

	taqs, _, err := store.SearchAutomationNgAutomations(ctx, ts, automationTypes.NgAutomationFilter{ProjectID: got.ID, Disabled: filter.StateInclusive})
	require.NoError(t, err)
	require.Len(t, taqs, 1)
	require.Equal(t, "conn_"+strconv.FormatUint(connector.ID, 10)+"_list", taqs[0].Steps[0].Ref)
	require.Equal(t, strconv.FormatUint(conns[0].ID, 10), cast.ToString(taqs[0].Steps[0].Arguments[0].Value))
}

func TestProjectPackage_RefusesWhatTheInstanceCannotSupply(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, doc := seedPackageSource(t, s)

	target, ts := newPackageTargetService(t)
	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))

	check, err := target.CheckPackage(ctx, ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)
	require.Len(t, check.Requires.LLMProviders, 1)
	require.Zero(t, check.Requires.LLMProviders[0].ResolvedID)
	require.Zero(t, check.Requires.Connectors[0].ResolvedID)
	require.Len(t, check.Requires.Users, 1, "the owner has no account here")
	require.Equal(t, 1, check.Counts["agents"])

	_, err = target.InstallPackage(ctx, ProjectPackageInstall{Package: pkg})
	require.Error(t, err)
	require.Contains(t, err.Error(), `"Package model"`)
	require.Contains(t, err.Error(), `connectors not installed here: "Warehouse API" (warehouse-api)`)

	pp, _, err := store.SearchProjects(ctx, ts, types.ProjectFilter{})
	require.NoError(t, err)
	require.Empty(t, pp, "nothing is written by an install that is refused")
	nss, _, err := store.SearchComposeNamespaces(ctx, ts, composeTypes.NamespaceFilter{})
	require.NoError(t, err)
	require.Empty(t, nss)

	// A provider chosen by hand stands in for the one the package names
	_, connector, _ := seedPackageTarget(t, ts, doc)
	_ = connector
	other := &types.LlmProvider{ID: nextID(), Handle: "house-model", Provider: "anthropic", Status: "active", CreatedAt: *now()}
	require.NoError(t, store.CreateLlmProvider(ctx, ts, other))
	installer := nextID()
	res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(installer)), ProjectPackageInstall{
		Package:      pkg,
		LLMProviders: map[uint64]uint64{pkg.Requires.LLMProviders[0].Ref: other.ID},
	})
	require.NoError(t, err)
	agents, _, err := store.SearchAgents(ctx, ts, types.AgentFilter{ProjectID: res.Project.ID})
	require.NoError(t, err)
	require.Equal(t, other.ID, agents[0].Execution.Model.LLMProviderID)
}

func TestProjectPackage_InstallsAsTheNextVersionOfAProject(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, doc := seedPackageSource(t, s)

	target, ts := newPackageTargetService(t)
	seedPackageTarget(t, ts, doc)
	live := seedRevisionProject(t, ts, "live-project")
	live.Meta.Short = "Live project"
	require.NoError(t, store.UpdateProject(ctx, ts, live))

	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))
	tctx := a.SetIdentityToContext(ctx, a.Authenticated(nextID()))

	res, err := target.InstallPackage(tctx, ProjectPackageInstall{Package: pkg, ProjectID: live.ID})
	require.NoError(t, err)

	got := res.Project
	require.Equal(t, types.ProjectStatusDraft, got.Status)
	require.Equal(t, live.ID, got.ParentRevisionID)
	require.Equal(t, live.ID, got.RootProjectID())
	require.Equal(t, live.Revision+1, got.Revision)
	require.Equal(t, "live-project-rev1", got.Handle)
	require.Equal(t, "Live project", got.Meta.Short, "a version keeps its project's name")

	agents, _, err := store.SearchAgents(ctx, ts, types.AgentFilter{ProjectID: got.ID})
	require.NoError(t, err)
	require.Len(t, agents, 1)

	mm, _, err := store.SearchProjectMembers(ctx, ts, types.ProjectMemberFilter{ProjectID: got.ID})
	require.NoError(t, err)
	require.Empty(t, mm, "members belong to the chain, not to a version")
	notices, _, err := store.SearchProjectPrivacyNoticeVersions(ctx, ts, types.ProjectPrivacyNoticeVersionFilter{})
	require.NoError(t, err)
	require.Empty(t, notices, "a project keeps the notice it has")

	// One draft per chain: a second install is refused like a second branch
	_, err = target.InstallPackage(tctx, ProjectPackageInstall{Package: pkg, ProjectID: live.ID})
	require.Error(t, err)
	require.Contains(t, err.Error(), "a draft revision already exists")
}

func TestProjectPackage_OwnerNamedByTheInstall(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, doc := seedPackageSource(t, s)

	target, ts := newPackageTargetService(t)
	_, _, provider := seedPackageTarget(t, ts, doc)
	_ = provider
	// The package's owner has no account here under that email
	uu, _, err := store.SearchUsers(ctx, ts, types.UserFilter{})
	require.NoError(t, err)
	for _, u := range uu {
		require.NoError(t, store.DeleteUserByID(ctx, ts, u.ID))
	}

	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))
	owner := nextID()

	res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), ProjectPackageInstall{Package: pkg, Owner: owner})
	require.NoError(t, err)
	require.Len(t, res.Needs.Users, 1)

	mm, _, err := store.SearchProjectMembers(ctx, ts, types.ProjectMemberFilter{ProjectID: res.Project.ID})
	require.NoError(t, err)
	require.Len(t, mm, 1)
	require.Equal(t, owner, mm[0].UserID)

	policies, _, err := store.SearchProjectPolicys(ctx, ts, types.ProjectPolicyFilter{ProjectID: res.Project.ID})
	require.NoError(t, err)
	require.Equal(t, owner, policies[0].OwnerID, "the owner stands in for a user this instance does not have")
}

func TestProjectPackage_NextVersionPlansOnlyWhatChanged(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, doc := seedPackageSource(t, s)

	target, ts := newPackageTargetService(t)
	seedPackageTarget(t, ts, doc)
	tctx := a.SetIdentityToContext(ctx, a.Authenticated(nextID()))

	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))
	first, err := target.InstallPackage(tctx, ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)
	live := first.Project
	live.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, ts, live))

	// The source gains an automation, and is exported again
	seedCloneTAQ(t, s, fx.parent.ID, "added-later")
	again, err := exportProjectPackage(ctx, s, fx.parent)
	require.NoError(t, err)
	doc2, err := json.Marshal(again)
	require.NoError(t, err)
	next := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc2, next))

	res, err := target.InstallPackage(tctx, ProjectPackageInstall{Package: next, ProjectID: live.ID})
	require.NoError(t, err)

	plan, err := target.DeploymentPlan(tctx, res.Project.ID)
	require.NoError(t, err)
	require.Len(t, plan.Changes, 1, "%+v", plan.Changes)
	require.Equal(t, "automation", plan.Changes[0].Kind)
	require.Equal(t, "added-later", plan.Changes[0].Name)
	require.Equal(t, types.ProjectChangeOp("added"), plan.Changes[0].Op)
}

func TestProjectPackage_RefusesWhatIsNotAPackage(t *testing.T) {
	target, _ := newPackageTargetService(t)
	ctx := context.Background()

	_, err := target.InstallPackage(ctx, ProjectPackageInstall{Package: &ProjectPackage{Format: "something-else"}})
	require.ErrorContains(t, err, "not a project package")

	_, err = target.InstallPackage(ctx, ProjectPackageInstall{Package: &ProjectPackage{Format: ProjectPackageFormat, Version: 99}})
	require.ErrorContains(t, err, "version 99 is not supported")
}

func TestProjectPackage_StoreIsGoneOnceClosed(t *testing.T) {
	ctx := context.Background()

	s, closeDB, err := sqlite.ConnectScratch(ctx, "package-store-closes")
	require.NoError(t, err)
	require.NoError(t, store.Upgrade(ctx, zap.NewNop(), s))
	require.NoError(t, store.CreateUser(ctx, s, &types.User{ID: nextID(), Email: "kept@package.tld", CreatedAt: *now()}))
	require.NoError(t, closeDB())

	again, closeAgain, err := sqlite.ConnectScratch(ctx, "package-store-closes")
	require.NoError(t, err)
	defer closeAgain()
	_, err = store.LookupUserByEmail(ctx, again, "kept@package.tld")
	require.Error(t, err)
	require.Contains(t, err.Error(), "no such table")
}

func TestProjectPackage_EveryLiveVersion(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()

	live := seedEveryProjectKind(t, s, "all-live-"+strconv.FormatUint(nextID(), 10))
	require.Equal(t, types.ProjectStatusActive, live.parent.Status)

	draft := seedRevisionProject(t, s, "all-draft-"+strconv.FormatUint(nextID(), 10))
	draft.Status = types.ProjectStatusDraft
	require.NoError(t, store.UpdateProject(ctx, s, draft))

	pkgs, skipped, err := svc.ExportLivePackages(ctx)
	require.NoError(t, err)

	var packaged, left []string
	for _, p := range pkgs {
		packaged = append(packaged, p.Handle)
		require.NotNil(t, p.Package)
	}
	for _, sk := range skipped {
		left = append(left, sk.Handle)
		require.NotEmpty(t, sk.Reason)
	}
	require.Contains(t, packaged, live.parent.Handle)
	require.NotContains(t, packaged, draft.Handle, "a project that was never published is not promoted")
	require.Contains(t, left, draft.Handle)
	require.True(t, sort.StringsAreSorted(packaged))
}

func TestProjectPackage_Promotion(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, doc := seedPackageSource(t, s)

	target, ts := newPackageTargetService(t)
	seedPackageTarget(t, ts, doc)
	tctx := a.SetIdentityToContext(ctx, a.Authenticated(nextID()))

	pkg := func() ProjectPackageInstall {
		p := &ProjectPackage{}
		require.NoError(t, json.Unmarshal(doc, p))
		return ProjectPackageInstall{Package: p}
	}
	handle := fx.parent.Handle
	require.Equal(t, handle, pkg().Package.Source.Handle)

	// a project the target does not hold arrives under the source's handle
	plan, err := target.PlanPromotion(tctx, pkg())
	require.NoError(t, err)
	require.Empty(t, plan.Refusal)
	require.Nil(t, plan.Target)

	first, err := target.Promote(tctx, pkg())
	require.NoError(t, err)
	require.Equal(t, handle, first.Project.Handle)
	require.Equal(t, types.ProjectStatusDraft, first.Project.Status)

	// until that draft is published the project cannot be promoted again
	plan, err = target.PlanPromotion(tctx, pkg())
	require.NoError(t, err)
	require.Contains(t, plan.Refusal, "no live version")
	_, err = target.Promote(tctx, pkg())
	require.Error(t, err)

	// once it is live, the package is its next draft version
	first.Project.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, ts, first.Project))

	plan, err = target.PlanPromotion(tctx, pkg())
	require.NoError(t, err)
	require.Empty(t, plan.Refusal)
	require.Equal(t, first.Project.ID, plan.Target.ID)

	second, err := target.Promote(tctx, pkg())
	require.NoError(t, err)
	require.Equal(t, first.Project.ID, second.Project.RootProjectID())
	require.Equal(t, types.ProjectStatusDraft, second.Project.Status)

	// and an open draft refuses the next promotion, naming why
	plan, err = target.PlanPromotion(tctx, pkg())
	require.NoError(t, err)
	require.Contains(t, plan.Refusal, "a draft revision already exists")

	all, _, err := store.SearchProjects(ctx, ts, types.ProjectFilter{})
	require.NoError(t, err)
	require.Len(t, all, 2, "one project, two versions")
}

func TestProjectPackage_PermitsTheConnectorsOfThisInstance(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, doc := seedPackageSource(t, s)

	target, ts := newPackageTargetService(t)
	owner, connector, _ := seedPackageTarget(t, ts, doc)

	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))
	pkg.Project.Config.ResourceManagement.Connections = []*types.ProjectPermittedConnection{
		{ID: "4242", Name: "Warehouse", Connector: connector.Handle},
		{ID: "4343", Name: "Nowhere", Connector: "not-installed-here"},
	}

	res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(owner.ID)), ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)

	permits := res.Project.Config.ResourceManagement.Connections
	require.Len(t, permits, 1, "a connector this instance does not have is not permitted")
	require.Equal(t, strconv.FormatUint(connector.ID, 10), permits[0].ID)
	require.Equal(t, "Warehouse", permits[0].Name)
}

func TestProjectPackage_KnowledgeArrivesWithItsTextAndFiles(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	files := &fakePackageAttachments{s: s}
	withPackageAttachments(t, files)

	fx, _ := seedPackageSource(t, s)
	src := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{}}
	exported, err := src.ExportPackage(ctx, fx.parent.ID)
	require.NoError(t, err)
	require.Len(t, exported.Files, 1)
	require.Equal(t, "refunds.md", exported.Files[0].Name)
	require.Empty(t, exported.Files[0].Hash, "a file has a hash once it is in a bundle")

	// Through a bundle, as one zip file
	path := filepath.Join(t.TempDir(), "promotion.zip")
	w, err := bundle.Create(path)
	require.NoError(t, err)
	part, err := src.WritePackage(ctx, w, "projects/source", exported)
	require.NoError(t, err)
	require.Equal(t, "projects/source/package.json", part.Path)
	require.Equal(t, 2, part.Counts["knowledgeSources"])
	require.Equal(t, 2, part.Counts["knowledgePassages"])
	require.NoError(t, w.Close(bundle.Manifest{Parts: []bundle.Part{part}}))

	r, err := bundle.Open(path)
	require.NoError(t, err)
	defer r.Close()
	require.NoError(t, r.Verify())
	require.Len(t, r.Manifest().Files, 1)
	require.EqualValues(t, len(packageFileText), r.Manifest().Files[0].Size)

	pkg, open, err := ReadPackage(r, r.Manifest().PartsOf(bundle.PartProject)[0])
	require.NoError(t, err)
	require.Equal(t, r.Manifest().Files[0].Hash, pkg.Files[0].Hash)

	sources := func(ts store.Storer, projectID uint64) (file, page *types.KnowledgeSource, passages types.KnowledgePassageSet) {
		kbs, _, err := store.SearchKnowledgeBases(ctx, ts, types.KnowledgeBaseFilter{ProjectID: projectID})
		require.NoError(t, err)
		var ids []uint64
		for _, kb := range kbs {
			ids = append(ids, kb.ID)
		}
		ss, _, err := store.SearchKnowledgeSources(ctx, ts, types.KnowledgeSourceFilter{KnowledgeBaseID: ids})
		require.NoError(t, err)
		require.Len(t, ss, 2)
		var srcIDs []uint64
		for _, src := range ss {
			srcIDs = append(srcIDs, src.ID)
			if src.Kind == types.KnowledgeSourceKindFile {
				file = src
			} else {
				page = src
			}
		}
		passages, _, err = store.SearchKnowledgePassages(ctx, ts, types.KnowledgePassageFilter{SourceID: srcIDs})
		require.NoError(t, err)
		return
	}

	t.Run("with its files", func(t *testing.T) {
		target, ts := newPackageTargetService(t)
		owner, _, _ := seedPackageTarget(t, ts, mustJSON(t, pkg))
		stored := &fakePackageAttachments{s: ts}
		withPackageAttachments(t, stored)

		res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(owner.ID)), ProjectPackageInstall{Package: pkg, Files: open})
		require.NoError(t, err)
		require.Empty(t, res.FilesNotCarried)

		file, page, passages := sources(ts, res.Project.ID)
		require.Len(t, passages, 2, "the indexed text arrives")
		require.Equal(t, "https://example.com/shipping", page.URL)
		require.NotZero(t, file.AttachmentID)
		require.NotEqual(t, pkg.Files[0].Ref, file.AttachmentID, "the file is this instance's own copy")
		require.Equal(t, packageFileText, stored.stored[file.AttachmentID])
	})

	t.Run("as a document alone", func(t *testing.T) {
		target, ts := newPackageTargetService(t)
		owner, _, _ := seedPackageTarget(t, ts, mustJSON(t, pkg))

		res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(owner.ID)), ProjectPackageInstall{Package: pkg})
		require.NoError(t, err)
		require.Equal(t, []string{"Refunds"}, res.FilesNotCarried)

		file, _, passages := sources(ts, res.Project.ID)
		require.Len(t, passages, 2, "the knowledge base still answers")
		require.Zero(t, file.AttachmentID, "and names no file of another instance")
	})

	t.Run("a file that is not what its hash says", func(t *testing.T) {
		target, ts := newPackageTargetService(t)
		owner, _, _ := seedPackageTarget(t, ts, mustJSON(t, pkg))
		withPackageAttachments(t, &fakePackageAttachments{s: ts})

		forged := func(string) (io.ReadCloser, error) { return nil, fmt.Errorf("does not match its hash") }
		_, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(owner.ID)), ProjectPackageInstall{Package: pkg, Files: forged})
		require.ErrorContains(t, err, `file "refunds.md": does not match its hash`)
	})
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	doc, err := json.Marshal(v)
	require.NoError(t, err)
	return doc
}

func TestProjectPackage_UserGroupsArriveEmptyWithTheirRoles(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, doc := seedPackageSource(t, s)

	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))
	require.NotContains(t, string(doc), "777001", "a group's place in the source's organisation stays there")

	var sent []*types.UserGroup
	require.NoError(t, json.Unmarshal(pkg.Resources["userGroups"], &sent))
	require.Len(t, sent, 1)

	target, ts := newPackageTargetService(t)
	owner, _, _ := seedPackageTarget(t, ts, doc)
	tctx := a.SetIdentityToContext(ctx, a.Authenticated(owner.ID))

	// the handle is taken here, by a group of no project
	require.NoError(t, store.CreateUserGroup(ctx, ts, &types.UserGroup{ID: nextID(), Handle: sent[0].Handle, CreatedAt: *now()}))

	groupsOf := func(p *types.Project) types.UserGroupSet {
		gg, _, err := store.SearchUserGroups(ctx, ts, types.UserGroupFilter{ProjectID: p.RootProjectID()})
		require.NoError(t, err)
		return gg
	}
	grants := func(p *types.Project) (out []string) {
		roles, _, err := store.SearchRoles(ctx, ts, types.RoleFilter{ProjectID: p.ID})
		require.NoError(t, err)
		for _, r := range roles {
			mm, _, err := store.SearchRoleMembers(ctx, ts, types.RoleMemberFilter{RoleID: r.ID})
			require.NoError(t, err)
			for _, m := range mm {
				out = append(out, m.Resource)
			}
		}
		return
	}

	res, err := target.InstallPackage(tctx, ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)

	gg := groupsOf(res.Project)
	require.Len(t, gg, 1)
	require.Equal(t, sent[0].Handle+"-2", gg[0].Handle, "a handle in use here gets the next free one")
	require.Equal(t, "Package staff", gg[0].Meta.Short)
	require.NotEqual(t, sent[0].ID, gg[0].ID)
	require.Equal(t, []string{userGroupResource(gg[0].ID)}, grants(res.Project), "the group gives the role; the person who held it stays behind")

	uu, _, err := store.SearchUsers(ctx, ts, types.UserFilter{UserGroupID: gg[0].ID, AllKinds: true})
	require.NoError(t, err)
	require.Empty(t, uu, "the group arrives empty")

	// The next version of that project finds the group it has
	res.Project.Status = types.ProjectStatusActive
	require.NoError(t, store.UpdateProject(ctx, ts, res.Project))
	next, err := target.InstallPackage(tctx, ProjectPackageInstall{Package: pkg, ProjectID: res.Project.ID})
	require.NoError(t, err)
	require.Len(t, groupsOf(next.Project), 1)
	require.Equal(t, []string{userGroupResource(gg[0].ID)}, grants(next.Project))
}

func TestProjectPackage_TranslationsFollowWhatTheyTranslate(t *testing.T) {
	svc, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, doc := seedPackageSource(t, s)

	ordersOf := func(st store.Storer, p *types.Project) []string {
		m, err := store.LookupComposeModuleByNamespaceIDHandle(ctx, st, p.Config.NamespaceID, "orders")
		require.NoError(t, err)
		tt, _, err := store.SearchResourceTranslations(ctx, st, types.ResourceTranslationFilter{
			Resource: fmt.Sprintf("%s/%d/%d", composeTypes.ModuleResourceType, m.NamespaceID, m.ID),
		})
		require.NoError(t, err)
		out := make([]string, 0, len(tt))
		for _, tr := range tt {
			out = append(out, tr.Lang.String()+" "+tr.K+" "+tr.Message)
		}
		return out
	}
	want := []string{"sl name Naročila"}

	// As a project on another instance
	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))
	target, ts := newPackageTargetService(t)
	owner, _, _ := seedPackageTarget(t, ts, doc)
	res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(owner.ID)), ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)
	require.Equal(t, want, ordersOf(ts, res.Project))

	// As the next version on the instance it is on
	draft, err := svc.CreateRevision(ctx, fx.parent.ID)
	require.NoError(t, err)
	require.Equal(t, want, ordersOf(s, draft))
	require.Equal(t, want, ordersOf(s, fx.parent), "the version copied from keeps its own")
}

// fakePagePackageAttachments keeps page files in memory, by attachment
type fakePagePackageAttachments struct {
	s     store.Storer
	files map[uint64][]byte
}

func (f *fakePagePackageAttachments) OpenOriginal(att *composeTypes.Attachment) (io.ReadSeekCloser, error) {
	data, ok := f.files[att.ID]
	if !ok {
		return nil, nil
	}
	return readSeekNopCloser{bytes.NewReader(data)}, nil
}

func (f *fakePagePackageAttachments) CreatePageAttachment(ctx context.Context, namespaceID uint64, name string, size int64, fh io.ReadSeeker, pageID uint64) (*composeTypes.Attachment, error) {
	data, err := io.ReadAll(fh)
	if err != nil {
		return nil, err
	}
	att := &composeTypes.Attachment{ID: nextID(), NamespaceID: namespaceID, Kind: composeTypes.PageAttachment, Name: name, CreatedAt: *now()}
	att.Meta.Original.Size = size
	if f.files == nil {
		f.files = map[uint64][]byte{}
	}
	f.files[att.ID] = data
	return att, store.CreateComposeAttachment(ctx, f.s, att)
}

func TestProjectPackage_PageFilesArriveInABundle(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, _ := seedPackageSource(t, s)

	here := &fakePagePackageAttachments{s: s}
	att, err := here.CreatePageAttachment(ctx, fx.parent.Config.NamespaceID, "price-list.pdf", 9, bytes.NewReader([]byte("%PDF-list")), 0)
	require.NoError(t, err)
	page := &composeTypes.Page{
		ID: nextID(), NamespaceID: fx.parent.Config.NamespaceID, ProjectID: fx.parent.ID, Handle: "downloads", Title: "Downloads", CreatedAt: *now(),
		Blocks: composeTypes.PageBlocks{{BlockID: 1, Kind: "File", Options: map[string]any{"attachments": []any{strconv.FormatUint(att.ID, 10)}}}},
	}
	require.NoError(t, store.CreateComposePage(ctx, s, page))

	projectPackagePageAttachments = here
	t.Cleanup(func() { projectPackagePageAttachments = nil })

	src := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{}}
	exported, err := src.ExportPackage(ctx, fx.parent.ID)
	require.NoError(t, err)

	dir := filepath.Join(t.TempDir(), "bundle")
	w, err := bundle.Create(dir)
	require.NoError(t, err)
	part, err := src.WritePackage(ctx, w, "projects/p", exported)
	require.NoError(t, err)
	require.NoError(t, w.Close(bundle.Manifest{Parts: []bundle.Part{part}}))

	r, err := bundle.Open(dir)
	require.NoError(t, err)
	defer r.Close()
	pkg, files, err := ReadPackage(r, r.Manifest().Parts[0])
	require.NoError(t, err)

	shown := func(st store.Storer, p *types.Project) []uint64 {
		pp, _, err := store.SearchComposePages(ctx, st, composeTypes.PageFilter{NamespaceID: p.Config.NamespaceID, Handle: "downloads"})
		require.NoError(t, err)
		require.Len(t, pp, 1)
		return pageBlockFiles(&pp[0].Blocks[0])
	}

	// With the bundle's files the page shows its own copy
	target, ts := newPackageTargetService(t)
	target.services.nsSvc = pageCopyingSourceCloner{sourceCopyingCloner{fakeProjectNamespaceCloner{s: ts}}}
	doc := mustJSON(t, pkg)
	owner, _, _ := seedPackageTarget(t, ts, doc)
	tctx := a.SetIdentityToContext(ctx, a.Authenticated(owner.ID))
	there := &fakePagePackageAttachments{s: ts}
	projectPackagePageAttachments = there

	res, err := target.InstallPackage(tctx, ProjectPackageInstall{Package: pkg, Files: files})
	require.NoError(t, err)
	require.Empty(t, res.PageFilesNotCarried)
	ids := shown(ts, res.Project)
	require.Len(t, ids, 1)
	require.NotEqual(t, att.ID, ids[0])
	require.Equal(t, []byte("%PDF-list"), there.files[ids[0]])

	// Without them the block is emptied and the page is named
	target2, ts2 := newPackageTargetService(t)
	target2.services.nsSvc = pageCopyingSourceCloner{sourceCopyingCloner{fakeProjectNamespaceCloner{s: ts2}}}
	owner2, _, _ := seedPackageTarget(t, ts2, doc)
	res, err = target2.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(owner2.ID)), ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)
	require.Equal(t, []string{`page "Downloads", file "price-list.pdf"`}, res.PageFilesNotCarried)
	require.Empty(t, shown(ts2, res.Project))
}

// pageCopyingSourceCloner also copies the namespace's pages
type pageCopyingSourceCloner struct{ sourceCopyingCloner }

func (c pageCopyingSourceCloner) CloneFromSourceWithIDs(ctx context.Context, src store.Storer, sourceNsID uint64, dup *composeTypes.Namespace) (*composeTypes.Namespace, composeTypes.NamespaceCloneIDs, error) {
	ns, ids, err := c.sourceCopyingCloner.CloneFromSourceWithIDs(ctx, src, sourceNsID, dup)
	if err != nil {
		return nil, nil, err
	}
	pp, _, err := store.SearchComposePages(ctx, src, composeTypes.PageFilter{NamespaceID: sourceNsID})
	if err != nil {
		return nil, nil, err
	}
	ids[composeTypes.PageResourceType] = map[uint64]uint64{}
	for _, p := range pp {
		cp := *p
		cp.ID, cp.NamespaceID = nextID(), ns.ID
		if err = store.CreateComposePage(ctx, c.s, &cp); err != nil {
			return nil, nil, err
		}
		ids[composeTypes.PageResourceType][p.ID] = cp.ID
	}
	return ns, ids, nil
}

// A package leaves the credentials its workflows' and TAQs' steps hold
// behind; installed as the next version of a project it gets back the ones
// that version's predecessor holds, and as a project of its own it has none
func TestProjectPackage_LeavesStepCredentials(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, _ := seedPackageSource(t, s)

	bearer := func(v string) []*automationTypes.Expr {
		return []*automationTypes.Expr{
			{Target: "url", Type: "String", Value: "https://example.com/hook"},
			{Target: "headerAuthBearer", Type: "String", Value: v},
		}
	}
	require.NoError(t, store.CreateAutomationWorkflow(ctx, s, &automationTypes.Workflow{
		ID: nextID(), ProjectID: fx.parent.ID, Handle: "posts-out", Meta: &automationTypes.WorkflowMeta{Name: "Posts out"}, CreatedAt: *now(),
		Steps: automationTypes.WorkflowStepSet{{ID: 7, Kind: automationTypes.WorkflowStepKindFunction, Ref: "httpRequestSend", Arguments: bearer("package-wf-bearer")}},
	}))
	require.NoError(t, store.CreateAutomationNgAutomation(ctx, s, &automationTypes.NgAutomation{
		ID: nextID(), ProjectID: fx.parent.ID, Handle: "posts-out-taq", Meta: &automationTypes.NgAutomationMeta{Short: "Posts out"}, CreatedAt: *now(),
		Steps: automationTypes.NgAutomationStepSet{{ID: 8, Handle: "post", Kind: "function", Ref: "httpRequestSend", Arguments: bearer("package-taq-bearer")}},
	}))

	svc := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{}}
	exported, err := svc.ExportPackage(ctx, fx.parent.ID)
	require.NoError(t, err)
	doc, err := json.Marshal(exported)
	require.NoError(t, err)
	require.Contains(t, string(doc), "posts-out")
	require.NotContains(t, string(doc), "package-wf-bearer", "a workflow's credential stays")
	require.NotContains(t, string(doc), "package-taq-bearer", "a TAQ's credential stays")

	stepArg := func(args []*automationTypes.Expr) any {
		for _, a := range args {
			if a.ArgKey() == "headerAuthBearer" {
				return a.Value
			}
		}
		return "missing"
	}
	installed := func(ts store.Storer, projectID uint64) (wf, taq any) {
		ww, _, err := store.SearchAutomationWorkflows(ctx, ts, automationTypes.WorkflowFilter{ProjectID: projectID, Disabled: filter.StateInclusive, SubWorkflow: filter.StateInclusive})
		require.NoError(t, err)
		for _, w := range ww {
			if w.Handle == "posts-out" {
				wf = stepArg(w.Steps[0].Arguments)
			}
		}
		aa, _, err := store.SearchAutomationNgAutomations(ctx, ts, automationTypes.NgAutomationFilter{ProjectID: projectID, Disabled: filter.StateInclusive})
		require.NoError(t, err)
		for _, a := range aa {
			if a.Handle == "posts-out-taq" {
				taq = stepArg(a.Steps[0].Arguments)
			}
		}
		return
	}

	t.Run("the next version gets back the ones its project holds", func(t *testing.T) {
		target, ts := newPackageTargetService(t)
		seedPackageTarget(t, ts, doc)
		live := seedRevisionProject(t, ts, "live-with-credentials")
		require.NoError(t, store.CreateAutomationWorkflow(ctx, ts, &automationTypes.Workflow{
			ID: nextID(), ProjectID: live.ID, Handle: "posts-out", Meta: &automationTypes.WorkflowMeta{Name: "Posts out"}, CreatedAt: *now(),
			Steps: automationTypes.WorkflowStepSet{{ID: 7, Kind: automationTypes.WorkflowStepKindFunction, Ref: "httpRequestSend", Arguments: bearer("wf-here")}},
		}))
		require.NoError(t, store.CreateAutomationNgAutomation(ctx, ts, &automationTypes.NgAutomation{
			ID: nextID(), ProjectID: live.ID, Handle: "posts-out-taq", Meta: &automationTypes.NgAutomationMeta{Short: "Posts out"}, CreatedAt: *now(),
			Steps: automationTypes.NgAutomationStepSet{{ID: 8, Handle: "post", Kind: "function", Ref: "httpRequestSend", Arguments: bearer("taq-here")}},
		}))

		pkg := &ProjectPackage{}
		require.NoError(t, json.Unmarshal(doc, pkg))
		res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), ProjectPackageInstall{Package: pkg, ProjectID: live.ID})
		require.NoError(t, err)
		wf, taq := installed(ts, res.Project.ID)
		require.Equal(t, "wf-here", wf)
		require.Equal(t, "taq-here", taq)
	})

	t.Run("a project of its own has none", func(t *testing.T) {
		target, ts := newPackageTargetService(t)
		seedPackageTarget(t, ts, doc)
		pkg := &ProjectPackage{}
		require.NoError(t, json.Unmarshal(doc, pkg))
		res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), ProjectPackageInstall{Package: pkg})
		require.NoError(t, err)
		wf, taq := installed(ts, res.Project.ID)
		require.Nil(t, wf)
		require.Nil(t, taq)
	})
}

// A connection travels without the sign-in it was enabled with: the package
// holds no credential link, data connection, discovered resources or active
// status, and an install takes none of them from a package that does, on
// this instance or on another
func TestProjectPackage_ConnectionArrivesAsADraftWithoutItsSignIn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, doc := seedPackageSource(t, s)

	const enabledLabel = "human/configured-connection-id"

	exported := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, exported))
	var carried []*types.ConfiguredConnection
	require.NoError(t, json.Unmarshal(exported.Resources["connections"], &carried))
	require.Len(t, carried, 1)
	require.Equal(t, "draft", carried[0].Status)
	require.Zero(t, carried[0].Config.CredentialID)
	require.Zero(t, carried[0].Config.DalConnectionID)
	require.Empty(t, carried[0].Config.Discovery)
	require.Equal(t, "Warehouse", carried[0].Name)
	require.Equal(t, []ProjectPackageConnection{{Name: "Warehouse", Credentials: []string{"token"}}}, exported.Requires.Connections)
	require.NotContains(t, string(doc), strconv.FormatUint(fx.conn.Config.CredentialID, 10))
	require.NotContains(t, string(doc), strconv.FormatUint(fx.conn.Config.DalConnectionID, 10))
	require.NotContains(t, string(doc), "source-sheet")

	// A package written before, or by hand, holding all of them
	handWritten := func() *ProjectPackage {
		pkg := &ProjectPackage{}
		require.NoError(t, json.Unmarshal(doc, pkg))
		var set []*types.ConfiguredConnection
		require.NoError(t, json.Unmarshal(pkg.Resources["connections"], &set))
		for _, c := range set {
			c.Status = "active"
			c.Config.CredentialID = fx.conn.Config.CredentialID
			c.Config.DalConnectionID = fx.conn.Config.DalConnectionID
			c.Config.Discovery = fx.conn.Config.Discovery
			if c.Labels == nil {
				c.Labels = map[string]labelTypes.LabelValue{}
			}
			c.Labels[enabledLabel] = labelTypes.LabelValue{Val: strconv.FormatUint(fx.conn.ID, 10)}
		}
		raw, err := json.Marshal(set)
		require.NoError(t, err)
		pkg.Resources["connections"] = raw
		return pkg
	}

	draftWithoutSignIn := func(t *testing.T, ts store.Storer, projectID uint64) {
		conns, _, err := store.SearchConfiguredConnections(ctx, ts, types.ConfiguredConnectionFilter{ProjectID: projectID})
		require.NoError(t, err)
		require.Len(t, conns, 1)
		require.NoError(t, label.Load(ctx, ts, toLabeledConfiguredConnections(conns)...))
		c := conns[0]
		require.NotEqual(t, fx.conn.ID, c.ID)
		require.Equal(t, "draft", c.Status, "a draft is what can be edited, signed in and enabled")
		require.Zero(t, c.Config.CredentialID, "the source's sign-in stays there")
		require.Zero(t, c.Config.DalConnectionID)
		require.Empty(t, c.Config.Discovery)
		require.NotContains(t, c.Labels, enabledLabel)
		require.Equal(t, "", c.Config.Params[0].Value)
	}

	t.Run("on another instance", func(t *testing.T) {
		target, ts := newPackageTargetService(t)
		seedPackageTarget(t, ts, doc)
		res, err := target.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), ProjectPackageInstall{Package: handWritten(), Name: "Elsewhere"})
		require.NoError(t, err)
		draftWithoutSignIn(t, ts, res.Project.ID)
	})

	t.Run("on this instance", func(t *testing.T) {
		require.NoError(t, store.CreateConnection(ctx, s, &types.Connection{ID: nextID(), Handle: "warehouse-api", Status: "active", CreatedAt: *now()}))
		same := &project{store: s, ac: permissiveProjectAccess{}, services: &projectServices{nsSvc: sourceCopyingCloner{fakeProjectNamespaceCloner{s: s}}}}
		res, err := same.InstallPackage(a.SetIdentityToContext(ctx, a.Authenticated(nextID())), ProjectPackageInstall{Package: handWritten(), Name: "Copy here"})
		require.NoError(t, err)
		draftWithoutSignIn(t, s, res.Project.ID)
	})
}

func TestProjectPackage_NextVersionKeepsTheLiveSignIn(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	fx, doc := seedPackageSource(t, s)
	tctx := a.SetIdentityToContext(ctx, a.Authenticated(nextID()))

	const enabledLabel = "human/configured-connection-id"

	// The package as exported, with a setting beside its blanked credential;
	// claimed, it also holds the source's sign-in as a package written before,
	// or by hand, would
	pkgOf := func(claimed bool) *ProjectPackage {
		pkg := &ProjectPackage{}
		require.NoError(t, json.Unmarshal(doc, pkg))
		var set []*types.ConfiguredConnection
		require.NoError(t, json.Unmarshal(pkg.Resources["connections"], &set))
		require.Len(t, set, 1)
		set[0].Config.Params = []types.ConfiguredConnectionParam{{Name: "token"}, {Name: "region", Value: "eu-package"}}
		if claimed {
			set[0].Status = "active"
			set[0].Config.CredentialID = fx.conn.Config.CredentialID
			set[0].Config.DalConnectionID = fx.conn.Config.DalConnectionID
			set[0].Config.Discovery = fx.conn.Config.Discovery
			if set[0].Labels == nil {
				set[0].Labels = map[string]labelTypes.LabelValue{}
			}
			set[0].Labels[enabledLabel] = labelTypes.LabelValue{Val: strconv.FormatUint(fx.conn.ID, 10)}
		}
		raw, err := json.Marshal(set)
		require.NoError(t, err)
		pkg.Resources["connections"] = raw
		return pkg
	}

	connectionsOf := func(t *testing.T, ts store.Storer, projectID uint64) types.ConfiguredConnectionSet {
		cc, _, err := store.SearchConfiguredConnections(ctx, ts, types.ConfiguredConnectionFilter{ProjectID: projectID})
		require.NoError(t, err)
		require.NoError(t, label.Load(ctx, ts, toLabeledConfiguredConnections(cc)...))
		return cc
	}

	type liveTarget struct {
		svc       *project
		s         store.Storer
		live      *types.Project
		conn      *types.ConfiguredConnection
		connector *types.Connection
	}

	// A target where the package's project is live, its connection signed in
	// and enabled there; change shapes that connection before it is saved
	newLive := func(t *testing.T, change func(ts store.Storer, lt *liveTarget)) *liveTarget {
		target, ts := newPackageTargetService(t)
		_, connector, _ := seedPackageTarget(t, ts, doc)

		first, err := target.Promote(tctx, ProjectPackageInstall{Package: pkgOf(true)})
		require.NoError(t, err)
		live := first.Project
		live.Status = types.ProjectStatusActive
		require.NoError(t, store.UpdateProject(ctx, ts, live))

		cc := connectionsOf(t, ts, live.ID)
		require.Len(t, cc, 1)
		c := cc[0]
		require.Equal(t, "draft", c.Status, "a project of its own arrives without a sign-in")
		require.Zero(t, c.Config.CredentialID)

		c.Status = "active"
		c.Config.AuthMethod = "service-account"
		c.Config.CredentialID = nextID()
		c.Config.DalConnectionID = nextID()
		c.Config.NamespaceID = live.Config.NamespaceID
		c.Config.Discovery = map[string]json.RawMessage{"spreadsheets": json.RawMessage(`[{"id":"live-sheet"}]`)}
		c.Config.Params = []types.ConfiguredConnectionParam{{Name: "token", Value: "live-token"}, {Name: "region", Value: "eu-live"}}
		if c.Labels == nil {
			c.Labels = map[string]labelTypes.LabelValue{}
		}
		c.Labels[enabledLabel] = labelTypes.LabelValue{Val: strconv.FormatUint(c.ID, 10)}

		lt := &liveTarget{svc: target, s: ts, live: live, conn: c, connector: connector}
		if change != nil {
			change(ts, lt)
		}
		require.NoError(t, store.UpdateConfiguredConnection(ctx, ts, c))
		require.NoError(t, label.Update(ctx, ts, c))
		return lt
	}

	// The live version's connection is as it was before the install
	liveUntouched := func(t *testing.T, lt *liveTarget) {
		cc := connectionsOf(t, lt.s, lt.live.ID)
		for _, c := range cc {
			if c.ID != lt.conn.ID {
				continue
			}
			require.Equal(t, lt.conn.Status, c.Status)
			require.Equal(t, lt.conn.Name, c.Name)
			require.Equal(t, lt.conn.Config, c.Config)
			require.Equal(t, lt.conn.Labels[enabledLabel], c.Labels[enabledLabel])
			return
		}
		t.Fatal("the live version's connection is gone")
	}

	keptSignIn := func(t *testing.T, lt *liveTarget, res *ProjectPackageResult) {
		cc := connectionsOf(t, lt.s, res.Project.ID)
		require.Len(t, cc, 1)
		c := cc[0]
		require.NotEqual(t, lt.conn.ID, c.ID, "the new version has a connection of its own")
		require.Equal(t, "active", c.Status)
		require.Equal(t, lt.conn.Config.CredentialID, c.Config.CredentialID)
		require.Equal(t, lt.conn.Config.DalConnectionID, c.Config.DalConnectionID)
		require.Equal(t, lt.conn.Config.Discovery, c.Config.Discovery)
		require.NotZero(t, res.Project.Config.NamespaceID)
		require.Equal(t, res.Project.Config.NamespaceID, c.Config.NamespaceID, "its data model is the new version's namespace")
		require.Equal(t, lt.conn.Config.AuthMethod, c.Config.AuthMethod, "the sign-in method goes with the sign-in")
		require.Equal(t, lt.conn.Labels[enabledLabel], c.Labels[enabledLabel])
		require.Equal(t, []types.ConfiguredConnectionParam{{Name: "token", Value: "live-token"}, {Name: "region", Value: "eu-live"}}, c.Config.Params,
			"the live connection's settings stay, the package's are left out")
		require.Empty(t, res.Needs.Connections, "nothing is left to sign in")
		liveUntouched(t, lt)
	}

	draftWithoutSignIn := func(t *testing.T, lt *liveTarget, res *ProjectPackageResult) {
		cc := connectionsOf(t, lt.s, res.Project.ID)
		require.Len(t, cc, 1)
		c := cc[0]
		require.Equal(t, "draft", c.Status)
		require.Zero(t, c.Config.CredentialID)
		require.Zero(t, c.Config.DalConnectionID)
		require.Empty(t, c.Config.Discovery)
		require.Empty(t, c.Config.AuthMethod)
		require.NotContains(t, c.Labels, enabledLabel)
		require.Equal(t, "", c.Config.Params[0].Value)
		require.Equal(t, []ProjectPackageConnection{{Name: "Warehouse", Credentials: []string{"token"}}}, res.Needs.Connections)
		liveUntouched(t, lt)
	}

	t.Run("a promotion takes over the live sign-in", func(t *testing.T) {
		lt := newLive(t, nil)

		plan, err := lt.svc.PlanPromotion(tctx, ProjectPackageInstall{Package: pkgOf(true)})
		require.NoError(t, err)
		require.Equal(t, lt.live.ID, plan.Target.ID)
		require.Empty(t, plan.Check.Requires.Connections, "the plan names no sign-in to make")

		res, err := lt.svc.Promote(tctx, ProjectPackageInstall{Package: pkgOf(true)})
		require.NoError(t, err)
		require.Equal(t, lt.live.ID, res.Project.ParentRevisionID)
		keptSignIn(t, lt, res)
	})

	t.Run("a package installed as the next version takes over the live sign-in", func(t *testing.T) {
		lt := newLive(t, nil)

		check, err := lt.svc.CheckPackage(tctx, ProjectPackageInstall{Package: pkgOf(false), ProjectID: lt.live.ID})
		require.NoError(t, err)
		require.Empty(t, check.Requires.Connections)
		check, err = lt.svc.CheckPackage(tctx, ProjectPackageInstall{Package: pkgOf(false)})
		require.NoError(t, err)
		require.Len(t, check.Requires.Connections, 1, "a project of its own signs in")

		res, err := lt.svc.InstallPackage(tctx, ProjectPackageInstall{Package: pkgOf(false), ProjectID: lt.live.ID})
		require.NoError(t, err)
		keptSignIn(t, lt, res)
	})

	t.Run("the name is matched without case or surrounding spaces", func(t *testing.T) {
		lt := newLive(t, func(_ store.Storer, lt *liveTarget) { lt.conn.Name = " warehouse " })
		res, err := lt.svc.InstallPackage(tctx, ProjectPackageInstall{Package: pkgOf(true), ProjectID: lt.live.ID})
		require.NoError(t, err)
		keptSignIn(t, lt, res)
	})

	t.Run("a connector that names its credentials", func(t *testing.T) {
		lt := newLive(t, func(ts store.Storer, lt *liveTarget) {
			lt.connector.Service.Params = []types.ConnectionPlaceholder{{Name: "token", Type: "password"}, {Name: "region", Type: "string"}}
			require.NoError(t, store.UpdateConnection(ctx, ts, lt.connector))
		})
		res, err := lt.svc.InstallPackage(tctx, ProjectPackageInstall{Package: pkgOf(true), ProjectID: lt.live.ID})
		require.NoError(t, err)
		keptSignIn(t, lt, res)
	})

	t.Run("another name arrives as a draft", func(t *testing.T) {
		lt := newLive(t, func(_ store.Storer, lt *liveTarget) { lt.conn.Name = "Warehouse (old)" })
		res, err := lt.svc.InstallPackage(tctx, ProjectPackageInstall{Package: pkgOf(true), ProjectID: lt.live.ID})
		require.NoError(t, err)
		draftWithoutSignIn(t, lt, res)
	})

	t.Run("the same name of another connector arrives as a draft", func(t *testing.T) {
		lt := newLive(t, func(ts store.Storer, lt *liveTarget) {
			other := &types.Connection{ID: nextID(), Handle: "other-api", Status: "active", CreatedAt: *now()}
			require.NoError(t, store.CreateConnection(ctx, ts, other))
			lt.conn.ConnectionID = other.ID
		})
		res, err := lt.svc.Promote(tctx, ProjectPackageInstall{Package: pkgOf(true)})
		require.NoError(t, err)
		draftWithoutSignIn(t, lt, res)
	})

	t.Run("a live connection not enabled gives nothing", func(t *testing.T) {
		lt := newLive(t, func(_ store.Storer, lt *liveTarget) { lt.conn.Status = "draft" })
		res, err := lt.svc.InstallPackage(tctx, ProjectPackageInstall{Package: pkgOf(true), ProjectID: lt.live.ID})
		require.NoError(t, err)
		draftWithoutSignIn(t, lt, res)
	})

	t.Run("two live connections of that name give nothing", func(t *testing.T) {
		lt := newLive(t, func(ts store.Storer, lt *liveTarget) {
			twin := lt.conn.Clone()
			twin.ID = nextID()
			twin.Config.CredentialID = nextID()
			require.NoError(t, store.CreateConfiguredConnection(ctx, ts, twin))
		})
		res, err := lt.svc.InstallPackage(tctx, ProjectPackageInstall{Package: pkgOf(true), ProjectID: lt.live.ID})
		require.NoError(t, err)
		draftWithoutSignIn(t, lt, res)
	})

	t.Run("a project of its own arrives without a sign-in", func(t *testing.T) {
		lt := newLive(t, nil)
		res, err := lt.svc.InstallPackage(tctx, ProjectPackageInstall{Package: pkgOf(true), Name: "Beside it"})
		require.NoError(t, err)
		require.Zero(t, res.Project.ParentRevisionID)
		draftWithoutSignIn(t, lt, res)
	})
}

func TestProjectPackage_ProviderWithoutAHandleIsFoundByNameAndAskedAbout(t *testing.T) {
	_, s := newTestProjectRevisionService(t)
	ctx := context.Background()
	_, doc := seedPackageSource(t, s)

	target, ts := newPackageTargetService(t)
	seedPackageTarget(t, ts, doc)
	pkg := &ProjectPackage{}
	require.NoError(t, json.Unmarshal(doc, pkg))
	pkg.Requires.LLMProviders[0].Handle = ""
	ref := pkg.Requires.LLMProviders[0].Ref

	here := &types.LlmProvider{ID: nextID(), Handle: "house-model", Provider: "anthropic", Status: "active", CreatedAt: *now()}
	here.Meta.Short = " package MODEL"
	require.NoError(t, store.CreateLlmProvider(ctx, ts, here))

	check, err := target.CheckPackage(ctx, ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)
	require.Equal(t, here.ID, check.Requires.LLMProviders[0].MatchedID, "the one provider of that name is found")
	require.Zero(t, check.Requires.LLMProviders[0].ResolvedID, "and not used without an answer")

	installer := a.SetIdentityToContext(ctx, a.Authenticated(nextID()))
	_, err = target.InstallPackage(installer, ProjectPackageInstall{Package: pkg})
	require.Error(t, err)
	require.Contains(t, err.Error(), `found here by name alone, to be confirmed or given a stand-in: "Package model" (llmProvider:`+strconv.FormatUint(ref, 10)+`)`)

	_, err = target.InstallPackage(installer, ProjectPackageInstall{Package: pkg, ProvidersByName: map[uint64]bool{ref: false}})
	require.Error(t, err)
	require.Contains(t, err.Error(), `to be chosen: "Package model"`, "a provider left is one to choose")

	res, err := target.InstallPackage(installer, ProjectPackageInstall{Package: pkg, ProvidersByName: map[uint64]bool{ref: true}})
	require.NoError(t, err)
	agents, _, err := store.SearchAgents(ctx, ts, types.AgentFilter{ProjectID: res.Project.ID})
	require.NoError(t, err)
	require.Equal(t, here.ID, agents[0].Execution.Model.LLMProviderID)

	// a name two providers share finds neither
	twin := &types.LlmProvider{ID: nextID(), Handle: "house-model-2", Provider: "anthropic", Status: "active", CreatedAt: *now()}
	twin.Meta.Short = "Package model"
	require.NoError(t, store.CreateLlmProvider(ctx, ts, twin))
	check, err = target.CheckPackage(ctx, ProjectPackageInstall{Package: pkg})
	require.NoError(t, err)
	require.Zero(t, check.Requires.LLMProviders[0].MatchedID)
}

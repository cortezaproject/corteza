package service

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeTypes "github.com/crusttech/human/server/compose/types"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/store/adapters/rdbms/drivers/sqlite"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// A project package is one version of a project as a document: its build, its
// governance registers and its configuration, with nothing that belongs to
// the instance it was exported from. Installing one makes a draft -- a
// project of its own, or the next version of an existing one -- by loading
// the document into a store of its own and copying from there the way a
// revision is branched.
//
// What a package leaves behind: members, end users, requests, approvals and
// records; every credential and key; and the users, LLM providers and auth
// clients it refers to, which it names so the installing instance can supply
// its own.

const (
	ProjectPackageFormat  = "human-project-package"
	ProjectPackageVersion = 1
)

type (
	ProjectPackage struct {
		Format      string    `json:"format"`
		Version     int       `json:"version"`
		Name        string    `json:"name"`
		Description string    `json:"description,omitempty"`
		ExportedAt  time.Time `json:"exportedAt"`

		Source   ProjectPackageSource   `json:"source"`
		Requires ProjectPackageRequires `json:"requires"`

		Project   *types.Project          `json:"project"`
		Namespace *composeTypes.Namespace `json:"namespace"`

		// The text people are asked to accept, as it last stood
		PrivacyNotice *ProjectPackageNotice `json:"privacyNotice,omitempty"`

		// The project's resources by kind, in the order packageKinds lists
		Resources map[string]json.RawMessage `json:"resources"`

		// The files those resources read
		Files []ProjectPackageFile `json:"files,omitempty"`
	}

	ProjectPackageNotice struct {
		Title     string   `json:"title"`
		Body      string   `json:"body"`
		Checklist []string `json:"checklist,omitempty"`
	}

	ProjectPackageSource struct {
		Handle   string `json:"handle"`
		Revision int    `json:"revision"`
	}

	// ProjectPackageRequires names what the package refers to and does not
	// carry
	ProjectPackageRequires struct {
		Users        []ProjectPackageUser       `json:"users,omitempty"`
		LLMProviders []ProjectPackageProvider   `json:"llmProviders,omitempty"`
		Connectors   []ProjectPackageConnector  `json:"connectors,omitempty"`
		Connections  []ProjectPackageConnection `json:"connections,omitempty"`
		AuthClients  []string                   `json:"authClients,omitempty"`
		// What the roles' rules name outside the project
		Platform []ProjectPackagePlatformRef `json:"platform,omitempty"`
	}

	ProjectPackageUser struct {
		Ref    uint64 `json:"ref,string"`
		Email  string `json:"email,omitempty"`
		Handle string `json:"handle,omitempty"`
		Name   string `json:"name,omitempty"`
	}

	ProjectPackageProvider struct {
		Ref      uint64 `json:"ref,string"`
		Handle   string `json:"handle,omitempty"`
		Name     string `json:"name,omitempty"`
		Provider string `json:"provider,omitempty"`
	}

	// ProjectPackageConnector is a connector the package's connections are
	// configured from
	ProjectPackageConnector struct {
		Ref    uint64 `json:"ref,string"`
		Handle string `json:"handle"`
		Name   string `json:"name,omitempty"`
	}

	// ProjectPackageConnection is a connection the package installs without
	// its credentials
	ProjectPackageConnection struct {
		Name        string   `json:"name"`
		Credentials []string `json:"credentials,omitempty"`
	}

	ProjectPackageInstall struct {
		Package *ProjectPackage

		// The project the package becomes the next version of; zero installs
		// a project of its own
		ProjectID uint64

		// Name of a project of its own; the package's when empty
		Name string

		// Handle of a project of its own; minted from the name when empty
		Handle string

		// The package's LLM providers, by ref, as providers of this instance
		LLMProviders map[uint64]uint64

		// ProvidersByName answers, by ref, for a provider without a handle
		// found here by its name alone: true uses it, false leaves it to be
		// chosen. One without an answer refuses the install.
		ProvidersByName map[uint64]bool

		// Who owns a project of its own and stands in for the users this
		// instance does not have; whoever installs when zero
		Owner uint64

		// Opens a file of the bundle the package came in; nil when it came
		// as a document alone
		Files PackageFileOpener
	}

	// ProjectPackageCheck is what installing a package here would need and do
	ProjectPackageCheck struct {
		Name     string               `json:"name"`
		Source   ProjectPackageSource `json:"source"`
		Counts   map[string]int       `json:"counts"`
		Requires ProjectPackageNeeds  `json:"requires"`
	}

	ProjectPackageNeeds struct {
		// Providers with the provider of this instance each resolves to; zero
		// when it has to be chosen
		LLMProviders []ProjectPackageProviderNeed `json:"llmProviders"`
		// Connectors with the connector of this instance of the same handle;
		// zero when it is not installed here
		Connectors []ProjectPackageConnectorNeed `json:"connectors"`
		// Users with no account here by that email; the installer stands in
		Users       []ProjectPackageUser       `json:"users"`
		Connections []ProjectPackageConnection `json:"connections"`
		AuthClients []string                   `json:"authClients"`
	}

	ProjectPackageProviderNeed struct {
		ProjectPackageProvider
		ResolvedID uint64 `json:"resolvedID,string"`

		// MatchedID is the provider without a handle found here by its name
		// alone, which the install uses only when told to
		MatchedID uint64 `json:"matchedID,string,omitempty"`
	}

	ProjectPackageConnectorNeed struct {
		ProjectPackageConnector
		ResolvedID uint64 `json:"resolvedID,string"`
	}

	ProjectPackageResult struct {
		Project *types.Project      `json:"project"`
		Needs   ProjectPackageNeeds `json:"needs"`

		// Knowledge sources that arrived with their text but without the
		// file it was read from
		FilesNotCarried []string `json:"filesNotCarried"`
		// PageFilesNotCarried names each page and the file its block lost
		PageFilesNotCarried []string `json:"pageFilesNotCarried"`
		// RulesNotCarried names what the roles' rules named outside the
		// project that this instance does not have
		RulesNotCarried []string `json:"rulesNotCarried"`
	}
)

// Fields naming a user; who created or changed a resource is not carried.
var (
	packageUserFields  = map[string]bool{"OwnerID": true, "OwnedBy": true, "RunAs": true, "AssigneeID": true, "DpoUserID": true, "ApproverID": true}
	packageAuditFields = map[string]bool{"CreatedBy": true, "UpdatedBy": true, "DeletedBy": true, "ApprovedBy": true, "InvitedBy": true}
)

// packageRefs visits every field of v that names a user, an LLM provider, an
// auth client or the tenant, by field name, however deeply nested.
type packageRefs struct {
	user, audit, provider, authClient, tenant func(field string, id *uint64)
}

func (pr packageRefs) walk(v reflect.Value) {
	switch v.Kind() {
	case reflect.Ptr, reflect.Interface:
		if !v.IsNil() {
			pr.walk(v.Elem())
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			pr.walk(v.Index(i))
		}
	case reflect.Struct:
		t := v.Type()
		if t == reflect.TypeOf(time.Time{}) {
			return
		}
		for i := 0; i < v.NumField(); i++ {
			f, name := v.Field(i), t.Field(i).Name
			if !f.CanSet() {
				continue
			}
			if f.Kind() != reflect.Uint64 {
				pr.walk(f)
				continue
			}
			id := f.Addr().Interface().(*uint64)
			switch {
			case packageUserFields[name] && pr.user != nil:
				pr.user(name, id)
			case packageAuditFields[name] && pr.audit != nil:
				pr.audit(name, id)
			case name == "LLMProviderID" && pr.provider != nil:
				pr.provider(name, id)
			case (name == "AuthClientID" || name == "ClientID") && pr.authClient != nil:
				pr.authClient(name, id)
			case name == "TenantID" && pr.tenant != nil:
				pr.tenant(name, id)
			}
		}
	}
}

// ExportPackage writes one version of a project as a package.
func (svc *project) ExportPackage(ctx context.Context, projectID uint64) (pkg *ProjectPackage, err error) {
	var (
		p      *types.Project
		aProps = &projectActionProps{}
	)

	err = func() error {
		if p, err = loadProject(ctx, svc.store, projectID); err != nil {
			return err
		}
		aProps.setProject(p)

		if !svc.ac.CanExportProject(ctx, p) {
			return ProjectErrNotAllowedToExport()
		}

		pkg, err = exportProjectPackage(ctx, svc.store, p)
		return err
	}()

	return pkg, svc.recordAction(ctx, aProps, ProjectActionLookup, err)
}

func exportProjectPackage(ctx context.Context, s store.Storer, p *types.Project) (*ProjectPackage, error) {
	ns, err := store.LookupComposeNamespaceByID(ctx, s, p.Config.NamespaceID)
	if err != nil {
		return nil, fmt.Errorf("load the project's namespace: %w", err)
	}

	if err = label.Load(ctx, s, ns); err != nil {
		return nil, err
	}

	root, err := chainRoot(ctx, s, p)
	if err != nil {
		return nil, err
	}

	pkg := &ProjectPackage{
		Format:      ProjectPackageFormat,
		Version:     ProjectPackageVersion,
		Name:        p.Meta.Short,
		Description: p.Meta.Description,
		ExportedAt:  now().UTC(),
		Source:      ProjectPackageSource{Handle: root.Handle, Revision: p.Revision},
		Project:     p.Clone(),
		Namespace:   ns.Clone(),
		Resources:   make(map[string]json.RawMessage),
	}

	// What the version was signed for and where it stood stays behind
	pkg.Project.Approvals = types.ProjectApprovals{}
	pkg.Project.Labels = nil
	pkg.Project.ArchivedAt = nil

	notice, err := privacyNoticeState(ctx, s, p)
	if err != nil {
		return nil, err
	}
	if len(notice.Versions) > 0 {
		v := notice.Versions[0]
		pkg.PrivacyNotice = &ProjectPackageNotice{Title: v.Title, Body: v.Body, Checklist: v.Meta.Checklist}
	}

	x := &packageRead{project: p, ns: ns}
	sets := make(map[string]any, len(packageKinds))
	for _, k := range packageKinds {
		if sets[k.key], err = k.read(ctx, s, x); err != nil {
			return nil, fmt.Errorf("export %s: %w", k.key, err)
		}
	}

	var (
		users     = map[uint64]bool{}
		providers = map[uint64]bool{}
		clients   = false
	)
	refs := packageRefs{
		user:       func(_ string, id *uint64) { users[*id] = *id != 0 },
		audit:      func(_ string, id *uint64) { *id = 0 },
		provider:   func(_ string, id *uint64) { providers[*id] = *id != 0 },
		authClient: func(_ string, id *uint64) { clients = clients || *id != 0; *id = 0 },
		tenant:     func(_ string, id *uint64) { *id = 0 },
	}
	refs.walk(reflect.ValueOf(pkg.Project))
	refs.walk(reflect.ValueOf(pkg.Namespace))
	for _, k := range packageKinds {
		refs.walk(reflect.ValueOf(sets[k.key]))
	}
	if ai := pkg.Project.Config.ResourceManagement.AI; ai != nil {
		for _, id := range append([]string{ai.Default}, ai.Providers...) {
			if n, _ := strconv.ParseUint(id, 10, 64); n != 0 {
				providers[n] = true
			}
		}
	}

	for _, id := range sortedPackageRefs(users) {
		u, err := store.LookupUserByID(ctx, s, id)
		if errors.IsNotFound(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		pkg.Requires.Users = append(pkg.Requires.Users, ProjectPackageUser{Ref: u.ID, Email: u.Email, Handle: u.Handle, Name: u.Name})
	}

	for _, id := range sortedPackageRefs(providers) {
		lp, err := store.LookupLlmProviderByID(ctx, s, id)
		if errors.IsNotFound(err) {
			continue
		} else if err != nil {
			return nil, err
		}
		pkg.Requires.LLMProviders = append(pkg.Requires.LLMProviders, ProjectPackageProvider{Ref: lp.ID, Handle: lp.Handle, Name: lp.Meta.Short, Provider: lp.Provider})
	}

	if pkg.Files, err = packageFiles(ctx, s, x.attachmentIDs); err != nil {
		return nil, err
	}
	pageFiles, err := packagePageFiles(ctx, s, sets["pages"].([]*composeTypes.Page))
	if err != nil {
		return nil, err
	}
	pkg.Files = append(pkg.Files, pageFiles...)

	pkg.Requires.Connections = x.connections
	pkg.Requires.Connectors = x.connectors
	if pkg.Requires.Platform, err = packagePlatformRefs(ctx, s, ns.ID, sets["rules"].([]*rbac.Rule)); err != nil {
		return nil, err
	}
	if clients {
		pkg.Requires.AuthClients = []string{"external forms and progressive web apps sign people in through an auth client of this instance"}
	}

	for _, k := range packageKinds {
		if reflect.ValueOf(sets[k.key]).Len() == 0 {
			continue
		}
		if pkg.Resources[k.key], err = json.Marshal(sets[k.key]); err != nil {
			return nil, fmt.Errorf("export %s: %w", k.key, err)
		}
	}

	return pkg, nil
}

func sortedPackageRefs(set map[uint64]bool) []uint64 {
	out := make([]uint64, 0, len(set))
	for id, ok := range set {
		if ok {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// withConnectors is the package with every connector function its resources
// call, conn_{connectorID}_{operation}, named after this instance's connector.
func (pkg *ProjectPackage) withConnectors(connectors map[uint64]uint64) *ProjectPackage {
	if len(connectors) == 0 {
		return pkg
	}

	pairs := make([]string, 0, len(connectors)*2)
	for ref, id := range connectors {
		pairs = append(pairs, "conn_"+strconv.FormatUint(ref, 10)+"_", "conn_"+strconv.FormatUint(id, 10)+"_")
	}
	fn := strings.NewReplacer(pairs...)

	dup := *pkg
	dup.Resources = make(map[string]json.RawMessage, len(pkg.Resources))
	for key, raw := range pkg.Resources {
		dup.Resources[key] = json.RawMessage(fn.Replace(string(raw)))
	}
	return &dup
}

// sets decodes the package's resources by kind.
func (pkg *ProjectPackage) sets() (map[string]any, error) {
	if pkg == nil || pkg.Format != ProjectPackageFormat {
		return nil, fmt.Errorf("not a project package")
	}
	if pkg.Version != ProjectPackageVersion {
		return nil, fmt.Errorf("project package version %d is not supported; this instance reads version %d", pkg.Version, ProjectPackageVersion)
	}
	if pkg.Project == nil || pkg.Namespace == nil {
		return nil, fmt.Errorf("project package holds no project")
	}

	var (
		err  error
		sets = make(map[string]any, len(packageKinds))
	)
	for _, k := range packageKinds {
		raw, ok := pkg.Resources[k.key]
		if !ok {
			raw = json.RawMessage("[]")
		}
		if sets[k.key], err = k.decode(raw); err != nil {
			return nil, fmt.Errorf("read %s: %w", k.key, err)
		}
	}
	return sets, nil
}

// packageResolved is what the package requires, as this instance has it.
type packageResolved struct {
	needs ProjectPackageNeeds

	// The package's refs as IDs of this instance
	users, providers, connectors map[uint64]uint64

	// leftByName are the providers found by name the install was told not
	// to use
	leftByName map[uint64]bool
}

func packageNotFound(err error) bool {
	return err == store.ErrNotFound || errors.IsNotFound(err)
}

// resolvePackage resolves what the package requires against this instance.
func resolvePackage(ctx context.Context, s store.Storer, in ProjectPackageInstall) (r packageResolved, err error) {
	req := in.Package.Requires
	r.users = make(map[uint64]uint64, len(req.Users))
	r.providers = make(map[uint64]uint64, len(req.LLMProviders))
	r.connectors = make(map[uint64]uint64, len(req.Connectors))
	r.leftByName = map[uint64]bool{}
	for ref, use := range in.ProvidersByName {
		if !use {
			r.leftByName[ref] = true
		}
	}

	r.needs = ProjectPackageNeeds{
		LLMProviders: []ProjectPackageProviderNeed{},
		Connectors:   []ProjectPackageConnectorNeed{},
		Users:        []ProjectPackageUser{},
		Connections:  req.Connections,
		AuthClients:  req.AuthClients,
	}
	if r.needs.Connections == nil {
		r.needs.Connections = []ProjectPackageConnection{}
	}
	if r.needs.AuthClients == nil {
		r.needs.AuthClients = []string{}
	}

	for _, u := range req.Users {
		var found *types.User
		if u.Email != "" {
			found, err = store.LookupUserByEmail(ctx, s, u.Email)
		} else if u.Handle != "" {
			found, err = store.LookupUserByHandle(ctx, s, u.Handle)
		} else {
			err = store.ErrNotFound
		}
		if packageNotFound(err) {
			r.needs.Users = append(r.needs.Users, u)
			err = nil
			continue
		} else if err != nil {
			return
		}
		r.users[u.Ref] = found.ID
	}

	for _, lp := range req.LLMProviders {
		need := ProjectPackageProviderNeed{ProjectPackageProvider: lp}
		if id := in.LLMProviders[lp.Ref]; id != 0 {
			var found *types.LlmProvider
			if found, err = store.LookupLlmProviderByID(ctx, s, id); err != nil {
				err = fmt.Errorf("LLM provider chosen for %q: %w", lp.Name, err)
				return
			}
			need.ResolvedID = found.ID
		} else if lp.Handle != "" {
			found, e := store.LookupLlmProviderByHandle(ctx, s, lp.Handle)
			if e == nil && found.DeletedAt == nil && found.ProjectID == 0 {
				need.ResolvedID = found.ID
			} else if e != nil && !packageNotFound(e) {
				return r, e
			}
		} else if strings.TrimSpace(lp.Name) != "" {
			if need.MatchedID, err = llmProviderByName(ctx, s, lp.Name); err != nil {
				return
			}
			if need.MatchedID != 0 && in.ProvidersByName[lp.Ref] {
				need.ResolvedID = need.MatchedID
			}
		}
		r.providers[lp.Ref] = need.ResolvedID
		r.needs.LLMProviders = append(r.needs.LLMProviders, need)
	}

	for _, c := range req.Connectors {
		need := ProjectPackageConnectorNeed{ProjectPackageConnector: c}
		if c.Handle != "" {
			found, e := store.LookupConnectionByHandle(ctx, s, c.Handle)
			if e == nil && found.DeletedAt == nil {
				need.ResolvedID = found.ID
			} else if e != nil && !packageNotFound(e) {
				return r, e
			}
		}
		r.connectors[c.Ref] = need.ResolvedID
		r.needs.Connectors = append(r.needs.Connectors, need)
	}

	if in.ProjectID != 0 {
		r.needs.Connections, err = withoutLiveSignIns(ctx, s, in, r.connectors, r.needs.Connections)
	}

	return
}

// withoutLiveSignIns leaves out of needs the connections that take over the
// sign-in of the project they become the next version of (keepPackageConnections).
func withoutLiveSignIns(ctx context.Context, s store.Storer, in ProjectPackageInstall, connectors map[uint64]uint64, needs []ProjectPackageConnection) ([]ProjectPackageConnection, error) {
	raw, ok := in.Package.Resources["connections"]
	if !ok || len(needs) == 0 {
		return needs, nil
	}
	var incoming []*types.ConfiguredConnection
	if err := json.Unmarshal(raw, &incoming); err != nil {
		return nil, fmt.Errorf("read connections: %w", err)
	}
	for _, c := range incoming {
		c.ConnectionID = connectors[c.ConnectionID]
	}

	pairs, err := liveSignIns(ctx, s, in.ProjectID, incoming)
	if err != nil {
		return nil, err
	}
	signedIn, toSignIn := map[string]bool{}, map[string]bool{}
	for _, c := range incoming {
		if pairs[c] != nil {
			signedIn[c.Name] = true
		} else {
			toSignIn[c.Name] = true
		}
	}

	out := make([]ProjectPackageConnection, 0, len(needs))
	for _, n := range needs {
		if !signedIn[n.Name] || toSignIn[n.Name] {
			out = append(out, n)
		}
	}
	return out, nil
}

// missing lists what has to be supplied before the package can be installed.
func (r packageResolved) missing() error {
	var providers, byName, connectors []string
	for _, lp := range r.needs.LLMProviders {
		switch {
		case lp.ResolvedID != 0:
		case lp.MatchedID != 0 && !r.leftByName[lp.Ref]:
			byName = append(byName, fmt.Sprintf("%q (llmProvider:%d)", lp.Name, lp.Ref))
		default:
			providers = append(providers, fmt.Sprintf("%q (%s)", lp.Name, lp.Handle))
		}
	}
	for _, c := range r.needs.Connectors {
		if c.ResolvedID == 0 {
			connectors = append(connectors, fmt.Sprintf("%q (%s)", c.Name, c.Handle))
		}
	}

	var parts []string
	if len(byName) > 0 {
		parts = append(parts, "LLM providers without a handle found here by name alone, to be confirmed or given a stand-in: "+strings.Join(byName, ", "))
	}
	if len(providers) > 0 {
		parts = append(parts, "LLM providers with no provider of the same handle here, to be chosen: "+strings.Join(providers, ", "))
	}
	if len(connectors) > 0 {
		parts = append(parts, "connectors not installed here: "+strings.Join(connectors, ", "))
	}
	if len(parts) == 0 {
		return nil
	}
	return errors.InvalidData("the package cannot be installed yet. %s", strings.Join(parts, "; "))
}

// CheckPackage reports what installing the package here would need, without
// installing it; it takes projects import, as the install does.
func (svc *project) CheckPackage(ctx context.Context, in ProjectPackageInstall) (*ProjectPackageCheck, error) {
	if !svc.ac.CanImportProjects(ctx) {
		return nil, ProjectErrNotAllowedToImport()
	}
	sets, err := in.Package.sets()
	if err != nil {
		return nil, err
	}

	resolved, err := resolvePackage(ctx, svc.store, in)
	if err != nil {
		return nil, err
	}
	needs := resolved.needs

	out := &ProjectPackageCheck{
		Name:     in.Package.Name,
		Source:   in.Package.Source,
		Counts:   make(map[string]int, len(sets)),
		Requires: needs,
	}
	for key, set := range sets {
		if n := reflect.ValueOf(set).Len(); n > 0 {
			out.Counts[key] = n
		}
	}
	return out, nil
}

// InstallPackage installs a package as a draft: a project of its own, or the
// next version of in.ProjectID.
func (svc *project) InstallPackage(ctx context.Context, in ProjectPackageInstall) (res *ProjectPackageResult, err error) {
	aProps := &projectActionProps{}

	err = func() error {
		res, err = svc.installPackage(ctx, in)
		if res != nil {
			aProps.setProject(res.Project)
		}
		return err
	}()

	action := ProjectActionCreate
	if in.ProjectID != 0 {
		action = ProjectActionCreateRevision
	}
	return res, svc.recordAction(ctx, aProps, action, err)
}

func (svc *project) installPackage(ctx context.Context, in ProjectPackageInstall) (*ProjectPackageResult, error) {
	if !svc.ac.CanImportProjects(ctx) {
		return nil, ProjectErrNotAllowedToImport()
	}
	if _, err := in.Package.sets(); err != nil {
		return nil, err
	}

	var (
		pkg     = in.Package
		invoker = a.GetIdentityFromContext(ctx).Identity()
		spec    draftSpec
		target  *types.Project
		err     error
	)

	if in.ProjectID != 0 {
		if target, err = loadProject(ctx, svc.store, in.ProjectID); err != nil {
			return nil, err
		}
		if spec, err = svc.nextRevisionSpec(ctx, target); err != nil {
			return nil, err
		}
	} else {
		if !svc.ac.CanCreateProject(ctx) {
			return nil, ProjectErrNotAllowedToCreate()
		}
	}

	if in.Owner != 0 {
		invoker = in.Owner
	}

	resolved, err := resolvePackage(ctx, svc.store, in)
	if err != nil {
		return nil, err
	}
	if err = resolved.missing(); err != nil {
		return nil, err
	}
	needs, users, providers := resolved.needs, resolved.users, resolved.providers

	// A step calls a connector's function by the connector's ID
	sets, err := pkg.withConnectors(resolved.connectors).sets()
	if err != nil {
		return nil, err
	}

	rules, rulesNotCarried, err := pointRulesAtThisInstance(ctx, svc.store, pkg.Requires.Platform, sets["rules"].([]*rbac.Rule))
	if err != nil {
		return nil, err
	}
	sets["rules"] = rules

	if target != nil {
		if err = keepPackageSecrets(ctx, svc.store, target, sets); err != nil {
			return nil, err
		}
	}

	// The package's own copy, repointed at this instance before it is loaded
	src := pkg.Project.Clone()
	srcNs := pkg.Namespace.Clone()
	var tenantID uint64
	if target != nil {
		tenantID = target.TenantID
	}

	refs := packageRefs{
		user: func(field string, id *uint64) {
			if *id == 0 {
				return
			}
			if mapped, ok := users[*id]; ok {
				*id = mapped
			} else if field == "RunAs" {
				// Nobody is made to run a workflow they did not choose to
				*id = 0
			} else {
				*id = invoker
			}
		},
		audit:      func(_ string, id *uint64) { *id = 0 },
		provider:   func(_ string, id *uint64) { *id = providers[*id] },
		authClient: func(_ string, id *uint64) { *id = 0 },
		tenant:     func(_ string, id *uint64) { *id = tenantID },
	}
	refs.walk(reflect.ValueOf(src))
	refs.walk(reflect.ValueOf(srcNs))
	for _, k := range packageKinds {
		refs.walk(reflect.ValueOf(sets[k.key]))
	}
	for _, c := range sets["connections"].([]*types.ConfiguredConnection) {
		def, err := store.LookupConnectionByID(ctx, svc.store, resolved.connectors[c.ConnectionID])
		if err != nil {
			return nil, fmt.Errorf("connector of connection %q: %w", c.Name, err)
		}
		c.ConnectionID, c.Connection = def.ID, *def
	}
	if ai := src.Config.ResourceManagement.AI; ai != nil {
		mapID := func(id string) string {
			n, _ := strconv.ParseUint(id, 10, 64)
			if mapped := providers[n]; mapped != 0 {
				return strconv.FormatUint(mapped, 10)
			}
			return ""
		}
		kept := make([]string, 0, len(ai.Providers))
		for _, id := range ai.Providers {
			if mapped := mapID(id); mapped != "" {
				kept = append(kept, mapped)
			}
		}
		ai.Providers, ai.Default = kept, mapID(ai.Default)
	}

	// A permitted connector is this instance's connector of the same handle,
	// and one it does not have is not permitted here
	permits := make([]*types.ProjectPermittedConnection, 0, len(src.Config.ResourceManagement.Connections))
	for _, pc := range src.Config.ResourceManagement.Connections {
		if pc == nil || pc.Connector == "" {
			continue
		}
		def, err := store.LookupConnectionByHandle(ctx, svc.store, pc.Connector)
		if packageNotFound(err) || (err == nil && def.DeletedAt != nil) {
			continue
		} else if err != nil {
			return nil, err
		}
		cp := *pc
		cp.ID = strconv.FormatUint(def.ID, 10)
		permits = append(permits, &cp)
	}
	src.Config.ResourceManagement.Connections = permits

	// The package is a project in a store of its own, and the draft is copied
	// out of it the way a revision is branched
	mem, closeMem, err := newPackageStore(ctx)
	if err != nil {
		return nil, fmt.Errorf("open a store for the package: %w", err)
	}
	defer closeMem()

	if src.ID == 0 || srcNs.ID == 0 {
		return nil, errors.InvalidData("project package holds no project")
	}
	src.Config.NamespaceID = srcNs.ID
	srcNs.ProjectID = src.ID
	src.DeletedAt, srcNs.DeletedAt = nil, nil
	if err = store.CreateProject(ctx, mem, src); err != nil {
		return nil, fmt.Errorf("load the package's project: %w", err)
	}
	if err = store.CreateComposeNamespace(ctx, mem, srcNs); err != nil {
		return nil, fmt.Errorf("load the package's namespace: %w", err)
	}
	if len(srcNs.Labels) > 0 {
		if err = label.Create(ctx, mem, srcNs); err != nil {
			return nil, fmt.Errorf("load the package's namespace: %w", err)
		}
	}
	for _, k := range packageKinds {
		if err = k.load(ctx, mem, sets[k.key]); err != nil {
			return nil, fmt.Errorf("load the package's %s: %w", k.key, err)
		}
	}
	if target != nil {
		if err = keepPackageConnections(ctx, svc.store, mem, target, src.ID, srcNs.ID); err != nil {
			return nil, err
		}
	}

	if target == nil {
		name := strings.TrimSpace(in.Name)
		if name == "" {
			name = pkg.Name
		}
		src.Meta.Short = name

		handle := strings.TrimSpace(in.Handle)
		if handle == "" {
			handle, err = mintProjectHandle(ctx, svc.store, name)
		} else {
			err = projectHandleFree(ctx, svc.store, handle)
		}
		if err != nil {
			return nil, err
		}
		spec = draftSpec{namespaceName: name, slug: handle, handle: handle}
	} else {
		// A version of an existing project keeps that project's name
		src.Meta = target.Meta
	}

	spec.src, spec.parent = mem, src

	rev, err := svc.buildDraft(ctx, spec)
	if err != nil {
		return nil, err
	}

	if target == nil {
		if err = label.Create(ctx, svc.store, rev); err != nil {
			return nil, err
		}
		if invoker != 0 {
			owner := &types.ProjectMember{
				ID:        nextID(),
				ProjectID: rev.ID,
				TenantID:  rev.TenantID,
				UserID:    invoker,
				Role:      types.ProjectMemberRoleProjectOwner,
				InvitedBy: invoker,
				CreatedAt: *now(),
			}
			if err = store.CreateProjectMember(ctx, svc.store, owner); err != nil {
				return nil, err
			}
		}
		// The notice arrives as a draft: publishing it is the owner's act
		if n := pkg.PrivacyNotice; n != nil && strings.TrimSpace(n.Title) != "" {
			err = store.CreateProjectPrivacyNoticeVersion(ctx, svc.store, &types.ProjectPrivacyNoticeVersion{
				ID:        nextID(),
				TenantID:  rev.TenantID,
				ProjectID: rev.RootProjectID(),
				Number:    1,
				Title:     n.Title,
				Body:      n.Body,
				Meta:      types.ProjectPrivacyNoticeVersionMeta{Checklist: types.PrivacyNoticeChecklistOf(n.Checklist)},
				CreatedAt: *now(),
				CreatedBy: invoker,
			})
			if err != nil {
				return nil, err
			}
		}

		forgetProjectAccess(rev.ID)
	}

	if err = svc.attachPackageGroups(ctx, sets["userGroups"].([]*types.UserGroup), rev); err != nil {
		return nil, err
	}

	filesNotCarried, err := svc.attachPackageFiles(ctx, in, rev)
	if err != nil {
		return nil, err
	}

	pageFilesNotCarried, err := svc.attachPackagePageFiles(ctx, in, rev)
	if err != nil {
		return nil, err
	}

	return &ProjectPackageResult{Project: rev, Needs: needs, FilesNotCarried: filesNotCarried, PageFilesNotCarried: pageFilesNotCarried, RulesNotCarried: rulesNotCarried}, nil
}

// keepPackageSecrets gives each credential the package's workflows and TAQs
// leave out the value the version it follows holds, in the workflow or TAQ of
// the same handle and the step of the same ID; a project of its own starts
// without them
func keepPackageSecrets(ctx context.Context, s store.Storer, target *types.Project, sets map[string]any) error {
	ww, _, err := store.SearchAutomationWorkflows(ctx, s, automationTypes.WorkflowFilter{
		ProjectID:   target.ID,
		Deleted:     filter.StateExcluded,
		Disabled:    filter.StateInclusive,
		SubWorkflow: filter.StateInclusive,
	})
	if err != nil {
		return err
	}
	workflows := make(map[string]*automationTypes.Workflow, len(ww))
	for _, wf := range ww {
		if wf.Handle != "" {
			workflows[strings.ToLower(wf.Handle)] = wf
		}
	}
	for _, wf := range sets["workflows"].([]*automationTypes.Workflow) {
		if stored := workflows[strings.ToLower(wf.Handle)]; wf.Handle != "" && stored != nil {
			wf.KeepSecrets(stored)
		}
	}

	aa, _, err := store.SearchAutomationNgAutomations(ctx, s, automationTypes.NgAutomationFilter{
		ProjectID: target.ID,
		Deleted:   filter.StateExcluded,
		Disabled:  filter.StateInclusive,
	})
	if err != nil {
		return err
	}
	taqs := make(map[string]*automationTypes.NgAutomation, len(aa))
	for _, a := range aa {
		if a.Handle != "" {
			taqs[strings.ToLower(a.Handle)] = a
		}
	}
	for _, a := range sets["automations"].([]*automationTypes.NgAutomation) {
		if stored := taqs[strings.ToLower(a.Handle)]; a.Handle != "" && stored != nil {
			a.KeepSecrets(stored)
		}
	}
	return nil
}

// keepPackageConnections makes each connection of the package, once loaded
// without its own sign-in, the connection liveSignIns pairs it with in the
// version it follows: that connection's settings, sign-in method,
// credentials, data connection, discovered resources, status and labels, as
// a draft branched from that version holds them. The package's own settings
// for it are left out.
func keepPackageConnections(ctx context.Context, s, mem store.Storer, target *types.Project, projectID, namespaceID uint64) error {
	cc, _, err := store.SearchConfiguredConnections(ctx, mem, types.ConfiguredConnectionFilter{ProjectID: projectID, Deleted: filter.StateExcluded})
	if err != nil {
		return err
	}

	pairs, err := liveSignIns(ctx, s, target.ID, cc)
	if err != nil {
		return err
	}
	for c, live := range pairs {
		c.Status = live.Status
		c.Config = *live.Config.Clone()
		if c.Config.NamespaceID != 0 {
			// The package's namespace, which the draft's copy is pointed from
			c.Config.NamespaceID = namespaceID
		}
		c.Labels = make(map[string]labelTypes.LabelValue, len(live.Labels))
		for k, v := range live.Labels {
			c.Labels[k] = v
		}
		if err = store.UpdateConfiguredConnection(ctx, mem, c); err != nil {
			return err
		}
		if err = label.Update(ctx, mem, c); err != nil {
			return err
		}
	}
	return nil
}

// liveSignIns pairs each incoming connection with the connection of project
// projectID it takes the sign-in of: the one of the same name, compared
// without case or surrounding spaces, and the same connector, when it is
// enabled and the only one of that name and connector on either side.
func liveSignIns(ctx context.Context, s store.Storer, projectID uint64, incoming []*types.ConfiguredConnection) (map[*types.ConfiguredConnection]*types.ConfiguredConnection, error) {
	if len(incoming) == 0 {
		return nil, nil
	}

	live, _, err := store.SearchConfiguredConnections(ctx, s, types.ConfiguredConnectionFilter{ProjectID: projectID, Deleted: filter.StateExcluded})
	if err != nil {
		return nil, err
	}
	if err = label.Load(ctx, s, toLabeledConfiguredConnections(live)...); err != nil {
		return nil, err
	}

	key := func(c *types.ConfiguredConnection) string {
		name := strings.ToLower(strings.TrimSpace(c.Name))
		if name == "" || c.ConnectionID == 0 {
			return ""
		}
		return strconv.FormatUint(c.ConnectionID, 10) + "/" + name
	}

	byKey := make(map[string][]*types.ConfiguredConnection, len(live))
	for _, l := range live {
		byKey[key(l)] = append(byKey[key(l)], l)
	}
	arriving := make(map[string]int, len(incoming))
	for _, c := range incoming {
		arriving[key(c)]++
	}

	out := make(map[*types.ConfiguredConnection]*types.ConfiguredConnection)
	for _, c := range incoming {
		k := key(c)
		if k == "" || arriving[k] > 1 || len(byKey[k]) != 1 || byKey[k][0].Status != "active" {
			continue
		}
		out[c] = byKey[k][0]
	}
	return out, nil
}

// newPackageStore opens an empty store in memory that lives until closed.
func newPackageStore(ctx context.Context) (store.Storer, func(), error) {
	s, closeDB, err := sqlite.ConnectScratch(ctx, "project-package-"+strconv.FormatUint(nextID(), 10))
	if err != nil {
		return nil, nil, err
	}
	closeStore := func() { _ = closeDB() }

	if err = store.Upgrade(ctx, zap.NewNop(), s); err != nil {
		closeStore()
		return nil, nil, err
	}
	return s, closeStore, nil
}

// packageRead is what one export has read so far, for the kinds found through
// another kind.
type packageRead struct {
	project *types.Project
	ns      *composeTypes.Namespace

	workflowIDs, aiSystemIDs, roleIDs []uint64

	knowledgeBaseIDs, knowledgeSourceIDs []uint64
	userGroupIDs                         []uint64

	// Attachments the project's resources read: the files a package carries
	attachmentIDs []uint64

	connections []ProjectPackageConnection
	connectors  []ProjectPackageConnector
}

// packageKind is one kind of resource a package carries: how it is read from
// a project, decoded from the document and loaded into the package's store.
type packageKind struct {
	key    string
	read   func(ctx context.Context, s store.Storer, x *packageRead) (any, error)
	decode func(raw json.RawMessage) (any, error)
	load   func(ctx context.Context, s store.Storer, set any) error
}

func kindOf[T any](
	key string,
	read func(ctx context.Context, s store.Storer, x *packageRead) ([]*T, error),
	create func(ctx context.Context, s store.Storer, res *T) error,
) packageKind {
	return packageKind{
		key: key,
		read: func(ctx context.Context, s store.Storer, x *packageRead) (any, error) {
			set, err := read(ctx, s, x)
			if err != nil {
				return nil, err
			}

			var labeled []label.LabeledResource
			for _, res := range set {
				if l, ok := any(res).(label.LabeledResource); ok {
					labeled = append(labeled, l)
				}
			}
			if len(labeled) > 0 {
				if err = label.Load(ctx, s, labeled...); err != nil {
					return nil, err
				}
			}
			if set == nil {
				set = []*T{}
			}
			return set, nil
		},
		decode: func(raw json.RawMessage) (any, error) {
			set := []*T{}
			return set, json.Unmarshal(raw, &set)
		},
		load: func(ctx context.Context, s store.Storer, set any) error {
			for _, res := range set.([]*T) {
				if err := create(ctx, s, res); err != nil {
					return err
				}
				if l, ok := any(res).(label.LabeledResource); ok && len(l.GetLabels()) > 0 {
					if err := label.Create(ctx, s, l); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

// llmProviderByName is the one active provider of no project with the name;
// zero when there is none, or more than one
func llmProviderByName(ctx context.Context, s store.Storer, name string) (uint64, error) {
	set, _, err := store.SearchLlmProviders(ctx, s, types.LlmProviderFilter{})
	if err != nil {
		return 0, err
	}
	var found uint64
	for _, lp := range set {
		if lp.DeletedAt != nil || lp.ProjectID != 0 || !strings.EqualFold(strings.TrimSpace(lp.Meta.Short), strings.TrimSpace(name)) {
			continue
		}
		if found != 0 {
			return 0, nil
		}
		found = lp.ID
	}
	return found, nil
}

package rest

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	composeEnvoy "github.com/crusttech/human/server/compose/envoy"
	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/service/event"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/envoyx"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/crusttech/human/server/pkg/rbac"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/commands"
	systemEnvoy "github.com/crusttech/human/server/system/envoy"
	systemService "github.com/crusttech/human/server/system/service"
	systemTypes "github.com/crusttech/human/server/system/types"
)

type (
	namespacePayload struct {
		*types.Namespace

		CanGrant           bool `json:"canGrant"`
		CanExportNamespace bool `json:"canExportNamespace"`
		CanUpdateNamespace bool `json:"canUpdateNamespace"`
		CanDeleteNamespace bool `json:"canDeleteNamespace"`
		CanManageNamespace bool `json:"canManageNamespace"`
		CanCreateModule    bool `json:"canCreateModule"`
		CanExportModules   bool `json:"canExportModules"`
		CanImportModules   bool `json:"canImportModules"`
		CanCreateChart     bool `json:"canCreateChart"`
		CanExportCharts    bool `json:"canExportCharts"`
		CanImportCharts    bool `json:"canImportCharts"`
		CanCreatePage      bool `json:"canCreatePage"`
		CanExportPages     bool `json:"canExportPages"`
		CanImportPages     bool `json:"canImportPages"`

		// Whether the namespace's project version has switched cdnjs off, so
		// a Custom block shown on its pages may not load from it.
		NoCdnjs bool `json:"noCdnjs,omitempty"`
	}

	namespaceSetPayload struct {
		Filter types.NamespaceFilter `json:"filter"`
		Set    []*namespacePayload   `json:"set"`
	}

	pageFinder interface {
		Search(ctx context.Context, filter types.PageFilter) (set types.PageSet, f types.PageFilter, err error)
	}

	pageLayoutFinder interface {
		Search(ctx context.Context, filter types.PageLayoutFilter) (set types.PageLayoutSet, f types.PageLayoutFilter, err error)
	}

	chartFinder interface {
		Search(ctx context.Context, filter types.ChartFilter) (set types.ChartSet, f types.ChartFilter, err error)
	}

	Namespace struct {
		namespace  service.NamespaceService
		module     service.ModuleService
		page       pageFinder
		pageLayout pageLayoutFinder
		chart      chartFinder
		locale     service.ResourceTranslationsManagerService
		attachment service.AttachmentService
		role       systemService.RoleService
		ac         namespaceAccessController
	}

	namespaceAccessController interface {
		CanGrant(context.Context) bool

		CanExportNamespace(context.Context, *types.Namespace) bool
		CanUpdateNamespace(context.Context, *types.Namespace) bool
		CanManageResourceTranslations(context.Context) bool
		CanDeleteNamespace(context.Context, *types.Namespace) bool
		CanManageNamespace(context.Context, *types.Namespace) bool

		CanCreateModuleOnNamespace(context.Context, *types.Namespace) bool
		CanExportModulesOnNamespace(context.Context, *types.Namespace) bool
		CanImportModulesOnNamespace(context.Context, *types.Namespace) bool
		CanCreateChartOnNamespace(context.Context, *types.Namespace) bool
		CanExportChartsOnNamespace(context.Context, *types.Namespace) bool
		CanImportChartsOnNamespace(context.Context, *types.Namespace) bool
		CanCreatePageOnNamespace(context.Context, *types.Namespace) bool
		CanExportPagesOnNamespace(context.Context, *types.Namespace) bool
		CanImportPagesOnNamespace(context.Context, *types.Namespace) bool
	}
)

func (Namespace) New() *Namespace {
	return &Namespace{
		namespace:  service.DefaultNamespace,
		module:     service.DefaultModule,
		page:       service.DefaultPage,
		pageLayout: service.DefaultPageLayout,
		chart:      service.DefaultChart,
		locale:     service.DefaultResourceTranslation,
		role:       systemService.DefaultRole,
		attachment: service.DefaultAttachment,
		ac:         service.DefaultAccessControl,
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl Namespace) makeFilter(ctx context.Context, r *request.NamespaceList) (types.NamespaceFilter, error) {
	var (
		err error
		f   = types.NamespaceFilter{
			Query:  r.Query,
			Slug:   r.Slug,
			Labels: r.Labels,
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if r.Disabled != "" {
		v, err := strconv.ParseUint(r.Disabled, 10, 8)
		if err != nil || v > uint64(filter.StateExclusive) {
			return f, errors.InvalidData("invalid disabled filter %q: want 0, 1 or 2", r.Disabled)
		}

		state := filter.State(v)
		f.Disabled = &state
	}

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Create controller
// already mapped the plain-value params.
func (ctrl Namespace) beforeCreate(ctx context.Context, res *types.Namespace, r *request.NamespaceCreate) error {
	if err := r.Meta.Unmarshal(&res.Meta); err != nil {
		return err
	}

	return nil
}

// beforeUpdate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Update controller
// already mapped the plain-value params and the resource ID/UpdatedAt.
func (ctrl Namespace) beforeUpdate(ctx context.Context, res *types.Namespace, r *request.NamespaceUpdate) error {
	if err := r.Meta.Unmarshal(&res.Meta); err != nil {
		return err
	}

	return nil
}

func (ctrl Namespace) ListTranslations(ctx context.Context, r *request.NamespaceListTranslations) (interface{}, error) {
	if _, err := ctrl.namespace.FindByID(ctx, r.NamespaceID); err != nil {
		return nil, err
	}

	return ctrl.locale.Namespace(ctx, r.NamespaceID)
}

func (ctrl Namespace) UpdateTranslations(ctx context.Context, r *request.NamespaceUpdateTranslations) (interface{}, error) {
	ns, err := ctrl.namespace.FindByID(ctx, r.NamespaceID)
	if err != nil {
		return nil, err
	}

	if !ctrl.ac.CanUpdateNamespace(ctx, ns) && !ctrl.ac.CanManageResourceTranslations(ctx) {
		return nil, service.NamespaceErrNotAllowedToUpdate()
	}

	if err = checkTranslatedResources(r.Translations, ns.ResourceTranslation()); err != nil {
		return nil, err
	}

	return api.OK(), ctrl.locale.Upsert(ctx, r.Translations)
}

func (ctrl Namespace) Upload(ctx context.Context, r *request.NamespaceUpload) (interface{}, error) {
	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	a, err := ctrl.attachment.CreateNamespaceAttachment(
		ctx,
		r.Upload.Filename,
		r.Upload.Size,
		file,
	)
	if err != nil {
		return nil, err
	}

	return makeAttachmentPayload(ctx, a, err)
}

func (ctrl Namespace) Clone(ctx context.Context, r *request.NamespaceClone) (interface{}, error) {
	dup := &types.Namespace{
		Name: r.Name,
		Slug: r.Slug,
	}

	// @todo temporary workaround cause Envoy requires some identifiable thing
	if dup.Slug == "" {
		dup.Slug = fmt.Sprintf("cl_%d", r.NamespaceID)
	}

	nodes, err := ctrl.gatherNodes(ctx, r.NamespaceID)
	if err != nil {
		return nil, err
	}

	decoder := func() (envoyx.NodeSet, error) {
		return nodes, nil
	}

	ns, err := ctrl.namespace.Clone(ctx, r.NamespaceID, dup, decoder)
	if err != nil {
		return nil, err
	}

	// @todo temporary workaround cause Envoy requires some identifiable thing
	if r.Slug == "" {
		ns.Slug = ""
		ns, err = ctrl.namespace.Update(ctx, ns)
		if err != nil {
			return nil, err
		}
	}
	return ctrl.makePayload(ctx, ns, err)
}

func (ctrl Namespace) Export(ctx context.Context, r *request.NamespaceExport) (out interface{}, err error) {
	nodes, err := ctrl.gatherNodes(ctx, r.NamespaceID)
	if err != nil {
		return
	}
	if denied := commands.CallerExportAccess(ctx).Denied(nodes); len(denied) > 0 {
		return nil, errors.Unauthorized("you may not export everything this namespace holds; exporting these is not allowed to you:\n  %s", strings.Join(denied, "\n  "))
	}

	p := envoyx.EncodeParams{
		Type:   envoyx.EncodeTypeIo,
		Params: map[string]any{},
	}

	evsvc := envoyx.Global()
	gg, err := evsvc.Bake(ctx, p, nil, nodes...)
	if err != nil {
		return
	}

	// Archive encoded resources
	buf := bytes.NewBuffer(nil)
	zw := zip.NewWriter(buf)

	f, err := zw.Create(fmt.Sprintf("%s.yaml", r.Filename))
	if err != nil {
		return
	}

	p.Params["writer"] = f
	err = evsvc.Encode(ctx, p, gg)
	if err != nil {
		return
	}

	err = zw.Close()
	if err != nil {
		return
	}

	return ctrl.serveExport(ctx, fmt.Sprintf("%s.zip", r.Filename), bytes.NewReader(buf.Bytes()), nil)
}

func (ctrl Namespace) ImportInit(ctx context.Context, r *request.NamespaceImportInit) (interface{}, error) {
	f, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return ctrl.namespace.ImportInit(ctx, f, r.Upload.Size)
	// return ctrl.namespace.ImportInit(ctx, f, r.Upload.Header.Get("content-type"), r.Upload.Size)
}

// inspectNamespaceImport matches a baked import against the store without
// writing
func inspectNamespaceImport(ctx context.Context, s store.Storer, gg *envoyx.DepGraph, nodes envoyx.NodeSet) (out service.NamespaceImportReview, prune func(context.Context, store.Storer) error, err error) {
	dl := dal.Service()
	r, err := composeEnvoy.ReviewImport(ctx, s, dl, envoyx.Global(), gg, nodes)
	if err != nil {
		return
	}

	out.Creates = r.Creates
	out.Updates = r.Updates
	out.Unresolved = r.Unresolved
	for _, l := range r.Leftovers {
		out.Leftovers = append(out.Leftovers, l.Label())
	}

	prune = func(ctx context.Context, s store.Storer) error {
		return composeEnvoy.PruneLeftovers(ctx, s, dl, r.Leftovers)
	}
	return
}

func (ctrl Namespace) ImportCheck(ctx context.Context, r *request.NamespaceImportCheck) (interface{}, error) {
	return ctrl.namespace.ImportCheck(ctx, r.SessionID, &types.Namespace{Name: r.Name, Slug: r.Slug}, service.NamespaceImportOptions{
		Inspect: inspectNamespaceImport,
	})
}

func (ctrl Namespace) ImportRun(ctx context.Context, r *request.NamespaceImportRun) (interface{}, error) {
	var (
		dup = &types.Namespace{
			Name: r.Name,
			Slug: r.Slug,
		}
	)

	// @todo temporary workaround cause Envoy requires some identifiable thing
	if dup.Slug == "" {
		dup.Slug = fmt.Sprintf("cl_%d", r.SessionID)
	}

	ns, err := ctrl.namespace.ImportRun(ctx, r.SessionID, dup, service.NamespaceImportOptions{
		Update:          r.Update,
		Prune:           r.Prune,
		AllowUnresolved: r.AllowUnresolved,
		Inspect:         inspectNamespaceImport,
	})
	if err != nil {
		return nil, err
	}

	// @todo temporary workaround cause Envoy requires some identifiable thing
	if r.Slug == "" {
		ns.Slug = ""
		ns, err = ctrl.namespace.Update(ctx, ns)
		if err != nil {
			return nil, err
		}
	}
	return ctrl.makePayload(ctx, ns, err)
}

func (ctrl Namespace) serveExport(ctx context.Context, fn string, archive io.ReadSeeker, err error) (interface{}, error) {
	if err != nil {
		return nil, err
	}

	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Add("Content-Disposition", "attachment; filename="+fn)

		http.ServeContent(w, req, fn, time.Now(), archive)
	}, nil
}

func (ctrl *Namespace) TriggerScript(ctx context.Context, r *request.NamespaceTriggerScript) (rsp interface{}, err error) {
	var (
		namespace *types.Namespace
	)

	if namespace, err = ctrl.namespace.FindByID(ctx, r.NamespaceID); err != nil {
		return
	}

	err = corredor.Service().Exec(ctx, r.Script, corredor.ExtendScriptArgs(event.NamespaceOnManual(namespace, nil), r.Args))
	return ctrl.makePayload(ctx, namespace, err)
}

func (ctrl Namespace) makePayload(ctx context.Context, ns *types.Namespace, err error) (*namespacePayload, error) {
	if err != nil || ns == nil {
		return nil, err
	}

	var noCdnjs bool
	if ns.ProjectID != 0 {
		on, err := systemService.ProjectCdnjsAllowed(ctx, systemService.DefaultStore, ns.ProjectID)
		if err != nil {
			return nil, err
		}
		noCdnjs = !on
	}

	return &namespacePayload{
		Namespace: ns,
		NoCdnjs:   noCdnjs,

		CanGrant:           ctrl.ac.CanGrant(ctx),
		CanExportNamespace: ctrl.ac.CanExportNamespace(ctx, ns),
		CanUpdateNamespace: ctrl.ac.CanUpdateNamespace(ctx, ns),
		CanDeleteNamespace: ctrl.ac.CanDeleteNamespace(ctx, ns),
		CanManageNamespace: ctrl.ac.CanManageNamespace(ctx, ns),

		CanCreateModule:  ctrl.ac.CanCreateModuleOnNamespace(ctx, ns),
		CanExportModules: ctrl.ac.CanExportModulesOnNamespace(ctx, ns),
		CanImportModules: ctrl.ac.CanImportModulesOnNamespace(ctx, ns),
		CanCreateChart:   ctrl.ac.CanCreateChartOnNamespace(ctx, ns),
		CanExportCharts:  ctrl.ac.CanExportChartsOnNamespace(ctx, ns),
		CanImportCharts:  ctrl.ac.CanImportChartsOnNamespace(ctx, ns),
		CanCreatePage:    ctrl.ac.CanCreatePageOnNamespace(ctx, ns),
		CanExportPages:   ctrl.ac.CanExportPagesOnNamespace(ctx, ns),
		CanImportPages:   ctrl.ac.CanImportPagesOnNamespace(ctx, ns),
	}, nil
}

func (ctrl Namespace) makeFilterPayload(ctx context.Context, nn types.NamespaceSet, f types.NamespaceFilter, err error) (*namespaceSetPayload, error) {
	if err != nil {
		return nil, err
	}

	nsp := &namespaceSetPayload{Filter: f, Set: make([]*namespacePayload, len(nn))}

	for i := range nn {
		nsp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return nsp, nil
}

func (ctrl Namespace) gatherNodes(ctx context.Context, namespaceID uint64) (resources envoyx.NodeSet, err error) {
	var (
		nsII envoyx.Identifiers
		aux  envoyx.NodeSet
	)

	// Prepare resources
	aux, nsII, err = ctrl.exportCompose(ctx, namespaceID)
	if err != nil {
		return
	}
	resources = append(resources, aux...)

	// Tweak exported resources
	resources = ctrl.tweakExport(ctx, resources, nsII)

	// Agents and chatbots the page blocks name travel by handle
	if err = composeEnvoy.PortablePageBlockRefs(ctx, systemService.DefaultStore, resources); err != nil {
		return
	}

	// Role placeholders and RBAC rules, only for a caller who may read rules
	if ctrl.ac.CanGrant(ctx) {
		aux, err = ctrl.preparePlaceholders(ctx)
		if err != nil {
			return
		}
		resources = append(resources, aux...)

		aux, err = ctrl.exportRBAC(ctx, resources)
		if err != nil {
			return
		}
		resources = append(resources, aux...)
	}

	// Translations
	aux, err = ctrl.exportResourceTranslations(ctx, resources)
	if err != nil {
		return
	}
	resources = append(resources, aux...)

	return
}

func (ctrl Namespace) exportCompose(ctx context.Context, namespaceID uint64) (resources envoyx.NodeSet, nsII envoyx.Identifiers, err error) {
	// - namespace
	n, err := ctrl.namespace.FindByID(ctx, namespaceID)
	if err != nil {
		return
	}

	// @todo this isn't ok, will do for now
	if !ctrl.ac.CanExportNamespace(ctx, n) {
		err = fmt.Errorf("not allowed to export namespace %s", n.Name)
		return
	}

	nsNode, err := composeEnvoy.NamespaceToEnvoyNode(n)
	if err != nil {
		return
	}
	nsII = nsNode.Identifiers
	resources = append(resources, nsNode)

	// - modules
	mm, _, err := ctrl.module.Search(ctx, types.ModuleFilter{NamespaceID: n.ID})
	if err != nil {
		return
	}
	for _, m := range mm {
		var aux *envoyx.Node
		aux, err = composeEnvoy.ModuleToEnvoyNode(m)
		if err != nil {
			return
		}
		resources = append(resources, aux)

		for _, f := range m.Fields {
			aux, err = composeEnvoy.ModuleFieldToEnvoyNode(f)
			if err != nil {
				return
			}
			resources = append(resources, aux)
		}
	}

	// - pages
	pp, _, err := ctrl.page.Search(ctx, types.PageFilter{NamespaceID: n.ID})
	if err != nil {
		return
	}
	for _, p := range pp {
		var aux *envoyx.Node
		aux, err = composeEnvoy.PageToEnvoyNode(p)
		if err != nil {
			return
		}
		resources = append(resources, aux)
	}

	// - page layouts
	ll, _, err := ctrl.pageLayout.Search(ctx, types.PageLayoutFilter{NamespaceID: n.ID})
	if err != nil {
		return
	}
	for _, l := range ll {
		var aux *envoyx.Node
		aux, err = composeEnvoy.PageLayoutToEnvoyNode(l)
		if err != nil {
			return
		}
		resources = append(resources, aux)
	}

	// - charts
	cc, _, err := ctrl.chart.Search(ctx, types.ChartFilter{NamespaceID: n.ID})
	if err != nil {
		return
	}
	for _, c := range cc {
		var aux *envoyx.Node
		aux, err = composeEnvoy.ChartToEnvoyNode(c)
		if err != nil {
			return
		}
		resources = append(resources, aux)
	}
	return
}

func (ctrl Namespace) exportRBAC(ctx context.Context, base envoyx.NodeSet) (resources envoyx.NodeSet, err error) {
	// Prepare RBAC Rules
	rawRules := rbac.Global().Rules()

	resources, err = envoyx.RBACRulesForNodes(rawRules, base...)
	if err != nil {
		return
	}

	return
}

func (ctrl Namespace) exportResourceTranslations(ctx context.Context, base envoyx.NodeSet) (resources envoyx.NodeSet, err error) {
	var (
		lsvc         = locale.Global()
		tags         = lsvc.Tags()
		translations = make([]*locale.ResourceTranslation, 0, 128)

		resKeyTrans map[string]map[string]*locale.ResourceTranslation
	)

	for _, t := range tags {
		resKeyTrans, err = lsvc.LoadResourceTranslations(ctx, t)
		if err != nil {
			return
		}

		for _, keyTrans := range resKeyTrans {
			for _, trans := range keyTrans {
				translations = append(translations, trans)
			}
		}
	}

	resources, err = envoyx.ResourceTranslationsForNodes(systemTypes.FromLocale(translations), base...)
	return
}

func (ctrl Namespace) tweakExport(ctx context.Context, nodes envoyx.NodeSet, nsII envoyx.Identifiers) envoyx.NodeSet {
	nsRef := envoyx.Ref{
		ResourceType: types.NamespaceResourceType,
		Identifiers:  nsII,
		Scope: envoyx.Scope{
			ResourceType: types.NamespaceResourceType,
			Identifiers:  nsII,
		},
	}
	nsNode := envoyx.NodeForRef(nsRef, nodes...)

	// - remove logo and icon references as attachments are not exported by default
	// @todo code in attachment exporting, most likely when we do attachment handling rework
	ns := nsNode.Resource.(*types.Namespace)
	ns.Meta.Icon = ""
	ns.Meta.IconID = 0
	ns.Meta.Logo = ""
	ns.Meta.LogoID = 0
	ns.Meta.LogoEnabled = false

	// - prune resources we won't preserve
	pref := envoyx.Ref{
		ResourceType: automationTypes.WorkflowResourceType,
	}
	for _, n := range nodes {
		n.Prune(pref)
	}

	return nodes
}

func (ctrl Namespace) preparePlaceholders(ctx context.Context) (resources envoyx.NodeSet, err error) {
	rr, _, err := ctrl.role.Search(ctx, systemTypes.RoleFilter{})
	if err != nil {
		return
	}
	var aux *envoyx.Node
	for _, role := range rr {
		aux, err = systemEnvoy.RoleToEnvoyNode(role)
		if err != nil {
			return
		}

		aux.Placeholder = true
		resources = append(resources, aux)
	}

	return
}

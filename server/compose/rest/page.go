package rest

import (
	"context"
	"strings"

	"github.com/crusttech/human/server/compose/rest/request"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/service/event"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/payload"
)

type (
	pagePayload struct {
		*types.Page

		Children []*pagePayload `json:"children,omitempty"`

		CanGrant      bool `json:"canGrant"`
		CanUpdatePage bool `json:"canUpdatePage"`
		CanExportPage bool `json:"canExportPage"`
		CanDeletePage bool `json:"canDeletePage"`
	}

	pageSetPayload struct {
		Filter types.PageFilter `json:"filter"`
		Set    []*pagePayload   `json:"set"`
	}

	pageIconPayload struct {
		*types.PageConfigIcon
	}

	Page struct {
		page interface {
			FindByID(ctx context.Context, namespaceID, pageID uint64) (*types.Page, error)
			FindByHandle(ctx context.Context, namespaceID uint64, handle string) (*types.Page, error)
			FindByPageID(ctx context.Context, namespaceID, pageID uint64) (*types.Page, error)
			FindBySelfID(ctx context.Context, namespaceID, selfID uint64) (pages types.PageSet, f types.PageFilter, err error)
			Search(ctx context.Context, filter types.PageFilter) (set types.PageSet, f types.PageFilter, err error)
			Tree(ctx context.Context, namespaceID uint64) (pages types.PageSet, err error)

			Create(ctx context.Context, page *types.Page) (*types.Page, error)
			Update(ctx context.Context, page *types.Page) (*types.Page, error)
			DeleteByID(ctx context.Context, namespaceID, pageID uint64, pds types.PageChildrenDeleteStrategy) error

			UpdateIcon(ctx context.Context, namespaceID, pageID uint64, icon *types.PageConfigIcon) (out *types.PageConfigIcon, err error)

			Reorder(ctx context.Context, namespaceID, selfID uint64, pageIDs []uint64) error
		}
		locale     service.ResourceTranslationsManagerService
		namespace  service.NamespaceService
		attachment service.AttachmentService
		ac         pageAccessController
	}

	pageAccessController interface {
		CanGrant(context.Context) bool

		CanUpdatePage(context.Context, *types.Page) bool
		CanExportPage(context.Context, *types.Page) bool
		CanManageResourceTranslations(context.Context) bool
		CanDeletePage(context.Context, *types.Page) bool
	}
)

func (Page) New() *Page {
	return &Page{
		page:       service.DefaultPage,
		locale:     service.DefaultResourceTranslation,
		namespace:  service.DefaultNamespace,
		attachment: service.DefaultAttachment,
		ac:         service.DefaultAccessControl,
	}
}

func (ctrl *Page) makeFilter(_ context.Context, r *request.PageList) (f types.PageFilter, err error) {
	f = types.PageFilter{
		NamespaceID: r.NamespaceID,
		ModuleID:    r.ModuleID,
		ParentID:    r.SelfID,
		Labels:      r.Labels,

		Handle: r.Handle,
		Query:  r.Query,
	}

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return
	}

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return
	}

	return
}

func (ctrl *Page) Tree(ctx context.Context, r *request.PageTree) (interface{}, error) {
	tree, err := ctrl.page.Tree(ctx, r.NamespaceID)
	return ctrl.makeTreePayload(ctx, tree, err)
}

func (ctrl *Page) beforeCreate(_ context.Context, res *types.Page, r *request.PageCreate) (err error) {
	// Project-scoped: stamp the owning project so the page is created inside it.
	res.ProjectID = r.ProjectID
	res.Meta = r.Meta

	if len(r.Config) > 2 {
		if err = r.Config.Unmarshal(&res.Config); err != nil {
			return err
		}
	}

	if len(r.Blocks) > 2 {
		if err = r.Blocks.Unmarshal(&res.Blocks); err != nil {
			return err
		}
	}

	return nil
}

func (ctrl *Page) ListTranslations(ctx context.Context, r *request.PageListTranslations) (interface{}, error) {
	if _, err := ctrl.page.FindByID(ctx, r.NamespaceID, r.PageID); err != nil {
		return nil, err
	}

	return ctrl.locale.Page(ctx, r.NamespaceID, r.PageID)
}

func (ctrl *Page) UpdateTranslations(ctx context.Context, r *request.PageUpdateTranslations) (interface{}, error) {
	page, err := ctrl.page.FindByID(ctx, r.NamespaceID, r.PageID)
	if err != nil {
		return nil, err
	}

	if !ctrl.ac.CanUpdatePage(ctx, page) && !ctrl.ac.CanManageResourceTranslations(ctx) {
		return nil, service.PageErrNotAllowedToUpdate()
	}

	// page and its layouts
	layouts := strings.TrimSuffix(types.PageLayoutResourceTranslation(page.NamespaceID, page.ID, 0), "0")
	if err = checkTranslatedResources(r.Translations, page.ResourceTranslation(), layouts); err != nil {
		return nil, err
	}

	return api.OK(), ctrl.locale.Upsert(ctx, r.Translations)
}

func (ctrl *Page) Reorder(ctx context.Context, r *request.PageReorder) (interface{}, error) {
	return api.OK(), ctrl.page.Reorder(ctx, r.NamespaceID, r.SelfID, payload.ParseUint64s(r.PageIDs))
}

func (ctrl *Page) beforeUpdate(_ context.Context, res *types.Page, r *request.PageUpdate) (err error) {
	res.Meta = r.Meta

	if len(r.Config) > 2 {
		// Process config if it was included in the request
		// if not, do not assume that config has been removed!
		if err = r.Config.Unmarshal(&res.Config); err != nil {
			return err
		}
	}

	if len(r.Blocks) > 2 {
		// Process blocks if they were included in the request
		// if not, do not assume that blocks were removed!
		if err = r.Blocks.Unmarshal(&res.Blocks); err != nil {
			return err
		}
	}

	return nil
}

func (ctrl *Page) Delete(ctx context.Context, r *request.PageDelete) (interface{}, error) {
	var strategy types.PageChildrenDeleteStrategy

	switch aux := types.PageChildrenDeleteStrategy(r.Strategy); aux {
	case types.PageChildrenOnDeleteForce,
		types.PageChildrenOnDeleteRebase,
		types.PageChildrenOnDeleteCascade:
		strategy = aux
	default:
		strategy = types.PageChildrenOnDeleteAbort
	}

	return api.OK(), ctrl.page.DeleteByID(ctx, r.NamespaceID, r.PageID, strategy)
}

func (ctrl *Page) Upload(ctx context.Context, r *request.PageUpload) (interface{}, error) {
	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}

	defer file.Close()

	a, err := ctrl.attachment.CreatePageAttachment(
		ctx,
		r.NamespaceID,
		r.Upload.Filename,
		r.Upload.Size,
		file,
		r.PageID,
	)

	return makeAttachmentPayload(ctx, a, err)
}

func (ctrl *Page) TriggerScript(ctx context.Context, r *request.PageTriggerScript) (rsp interface{}, err error) {
	var (
		page      *types.Page
		namespace *types.Namespace
	)

	if page, err = ctrl.page.FindByID(ctx, r.NamespaceID, r.PageID); err != nil {
		return
	}
	if namespace, err = ctrl.namespace.FindByID(ctx, r.NamespaceID); err != nil {
		return
	}

	// @todo implement same behaviour as we have on record - page+oldPage
	err = corredor.Service().Exec(ctx, r.Script, corredor.ExtendScriptArgs(event.PageOnManual(page, page, namespace, nil), r.Args))
	return ctrl.makePayload(ctx, page, err)
}

func (ctrl *Page) UpdateIcon(ctx context.Context, r *request.PageUpdateIcon) (interface{}, error) {
	var (
		err  error
		icon = &types.PageConfigIcon{
			Type: r.Type,
			Src:  r.Source,
			Style: func() map[string]string {
				style := make(map[string]string, len(r.Style))
				for k, v := range r.Style {
					if v.Val != "" {
						style[k] = v.Val
					} else if len(v.Values) > 0 {
						style[k] = strings.Join(v.Values, ",")
					}
				}
				return style
			}(),
		}
	)

	icon, err = ctrl.page.UpdateIcon(ctx, r.NamespaceID, r.PageID, icon)
	return ctrl.makeIconPayload(ctx, icon, err)
}

func (ctrl Page) makePayload(ctx context.Context, c *types.Page, err error) (*pagePayload, error) {
	if err != nil || c == nil {
		return nil, err
	}

	return &pagePayload{
		Page: c,

		CanGrant: ctrl.ac.CanGrant(ctx),

		CanUpdatePage: ctrl.ac.CanUpdatePage(ctx, c),
		CanExportPage: ctrl.ac.CanExportPage(ctx, c),
		CanDeletePage: ctrl.ac.CanDeletePage(ctx, c),
	}, nil
}

func (ctrl Page) makeIconPayload(_ context.Context, i *types.PageConfigIcon, err error) (*pageIconPayload, error) {
	if err != nil || i == nil {
		return nil, err
	}

	return &pageIconPayload{
		PageConfigIcon: i,
	}, nil
}

func (ctrl Page) makeTreePayload(ctx context.Context, pp types.PageSet, err error) ([]*pagePayload, error) {
	if err != nil {
		return nil, err
	}

	set := make([]*pagePayload, len(pp))

	for i := range pp {
		set[i], err = ctrl.makePayload(ctx, pp[i], nil)
		if err != nil {
			return nil, err
		}

		if len(pp[i].Children) > 0 {
			set[i].Children, err = ctrl.makeTreePayload(ctx, pp[i].Children, nil)
			if err != nil {
				return nil, err
			}
		}
	}

	return set, nil
}

func (ctrl Page) makeFilterPayload(ctx context.Context, nn types.PageSet, f types.PageFilter, err error) (*pageSetPayload, error) {
	if err != nil {
		return nil, err
	}

	modp := &pageSetPayload{Filter: f, Set: make([]*pagePayload, len(nn))}

	for i := range nn {
		modp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return modp, nil
}

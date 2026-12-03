package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/corredor"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/flag"
	"github.com/crusttech/human/server/system/customapp"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/service/event"
	"github.com/crusttech/human/server/system/types"
)

type (
	Application struct {
		application applicationService
		attachment  service.AttachmentService
		ac          applicationAccessController
	}

	applicationService interface {
		FindByID(ctx context.Context, ID uint64) (app *types.Application, err error)
		Search(ctx context.Context, filter types.ApplicationFilter) (aa types.ApplicationSet, f types.ApplicationFilter, err error)
		Create(ctx context.Context, new *types.Application) (app *types.Application, err error)
		Update(ctx context.Context, upd *types.Application) (app *types.Application, err error)
		DeleteByID(ctx context.Context, ID uint64) (err error)
		UndeleteByID(ctx context.Context, ID uint64) (err error)
		Reorder(ctx context.Context, order []uint64) (err error)
		Flag(ctx context.Context, app *types.Application, ownedBy uint64, f string) error
		Unflag(ctx context.Context, app *types.Application, ownedBy uint64, f string) error
		SetSource(ctx context.Context, app *types.Application, source string, meta *types.ApplicationSourceMeta) error
		SetPublic(ctx context.Context, app *types.Application, settings *types.ApplicationPublic, regenerate bool) (*types.Application, error)
		Link(ctx context.Context, ID uint64, projectID uint64) (*types.Application, error)
		Unlink(ctx context.Context, ID uint64) (*types.Application, error)
	}

	applicationAccessController interface {
		CanGrant(context.Context) bool

		CanAccessApplication(context.Context, *types.Application) bool
		CanUpdateApplication(context.Context, *types.Application) bool
		CanExportApplication(context.Context, *types.Application) bool
		CanDeleteApplication(context.Context, *types.Application) bool
		CanManageSourceOnApplication(context.Context, *types.Application) bool
		CanManagePublicOnApplication(context.Context, *types.Application) bool
	}

	applicationPayload struct {
		*types.Application

		CanGrant                     bool `json:"canGrant"`
		CanAccessApplication         bool `json:"canAccessApplication"`
		CanUpdateApplication         bool `json:"canUpdateApplication"`
		CanExportApplication         bool `json:"canExportApplication"`
		CanDeleteApplication         bool `json:"canDeleteApplication"`
		CanManageSourceOnApplication bool `json:"canManageSourceOnApplication"`
		CanManagePublicOnApplication bool `json:"canManagePublicOnApplication"`
	}

	// The one response that carries a custom application's HTML.
	applicationSourcePayload struct {
		ApplicationID uint64            `json:"applicationID,string"`
		Source        string            `json:"source"`
		SourceMeta    *servedSourceMeta `json:"sourceMeta,omitempty"`
	}

	// servedSourceMeta is the declaration as the sandbox is built from it:
	// what the page declared, and whether its project version has switched
	// cdnjs off.
	servedSourceMeta struct {
		*types.ApplicationSourceMeta
		NoCdnjs bool `json:"noCdnjs,omitempty"`
	}

	// The public settings and the key of the link, to whoever may change them;
	// the list and read payloads never carry either.
	applicationPublicPayload struct {
		ApplicationID uint64 `json:"applicationID,string"`
		*types.ApplicationPublic
		Key string `json:"key,omitempty"`
	}

	applicationSetPayload struct {
		Filter types.ApplicationFilter `json:"filter"`
		Set    []*applicationPayload   `json:"set"`
	}
)

func (Application) New() *Application {
	return &Application{
		application: service.DefaultApplication,
		attachment:  service.DefaultAttachment,
		ac:          service.DefaultAccessControl,
	}
}

// makeFilter builds the search filter for the generated List controller.
func (ctrl Application) makeFilter(ctx context.Context, r *request.ApplicationList) (types.ApplicationFilter, error) {
	var (
		err error
		f   = types.ApplicationFilter{
			Name:     r.Name,
			Query:    r.Query,
			Labels:   r.Labels,
			Flags:    r.Flags,
			IncFlags: r.IncFlags,

			ProjectID: r.ProjectID,

			Deleted: filter.State(r.Deleted),
		}
	)

	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return f, err
	}

	f.IncTotal = r.IncTotal

	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return f, err
	}

	return f, nil
}

// beforeCreate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Create controller
// already mapped the plain-value params.
func (ctrl Application) beforeCreate(ctx context.Context, res *types.Application, r *request.ApplicationCreate) error {
	res.Labels = r.Labels

	if r.Meta != nil {
		res.Meta = &types.ApplicationMeta{}
		if err := r.Meta.Unmarshal(res.Meta); err != nil {
			return err
		}
	}

	if r.Unify != nil {
		res.Unify = &types.ApplicationUnify{}
		if err := r.Unify.Unmarshal(res.Unify); err != nil {
			return err
		}
	}

	return nil
}

// beforeUpdate fills the complex/hook-managed fields onto the resource
// before it is handed to the service. The generated Update controller
// already mapped the plain-value params (and ID/UpdatedAt).
func (ctrl Application) beforeUpdate(ctx context.Context, res *types.Application, r *request.ApplicationUpdate) error {
	res.Labels = r.Labels

	if r.Meta != nil {
		res.Meta = &types.ApplicationMeta{}
		if err := r.Meta.Unmarshal(res.Meta); err != nil {
			return err
		}
	}

	if r.Unify != nil {
		res.Unify = &types.ApplicationUnify{}
		if err := r.Unify.Unmarshal(res.Unify); err != nil {
			return err
		}
	}

	return nil
}

// Read is kept as a custom method because the generated Read cannot
// reproduce the flag.Load post-load enrichment: it depends on r.IncFlags
// (only available on the request) and cannot be folded into makePayload,
// which has no access to the request. The generator's Read does not call
// an afterRead hook, so this enrichment must stay here to preserve behavior.
func (ctrl *Application) Read(ctx context.Context, r *request.ApplicationRead) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return ctrl.makePayload(ctx, app, err)
	}

	err = flag.Load(ctx, service.DefaultStore, r.IncFlags, auth.GetIdentityFromContext(ctx).Identity(), app)
	return ctrl.makePayload(ctx, app, err)
}

// SourceRead hands out the HTML to whoever may open the application, and that
// of a disabled or deleted one only to whoever may change it; the list and read
// payloads never carry it.
func (ctrl *Application) SourceRead(ctx context.Context, r *request.ApplicationSourceRead) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return nil, err
	}

	if !service.CanReadApplicationSource(ctx, ctrl.ac, app) {
		return nil, service.ApplicationErrNotAllowedToRead()
	}

	out := &applicationSourcePayload{ApplicationID: app.ID, Source: app.Source}
	if app.SourceMeta != nil {
		out.SourceMeta = &servedSourceMeta{ApplicationSourceMeta: app.SourceMeta}
	}
	if app.ProjectID != 0 {
		on, err := service.ProjectCdnjsAllowed(ctx, service.DefaultStore, app.ProjectID)
		if err != nil {
			return nil, err
		}
		if !on {
			if out.SourceMeta == nil {
				out.SourceMeta = &servedSourceMeta{ApplicationSourceMeta: &types.ApplicationSourceMeta{}}
			}
			out.SourceMeta.NoCdnjs = true
		}
	}
	return out, nil
}

func (ctrl *Application) SourceSet(ctx context.Context, r *request.ApplicationSourceSet) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return nil, err
	}

	meta := &types.ApplicationSourceMeta{
		Namespace:   r.Namespace,
		Modules:     r.Modules,
		Writes:      r.Writes,
		Deletes:     r.Deletes,
		Origins:     r.Origins,
		Automations: r.Automations,
		Chatbots:    r.Chatbots,

		AskWrites:      r.AskWrites,
		AskDeletes:     r.AskDeletes,
		AskAutomations: r.AskAutomations,
		AskLinks:       r.AskLinks,
		Links:          r.Links,
		Fullscreen:     r.Fullscreen,
	}

	if err = customapp.Resolve(ctx, meta); err != nil {
		return nil, err
	}

	if err = ctrl.application.SetSource(ctx, app, r.Source, meta); err != nil {
		return nil, err
	}

	app, err = ctrl.application.FindByID(ctx, r.ApplicationID)
	return ctrl.makePayload(ctx, app, err)
}

func (ctrl *Application) PublicRead(ctx context.Context, r *request.ApplicationPublicRead) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return nil, err
	}

	if !ctrl.ac.CanManagePublicOnApplication(ctx, app) {
		return nil, service.ApplicationErrNotAllowedToManagePublic()
	}

	return publicPayload(app), nil
}

func (ctrl *Application) PublicSet(ctx context.Context, r *request.ApplicationPublicSet) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return nil, err
	}

	app, err = ctrl.application.SetPublic(ctx, app, &types.ApplicationPublic{
		Enabled:         r.Enabled,
		RunAs:           r.RunAs,
		CallsPerMinute:  r.CallsPerMinute,
		WritesPerMinute: r.WritesPerMinute,
	}, r.Regenerate)
	if err != nil {
		return nil, err
	}

	return publicPayload(app), nil
}

// Bridge answers one call of a custom app's page for the signed-in viewer, as
// them. The declaration comes from the shell showing the page — an
// application's stored one, a Custom block's options, or the one an editor's
// Preview holds — since the page itself cannot reach the shell; whatever a
// viewer sends, the call stays within their own permissions.
func (ctrl *Application) Bridge(ctx context.Context, r *request.ApplicationBridge) (interface{}, error) {
	if !auth.GetIdentityFromContext(ctx).Valid() {
		return nil, service.ApplicationErrNotAllowedToRead()
	}

	meta := &types.ApplicationSourceMeta{}
	if err := json.Unmarshal(r.Meta, meta); err != nil {
		return nil, fmt.Errorf("the page's declaration could not be read: %w", err)
	}

	where := customapp.Where{}
	if len(r.Where) > 0 {
		if err := json.Unmarshal(r.Where, &where); err != nil {
			return nil, fmt.Errorf("where the page is shown could not be read: %w", err)
		}
	}

	return customapp.RunAt(ctx, meta, r.Op, r.Args, where)
}

// PublicCheck answers what the user an application runs as — or the one named
// instead, who the caller may impersonate — may do with each module its page
// declares.
func (ctrl *Application) PublicCheck(ctx context.Context, r *request.ApplicationPublicCheck) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return nil, err
	}

	return customapp.CheckFor(ctx, app, r.RunAs)
}

func publicPayload(app *types.Application) *applicationPublicPayload {
	settings := app.Public
	if settings == nil {
		settings = &types.ApplicationPublic{}
	}
	return &applicationPublicPayload{ApplicationID: app.ID, ApplicationPublic: settings, Key: app.PublicKey}
}

func (ctrl *Application) Link(ctx context.Context, r *request.ApplicationLink) (interface{}, error) {
	app, err := ctrl.application.Link(ctx, r.ApplicationID, r.ProjectID)
	return ctrl.makePayload(ctx, app, err)
}

func (ctrl *Application) Unlink(ctx context.Context, r *request.ApplicationUnlink) (interface{}, error) {
	app, err := ctrl.application.Unlink(ctx, r.ApplicationID)
	return ctrl.makePayload(ctx, app, err)
}

func (ctrl *Application) Upload(ctx context.Context, r *request.ApplicationUpload) (interface{}, error) {
	file, err := r.Upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	a, err := ctrl.attachment.CreateApplicationAttachment(
		ctx,
		r.Upload.Filename,
		r.Upload.Size,
		file,
		nil,
	)
	if err != nil {
		return nil, err
	}

	return makeAttachmentPayload(ctx, a, err)
}

func (ctrl *Application) TriggerScript(ctx context.Context, r *request.ApplicationTriggerScript) (rsp interface{}, err error) {
	var (
		application *types.Application
	)

	if application, err = ctrl.application.FindByID(ctx, r.ApplicationID); err != nil {
		return
	}

	// @todo implement same behaviour as we have on record - Application+oldApplication
	err = corredor.Service().Exec(ctx, r.Script, corredor.ExtendScriptArgs(event.ApplicationOnManual(application, application), r.Args))
	return application, err
}

func (ctrl *Application) Reorder(ctx context.Context, r *request.ApplicationReorder) (interface{}, error) {
	order := make([]uint64, len(r.ApplicationIDs))

	for i, aid := range r.ApplicationIDs {
		parsed, err := strconv.ParseUint(aid, 10, 64)
		if err != nil {
			return nil, err
		}

		order[i] = parsed
	}

	return api.OK(), ctrl.application.Reorder(ctx, order)
}

func (ctrl *Application) FlagCreate(ctx context.Context, r *request.ApplicationFlagCreate) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return nil, err
	}

	return api.OK(), ctrl.application.Flag(ctx, app, r.OwnedBy, r.Flag)

}

func (ctrl *Application) FlagDelete(ctx context.Context, r *request.ApplicationFlagDelete) (interface{}, error) {
	app, err := ctrl.application.FindByID(ctx, r.ApplicationID)
	if err != nil {
		return nil, err
	}

	return api.OK(), ctrl.application.Unflag(ctx, app, r.OwnedBy, r.Flag)
}

func (ctrl Application) makePayload(ctx context.Context, m *types.Application, err error) (*applicationPayload, error) {
	if err != nil || m == nil {
		return nil, err
	}

	return &applicationPayload{
		Application: m,

		CanGrant: ctrl.ac.CanGrant(ctx),

		CanAccessApplication: ctrl.ac.CanAccessApplication(ctx, m),
		CanUpdateApplication: ctrl.ac.CanUpdateApplication(ctx, m),
		CanExportApplication: ctrl.ac.CanExportApplication(ctx, m),
		CanDeleteApplication: ctrl.ac.CanDeleteApplication(ctx, m),

		CanManageSourceOnApplication: ctrl.ac.CanManageSourceOnApplication(ctx, m),
		CanManagePublicOnApplication: ctrl.ac.CanManagePublicOnApplication(ctx, m),
	}, nil
}

func (ctrl Application) makeFilterPayload(ctx context.Context, nn types.ApplicationSet, f types.ApplicationFilter, err error) (*applicationSetPayload, error) {
	if err != nil {
		return nil, err
	}

	msp := &applicationSetPayload{Filter: f, Set: make([]*applicationPayload, len(nn))}

	for i := range nn {
		msp.Set[i], _ = ctrl.makePayload(ctx, nn[i], nil)
	}

	return msp, nil
}

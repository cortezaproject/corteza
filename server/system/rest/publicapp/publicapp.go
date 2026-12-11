// Package publicapp serves a custom application to anyone with its public
// link: the page, and its bridge calls run as the application's run-as user.
//
// Mounted outside the token validators: a visitor has no session. What a call
// may reach is decided by the application's public settings, its declaration
// (customapp.Run) and the run-as user's permissions, in that order.
package publicapp

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"

	"github.com/go-chi/chi/v5"

	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/customapp"
	sysService "github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// maxCallBody bounds one bridge call: a file upload's 10 MB as a data: URL.
const maxCallBody = 14 << 20

// writeOps are the calls counted against an app's writes-per-minute as well.
var writeOps = []string{"records.create", "records.update", "records.delete", "files.upload", "automation.run"}

var errUnavailable = errors.New("this app is not available")

type Controller struct {
	store   store.Storer
	limiter *limiter
}

func New(s store.Storer) *Controller {
	return &Controller{store: s, limiter: newLimiter()}
}

func (c *Controller) MountRoutes(r chi.Router) {
	r.Route("/public/v1/apps/{key}", func(r chi.Router) {
		r.Get("/source", c.source)
		r.Post("/bridge", c.bridge)
	})
}

// sourcePayload is what the public shell needs to show the page: the HTML and
// the parts of the declaration the shell itself acts on.
type sourcePayload struct {
	Name       string   `json:"name"`
	Source     string   `json:"source"`
	Namespace  string   `json:"namespace,omitempty"`
	Origins    []string `json:"origins,omitempty"`
	Chatbots   []string `json:"chatbots,omitempty"`
	Modules    []string `json:"modules,omitempty"`
	Writes     []string `json:"writes,omitempty"`
	Deletes    []string `json:"deletes,omitempty"`
	Automation []string `json:"automations,omitempty"`
	AskLinks   string   `json:"askLinks,omitempty"`
	Links      bool     `json:"links,omitempty"`

	// Whether the app's project version has switched cdnjs off.
	NoCdnjs bool `json:"noCdnjs,omitempty"`

	// The instance's saved palettes, as the webapp reads them from
	// ui.studio.themes: a visitor cannot read settings.
	Themes any `json:"themes,omitempty"`
}

func (c *Controller) source(w http.ResponseWriter, r *http.Request) {
	app, _, err := c.resolve(r)
	if err != nil {
		reply(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}

	out := sourcePayload{Name: app.Name, Source: app.Source}
	if settings := sysService.CurrentSettings; settings != nil {
		out.Themes = settings.UI.Studio.Themes
	}
	if app.Unify != nil && app.Unify.Name != "" {
		out.Name = app.Unify.Name
	}
	if m := app.SourceMeta; m != nil {
		out.Namespace, out.Origins, out.Chatbots = m.Namespace, m.Origins, m.Chatbots
		out.Modules, out.Writes, out.Deletes, out.Automation = m.Modules, m.Writes, m.Deletes, m.Automations
		out.AskLinks, out.Links = m.AskLinks, m.Links
	}
	if app.ProjectID != 0 {
		on, err := sysService.ProjectCdnjsAllowed(r.Context(), c.store, app.ProjectID)
		if err != nil {
			reply(w, http.StatusInternalServerError, map[string]any{"error": "the app could not be loaded"})
			return
		}
		out.NoCdnjs = !on
	}

	w.Header().Set("Cache-Control", "no-store")
	reply(w, http.StatusOK, map[string]any{"response": out})
}

type call struct {
	Op   string          `json:"op"`
	Args json.RawMessage `json:"args"`
}

func (c *Controller) bridge(w http.ResponseWriter, r *http.Request) {
	app, ctx, err := c.resolve(r)
	if err != nil {
		reply(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}

	var in call
	if err = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCallBody)).Decode(&in); err != nil || in.Op == "" {
		reply(w, http.StatusBadRequest, map[string]any{"error": "a call is {op, args}"})
		return
	}

	if !c.limiter.allow(app, clientAddress(r), slices.Contains(writeOps, in.Op)) {
		reply(w, http.StatusTooManyRequests, map[string]any{"error": "too many requests"})
		return
	}

	result, err := customapp.Run(ctx, app.SourceMeta, in.Op, in.Args)
	if err != nil {
		reply(w, http.StatusOK, map[string]any{"error": err.Error()})
		return
	}

	reply(w, http.StatusOK, map[string]any{"result": result})
}

// resolve finds the application a key names and the context its calls run
// in. Anything not open to the public answers the same as an unknown key.
func (c *Controller) resolve(r *http.Request) (*types.Application, context.Context, error) {
	svcCtx := auth.SetIdentityToContext(r.Context(), auth.ServiceUser())

	app, err := store.LookupApplicationByPublicKey(svcCtx, c.store, chi.URLParam(r, "key"))
	if err != nil || !IsOpen(app) {
		return nil, nil, errUnavailable
	}

	if app.ProjectID != 0 {
		p, err := store.LookupProjectByID(svcCtx, c.store, app.ProjectID)
		if err != nil || !projectOpen(p) {
			return nil, nil, errUnavailable
		}
	}

	u, err := store.LookupUserByID(svcCtx, c.store, app.Public.RunAs)
	if err != nil || u == nil || u.DeletedAt != nil || u.SuspendedAt != nil {
		return nil, nil, errUnavailable
	}

	return app, sysService.ImpersonateServiceAccount(r.Context(), c.store, u.ID), nil
}

// IsOpen tells whether an application may be opened by its public link.
func IsOpen(app *types.Application) bool {
	return app != nil &&
		app.DeletedAt == nil &&
		app.Enabled &&
		app.Unify != nil && app.Unify.Kind == sysService.ApplicationKindCustom &&
		app.Public != nil && app.Public.Enabled && app.Public.RunAs != 0 &&
		app.PublicKey != ""
}

// projectOpen tells whether an application's project version is in service:
// neither archived nor deleted.
func projectOpen(p *types.Project) bool {
	return p != nil && p.ArchivedAt == nil && p.DeletedAt == nil
}

// clientAddress is the request's client IP, without a port.
func clientAddress(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

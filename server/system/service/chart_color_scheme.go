package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	intAuth "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// ChartColorSchemesSetting is where the instance keeps its own chart palettes.
const ChartColorSchemesSetting = "ui.charts.colorSchemes"

var chartColorHex = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

type (
	chartColorSchemeAccess interface {
		CanManageSettings(context.Context) bool
		CanUpdateProject(context.Context, *types.Project) bool
		CanBuildInProject(context.Context, uint64) bool
	}

	chartColorSchemeSettings interface {
		Get(ctx context.Context, name string, ownedBy uint64) (*types.SettingValue, error)
		Set(ctx context.Context, v *types.SettingValue) error
	}

	// chartColorScheme manages the instance's chart palettes. They are one
	// settings value, which only a settings manager may write; a palette tied to
	// a project is instead written for whoever may build in that project, so
	// the service checks that and then writes the setting as the system.
	chartColorScheme struct {
		ac       chartColorSchemeAccess
		store    store.Projects
		settings chartColorSchemeSettings
		nextID   func() uint64
	}

	// ChartColorSchemeFilter narrows a listing to the palettes a chart in a
	// project may use: those tied to no project, and those tied to this one.
	ChartColorSchemeFilter struct {
		ProjectID uint64
	}
)

func ChartColorScheme(ac chartColorSchemeAccess, s store.Projects, settings chartColorSchemeSettings) *chartColorScheme {
	return &chartColorScheme{ac: ac, store: s, settings: settings, nextID: nextID}
}

// List returns the palettes a chart in the filter's project may use, in the
// order they are stored. Every user is served them with the settings, so
// listing takes no permission.
func (svc *chartColorScheme) List(ctx context.Context, f ChartColorSchemeFilter) ([]types.ChartColorScheme, error) {
	all, err := svc.load(ctx)
	if err != nil {
		return nil, err
	}

	root := svc.root(ctx, f.ProjectID)
	out := make([]types.ChartColorScheme, 0, len(all))
	for _, s := range all {
		if s.ProjectID == 0 || s.ProjectID == root {
			out = append(out, s)
		}
	}
	return out, nil
}

// Find returns one palette by its ID.
func (svc *chartColorScheme) Find(ctx context.Context, id string) (*types.ChartColorScheme, error) {
	all, err := svc.load(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range all {
		if s.ID == id {
			return &s, nil
		}
	}
	return nil, errors.NotFound("chart colour scheme %q does not exist", id)
}

// Create adds a palette. A project ID ties it to that project's root; without
// one it is offered everywhere and needs settings management.
func (svc *chartColorScheme) Create(ctx context.Context, s types.ChartColorScheme) (*types.ChartColorScheme, error) {
	if err := checkChartColorScheme(s); err != nil {
		return nil, err
	}

	s.ProjectID = svc.root(ctx, s.ProjectID)
	if err := svc.canWrite(ctx, s.ProjectID); err != nil {
		return nil, err
	}

	all, err := svc.load(ctx)
	if err != nil {
		return nil, err
	}

	s.ID = "custom-" + strconv.FormatUint(svc.nextID(), 10)
	s.Name = strings.TrimSpace(s.Name)
	all = append(all, s)

	if err = svc.save(ctx, all); err != nil {
		return nil, err
	}
	return &s, nil
}

// Update changes a palette's name and colours; the project it is tied to
// stays as it is.
func (svc *chartColorScheme) Update(ctx context.Context, upd types.ChartColorScheme) (*types.ChartColorScheme, error) {
	if err := checkChartColorScheme(upd); err != nil {
		return nil, err
	}

	all, err := svc.load(ctx)
	if err != nil {
		return nil, err
	}

	for i := range all {
		if all[i].ID != upd.ID {
			continue
		}
		if err = svc.canWrite(ctx, all[i].ProjectID); err != nil {
			return nil, err
		}

		all[i].Name = strings.TrimSpace(upd.Name)
		all[i].Colors = upd.Colors
		if err = svc.save(ctx, all); err != nil {
			return nil, err
		}
		out := all[i]
		return &out, nil
	}

	return nil, errors.NotFound("chart colour scheme %q does not exist", upd.ID)
}

// Delete removes a palette. A chart still naming it draws in the default
// palette, as it does for any scheme that resolves to nothing.
func (svc *chartColorScheme) Delete(ctx context.Context, id string) error {
	all, err := svc.load(ctx)
	if err != nil {
		return err
	}

	for i := range all {
		if all[i].ID != id {
			continue
		}
		if err = svc.canWrite(ctx, all[i].ProjectID); err != nil {
			return err
		}
		return svc.save(ctx, append(all[:i], all[i+1:]...))
	}

	return errors.NotFound("chart colour scheme %q does not exist", id)
}

// canWrite: a palette offered everywhere is the settings manager's; a
// project's palette is anyone's who may update or build in that project.
func (svc *chartColorScheme) canWrite(ctx context.Context, projectID uint64) error {
	if projectID == 0 {
		if !svc.ac.CanManageSettings(ctx) {
			return errors.Unauthorized("not allowed to manage the instance's chart colour schemes; a scheme for every namespace needs permission to manage settings")
		}
		return nil
	}

	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return err
	}
	if svc.ac.CanUpdateProject(ctx, p) || svc.ac.CanBuildInProject(ctx, p.ID) {
		return nil
	}
	return errors.Unauthorized("not allowed to change chart colour schemes of project %d", projectID)
}

// root is the root of the project an ID names, so a palette made in any
// revision belongs to all of them; zero stays zero.
func (svc *chartColorScheme) root(ctx context.Context, projectID uint64) uint64 {
	return rootProjectID(ctx, svc.store, projectID)
}

// load reads the whole list as the system: every user is served it with the
// settings already, and a project builder need not read settings to see it.
func (svc *chartColorScheme) load(ctx context.Context) ([]types.ChartColorScheme, error) {
	v, err := svc.settings.Get(asSystem(ctx), ChartColorSchemesSetting, 0)
	if err != nil {
		return nil, err
	}

	out := []types.ChartColorScheme{}
	if v == nil || v.IsNull() {
		return out, nil
	}
	if err = json.Unmarshal(v.Value, &out); err != nil {
		return nil, fmt.Errorf("%s does not hold a list of chart colour schemes: %w", ChartColorSchemesSetting, err)
	}
	return out, nil
}

// save writes the whole list. The permission was checked per palette, so the
// write itself is the system's: a project builder may change their project's
// palettes without managing settings.
func (svc *chartColorScheme) save(ctx context.Context, all []types.ChartColorScheme) error {
	value, err := json.Marshal(all)
	if err != nil {
		return err
	}

	return svc.settings.Set(asSystem(ctx), &types.SettingValue{Name: ChartColorSchemesSetting, Value: value})
}

func asSystem(ctx context.Context) context.Context {
	return intAuth.SetIdentityToContext(ctx, intAuth.ServiceUser())
}

func checkChartColorScheme(s types.ChartColorScheme) error {
	if strings.TrimSpace(s.Name) == "" {
		return errors.InvalidData("a chart colour scheme needs a name")
	}
	if len(s.Colors) == 0 {
		return errors.InvalidData("a chart colour scheme needs at least one colour")
	}
	for i, c := range s.Colors {
		if !chartColorHex.MatchString(c) {
			return errors.InvalidData("colour %d is %q, which is not a hex colour such as \"#4E79A7\"", i+1, c)
		}
	}
	return nil
}

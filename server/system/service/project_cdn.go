package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// The CRUD method bodies and the access-controller interface are generated in
// project_cdn.gen.go from system/project_cdn.cue; this file holds the
// constructor, the service contract, the hooks the generated CRUD calls and
// the version's cdnjs switch.

type (
	ProjectCdnService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectCdn, error)
		Search(ctx context.Context, f types.ProjectCdnFilter) (types.ProjectCdnSet, types.ProjectCdnFilter, error)
		Create(ctx context.Context, p *types.ProjectCdn) (*types.ProjectCdn, error)
		Update(ctx context.Context, p *types.ProjectCdn) (*types.ProjectCdn, error)
		DeleteByID(ctx context.Context, id uint64) error

		// Cdnjs switches cdnjs on or off for a project draft.
		Cdnjs(ctx context.Context, projectID uint64, allowed bool) (*types.Project, error)
		// CdnjsAllowed reports whether a version's code may load from cdnjs.
		CdnjsAllowed(ctx context.Context, projectID uint64) (bool, error)
		// Uses is what of a version's own code names each origin.
		Uses(ctx context.Context, projectID uint64) (map[string][]types.ProjectCdnUse, error)
	}
)

func ProjectCdn() *projectCdn {
	return &projectCdn{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
	}
}

// guard keeps a published version's CDNs as they were published.
func (svc *projectCdn) guard(ctx context.Context, res *types.ProjectCdn) error {
	return guardProjectWritable(ctx, svc.store, res.ProjectID)
}

// beforeCreate validates the CDN against its project and resolves the owning
// tenant from it.
func (svc *projectCdn) beforeCreate(ctx context.Context, new *types.ProjectCdn) error {
	if new.ProjectID == 0 {
		return ProjectCdnErrMissingProject()
	}
	if err := guardProjectWritable(ctx, svc.store, new.ProjectID); err != nil {
		return err
	}

	p, err := loadProject(ctx, svc.store, new.ProjectID)
	if err != nil {
		return err
	}

	if err = svc.normalize(ctx, p, new, nil); err != nil {
		return err
	}

	new.TenantID = p.TenantID
	new.CreatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// beforeUpdate validates the CDN and takes the meta as sent, so an emptied
// field is cleared. The generated Update copies the plain columns afterwards.
func (svc *projectCdn) beforeUpdate(ctx context.Context, upd, existing *types.ProjectCdn) error {
	p, err := loadProject(ctx, svc.store, existing.ProjectID)
	if err != nil {
		return err
	}

	upd.ProjectID = existing.ProjectID
	if err = svc.normalize(ctx, p, upd, existing); err != nil {
		return err
	}

	existing.Meta = upd.Meta
	upd.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

func (svc *projectCdn) beforeDelete(ctx context.Context, res *types.ProjectCdn) error {
	res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
	return nil
}

// normalize trims what was sent and checks it: a name; at least one host, each
// an exact https origin, none of them cdnjs and none listed by another CDN of
// the version; a known status, awaiting when unset, an approved or declined
// one naming the project member who decided it and a declined one why; an AI
// system of the version's own, kept only while the CDN is marked as serving
// one; and named assets. The decision date is set when the decision changes.
func (svc *projectCdn) normalize(ctx context.Context, p *types.Project, c, was *types.ProjectCdn) error {
	if c.Name = strings.TrimSpace(c.Name); c.Name == "" {
		return ProjectCdnErrMissingName()
	}

	m := &c.Meta
	for _, h := range m.Hosts {
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(h), "/"), types.CdnjsOrigin) {
			return ProjectCdnErrDefaultHost()
		}
	}
	hosts, err := NormalizeSourceOrigins(m.Hosts)
	if err != nil {
		return ProjectCdnErrInvalidHost()
	}
	if len(hosts) == 0 {
		return ProjectCdnErrNoHosts()
	}
	m.Hosts = hosts

	others, _, err := store.SearchProjectCdns(ctx, svc.store, types.ProjectCdnFilter{ProjectID: p.ID, Paging: filter.Paging{Limit: 0}})
	if err != nil {
		return err
	}
	for _, o := range others {
		if c.ID != 0 && o.ID == c.ID {
			continue
		}
		for _, h := range o.Meta.Hosts {
			if slices.Contains(hosts, h) {
				return ProjectCdnErrDuplicateHost()
			}
		}
	}

	for _, f := range []*string{&m.Operator, &m.Description, &m.Purpose, &m.Nature, &m.AIWhy, &m.DataLeaves, &m.Region, &m.DeclineReason} {
		*f = strings.TrimSpace(*f)
	}

	if c.Status == "" {
		c.Status = types.CdnStatusAwaiting
	}
	if !slices.Contains(types.CdnStatuses, c.Status) {
		return ProjectCdnErrInvalidStatus()
	}

	if c.Status == types.CdnStatusAwaiting {
		m.ApproverID, m.DecidedAt, m.DeclineReason = "", "", ""
	} else {
		approver, _ := strconv.ParseUint(m.ApproverID, 10, 64)
		if approver == 0 {
			return ProjectCdnErrApproverRequired()
		}
		ok, err := isProjectMember(ctx, svc.store, p, approver)
		if err != nil {
			return err
		}
		if !ok {
			return ProjectCdnErrApproverNotMember()
		}
		m.ApproverID = strconv.FormatUint(approver, 10)

		if c.Status == types.CdnStatusDeclined && m.DeclineReason == "" {
			return ProjectCdnErrDeclineReasonRequired()
		}
		if c.Status == types.CdnStatusApproved {
			m.DeclineReason = ""
		}

		if was != nil && was.Status == c.Status && was.Meta.ApproverID == m.ApproverID && was.Meta.DecidedAt != "" {
			m.DecidedAt = was.Meta.DecidedAt
		} else {
			m.DecidedAt = now().Format(time.RFC3339)
		}
	}

	if !m.AI {
		c.AiSystemID = 0
	}
	if c.AiSystemID != 0 {
		s, err := store.LookupProjectAiSystemByID(ctx, svc.store, c.AiSystemID)
		if err != nil && !errors.IsNotFound(err) {
			return err
		}
		if s == nil || s.DeletedAt != nil || s.ProjectID != p.ID {
			return ProjectCdnErrAiSystemNotInProject()
		}
	}

	assets := make([]types.ProjectCdnAsset, 0, len(m.Assets))
	for _, as := range m.Assets {
		as.Name, as.Version, as.Kind, as.Pin = strings.TrimSpace(as.Name), strings.TrimSpace(as.Version), strings.TrimSpace(as.Kind), strings.TrimSpace(as.Pin)
		if as.Name == "" {
			return ProjectCdnErrInvalidAsset()
		}
		assets = append(assets, as)
	}
	m.Assets = assets

	return nil
}

// Cdnjs switches cdnjs on or off for a project draft, taking what adding a
// CDN to it takes: edit on Setup's Content Delivery Networks section, or the
// component-wide create.
func (svc *projectCdn) Cdnjs(ctx context.Context, projectID uint64, allowed bool) (p *types.Project, err error) {
	var aProps = &projectCdnActionProps{project: &types.Project{ID: projectID}}

	err = func() error {
		if err = guardProjectWritable(ctx, svc.store, projectID); err != nil {
			return err
		}
		if p, err = loadProject(ctx, svc.store, projectID); err != nil {
			return err
		}
		aProps.setProject(p)

		if !svc.ac.CanCreateProjectCdn(ctx) && !svc.ac.CanEditSectionInProject(ctx, projectID, types.ProjectCdnSections...) {
			return ProjectCdnErrNotAllowedToSwitchCdnjs()
		}

		p.Config.CdnjsOff = !allowed
		p.UpdatedAt = now()
		p.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
		return store.UpdateProject(ctx, svc.store, p)
	}()

	return p, svc.recordAction(ctx, aProps, ProjectCdnActionCdnjs, err)
}

func (svc *projectCdn) CdnjsAllowed(ctx context.Context, projectID uint64) (bool, error) {
	if err := svc.readsCdns(ctx, projectID); err != nil {
		return false, err
	}
	return ProjectCdnjsAllowed(ctx, svc.store, projectID)
}

func (svc *projectCdn) Uses(ctx context.Context, projectID uint64) (map[string][]types.ProjectCdnUse, error) {
	if err := svc.readsCdns(ctx, projectID); err != nil {
		return nil, err
	}
	return projectOriginUses(ctx, svc.store, projectID)
}

// projectReadAccessController is what reading a version's CDN settings asks of
// access control beyond projectCdnAccessController.
type projectReadAccessController interface {
	CanReadProject(context.Context, *types.Project) bool
}

// readsCdns refuses unless the caller reads the project version and its
// Content Delivery Networks section.
func (svc *projectCdn) readsCdns(ctx context.Context, projectID uint64) error {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return err
	}
	ac, ok := svc.ac.(projectReadAccessController)
	if !ok || !ac.CanReadProject(ctx, p) || !ReadsProjectSection(ctx, p.ID, types.ProjectCdnSections...) {
		return ProjectCdnErrNotAllowedToRead()
	}
	return nil
}

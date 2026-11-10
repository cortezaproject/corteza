package service

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/revisions"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// Approval gates: which areas of a version need sign-off before it can be
// published, and the requests that collect that sign-off.
//
// The gate set lives in the version's Config, so a draft inherits its parent's
// and changing it is itself a change somebody signs. Requests live on the
// version row: each names a gate -- a stage, or one section of a stage -- is
// raised against the fingerprint of the part of the version that gate covers,
// and collects one signature per named role. A signer must hold the role --
// organisation owners hold every role -- and the role must have Grant approval
// on the gate's area. The person who raised a request never signs it.

// gateCaller is who the caller is on a version's chain.
type gateCaller struct {
	id    uint64
	full  bool
	roles []types.ProjectMemberRole
	root  *types.Project
	// version is the one asked about; its config holds the role matrices.
	version *types.Project
}

func (c gateCaller) holds(r types.ProjectMemberRole) bool {
	return c.full || slices.Contains(c.roles, r)
}

func (svc *project) gateCallerOn(ctx context.Context, p *types.Project) (c gateCaller, err error) {
	ident := a.GetIdentityFromContext(ctx)
	c.id = ident.Identity()
	c.version = p

	if c.root, err = chainRoot(ctx, svc.store, p); err != nil {
		return
	}
	if c.id == 0 {
		return
	}
	if holdsBypassRole(ident.Roles()) {
		c.full = true
		return
	}

	rows, err := projectMemberRows(ctx, svc.store, c.root.ID, c.id)
	if err != nil {
		return
	}
	for _, m := range rows {
		c.roles = append(c.roles, m.Role)
	}
	return
}

// access is the caller's capabilities, from the roles they hold.
func (c gateCaller) access() types.ProjectAccess {
	acc := types.ProjectAccess{Full: c.full}
	for _, r := range c.roles {
		m, _ := c.version.Config.RoleMatrix(r)
		acc.Matrices = append(acc.Matrices, m)
	}
	return acc
}

// signsAs are the roles the caller may sign gate key as on settings g, among
// those not yet on r.
func (c gateCaller) signsAs(g types.ProjectGates, key string, r *types.ProjectApproval) []types.ProjectMemberRole {
	var out []types.ProjectMemberRole
	for _, role := range g.Signatories(key) {
		if r != nil && r.Signed(role) {
			continue
		}
		if !c.holds(role) {
			continue
		}
		m, _ := c.version.Config.RoleMatrix(role)
		if !c.full && !m.Allows(key, types.ProjectCapabilityGrant) {
			continue
		}
		out = append(out, role)
	}
	return out
}

// loadGated loads a version for a gate operation; the caller must be able to
// read it.
func (svc *project) loadGated(ctx context.Context, projectID uint64, aProps *projectActionProps) (*types.Project, error) {
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}

	aProps.setProject(p)

	if !svc.ac.CanReadProject(ctx, p) {
		return nil, ProjectErrNotAllowedToRead()
	}
	if p.DeletedAt != nil {
		return nil, ProjectErrNotFound()
	}

	return p, nil
}

// loadGatedDraft is loadGated for operations that change a version: only a
// draft has anything left to sign.
func (svc *project) loadGatedDraft(ctx context.Context, projectID uint64, aProps *projectActionProps) (*types.Project, error) {
	p, err := svc.loadGated(ctx, projectID, aProps)
	if err != nil {
		return nil, err
	}
	if p.Status != types.ProjectStatusDraft {
		return nil, ProjectErrInvalidStatus()
	}
	return p, nil
}

// Gates is a version's gates, where each stands and every request raised.
// Those whose roles read Setup › Approval gates, or who may raise or sign one
// of the gates, see them all; anyone else sees the gates on what their roles
// read, with those gates' requests, and is refused when that is none.
func (svc *project) Gates(ctx context.Context, projectID uint64) (*types.ProjectGateView, error) {
	p, err := svc.loadGated(ctx, projectID, &projectActionProps{})
	if err != nil {
		return nil, err
	}

	view, err := svc.gateView(ctx, p)
	if err != nil || ReadsProjectSection(ctx, p.ID, "setup.gates") {
		return view, err
	}

	c, err := svc.gateCallerOn(ctx, p)
	if err != nil {
		return nil, err
	}
	if c.actsOn(p.Config.GateSet()) {
		return view, nil
	}

	kept := view.Gates[:0]
	for _, g := range view.Gates {
		if ReadsProjectSection(ctx, p.ID, gateAreas(g.Key)...) {
			kept = append(kept, g)
		}
	}
	if len(kept) == 0 {
		return nil, ProjectErrNotAllowedToRead()
	}

	requests := view.Requests[:0]
	for _, r := range view.Requests {
		if slices.ContainsFunc(kept, func(g *types.ProjectGate) bool { return g.Key == r.Gate }) {
			requests = append(requests, r)
		}
	}
	view.Gates, view.Requests = kept, requests
	return view, nil
}

// gateAreas are the console areas reading which shows gate key: its section,
// or any section of its stage.
func gateAreas(key string) []string {
	if types.GateSection(key) != "" {
		return []string{key}
	}
	out := make([]string, 0, len(types.ProjectStageSections[key]))
	for _, section := range types.ProjectStageSections[key] {
		out = append(out, key+"."+section)
	}
	return out
}

// actsOn reports whether the caller may raise or sign any of g's gates.
func (c gateCaller) actsOn(g types.ProjectGates) bool {
	acc := c.access()
	for _, key := range g.Keys {
		if acc.Can(key, types.ProjectCapabilityRequest) || acc.Can(key, types.ProjectCapabilityGrant) {
			return true
		}
	}
	return false
}

func (svc *project) gateView(ctx context.Context, p *types.Project) (*types.ProjectGateView, error) {
	prints, err := svc.gatePrints(ctx, p)
	if err != nil {
		return nil, err
	}

	g := p.Config.GateSet()
	out := &types.ProjectGateView{
		Settings: g,
		Gates:    make([]*types.ProjectGate, 0, len(g.Keys)),
		Requests: make([]*types.ProjectApproval, 0, len(p.Approvals.Requests)),
		Ready:    true,
	}

	t := *now()
	for _, key := range g.Keys {
		signatories := g.Signatories(key)
		r := p.Approvals.Latest(key)
		gate := &types.ProjectGate{
			Key:         key,
			Stage:       types.GateStage(key),
			Section:     types.GateSection(key),
			Required:    key == types.GateRequiredKey,
			Signatories: signatories,
			Needed:      g.Needed(len(signatories)),
			State:       g.GateState(r, prints.For(r), t),
			Request:     r,
		}
		if gate.State != types.GateStateSigned {
			out.Ready = false
		}
		out.Gates = append(out.Gates, gate)
	}

	for i := len(p.Approvals.Requests) - 1; i >= 0; i-- {
		out.Requests = append(out.Requests, p.Approvals.Requests[i])
	}

	return out, nil
}

// Approvals lists the gate requests the caller may see, newest first: on the
// version named, or with allVersions on every version of its chain. A caller
// whose roles read Manage › Approvals sees the requests they raised and those
// addressed to a role they hold; organisation owners see them all.
func (svc *project) Approvals(ctx context.Context, projectID uint64, allVersions bool) ([]*types.ProjectApprovalItem, error) {
	p, err := svc.loadGated(ctx, projectID, &projectActionProps{})
	if err != nil {
		return nil, err
	}

	versions := types.ProjectSet{p}
	if allVersions {
		if versions, err = svc.ListRevisions(ctx, projectID); err != nil {
			return nil, err
		}
	}

	if !ReadsProjectChainSection(ctx, p.ID, "manage.approvals") {
		return nil, ProjectErrNotAllowedToRead()
	}

	c, err := svc.gateCallerOn(ctx, p)
	if err != nil {
		return nil, err
	}

	out := make([]*types.ProjectApprovalItem, 0)
	for _, v := range versions {
		if v.DeletedAt != nil || len(v.Approvals.Requests) == 0 {
			continue
		}

		g := v.Config.GateSet()
		prints := &versionPrints{}
		if v.Status == types.ProjectStatusDraft {
			if prints, err = svc.gatePrints(ctx, v); err != nil {
				return nil, err
			}
		}

		for i := len(v.Approvals.Requests) - 1; i >= 0; i-- {
			r := v.Approvals.Requests[i]
			if !types.ValidGateKey(r.Gate) {
				continue
			}
			signatories := g.Signatories(r.Gate)
			if !c.full && r.RequestedBy != c.id && !slices.ContainsFunc(signatories, c.holds) {
				continue
			}

			state := r.Status
			switch {
			case r.Status == types.GateRequestOpen && v.Status != types.ProjectStatusDraft:
				state = types.GateRequestClosed
			case r.Status == types.GateRequestOpen && r.Fingerprint != prints.For(r):
				state = types.GateRequestLapsed
			case r.Status == types.GateRequestSigned && v.Status == types.ProjectStatusDraft &&
				g.GateState(r, prints.For(r), *now()) == types.GateStateLapsed:
				state = types.GateRequestLapsed
			}

			out = append(out, &types.ProjectApprovalItem{
				ProjectApproval: r,
				State:           state,
				ProjectID:       p.RootProjectID(),
				VersionID:       v.ID,
				Revision:        v.Revision,
				VersionStatus:   v.Status,
				Signatories:     signatories,
				Needed:          g.Needed(len(signatories)),
			})
		}
	}

	sortApprovals(out)
	return out, nil
}

// DeskApprovals lists, newest first, the gate requests the caller may see on
// every version of every project they may read: the Service Desk's Gate
// approvals across projects. A project whose roles keep Manage › Approvals
// from the caller is left out.
func (svc *project) DeskApprovals(ctx context.Context) ([]*types.ProjectApprovalItem, error) {
	f := types.ProjectFilter{
		TenantID: scope.GetScopeFromContext(ctx).TenantID,
		Check: func(p *types.Project) (bool, error) {
			return svc.ac.CanReadProject(ctx, p), nil
		},
	}
	set, _, err := store.SearchProjects(ctx, svc.store, f)
	if err != nil {
		return nil, err
	}

	out := make([]*types.ProjectApprovalItem, 0)
	seen := map[uint64]bool{}
	for _, p := range set {
		root := p.RootProjectID()
		if seen[root] {
			continue
		}
		seen[root] = true
		if !ReadsProjectChainSection(ctx, root, "manage.approvals") {
			continue
		}
		items, err := svc.Approvals(ctx, root, true)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
	}

	sortApprovals(out)
	return out, nil
}

// WaitingOnCaller keeps the gate requests that wait on the caller's
// signature (ProjectApprovalItem.WaitsOn), reading the roles they hold on each
// project once.
func (svc *project) WaitingOnCaller(ctx context.Context, items []*types.ProjectApprovalItem) ([]*types.ProjectApprovalItem, error) {
	ident := a.GetIdentityFromContext(ctx)
	id, full := ident.Identity(), holdsBypassRole(ident.Roles())
	if id == 0 {
		return []*types.ProjectApprovalItem{}, nil
	}

	held := map[uint64][]types.ProjectMemberRole{}
	out := make([]*types.ProjectApprovalItem, 0)
	for _, i := range items {
		roles, ok := held[i.ProjectID]
		if !ok && !full {
			rows, err := projectMemberRows(ctx, svc.store, i.ProjectID, id)
			if err != nil {
				return nil, err
			}
			for _, m := range rows {
				roles = append(roles, m.Role)
			}
			held[i.ProjectID] = roles
		}
		if i.WaitsOn(id, roles, full) {
			out = append(out, i)
		}
	}
	return out, nil
}

func sortApprovals(out []*types.ProjectApprovalItem) {
	slices.SortStableFunc(out, func(a, b *types.ProjectApprovalItem) int {
		if a.RequestedAt == nil || b.RequestedAt == nil {
			return 0
		}
		return b.RequestedAt.Compare(*a.RequestedAt)
	})
}

// UpdateGates sets a draft's gate set. Taking edit on Setup's gates section.
func (svc *project) UpdateGates(ctx context.Context, projectID uint64, g types.ProjectGates) (view *types.ProjectGateView, err error) {
	var aProps = &projectActionProps{project: &types.Project{ID: projectID}}

	err = func() error {
		p, err := svc.loadGatedDraft(ctx, projectID, aProps)
		if err != nil {
			return err
		}

		c, err := svc.gateCallerOn(ctx, p)
		if err != nil {
			return err
		}
		if !c.access().Can(types.ProjectStageSetup+".gates", types.ProjectCapabilityEdit) {
			return ProjectErrNotAllowedToEditGates()
		}

		norm, ok := g.Normalize()
		if !ok {
			return ProjectErrInvalidGates()
		}

		p.Config.Gates = &norm
		p.UpdatedAt = now()
		p.UpdatedBy = c.id
		if err = store.UpdateProject(ctx, svc.store, p); err != nil {
			return err
		}

		view, err = svc.gateView(ctx, p)
		return err
	}()

	return view, svc.recordAction(ctx, aProps, ProjectActionUpdateGates, err)
}

// RaiseGateRequest asks for sign-off on one gate of a draft, against the
// draft as it stands, as a normal or emergency change (empty is normal). A
// decision is due the desk's target for that type after it is raised.
// Raising again over the caller's own open request edits its note and type,
// recorded before and after, and a new type moves the decision from when it
// was raised; anybody else's open request has to be answered first.
func (svc *project) RaiseGateRequest(ctx context.Context, projectID uint64, gate, note, changeType string) (view *types.ProjectGateView, err error) {
	var (
		aProps = &projectActionProps{project: &types.Project{ID: projectID}}
		action = ProjectActionRaiseGateRequest
	)

	err = func() error {
		p, err := svc.loadGatedDraft(ctx, projectID, aProps)
		if err != nil {
			return err
		}

		g := p.Config.GateSet()
		if !slices.Contains(g.Keys, gate) {
			return ProjectErrGateNotInSet()
		}
		if changeType == "" {
			changeType = types.ChangeTypeNormal
		}
		if !types.ValidChangeType(changeType) {
			return ProjectErrInvalidChangeType()
		}

		c, err := svc.gateCallerOn(ctx, p)
		if err != nil {
			return err
		}
		if g.Requester != "" {
			if !c.holds(g.Requester) {
				return ProjectErrNotAllowedToRequestApproval()
			}
		} else if !c.access().CanAnywhere(types.ProjectCapabilityRequest) {
			return ProjectErrNotAllowedToRequestApproval()
		}

		prints, err := svc.gatePrints(ctx, p)
		if err != nil {
			return err
		}

		latest := p.Approvals.Latest(gate)
		switch g.GateState(latest, prints.For(latest), *now()) {
		case types.GateStateSigned:
			return ProjectErrGateAlreadySigned()
		case types.GateStateAwaiting:
			if latest.RequestedBy != c.id {
				return ProjectErrGateRequestOpen()
			}
			action = ProjectActionEditGateRequest
			diff := []*revisions.Change{{Key: "note", Old: []any{latest.Note}, New: []any{note}}}
			if latest.Type() != changeType {
				diff = append(diff, &revisions.Change{Key: "changeType", Old: []any{latest.Type()}, New: []any{changeType}})
				latest.ChangeType = changeType
				latest.DecideBy = svc.decideBy(latest.RequestedAt, changeType)
			}
			aProps.setDiff(diff)
			latest.Note = note
			return svc.saveApprovals(ctx, p, &view)
		case types.GateStateLapsed:
			// An open request on a version that has since changed is retired:
			// its signatures cover something that would no longer ship.
			if latest.Status == types.GateRequestOpen {
				latest.Status = types.GateRequestLapsed
			}
		}

		at := now()
		p.Approvals.Requests = append(p.Approvals.Requests, &types.ProjectApproval{
			ID:               strconv.FormatUint(nextID(), 10),
			Gate:             gate,
			Status:           types.GateRequestOpen,
			Note:             note,
			RequestedBy:      c.id,
			RequestedAt:      at,
			Fingerprint:      prints.of(gate),
			FingerprintScope: types.GateFingerprintScopeGate,
			ChangeType:       changeType,
			DecideBy:         svc.decideBy(at, changeType),
		})

		return svc.saveApprovals(ctx, p, &view)
	}()

	return view, svc.recordAction(ctx, aProps, action, err)
}

// decideBy is when a decision on a change of changeType raised at is due,
// by the desk's current target for that type.
func (svc *project) decideBy(at *time.Time, changeType string) *time.Time {
	if at == nil {
		return nil
	}
	var targets types.DeskApprovalSettings
	if CurrentSettings != nil {
		targets = CurrentSettings.Desk.Approvals
	}
	due := at.Add(targets.Target(changeType))
	return &due
}

// SignGateRequest signs an open request for every named role the caller may
// sign it as. The gate opens once the quorum is met.
func (svc *project) SignGateRequest(ctx context.Context, projectID uint64, requestID, note string) (view *types.ProjectGateView, err error) {
	var aProps = &projectActionProps{project: &types.Project{ID: projectID}}

	err = func() error {
		p, r, c, g, err := svc.answerable(ctx, projectID, requestID, aProps)
		if err != nil {
			return err
		}

		roles := c.signsAs(g, r.Gate, r)
		if len(roles) == 0 {
			return ProjectErrNotAllowedToSignGate()
		}
		if g.Evidence == types.GateEvidenceRequired && strings.TrimSpace(note) == "" {
			return ProjectErrGateNoteRequired()
		}
		if g.Evidence == types.GateEvidenceNone {
			note = ""
		}

		for _, role := range roles {
			r.Signatures = append(r.Signatures, &types.ProjectApprovalSignature{
				Role: role,
				By:   c.id,
				At:   now(),
				Note: note,
			})
		}

		if len(r.Signatures) >= g.Needed(len(g.Signatories(r.Gate))) {
			r.Status = types.GateRequestSigned
			r.SignedAt = now()
		}

		return svc.saveApprovals(ctx, p, &view)
	}()

	return view, svc.recordAction(ctx, aProps, ProjectActionSignGateRequest, err)
}

// SendBackGateRequest returns an open request to its requester with what has
// to change. Anyone who could sign it may send it back.
func (svc *project) SendBackGateRequest(ctx context.Context, projectID uint64, requestID, note string) (view *types.ProjectGateView, err error) {
	var aProps = &projectActionProps{project: &types.Project{ID: projectID}}

	err = func() error {
		p, r, c, g, err := svc.answerable(ctx, projectID, requestID, aProps)
		if err != nil {
			return err
		}

		if len(c.signsAs(g, r.Gate, nil)) == 0 {
			return ProjectErrNotAllowedToSignGate()
		}
		if strings.TrimSpace(note) == "" {
			return ProjectErrGateNoteRequired()
		}

		r.Status = types.GateRequestSentBack
		r.SentBackBy = c.id
		r.SentBackAt = now()
		r.SentBackNote = note

		return svc.saveApprovals(ctx, p, &view)
	}()

	return view, svc.recordAction(ctx, aProps, ProjectActionSendBackGateRequest, err)
}

// answerable is the shared front half of signing and sending back: an open
// request on a draft that has not changed since, answered by someone other
// than its requester.
func (svc *project) answerable(ctx context.Context, projectID uint64, requestID string, aProps *projectActionProps) (
	p *types.Project, r *types.ProjectApproval, c gateCaller, g types.ProjectGates, err error,
) {
	if p, err = svc.loadGatedDraft(ctx, projectID, aProps); err != nil {
		return
	}

	if r = p.Approvals.Find(requestID); r == nil {
		err = ProjectErrGateRequestNotFound()
		return
	}
	if r.Status != types.GateRequestOpen {
		err = ProjectErrGateRequestNotOpen()
		return
	}

	g = p.Config.GateSet()
	if !slices.Contains(g.Keys, r.Gate) {
		err = ProjectErrGateNotInSet()
		return
	}

	if c, err = svc.gateCallerOn(ctx, p); err != nil {
		return
	}
	if r.RequestedBy == c.id {
		err = ProjectErrCannotApproveOwnRequest()
		return
	}

	prints, err := svc.gatePrints(ctx, p)
	if err != nil {
		return
	}
	if prints.For(r) != r.Fingerprint {
		err = ProjectErrGateRequestChanged()
	}
	return
}

func (svc *project) saveApprovals(ctx context.Context, p *types.Project, view **types.ProjectGateView) (err error) {
	if err = store.UpdateProject(ctx, svc.store, p); err != nil {
		return
	}
	*view, err = svc.gateView(ctx, p)
	return
}

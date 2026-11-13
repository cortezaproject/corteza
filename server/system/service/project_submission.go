package service

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	a "github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/comply"
	"github.com/crusttech/human/server/system/types"
)

type (
	// projectSubmission keeps the Comply submissions of a revision chain: each
	// one obligation of a regime, reported for one version of the chain. Whoever
	// may edit the regime's section, by the matrix of the chain's live version,
	// generates and works them.
	projectSubmission struct {
		actionlog actionlog.Recorder
		store     store.Storer
		ac        projectSubmissionAccessController
		eventLog  submissionEventLog
		renderer  submissionRenderer
	}

	ProjectSubmissionService interface {
		FindByID(ctx context.Context, id uint64) (*types.ProjectSubmission, error)
		Search(ctx context.Context, f types.ProjectSubmissionFilter) (types.ProjectSubmissionSet, types.ProjectSubmissionFilter, error)
		Catalogue(ctx context.Context, projectID uint64, regime string) (*SubmissionCatalogue, error)
		Generate(ctx context.Context, in SubmissionGenerate) (*types.ProjectSubmission, error)
		Regenerate(ctx context.Context, id uint64) (*types.ProjectSubmission, error)
		Update(ctx context.Context, upd *types.ProjectSubmission) (*types.ProjectSubmission, error)
		Answer(ctx context.Context, id uint64, section, requirement, written string, accept bool) (*types.ProjectSubmission, error)
		Advance(ctx context.Context, id uint64) (*types.ProjectSubmission, error)
		Export(ctx context.Context, id uint64) (*SubmissionExport, error)
		DeleteByID(ctx context.Context, id uint64) error
		RootOf(ctx context.Context, projectID uint64) uint64
	}

	projectSubmissionAccessController interface {
		CanCreateProjectSubmission(context.Context) bool
		CanSearchProjectSubmissions(context.Context) bool
		CanReadProjectSubmission(context.Context, *types.ProjectSubmission) bool
		CanUpdateProjectSubmission(context.Context, *types.ProjectSubmission) bool
		CanDeleteProjectSubmission(context.Context, *types.ProjectSubmission) bool
		CanEditChainSection(context.Context, uint64, ...string) bool
		CanReadProject(context.Context, *types.Project) bool
	}

	submissionEventLog interface {
		EventLogCounts(ctx context.Context, projectID uint64, f ProjectEventLogFilter) (*ProjectEventLogCounts, error)
	}

	// SubmissionGenerate is what a submission is generated for.
	SubmissionGenerate struct {
		// Any version of the chain; the one reported on unless RevisionID
		// names another.
		ProjectID  uint64
		RevisionID uint64
		AiSystemID uint64
		// The Manage request it is opened from.
		RequestID  uint64
		Regime     string
		Obligation string
		Scope      string
		DueNote    string
		DueAt      *time.Time
		// auto when left empty.
		Status string
	}

	// SubmissionCatalogue is a regime's obligations as a project sees them.
	SubmissionCatalogue struct {
		Regime      string                  `json:"regime"`
		RefPrefix   string                  `json:"refPrefix"`
		Regulators  []comply.Regulator      `json:"regulators,omitempty"`
		Obligations []*SubmissionObligation `json:"obligations"`
	}

	// SubmissionObligation is one obligation, without its rows: how many it
	// has and how many a source can answer.
	SubmissionObligation struct {
		Key       string `json:"key"`
		Icon      string `json:"icon"`
		Color     string `json:"color"`
		Name      string `json:"name"`
		Art       string `json:"art"`
		Role      string `json:"role"`
		Risk      string `json:"risk"`
		Principle string `json:"principle,omitempty"`
		Regulator string `json:"regulator,omitempty"`
		Trigger   string `json:"trigger,omitempty"`
		Channel   string `json:"channel"`
		Recipient string `json:"recipient"`
		Cadence   string `json:"cadence"`
		Blurb     string `json:"blurb"`
		Rows      int    `json:"rows"`
		Sourced   int    `json:"sourced"`
	}
)

// ProjectSubmission is the submission service; r renders the PDF exports.
func ProjectSubmission(r submissionRenderer) *projectSubmission {
	return &projectSubmission{
		actionlog: DefaultActionlog,
		store:     DefaultStore,
		ac:        DefaultAccessControl,
		eventLog:  DefaultProject,
		renderer:  r,
	}
}

func (svc *projectSubmission) FindByID(ctx context.Context, ID uint64) (res *types.ProjectSubmission, err error) {
	aProps := &projectSubmissionActionProps{projectSubmission: &types.ProjectSubmission{ID: ID}}

	err = func() error {
		if res, err = svc.loadReadable(ctx, scope.CapRead, ID, aProps); err != nil {
			return err
		}
		return nil
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSubmissionActionLookup, err)
}

// Search lists the submissions of the chain f.ProjectID belongs to. Asking
// for overdue ones finds those not yet in review whose due date has passed.
// Records under a regime no longer built are left out.
func (svc *projectSubmission) Search(ctx context.Context, f types.ProjectSubmissionFilter) (set types.ProjectSubmissionSet, _ types.ProjectSubmissionFilter, err error) {
	aProps := &projectSubmissionActionProps{search: &f}

	asked := f.Status
	if slices.Contains(asked, types.SubmissionOverdue) {
		f.Status = append(slices.Clone(asked), types.SubmissionAuto, types.SubmissionDraft)
	}
	at := *now()
	f.Check = func(res *types.ProjectSubmission) (bool, error) {
		if _, built := comply.Lookup(res.Regime); !built {
			return false, nil
		}
		res.FillOverdue(at)
		if len(asked) > 0 && !slices.Contains(asked, res.Status) {
			return false, nil
		}
		return svc.ac.CanReadProjectSubmission(ctx, res), nil
	}

	err = func() error {
		if err = checkTenantScope(ctx, scope.CapRead); err != nil {
			return err
		}
		if !svc.ac.CanSearchProjectSubmissions(ctx) {
			return ProjectSubmissionErrNotAllowedToSearch()
		}
		if f.ProjectID == 0 {
			return ProjectSubmissionErrMissingProject()
		}
		if t := scope.GetScopeFromContext(ctx).TenantID; t != 0 {
			f.TenantID = t
		}
		f.ProjectID = rootProjectID(ctx, svc.store, f.ProjectID)
		set, f, err = store.SearchProjectSubmissions(ctx, svc.store, f)
		return err
	}()
	f.Status = asked

	return set, f, svc.recordAction(ctx, aProps, ProjectSubmissionActionSearch, err)
}

// Catalogue is the regime's obligations, to whoever reads the project.
func (svc *projectSubmission) Catalogue(ctx context.Context, projectID uint64, regime string) (*SubmissionCatalogue, error) {
	if err := checkTenantScope(ctx, scope.CapRead); err != nil {
		return nil, err
	}
	r, ok := comply.Lookup(regime)
	if !ok {
		return nil, ProjectSubmissionErrInvalidRegime()
	}
	p, err := loadProject(ctx, svc.store, projectID)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanReadProject(ctx, p) {
		return nil, ProjectSubmissionErrNotAllowedToRead()
	}

	out := &SubmissionCatalogue{Regime: r.Key, RefPrefix: r.RefPrefix, Regulators: r.Regulators, Obligations: make([]*SubmissionObligation, 0, len(r.Obligations))}
	for _, o := range r.Obligations {
		rows, sourced := o.Rows()
		out.Obligations = append(out.Obligations, &SubmissionObligation{
			Key: o.Key, Icon: o.Icon, Color: o.Color, Name: o.Name, Art: o.Art, Role: o.Role, Risk: o.Risk,
			Principle: o.Principle, Regulator: o.Regulator, Trigger: o.Trigger,
			Channel: o.Channel, Recipient: o.Recipient, Cadence: o.Cadence, Blurb: o.Blurb,
			Rows: rows, Sourced: sourced,
		})
	}
	return out, nil
}

// Generate reports an obligation for a version: every row read from the
// project as the caller may read it, the rest left for a person.
func (svc *projectSubmission) Generate(ctx context.Context, in SubmissionGenerate) (res *types.ProjectSubmission, err error) {
	return svc.generate(ctx, in, true)
}

type regulatoryReport struct {
	regime, obligation string
	// due is how long after awareness the report is due, and dueNote why,
	// by the case the request names and the role its AI system is held in.
	due func(fields map[string]string, deployer bool) (time.Duration, string)
}

const art73Deployer = "As a deployer, tell the provider first, then the importer or distributor and the market surveillance authority, immediately (Art. 26(5)). "

// deployerOnly reports whether the organisation holds sys only as its
// deployer.
func deployerOnly(sys *types.ProjectAiSystem) bool {
	return sys != nil && sys.Meta.Classification != nil && sys.Meta.Classification.Role == "deployer"
}

const art73Initial = "; an initial report may be incomplete and completed later (Art. 73(5))"

// regulatoryReports are the reports a resolved request opens when it answers
// its regulatory question yes, by that question's field: a serious incident's
// Art. 73 report, due by its case, and a notifiable breach's Art. 33 record.
var regulatoryReports = map[string]regulatoryReport{
	types.SeriousIncidentField: {
		regime: types.ComplyRegimeEuAiAct, obligation: "art73",
		due: func(fields map[string]string, deployer bool) (time.Duration, string) {
			lead := ""
			if deployer {
				lead = art73Deployer
			}
			switch fields[types.SeriousIncidentCaseField] {
			case "widespread":
				return 2 * 24 * time.Hour, lead + "2 days from awareness, for a widespread infringement or a serious and irreversible disruption of critical infrastructure (Art. 73(3))" + art73Initial
			case "death":
				return 10 * 24 * time.Hour, lead + "10 days from awareness, as a person died (Art. 73(4))" + art73Initial
			}
			return 15 * 24 * time.Hour, lead + "15 days from awareness (Art. 73(2))" + art73Initial
		},
	},
	types.BreachNotificationField: {
		regime: types.ComplyRegimeGdpr, obligation: "gdpr_breach",
		due: func(map[string]string, bool) (time.Duration, string) {
			return 72 * time.Hour, "72 hours from awareness to the supervisory authority, with the reasons for any delay past them (Art. 33(1)); the people affected without undue delay where the risk to them is high (Art. 34)"
		},
	},
}

// FileRegulatoryReport opens the draft report request r owes once it is
// resolved answering a regulatory question it was asked yes, unless one is
// open already: an incident's Art. 73 report, a breach assessment's Art. 33
// record. The obligation follows from the request, so it is filed for whoever
// resolved it whatever they may edit in Comply; its rows are read as far as
// they may read. A test request files nothing.
func (svc *projectSubmission) FileRegulatoryReport(ctx context.Context, r *types.ProjectRequest) (*types.ProjectSubmission, error) {
	if r.Test || !r.Resolved() {
		return nil, nil
	}
	sys, err := svc.aiSystemOf(ctx, r.RevisionID, r.AiSystemID)
	if err != nil {
		return nil, err
	}
	for _, field := range r.RegulatoryChecks(sys) {
		if rep, ok := regulatoryReports[field]; ok && r.Meta.Fields[field] == "yes" {
			return svc.fileRegulatoryReport(ctx, r, rep, sys)
		}
	}
	return nil, nil
}

func (svc *projectSubmission) fileRegulatoryReport(ctx context.Context, r *types.ProjectRequest, rep regulatoryReport, sys *types.ProjectAiSystem) (*types.ProjectSubmission, error) {
	set, _, err := store.SearchProjectSubmissions(ctx, svc.store, types.ProjectSubmissionFilter{
		ProjectID: r.ProjectID, RequestID: r.ID, Regime: rep.regime, Obligation: rep.obligation,
	})
	if err != nil {
		return nil, err
	}
	if len(set) > 0 {
		return set[0], nil
	}

	dueIn, dueNote := rep.due(r.Meta.Fields, deployerOnly(sys))
	in := SubmissionGenerate{
		ProjectID:  r.RevisionID,
		RequestID:  r.ID,
		Regime:     rep.regime,
		Obligation: rep.obligation,
		Scope:      r.Ref() + " · " + r.Title,
		DueNote:    dueNote,
		Status:     types.SubmissionDraft,
	}
	if sys != nil {
		in.AiSystemID = sys.ID
	}
	due := r.AwareAt().Add(dueIn)
	in.DueAt = &due
	return svc.generate(ctx, in, false)
}

// generate is Generate, with the caller's right to generate checked or not.
func (svc *projectSubmission) generate(ctx context.Context, in SubmissionGenerate, checkRights bool) (res *types.ProjectSubmission, err error) {
	aProps := &projectSubmissionActionProps{}

	err = func() error {
		if err = checkTenantScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		if in.ProjectID == 0 {
			return ProjectSubmissionErrMissingProject()
		}
		regime, ok := comply.Lookup(in.Regime)
		if !ok {
			return ProjectSubmissionErrInvalidRegime()
		}
		obligation, ok := regime.Obligation(in.Obligation)
		if !ok {
			return ProjectSubmissionErrInvalidObligation()
		}
		if in.Status == "" {
			in.Status = types.SubmissionAuto
		}
		if in.Status != types.SubmissionAuto && in.Status != types.SubmissionDraft {
			return ProjectSubmissionErrGeneric()
		}

		p, err := loadProject(ctx, svc.store, in.ProjectID)
		if err != nil {
			return err
		}
		root := p.RootProjectID()
		version := p
		if in.RevisionID != 0 && in.RevisionID != p.ID {
			if ok, err := revisionInChain(ctx, svc.store, root, in.RevisionID); err != nil {
				return err
			} else if !ok {
				return ProjectSubmissionErrRevisionNotInProject()
			}
			if version, err = loadProject(ctx, svc.store, in.RevisionID); err != nil {
				return err
			}
		}

		if checkRights && !svc.ac.CanCreateProjectSubmission(ctx) && !svc.ac.CanEditChainSection(ctx, root, regime.Section) {
			return ProjectSubmissionErrNotAllowedToCreate()
		}

		sys, err := svc.aiSystemOf(ctx, version.ID, in.AiSystemID)
		if err != nil {
			return err
		}
		if in.AiSystemID != 0 && sys == nil {
			return ProjectSubmissionErrAiSystemNotInProject()
		}

		res = &types.ProjectSubmission{
			ID:         nextID(),
			TenantID:   p.TenantID,
			ProjectID:  root,
			RevisionID: version.ID,
			AiSystemID: in.AiSystemID,
			Regime:     regime.Key,
			Obligation: obligation.Key,
			Status:     in.Status,
			RequestID:  in.RequestID,
			DueAt:      in.DueAt,
			CreatedAt:  *now(),
			CreatedBy:  a.GetIdentityFromContext(ctx).Identity(),
		}
		res.Meta.Scope = strings.TrimSpace(in.Scope)
		res.Meta.DueNote = strings.TrimSpace(in.DueNote)
		if res.Meta.Sections, err = svc.report(ctx, res, obligation, version, sys); err != nil {
			return err
		}
		res.Meta.GeneratedAt = now()
		aProps.setProjectSubmission(res)

		return store.Tx(ctx, svc.store, func(ctx context.Context, s store.Storer) (err error) {
			if res.RefNo, err = nextSubmissionRef(ctx, s, root, regime.Key); err != nil {
				return err
			}
			aProps.setRef(refOf(res))
			return store.CreateProjectSubmission(ctx, s, res)
		})
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSubmissionActionCreate, err)
}

// Regenerate reads every row from the project again, keeping what people
// wrote and accepted. One in review goes back to auto-drafted: what was
// reviewed is no longer what it says.
func (svc *projectSubmission) Regenerate(ctx context.Context, ID uint64) (res *types.ProjectSubmission, err error) {
	aProps := &projectSubmissionActionProps{}

	err = func() error {
		if res, err = svc.loadWritable(ctx, ID, aProps); err != nil {
			return err
		}
		regime, _ := comply.Lookup(res.Regime)
		obligation, ok := regime.Obligation(res.Obligation)
		if !ok {
			return ProjectSubmissionErrInvalidObligation()
		}
		version, err := loadProject(ctx, svc.store, res.RevisionID)
		if err != nil {
			return err
		}
		// An AI system deleted since answers nothing.
		sys, err := svc.aiSystemOf(ctx, version.ID, res.AiSystemID)
		if err != nil {
			return err
		}

		next, err := svc.report(ctx, res, obligation, version, sys)
		if err != nil {
			return err
		}
		comply.Carry(obligation, res.Meta.Sections, next)
		res.Meta.Sections = next
		res.Meta.GeneratedAt = now()
		if res.Status == types.SubmissionReview {
			res.Status = types.SubmissionAuto
		}
		return svc.save(ctx, res)
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSubmissionActionRegenerate, err)
}

// Update changes what a submission covers and when it is due.
func (svc *projectSubmission) Update(ctx context.Context, upd *types.ProjectSubmission) (res *types.ProjectSubmission, err error) {
	aProps := &projectSubmissionActionProps{}

	err = func() error {
		if res, err = svc.loadWritable(ctx, upd.ID, aProps); err != nil {
			return err
		}
		if isStale(upd.UpdatedAt, res.UpdatedAt, res.CreatedAt) {
			return ProjectSubmissionErrStaleData()
		}
		res.Meta.Scope = strings.TrimSpace(upd.Meta.Scope)
		res.Meta.DueNote = strings.TrimSpace(upd.Meta.DueNote)
		res.DueAt = upd.DueAt
		return svc.save(ctx, res)
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSubmissionActionUpdate, err)
}

// Answer writes a person's answer to one requirement. Accepting it counts it
// as filled and names who accepted it; changing the text of an accepted
// answer without accepting it again takes the acceptance back.
func (svc *projectSubmission) Answer(ctx context.Context, ID uint64, section, requirement, written string, accept bool) (res *types.ProjectSubmission, err error) {
	aProps := &projectSubmissionActionProps{requirement: requirement}

	err = func() error {
		if res, err = svc.loadWritable(ctx, ID, aProps); err != nil {
			return err
		}
		row := res.Row(section, requirement)
		if row == nil {
			return ProjectSubmissionErrRequirementNotFound()
		}
		written = strings.TrimSpace(written)
		if accept && written == "" {
			return ProjectSubmissionErrEmptyAnswer()
		}

		changed := written != row.Written
		row.Written = written
		switch {
		case !accept:
			row.AcceptedBy, row.AcceptedAt = 0, nil
		case changed || row.AcceptedBy == 0:
			row.AcceptedBy, row.AcceptedAt = a.GetIdentityFromContext(ctx).Identity(), now()
		}
		return svc.save(ctx, res)
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSubmissionActionAnswer, err)
}

// Advance moves a submission to its next status, stamping when it was
// submitted and acknowledged.
func (svc *projectSubmission) Advance(ctx context.Context, ID uint64) (res *types.ProjectSubmission, err error) {
	aProps := &projectSubmissionActionProps{}

	err = func() error {
		if res, err = svc.loadUpdatable(ctx, ID, aProps); err != nil {
			return err
		}
		next := res.Next()
		if next == "" {
			return ProjectSubmissionErrFinished()
		}
		res.Status = next
		aProps.setStatus(next)
		switch next {
		case types.SubmissionSubmitted:
			res.SubmittedAt = now()
		case types.SubmissionAck:
			res.AcknowledgedAt = now()
		}
		return svc.save(ctx, res)
	}()

	return res, svc.recordAction(ctx, aProps, ProjectSubmissionActionAdvance, err)
}

// DeleteByID deletes a submission not yet sent.
func (svc *projectSubmission) DeleteByID(ctx context.Context, ID uint64) (err error) {
	aProps := &projectSubmissionActionProps{}

	err = func() error {
		if err = checkTenantScope(ctx, scope.CapWrite); err != nil {
			return err
		}
		res, err := loadProjectSubmission(ctx, svc.store, ID)
		if err != nil {
			return err
		}
		aProps.setProjectSubmission(res).setRef(refOf(res))
		if !svc.ac.CanDeleteProjectSubmission(ctx, res) {
			return ProjectSubmissionErrNotAllowedToDelete()
		}
		if res.Sent() {
			return ProjectSubmissionErrSent()
		}
		res.DeletedAt = now()
		res.DeletedBy = a.GetIdentityFromContext(ctx).Identity()
		return store.UpdateProjectSubmission(ctx, svc.store, res)
	}()

	return svc.recordAction(ctx, aProps, ProjectSubmissionActionDelete, err)
}

// loadReadable loads a submission the caller may read.
func (svc *projectSubmission) loadReadable(ctx context.Context, cap scope.Capability, ID uint64, aProps *projectSubmissionActionProps) (*types.ProjectSubmission, error) {
	if err := checkTenantScope(ctx, cap); err != nil {
		return nil, err
	}
	res, err := loadProjectSubmission(ctx, svc.store, ID)
	if err != nil {
		return nil, err
	}
	aProps.setProjectSubmission(res).setRef(refOf(res))
	if !svc.ac.CanReadProjectSubmission(ctx, res) {
		return nil, ProjectSubmissionErrNotAllowedToRead()
	}
	return res, nil
}

// loadUpdatable loads a submission the caller may update.
func (svc *projectSubmission) loadUpdatable(ctx context.Context, ID uint64, aProps *projectSubmissionActionProps) (*types.ProjectSubmission, error) {
	res, err := svc.loadReadable(ctx, scope.CapWrite, ID, aProps)
	if err != nil {
		return nil, err
	}
	if !svc.ac.CanUpdateProjectSubmission(ctx, res) {
		return nil, ProjectSubmissionErrNotAllowedToUpdate()
	}
	return res, nil
}

// loadWritable loads a submission the caller may change: one not yet sent.
func (svc *projectSubmission) loadWritable(ctx context.Context, ID uint64, aProps *projectSubmissionActionProps) (*types.ProjectSubmission, error) {
	res, err := svc.loadUpdatable(ctx, ID, aProps)
	if err != nil {
		return nil, err
	}
	if res.Sent() {
		return nil, ProjectSubmissionErrSent()
	}
	return res, nil
}

func (svc *projectSubmission) save(ctx context.Context, res *types.ProjectSubmission) error {
	res.UpdatedAt = now()
	res.UpdatedBy = a.GetIdentityFromContext(ctx).Identity()
	return store.UpdateProjectSubmission(ctx, svc.store, res)
}

// refOf is how res is referred to, by its regime's prefix ("DRAFT-0003").
func refOf(res *types.ProjectSubmission) string {
	if r, ok := comply.Lookup(res.Regime); ok {
		return res.Ref(r.RefPrefix)
	}
	return ""
}

// aiSystemOf is the version's AI system ID, nil when it has none by that ID.
func (svc *projectSubmission) aiSystemOf(ctx context.Context, versionID, ID uint64) (*types.ProjectAiSystem, error) {
	if ID == 0 {
		return nil, nil
	}
	sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, ID)
	if errors.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if sys.ProjectID != versionID || sys.DeletedAt != nil {
		return nil, nil
	}
	return sys, nil
}

// report is the obligation's report on version, read from what the caller
// may read of the project.
func (svc *projectSubmission) report(ctx context.Context, sub *types.ProjectSubmission, o *comply.Obligation, version *types.Project, sys *types.ProjectAiSystem) ([]types.ProjectSubmissionSection, error) {
	f, err := svc.facts(ctx, sub, version, sys)
	if err != nil {
		return nil, err
	}
	return o.Generate(f, submissionReads(ctx, sub.ProjectID, version.ID)), nil
}

// submissionReads tells whether the caller reads an area: Manage and Comply
// by the chain's live matrix, the rest by the version's.
func submissionReads(ctx context.Context, root, versionID uint64) func(string) bool {
	return func(area string) bool {
		stage, _, _ := strings.Cut(area, ".")
		switch stage {
		case "":
			return false
		case types.ProjectStageManage, types.ProjectStageComply:
			return ReadsProjectChainSection(ctx, root, area)
		case "publish":
			return true
		}
		return ReadsProjectSection(ctx, versionID, area)
	}
}

func nextSubmissionRef(ctx context.Context, s store.ProjectSubmissions, root uint64, regime string) (int, error) {
	f := types.ProjectSubmissionFilter{ProjectID: root, Regime: regime, Deleted: filter.StateInclusive}
	f.Sort = filter.SortExprSet{{Column: "refNo", Descending: true}}
	f.Limit = 1

	set, _, err := store.SearchProjectSubmissions(ctx, s, f)
	if err != nil || len(set) == 0 {
		return 1, err
	}
	return set[0].RefNo + 1, nil
}

func loadProjectSubmission(ctx context.Context, s store.ProjectSubmissions, ID uint64) (res *types.ProjectSubmission, err error) {
	if ID == 0 {
		return nil, ProjectSubmissionErrInvalidID()
	}
	if res, err = store.LookupProjectSubmissionByID(ctx, s, ID); errors.IsNotFound(err) {
		return nil, ProjectSubmissionErrNotFound()
	}
	// A record under a regime no longer built is kept but never served.
	if res != nil {
		if _, built := comply.Lookup(res.Regime); !built {
			return nil, ProjectSubmissionErrNotFound()
		}
	}
	if res != nil {
		res.FillOverdue(*now())
	}
	return
}

func checkTenantScope(ctx context.Context, cap scope.Capability) error {
	if err := scope.RequireTenantMembership(ctx); err != nil {
		return err
	}
	return scope.RequireCapability(ctx, cap)
}

// RootOf is the root of the chain projectID belongs to.
func (svc *projectSubmission) RootOf(ctx context.Context, projectID uint64) uint64 {
	return rootProjectID(ctx, svc.store, projectID)
}

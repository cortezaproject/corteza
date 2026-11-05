package rest

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/crusttech/human/server/pkg/api"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/system/comply"
	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

type (
	ProjectSubmission struct {
		svc service.ProjectSubmissionService
		ac  projectSubmissionAccessController
	}

	projectSubmissionPayload struct {
		*types.ProjectSubmission

		// Ref is how the submission is referred to, e.g. "DRAFT-0003".
		Ref      string                          `json:"ref"`
		Coverage types.ProjectSubmissionCoverage `json:"coverage"`
		// Next is the status advancing it moves it to, empty at the end.
		Next string `json:"next"`

		// CanUpdate is changing what it says, which ends once it is sent;
		// CanAdvance is moving it on, which an acknowledged one cannot.
		CanUpdate  bool `json:"canUpdate"`
		CanAdvance bool `json:"canAdvance"`
		CanDelete  bool `json:"canDelete"`
	}

	projectSubmissionSetPayload struct {
		Filter types.ProjectSubmissionFilter `json:"filter"`
		Set    []*projectSubmissionPayload   `json:"set"`
	}

	projectSubmissionAccessController interface {
		CanUpdateProjectSubmission(context.Context, *types.ProjectSubmission) bool
		CanDeleteProjectSubmission(context.Context, *types.ProjectSubmission) bool
	}
)

func (ProjectSubmission) New() *ProjectSubmission {
	return &ProjectSubmission{
		svc: service.DefaultProjectSubmission,
		ac:  service.DefaultAccessControl,
	}
}

func (ctrl *ProjectSubmission) List(ctx context.Context, r *request.ProjectSubmissionList) (interface{}, error) {
	var (
		err error
		f   = types.ProjectSubmissionFilter{
			ProjectID:  r.ProjectID,
			Regime:     r.Regime,
			Obligation: r.Obligation,
			Status:     r.Status,
			RevisionID: r.RevisionID,
			AiSystemID: r.AiSystemID,
			RequestID:  r.RequestID,
			Deleted:    filter.State(r.Deleted),
		}
	)
	if f.Paging, err = filter.NewPaging(r.Limit, r.PageCursor); err != nil {
		return nil, err
	}
	f.IncTotal = r.IncTotal
	if f.Sorting, err = filter.NewSorting(r.Sort); err != nil {
		return nil, err
	}

	set, f, err := ctrl.svc.Search(ctx, f)
	if err != nil {
		return nil, err
	}
	out := &projectSubmissionSetPayload{Filter: f, Set: make([]*projectSubmissionPayload, len(set))}
	for i, res := range set {
		out.Set[i] = ctrl.payload(ctx, res)
	}
	return out, nil
}

func (ctrl *ProjectSubmission) Catalogue(ctx context.Context, r *request.ProjectSubmissionCatalogue) (interface{}, error) {
	return ctrl.svc.Catalogue(ctx, r.ProjectID, r.Regime)
}

func (ctrl *ProjectSubmission) Create(ctx context.Context, r *request.ProjectSubmissionCreate) (interface{}, error) {
	res, err := ctrl.svc.Generate(ctx, service.SubmissionGenerate{
		ProjectID:  r.ProjectID,
		RevisionID: r.RevisionID,
		AiSystemID: r.AiSystemID,
		Regime:     r.Regime,
		Obligation: r.Obligation,
		Scope:      r.Scope,
		DueAt:      r.DueAt,
		DueNote:    r.DueNote,
	})
	if err != nil {
		return nil, err
	}
	return ctrl.payload(ctx, res), nil
}

func (ctrl *ProjectSubmission) Read(ctx context.Context, r *request.ProjectSubmissionRead) (interface{}, error) {
	res, err := ctrl.load(ctx, r.ProjectID, r.SubmissionID)
	if err != nil {
		return nil, err
	}
	return ctrl.payload(ctx, res), nil
}

func (ctrl *ProjectSubmission) Update(ctx context.Context, r *request.ProjectSubmissionUpdate) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.SubmissionID); err != nil {
		return nil, err
	}
	res, err := ctrl.svc.Update(ctx, &types.ProjectSubmission{
		ID:        r.SubmissionID,
		DueAt:     r.DueAt,
		Meta:      types.ProjectSubmissionMeta{Scope: r.Scope, DueNote: r.DueNote},
		UpdatedAt: r.UpdatedAt,
	})
	return ctrl.result(ctx, res, err)
}

func (ctrl *ProjectSubmission) Regenerate(ctx context.Context, r *request.ProjectSubmissionRegenerate) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.SubmissionID); err != nil {
		return nil, err
	}
	res, err := ctrl.svc.Regenerate(ctx, r.SubmissionID)
	return ctrl.result(ctx, res, err)
}

func (ctrl *ProjectSubmission) Answer(ctx context.Context, r *request.ProjectSubmissionAnswer) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.SubmissionID); err != nil {
		return nil, err
	}
	res, err := ctrl.svc.Answer(ctx, r.SubmissionID, r.Section, r.Requirement, r.Written, r.Accept)
	return ctrl.result(ctx, res, err)
}

func (ctrl *ProjectSubmission) Advance(ctx context.Context, r *request.ProjectSubmissionAdvance) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.SubmissionID); err != nil {
		return nil, err
	}
	res, err := ctrl.svc.Advance(ctx, r.SubmissionID)
	return ctrl.result(ctx, res, err)
}

func (ctrl *ProjectSubmission) Export(ctx context.Context, r *request.ProjectSubmissionExport) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.SubmissionID); err != nil {
		return nil, err
	}
	doc, err := ctrl.svc.Export(ctx, r.SubmissionID)
	if err != nil {
		return nil, err
	}
	return func(w http.ResponseWriter, req *http.Request) {
		name := url.PathEscape(doc.Filename)
		w.Header().Add("Content-Disposition", "attachment; filename="+name)
		w.Header().Add("Content-Type", string(types.DocumentTypePDF))
		http.ServeContent(w, req, name, time.Now(), doc.Document)
	}, nil
}

func (ctrl *ProjectSubmission) Delete(ctx context.Context, r *request.ProjectSubmissionDelete) (interface{}, error) {
	if _, err := ctrl.load(ctx, r.ProjectID, r.SubmissionID); err != nil {
		return nil, err
	}
	return api.OK(), ctrl.svc.DeleteByID(ctx, r.SubmissionID)
}

// load is a submission of the chain projectID belongs to.
func (ctrl *ProjectSubmission) load(ctx context.Context, projectID, submissionID uint64) (*types.ProjectSubmission, error) {
	res, err := ctrl.svc.FindByID(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	if res.ProjectID != ctrl.svc.RootOf(ctx, projectID) {
		return nil, service.ProjectSubmissionErrNotFound()
	}
	return res, nil
}

func (ctrl *ProjectSubmission) result(ctx context.Context, res *types.ProjectSubmission, err error) (interface{}, error) {
	if err != nil {
		return nil, err
	}
	return ctrl.payload(ctx, res), nil
}

func (ctrl *ProjectSubmission) payload(ctx context.Context, res *types.ProjectSubmission) *projectSubmissionPayload {
	prefix := ""
	if r, ok := comply.Lookup(res.Regime); ok {
		prefix = r.RefPrefix
	}
	updates := ctrl.ac.CanUpdateProjectSubmission(ctx, res)
	return &projectSubmissionPayload{
		ProjectSubmission: res,
		Ref:               res.Ref(prefix),
		Coverage:          res.Coverage(),
		Next:              res.Next(),
		CanUpdate:         updates && !res.Sent(),
		CanAdvance:        updates && res.Next() != "",
		CanDelete:         !res.Sent() && ctrl.ac.CanDeleteProjectSubmission(ctx, res),
	}
}

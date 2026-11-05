package service

import (
	"bytes"
	"context"
	_ "embed"
	"io"
	"strings"

	"github.com/crusttech/human/server/pkg/errors"
	"github.com/crusttech/human/server/pkg/scope"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/comply"
	"github.com/crusttech/human/server/system/renderer"
	"github.com/crusttech/human/server/system/types"
)

type (
	submissionRenderer interface {
		Render(ctx context.Context, p *renderer.RendererPayload) (io.ReadSeeker, error)
	}

	// SubmissionExport is a submission's report as a PDF.
	SubmissionExport struct {
		Filename string
		Document io.ReadSeeker
	}
)

//go:embed templates/project_submission.html
var submissionExportTemplate []byte

var regimeNames = map[string]string{
	types.ComplyRegimeEuAiAct: "EU AI Act",
}

// Export renders a submission's report as a PDF, as it stands.
func (svc *projectSubmission) Export(ctx context.Context, ID uint64) (out *SubmissionExport, err error) {
	aProps := &projectSubmissionActionProps{}

	err = func() error {
		res, err := svc.loadReadable(ctx, scope.CapRead, ID, aProps)
		if err != nil {
			return err
		}
		if svc.renderer == nil {
			return ProjectSubmissionErrExportUnavailable()
		}
		vars, err := svc.exportVariables(ctx, res)
		if err != nil {
			return err
		}
		doc, err := svc.renderer.Render(ctx, &renderer.RendererPayload{
			Template:     bytes.NewReader(submissionExportTemplate),
			TemplateType: types.DocumentTypeHTML,
			TargetType:   types.DocumentTypePDF,
			Variables:    vars,
		})
		if err != nil && strings.Contains(err.Error(), "driver not found") {
			return ProjectSubmissionErrExportUnavailable()
		}
		if err != nil {
			return ProjectSubmissionErrExportFailed().Wrap(err)
		}
		out = &SubmissionExport{Filename: vars["ref"].(string) + ".pdf", Document: doc}
		return nil
	}()

	return out, svc.recordAction(ctx, aProps, ProjectSubmissionActionExport, err)
}

func (svc *projectSubmission) exportVariables(ctx context.Context, s *types.ProjectSubmission) (map[string]interface{}, error) {
	regime, _ := comply.Lookup(s.Regime)
	o, ok := regime.Obligation(s.Obligation)
	if !ok {
		return nil, ProjectSubmissionErrInvalidObligation()
	}
	vars := map[string]interface{}{
		"ref":        s.Ref(regime.RefPrefix),
		"regimeName": regimeNames[s.Regime],
		"obligation": o,
		"scope":      s.Meta.Scope,
		"dueNote":    s.Meta.DueNote,
		"status":     submissionStatusWords[s.Status],
		"coverage":   s.Coverage(),
		"sections":   s.Meta.Sections,
	}
	if s.DueAt != nil {
		vars["due"] = s.DueAt.Format("2 Jan 2006")
	}
	if s.Meta.GeneratedAt != nil {
		vars["generated"] = s.Meta.GeneratedAt.UTC().Format("2 Jan 2006 15:04") + " UTC"
	}
	if v, err := store.LookupProjectByID(ctx, svc.store, s.RevisionID); err == nil {
		vars["version"] = comply.VersionName(v)
	} else if !errors.IsNotFound(err) {
		return nil, err
	}
	if s.AiSystemID != 0 {
		if sys, err := store.LookupProjectAiSystemByID(ctx, svc.store, s.AiSystemID); err == nil {
			vars["aiSystem"] = firstNonEmpty(sys.Meta.Short, sys.Handle)
		} else if !errors.IsNotFound(err) {
			return nil, err
		}
	}
	return vars, nil
}

var submissionStatusWords = map[string]string{
	types.SubmissionAuto:      "Auto-drafted",
	types.SubmissionDraft:     "Draft",
	types.SubmissionReview:    "In review",
	types.SubmissionSubmitted: "Submitted",
	types.SubmissionAck:       "Acknowledged",
	types.SubmissionOverdue:   "Overdue",
}

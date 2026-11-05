package rest

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crusttech/human/server/system/rest/request"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

// stubSubmissions holds one submission of chain 1, exported as pdf.
type stubSubmissions struct {
	service.ProjectSubmissionService
	sub *types.ProjectSubmission
	pdf []byte
}

func (s stubSubmissions) FindByID(context.Context, uint64) (*types.ProjectSubmission, error) {
	return s.sub, nil
}

func (stubSubmissions) RootOf(_ context.Context, projectID uint64) uint64 {
	if projectID == 2 {
		return 1
	}
	return projectID
}

func (s stubSubmissions) Export(context.Context, uint64) (*service.SubmissionExport, error) {
	return &service.SubmissionExport{Filename: "DRAFT-0003.pdf", Document: bytes.NewReader(s.pdf)}, nil
}

// Export serves the report as a PDF download named by its ref, from any
// version of the submission's chain and no other.
func TestProjectSubmissionExportServesThePDF(t *testing.T) {
	pdf := []byte("%PDF-1.7 report")
	ctrl := &ProjectSubmission{svc: stubSubmissions{sub: &types.ProjectSubmission{ID: 9, ProjectID: 1}, pdf: pdf}}

	out, err := ctrl.Export(context.Background(), &request.ProjectSubmissionExport{ProjectID: 2, SubmissionID: 9})
	require.NoError(t, err)
	serve, ok := out.(func(http.ResponseWriter, *http.Request))
	require.True(t, ok, "the export is served as a file, not as JSON")

	w := httptest.NewRecorder()
	serve(w, httptest.NewRequest(http.MethodGet, "/projects/2/submissions/9/export", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, string(types.DocumentTypePDF), w.Header().Get("Content-Type"))
	require.Equal(t, "attachment; filename=DRAFT-0003.pdf", w.Header().Get("Content-Disposition"))
	require.Equal(t, pdf, w.Body.Bytes())

	_, err = ctrl.Export(context.Background(), &request.ProjectSubmissionExport{ProjectID: 5, SubmissionID: 9})
	require.Error(t, err, "another chain's submission is not there")
}

package compose

import (
	"bytes"
	"context"
	"net/http"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/tests/helpers"
)

// A TAQ exported over the API needs read on it; a project's is refused by name
func TestNamespaceExportBundleTAQ(t *testing.T) {
	var (
		ctx = context.Background()
		h   = newHelper(t)
		s   = service.DefaultStore
		now = time.Now()
	)
	h.noError(store.TruncateAutomationNgAutomations(ctx, s))

	taq := &automationTypes.NgAutomation{ID: id.Next(), Handle: "exported_taq", Meta: &automationTypes.NgAutomationMeta{Short: "Exported"}, CreatedAt: now}
	theirs := &automationTypes.NgAutomation{ID: id.Next(), Handle: "their_taq", ProjectID: id.Next(), Meta: &automationTypes.NgAutomationMeta{Short: "A project's"}, CreatedAt: now}
	h.noError(store.CreateAutomationNgAutomation(ctx, s, taq, theirs))

	_, body := h.exportBundle("select=taq:exported_taq")
	h.a.Contains(string(body), "not allowed to export")

	helpers.AllowMe(h, taq.RbacResource(), "read")
	status, body := h.exportBundle("select=taq:exported_taq")
	h.a.Equal(http.StatusOK, status)
	r, err := bundle.OpenZip(bytes.NewReader(body), int64(len(body)))
	h.a.NoError(err, string(body))
	parts := r.Manifest().PartsOf(bundle.PartResources)
	h.a.Len(parts, 1)
	h.a.Equal("taq exported_taq", parts[0].Holds[0].Kind+" "+parts[0].Holds[0].Handle)

	helpers.AllowMe(h, theirs.RbacResource(), "read")
	_, body = h.exportBundle("select=taq:their_taq")
	h.a.Contains(string(body), "taq their_taq belongs to a project")
}

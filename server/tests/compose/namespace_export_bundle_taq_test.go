package compose

import (
	"bytes"
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	automationTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/bundle"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/steinfletcher/apitest-jsonpath"
)

// A TAQ exported over the API needs export on it; a project's is refused by name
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
	_, body = h.exportBundle("select=taq:exported_taq")
	h.a.Contains(string(body), "not allowed to export", "read alone does not export")

	helpers.AllowMe(h, taq.RbacResource(), "export")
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

// The export plan lists the IDs a TAQ holds that could not be written as
// handles, with what they name and where they sit
func TestNamespaceExportPlanUnportable(t *testing.T) {
	var (
		ctx  = context.Background()
		h    = newHelper(t)
		s    = service.DefaultStore
		gone = strconv.FormatUint(id.Next(), 10)
	)
	h.noError(store.TruncateAutomationNgAutomations(ctx, s))

	taq := &automationTypes.NgAutomation{
		ID: id.Next(), Handle: "lost_taq", Meta: &automationTypes.NgAutomationMeta{Short: "Lost"}, CreatedAt: time.Now(),
		Steps: automationTypes.NgAutomationStepSet{{ID: id.Next(), Handle: "find", Kind: "function", Ref: "composeRecordsSearch", Arguments: []*automationTypes.Expr{
			{Target: "module", Type: "ID", Value: gone},
		}}},
	}
	h.noError(store.CreateAutomationNgAutomation(ctx, s, taq))
	helpers.AllowMe(h, taq.RbacResource(), "export")

	var aux struct {
		Response struct {
			Holds      []bundle.Item `json:"holds"`
			Unportable []bundle.Item `json:"unportable"`
		}
	}
	h.apiInit().
		Get("/namespace/export/bundle").
		Query("select", "taq:lost_taq").
		Query("depth", "alone").
		Expect(h.t).
		Status(http.StatusOK).
		Assert(jsonpath.Present("$.response.unportable")).
		End().
		JSON(&aux)

	h.a.Len(aux.Response.Unportable, 1)
	h.a.Equal(gone, aux.Response.Unportable[0].Handle)
	h.a.Equal("module", aux.Response.Unportable[0].Kind)
	h.a.Contains(aux.Response.Unportable[0].Name, "taq lost_taq")
}

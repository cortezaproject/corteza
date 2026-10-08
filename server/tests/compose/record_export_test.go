package compose

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// A failed export reports its error, not an empty file, and not as an
// attachment, which browsers hide behind their own error page.
func TestRecordExport_failureReportsTheError(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("record export failure module")
	helpers.AllowMe(h, module.RbacResource(), "records.search")
	h.makeRecord(module, &types.RecordValue{Name: "name", Value: "a"})

	rsp := h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d/record/export.csv", module.NamespaceID, module.ID)).
		Query("fields", "name").
		Query("filter", "nope = 1").
		Expect(t).
		Status(http.StatusInternalServerError).
		End()

	raw, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)

	h.a.Empty(rsp.Response.Header.Get("Content-Disposition"))
	h.a.NotEmpty(string(raw))
}

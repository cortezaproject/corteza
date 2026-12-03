package system

import (
	"io"
	"net/http"
	"testing"

	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// Exporting users takes users.export: listing them is not enough, and is
// not needed
func TestUserExportNeedsUsersExport(t *testing.T) {
	h := newHelper(t)
	h.createUserWithEmail("exported.person@example.test")
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.UserRbacResource(0), "read")

	h.apiInit().
		Get("/users/export/out.zip").
		Header("Accept", "application/json").
		Expect(t).
		Assert(helpers.AssertError("user.errors.notAllowedToExport")).
		End()

	helpers.DenyMe(h, types.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, types.ComponentRbacResource(), "users.export")
	rsp := h.apiInit().
		Get("/users/export/out.zip").
		Expect(t).
		Status(http.StatusOK).
		End()
	defer rsp.Response.Body.Close()
	bb, err := io.ReadAll(rsp.Response.Body)
	h.noError(err)
	h.a.Equal("PK", string(bb[:2]), string(bb))
}

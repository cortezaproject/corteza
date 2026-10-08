package system

import (
	"net/http"
	"testing"

	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

func Test_dal_driver_list(t *testing.T) {
	h := newHelper(t)

	h.apiInit().
		Get("/dal/drivers/").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		// Every registered driver is listed; the database one always is.
		Assert(jsonpath.Contains("$.response.set[*].type", "corteza::dal:driver:rdbms")).
		Assert(jsonpath.Present("$.response.set[0].operations")).
		End()
}

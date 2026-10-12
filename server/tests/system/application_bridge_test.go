package system

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	composeService "github.com/crusttech/human/server/compose/service"
	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/auth"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

// A signed-in viewer's call runs as them, held to the declaration the shell
// sends with it.
func TestApplicationBridge(t *testing.T) {
	h := newHelper(t)
	ctx := context.Background()

	slug := "ns_" + rs()
	ns := &composeTypes.Namespace{ID: id.Next(), Name: slug, Slug: slug, CreatedAt: time.Now()}
	h.noError(store.CreateComposeNamespace(ctx, service.DefaultStore, ns))
	// Through the service, so the module's records have a store to go to.
	mod, err := composeService.DefaultModule.Create(
		auth.SetIdentityToContext(ctx, auth.ServiceUser()),
		&composeTypes.Module{NamespaceID: ns.ID, Name: "Leads", Handle: "leads", Fields: composeTypes.ModuleFieldSet{
			{Name: "name", Kind: "String"},
		}},
	)
	h.noError(err)

	helpers.AllowMe(h, composeTypes.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, composeTypes.ModuleRbacResource(0, 0), "read", "records.search", "record.create")
	helpers.AllowMe(h, composeTypes.RecordRbacResource(0, 0, 0), "read")
	helpers.AllowMe(h, composeTypes.ModuleFieldRbacResource(0, 0, 0), "record.value.read", "record.value.update")

	meta := fmt.Sprintf(`{"namespace":%q,"namespaceID":"%d","modules":["leads"],"moduleIDs":{"leads":"%d"},"writes":["leads"]}`, slug, ns.ID, mod.ID)

	h.apiInit().
		Post("/application/bridge").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"op":"modules","meta":%s}`, meta)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response[0].handle`, "leads")).
		Assert(jsonpath.Equal(`$.response[0].writable`, true)).
		Assert(jsonpath.Equal(`$.response[0].fields[0].name`, "name")).
		End()

	h.apiInit().
		Post("/application/bridge").
		Header("Accept", "application/json").
		JSON(fmt.Sprintf(`{"op":"records.list","args":{"module":"deals"},"meta":%s}`, meta)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP(`module "deals" is not declared for this app`)).
		End()

	h.apiInit().
		Post("/application/bridge").
		Header("Accept", "application/json").
		JSON(`{"op":"records.list","args":{"module":"leads"},"meta":"not a declaration"}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP(`declaration could not be read`)).
		End()
}

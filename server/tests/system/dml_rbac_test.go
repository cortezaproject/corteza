package system

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

const dmlMappingBody = `{"namespaceHandle":"dml_rbac","sourceIdent":"people","moduleHandle":"people","columns":[{"sourceIdent":"name","fieldName":"name","fieldKind":"String"}]}`

func (h helper) clearDml() {
	ctx := context.Background()
	h.noError(store.TruncateDmlImportRuns(ctx, service.DefaultStore))
	h.noError(store.TruncateDmlMappings(ctx, service.DefaultStore))
	h.noError(store.TruncateDmlConnections(ctx, service.DefaultStore))
}

// createDmlConnection stores a database import connection without registering
// it with the DAL: the checks under test come before any read of the source.
func (h helper) createDmlConnection(handle, connType string) *types.DmlConnection {
	c := &types.DmlConnection{
		ID:        id.Next(),
		Handle:    handle,
		Label:     handle,
		Params:    types.DmlConnectionParams{Type: connType, Params: map[string]any{}},
		CreatedAt: time.Now(),
	}
	h.noError(store.CreateDmlConnection(context.Background(), service.DefaultStore, c))
	return c
}

func (h helper) createDmlMapping(connectionID uint64) *types.DmlMapping {
	mp := &types.DmlMapping{
		ID:           id.Next(),
		ConnectionID: connectionID,
		SourceIdent:  "people",
		ModuleHandle: "people",
		Columns:      types.DmlColumnMapSet{{SourceIdent: "name", FieldName: "name", FieldKind: "String"}},
		CreatedAt:    time.Now(),
	}
	h.noError(store.CreateDmlMapping(context.Background(), service.DefaultStore, mp))
	return mp
}

func (h helper) createDmlRun(mp *types.DmlMapping) *types.DmlImportRun {
	run := &types.DmlImportRun{ID: id.Next(), ConnectionID: mp.ConnectionID, MappingID: mp.ID, Method: "background", Status: "completed"}
	h.noError(store.CreateDmlImportRun(context.Background(), service.DefaultStore, run))
	return run
}

func Test_dml_reaches_only_database_import_connections(t *testing.T) {
	h := newHelper(t)
	h.clearDml()
	defer h.clearDml()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dml-connections.search")
	helpers.AllowMe(h, types.DmlConnectionRbacResource(0), "read", "update", "import")

	internal := h.createDmlConnection("internal-publish", "corteza::dal:connection:internal")
	primary := h.getPrimaryConnection()

	// 0 is the DAL's primary connection, @Human's own database.
	for _, connID := range []uint64{0, primary.ID, internal.ID} {
		h.apiInit().
			Get(fmt.Sprintf("/dml/connections/%d/models", connID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertErrorP("not found")).
			End()

		h.apiInit().
			Post(fmt.Sprintf("/dml/connections/%d/mapping", connID)).
			Header("Accept", "application/json").
			Header("Content-Type", "application/json").
			Body(dmlMappingBody).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertErrorP("not found")).
			End()
	}

	h.apiInit().
		Get("/dml/connections").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len("$.response.set", 0)).
		End()
}

func Test_dml_connection_read_is_per_connection(t *testing.T) {
	h := newHelper(t)
	h.clearDml()
	defer h.clearDml()

	a := h.createDmlConnection("dml_a", "corteza::dal:connection:dsn")
	b := h.createDmlConnection("dml_b", "corteza::dal:connection:dsn")
	runB := h.createDmlRun(h.createDmlMapping(b.ID))

	helpers.AllowMe(h, types.ComponentRbacResource(), "dml-connections.search")
	helpers.AllowMe(h, types.DmlConnectionRbacResource(0), "read")
	helpers.DenyMe(h, types.DmlConnectionRbacResource(b.ID), "read")

	h.apiInit().
		Get("/dml/connections").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len("$.response.set", 1)).
		Assert(jsonpath.Equal("$.response.set[0].handle", "dml_a")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/dml/connections/%d", a.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/dml/connections/%d", b.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to read")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/dml/connections/%d/models", b.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to read")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/dml/connections/%d/mapping/%d/import/%d", b.ID, runB.MappingID, runB.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to read")).
		End()
}

func Test_dml_mappings_take_update_on_their_connection(t *testing.T) {
	h := newHelper(t)
	h.clearDml()
	defer h.clearDml()

	a := h.createDmlConnection("dml_a", "corteza::dal:connection:dsn")
	b := h.createDmlConnection("dml_b", "corteza::dal:connection:dsn")
	mp := h.createDmlMapping(a.ID)

	helpers.AllowMe(h, types.DmlConnectionRbacResource(0), "read")

	h.apiInit().
		Post(fmt.Sprintf("/dml/connections/%d/mapping", a.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(dmlMappingBody).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to change the mappings of")).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/dml/connections/%d/mapping/%d", a.ID, mp.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(dmlMappingBody).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to change the mappings of")).
		End()

	h.apiInit().
		Delete(fmt.Sprintf("/dml/connections/%d/mapping/%d", a.ID, mp.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to change the mappings of")).
		End()

	helpers.AllowMe(h, types.DmlConnectionRbacResource(a.ID), "update")

	h.apiInit().
		Put(fmt.Sprintf("/dml/connections/%d/mapping/%d", a.ID, mp.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(dmlMappingBody).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	// A mapping is reached only through the connection that holds it.
	h.apiInit().
		Get(fmt.Sprintf("/dml/connections/%d/mapping/%d", b.ID, mp.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not found")).
		End()

	h.apiInit().
		Put(fmt.Sprintf("/dml/connections/%d/mapping/%d", b.ID, mp.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(dmlMappingBody).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not found")).
		End()

	h.apiInit().
		Delete(fmt.Sprintf("/dml/connections/%d/mapping/%d", a.ID, mp.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func Test_dml_import_takes_import_on_its_connection(t *testing.T) {
	h := newHelper(t)
	h.clearDml()
	defer h.clearDml()

	a := h.createDmlConnection("dml_a", "corteza::dal:connection:dsn")
	mp := h.createDmlMapping(a.ID)
	run := h.createDmlRun(mp)

	helpers.AllowMe(h, types.DmlConnectionRbacResource(0), "read", "update")

	h.apiInit().
		Post(fmt.Sprintf("/dml/connections/%d/mapping/%d/import", a.ID, mp.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(`{"method":"background"}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to run imports from")).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/dml/connections/%d/mapping/%d/import/%d", a.ID, mp.ID, run.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal("$.response.status", "completed")).
		End()
}

func Test_dml_connection_create_takes_its_own_operation(t *testing.T) {
	h := newHelper(t)
	h.clearDml()
	defer h.clearDml()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dal-connection.create")

	h.apiInit().
		Post("/dml/connections").
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(`{"handle":"dml_new","params":{"type":"corteza::dal:connection:dsn","params":{"dsn":"sqlite3://file::memory:"}}}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("not allowed to create database import connections")).
		End()
}

func Test_dml_connection_masks_credentials(t *testing.T) {
	h := newHelper(t)
	h.clearDml()
	defer h.clearDml()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dml-connection.create", "dml-connections.search")
	helpers.AllowMe(h, types.DmlConnectionRbacResource(0), "read")

	body := `{"handle":"masked","params":{"type":"corteza::dal:connection:rest","params":{` +
		`"url":"https://svc:Hunter2@api.example/v1",` +
		`"auth":{"method":"basic","params":{"username":"svc","password":"Hunter2"}}}}}`

	assertMasked := func(res *http.Response, _ *http.Request) error {
		bb, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		if strings.Contains(string(bb), "Hunter2") {
			return fmt.Errorf("response carries a credential: %s", bb)
		}
		if !strings.Contains(string(bb), "svc:xxxxx@api.example") {
			return fmt.Errorf("response lost the masked URL: %s", bb)
		}
		return nil
	}

	h.apiInit().
		Post("/dml/connections").
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(body).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(assertMasked).
		End()

	set, _, err := store.SearchDmlConnections(context.Background(), service.DefaultStore, types.DmlConnectionFilter{Handle: "masked"})
	h.noError(err)
	h.a.Len(set, 1)
	h.a.Equal("https://svc:Hunter2@api.example/v1", set[0].Params.Params["url"], "the stored URL keeps its password")

	h.apiInit().
		Get("/dml/connections").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(assertMasked).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/dml/connections/%d", set[0].ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(assertMasked).
		End()
}

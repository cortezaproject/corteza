package system

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
)

func (h helper) clearDalConnections() {
	cc, _, err := store.SearchDalConnections(context.Background(), service.DefaultStore, types.DalConnectionFilter{})
	h.noError(err)

	for _, c := range cc {
		if c.Type == types.DalPrimaryConnectionResourceType {
			continue
		}
		h.noError(store.DeleteDalConnection(context.Background(), service.DefaultStore, c))
	}
}

func (h helper) getPrimaryConnection() *types.DalConnection {
	cc, _, err := store.SearchDalConnections(context.Background(), service.DefaultStore, types.DalConnectionFilter{Type: types.DalPrimaryConnectionResourceType})
	h.a.NoError(err)

	if len(cc) != 1 {
		h.a.FailNow("invalid state: no or too many primary connections")
	}

	return cc[0]
}

func (h helper) createDalConnection(res *types.DalConnection) *types.DalConnection {
	if res.ID == 0 {
		res.ID = id.Next()
	}

	if res.Meta.Name == "" {
		res.Meta.Name = "Test Connection"
	}
	if res.Handle == "" {
		res.Handle = "test_connection"
	}
	if res.Type == "" {
		res.Type = types.DalConnectionResourceType
	}
	if res.Meta.Ownership == "" {
		res.Meta.Ownership = "tester"
	}

	if res.Config.DAL == nil {
		res.Config.DAL = &types.DalConnectionConfigDAL{
			Type: "corteza::dal:connection:dsn",
			Params: map[string]any{
				"dsn": "sqlite3://file::memory:?cache=shared&mode=memory",
			},
		}
	}

	if res.Config.DAL.ModelIdent == "" {
		res.Config.DAL.ModelIdent = "compose_records_{{namespace}}_{{module}}"
	}

	if res.CreatedAt.IsZero() {
		res.CreatedAt = time.Now()
	}
	if res.CreatedBy == 0 {
		res.CreatedBy = h.cUser.ID
	}

	h.a.NoError(service.DefaultStore.CreateDalConnection(context.Background(), res))
	h.a.NoError(service.DefaultDalConnection.ReloadConnections(context.Background()))
	return res
}

func Test_dal_connection_list(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dal-connections.search")
	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "read")

	h.apiInit().
		Get("/dal/connections/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Len("$.response.set", 1)).
		End()
}

func Test_dal_connection_list_forbidden(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	h.apiInit().
		Get("/dal/connections/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("dal-connection.errors.notAllowedToSearch")).
		End()
}

func Test_dal_connection_list_forbidden_read(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dal-connections.search")

	h.apiInit().
		Get("/dal/connections/").
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(jsonpath.Len("$.response.set", 0)).
		End()
}

func Test_dal_connection_create(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dal-connection.create")
	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "dal-config.manage")

	h.apiInit().
		Post("/dal/connections/").
		Body(loadScenarioRequest(t, "generic.json")).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present("$.response.connectionID")).
		End()
}

func Test_dal_connection_create_invalid_type(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dal-connection.create")

	h.apiInit().
		Post("/dal/connections/").
		Body(loadScenarioRequest(t, "generic.json")).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertErrorP("corteza::system:primary-dal-connection")).
		End()
}

func Test_dal_connection_create_forbidden(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	h.apiInit().
		Post("/dal/connections/").
		Body(loadScenarioRequest(t, "generic.json")).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("dal-connection.errors.notAllowedToCreate")).
		End()
}

func Test_dal_connection_update(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
	})

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "update", "dal-config.manage")

	h.apiInit().
		Put(fmt.Sprintf("/dal/connections/%d", sl.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(loadScenarioRequest(t, "generic.json")).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal("$.response.handle", "test_connection_edited")).
		End()
}

func Test_dal_connection_create_dal_config_forbidden(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	helpers.AllowMe(h, types.ComponentRbacResource(), "dal-connection.create")

	h.apiInit().
		Post("/dal/connections/").
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(`{"handle":"with_dal","type":"corteza::system:dal-connection","meta":{"name":"With DAL"},"config":{"dal":{"type":"corteza::dal:connection:dsn","params":{"dsn":"sqlite3://file::memory:?cache=shared&mode=memory"}}}}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("dal-connection.errors.notAllowedToCreate")).
		End()

	h.apiInit().
		Post("/dal/connections/").
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(`{"handle":"without_dal","type":"corteza::system:dal-connection","meta":{"name":"Without DAL"},"config":{}}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present("$.response.connectionID")).
		End()
}

func Test_dal_connection_update_keeps_meta_and_config(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	c := h.createDalConnection(&types.DalConnection{Handle: "test_connection"})

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "update", "dal-config.manage")

	const dsn = "sqlite3://file::memory:?cache=shared&mode=memory&_edited=1"

	h.apiInit().
		Put(fmt.Sprintf("/dal/connections/%d", c.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(fmt.Sprintf(`{
			"handle": "test_connection",
			"type": "corteza::system:primary-dal-connection",
			"meta": {"name": "Edited", "ownership": "Ops", "location": {"properties": {"name": "Ljubljana"}}},
			"config": {"dal": {"type": "corteza::dal:connection:dsn", "params": {"dsn": %q}, "modelIdent": "edited_{{module}}"}}
		}`, dsn)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal("$.response.meta.name", "Edited")).
		Assert(jsonpath.Equal("$.response.config.dal.params.dsn", dsn)).
		End()

	stored, err := store.LookupDalConnectionByID(context.Background(), service.DefaultStore, c.ID)
	h.noError(err)
	h.a.Equal("Edited", stored.Meta.Name)
	h.a.Equal("Ops", stored.Meta.Ownership)
	h.a.Equal("Ljubljana", stored.Meta.Location.Properties.Name)
	h.a.Equal(dsn, stored.Config.DAL.Params["dsn"])
	h.a.Equal("edited_{{module}}", stored.Config.DAL.ModelIdent)
	h.a.Equal(types.DalConnectionResourceType, stored.Type, "type is fixed at create")
	h.a.Equal(c.CreatedBy, stored.CreatedBy)
}

func Test_dal_connection_update_hides_dal_config(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()
	h.clearActionLog()

	c := h.createDalConnection(&types.DalConnection{Handle: "test_connection"})

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "update")

	h.apiInit().
		Put(fmt.Sprintf("/dal/connections/%d", c.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(`{"handle": "test_connection", "type": "corteza::system:dal-connection", "meta": {"name": "Renamed"}, "config": {}}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal("$.response.meta.name", "Renamed")).
		Assert(jsonpath.NotPresent("$.response.config.dal")).
		End()

	stored, err := store.LookupDalConnectionByID(context.Background(), service.DefaultStore, c.ID)
	h.noError(err)
	h.a.Equal(c.Config.DAL.Params["dsn"], stored.Config.DAL.Params["dsn"])

	// the audit diff is what was saved, not what the caller was shown
	aa, _, err := store.SearchActionlogs(context.Background(), service.DefaultStore, actionlog.Filter{
		Resource: "system:dal-connection",
		Action:   "update",
	})
	h.noError(err)
	h.a.NotEmpty(aa)

	keys := []string{}
	for _, ch := range aa[0].Delta {
		keys = append(keys, ch.Key)
	}
	h.a.Contains(keys, "meta.name")
	for _, k := range keys {
		h.a.NotContains(k, "config.dal", "a rename must not log the DAL config as changed")
	}
}

func Test_dal_connection_update_primary(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.getPrimaryConnection()

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "update")

	// a bit of a problem with testing primary connection update
	//
	// when using (for running tests) anything else than connection params specified
	// in the generic.json scenario, the update will fail
	// with "can not update connection parameters for primary ..."
	//
	// see Update on dalConnection service.

	h.apiInit().
		Put(fmt.Sprintf("/dal/connections/%d", sl.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(loadScenarioRequest(t, "generic.json")).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal("$.response.meta.name", "Primary Connection EDITED")).
		End()
}

func Test_dal_connection_update_forbidden(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
	})

	h.apiInit().
		Put(fmt.Sprintf("/dal/connections/%d", sl.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(loadScenarioRequest(t, "generic.json")).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("dal-connection.errors.notAllowedToUpdate")).
		End()
}

func Test_dal_connection_read(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
	})

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "read")

	h.apiInit().
		Get(fmt.Sprintf("/dal/connections/%d", sl.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present("$.response.connectionID")).
		End()
}

func Test_dal_connection_read_forbidden(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
	})

	h.apiInit().
		Get(fmt.Sprintf("/dal/connections/%d", sl.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("dal-connection.errors.notAllowedToRead")).
		End()
}

func Test_dal_connection_delete(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
	})

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "delete")

	h.apiInit().
		Delete(fmt.Sprintf("/dal/connections/%d", sl.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal("$.success.message", "OK")).
		End()
}

func Test_dal_connection_delete_forbidden(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
	})

	h.apiInit().
		Delete(fmt.Sprintf("/dal/connections/%d", sl.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("dal-connection.errors.notAllowedToDelete")).
		End()
}

func Test_dal_connection_undelete(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle:    "test_connection",
		DeletedAt: &h.cUser.CreatedAt,
		DeletedBy: h.cUser.ID,
	})

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "delete")

	h.apiInit().
		Post(fmt.Sprintf("/dal/connections/%d/undelete", sl.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal("$.success.message", "OK")).
		End()
}

func Test_dal_connection_undelete_forbidden(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	sl := h.createDalConnection(&types.DalConnection{
		Handle:    "test_connection",
		DeletedAt: &h.cUser.CreatedAt,
		DeletedBy: h.cUser.ID,
	})

	h.apiInit().
		Post(fmt.Sprintf("/dal/connections/%d/undelete", sl.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("dal-connection.errors.notAllowedToUndelete")).
		End()
}

func Test_dal_connection_update_masks_dsn_password_in_action_log(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()
	h.clearActionLog()

	c := h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
		Config: types.DalConnectionConfig{DAL: &types.DalConnectionConfigDAL{
			Type: "corteza::dal:connection:dsn",
			Params: map[string]any{
				"dsn":  "postgres://admin:OldHunter2@127.0.0.1:1/x",
				"auth": map[string]any{"method": "bearer", "params": map[string]any{"token": "OldTokHunter2"}},
			},
		}},
	})

	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "update", "dal-config.manage")

	h.apiInit().
		Put(fmt.Sprintf("/dal/connections/%d", c.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(`{"handle": "test_connection", "type": "corteza::system:dal-connection", "meta": {"name": "Moved"}, "config": {"dal": {"type": "corteza::dal:connection:dsn", "params": {"dsn": "postgres://admin:NewHunter2@127.0.0.1:2/x", "auth": {"method": "bearer", "params": {"token": "NewTokHunter2"}}}, "modelIdent": "compose_records_{{namespace}}_{{module}}"}}}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	aa, _, err := store.SearchActionlogs(context.Background(), service.DefaultStore, actionlog.Filter{
		Resource: "system:dal-connection",
		Action:   "update",
	})
	h.noError(err)
	h.a.NotEmpty(aa)

	delta, err := json.Marshal(aa[0].Delta)
	h.noError(err)
	h.a.Contains(string(delta), "127.0.0.1:2", "the DSN change is still logged")
	h.a.NotContains(string(delta), "Hunter2")
	h.a.NotContains(string(aa[0].OldState), "Hunter2")
}

// maskedProbe is a data source whose DSN and auth params carry credentials.
func (h helper) maskedProbe() *types.DalConnection {
	return h.createDalConnection(&types.DalConnection{
		Handle: "test_connection",
		Config: types.DalConnectionConfig{DAL: &types.DalConnectionConfigDAL{
			Type: "corteza::dal:connection:dsn",
			Params: map[string]any{
				"dsn": "postgres://admin:Hunter2@127.0.0.1:1/x?sslmode=disable",
				"auth": map[string]any{"method": "oauth2", "params": map[string]any{
					"username":     "svc",
					"clientSecret": "Hunter2",
					"accessToken":  "Hunter2",
				}},
			},
		}},
	})
}

// readBody keeps a response's body in out and fails when it carries a
// credential.
func readBody(out *[]byte) func(*http.Response, *http.Request) error {
	return func(res *http.Response, _ *http.Request) error {
		bb, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		*out = bb
		if strings.Contains(string(bb), "Hunter2") {
			return fmt.Errorf("response carries a credential: %s", bb)
		}
		return nil
	}
}

func Test_dal_connection_read_masks_credentials(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	c := h.maskedProbe()
	helpers.AllowMe(h, types.ComponentRbacResource(), "dal-connections.search")
	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "read", "dal-config.manage")

	var bb []byte
	for _, path := range []string{fmt.Sprintf("/dal/connections/%d", c.ID), "/dal/connections/"} {
		h.apiInit().
			Get(path).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(readBody(&bb)).
			End()
		h.a.Contains(string(bb), "admin:xxxxx@127.0.0.1:1", path)
		h.a.Contains(string(bb), `"username":"svc"`, path)
	}
}

func Test_dal_connection_update_keeps_masked_credentials(t *testing.T) {
	h := newHelper(t)
	defer h.clearDalConnections()

	c := h.maskedProbe()
	helpers.AllowMe(h, types.DalConnectionRbacResource(0), "read", "update", "dal-config.manage")

	var bb []byte
	h.apiInit().
		Get(fmt.Sprintf("/dal/connections/%d", c.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(readBody(&bb)).
		End()

	var read struct {
		Response map[string]any `json:"response"`
	}
	h.noError(json.Unmarshal(bb, &read))
	body := strings.Replace(string(must(json.Marshal(read.Response))), "127.0.0.1:1", "127.0.0.1:2", 1)

	h.apiInit().
		Put(fmt.Sprintf("/dal/connections/%d", c.ID)).
		Header("Accept", "application/json").
		Header("Content-Type", "application/json").
		Body(body).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(readBody(&bb)).
		End()

	stored, err := store.LookupDalConnectionByID(context.Background(), service.DefaultStore, c.ID)
	h.noError(err)
	h.a.Equal("postgres://admin:Hunter2@127.0.0.1:2/x?sslmode=disable", stored.Config.DAL.Params["dsn"])
	auth := stored.Config.DAL.Params["auth"].(map[string]any)["params"].(map[string]any)
	h.a.Equal("Hunter2", auth["clientSecret"])
	h.a.Equal("Hunter2", auth["accessToken"])
}

func must(bb []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return bb
}

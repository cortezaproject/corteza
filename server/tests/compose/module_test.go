package compose

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/spf13/cast"
	"github.com/steinfletcher/apitest"
	jsonpath "github.com/steinfletcher/apitest-jsonpath"
	"github.com/stretchr/testify/require"
)

func (h helper) clearModules() {
	h.clearNamespaces()
	h.noError(store.TruncateComposeModules(context.Background(), service.DefaultStore))
	h.noError(store.TruncateComposeModuleFields(context.Background(), service.DefaultStore))

	models, err := defDal.SearchModels(context.Background())
	h.noError(err)
	for _, m := range models {
		h.noError(defDal.RemoveModel(context.Background(), m.ConnectionID, m.ResourceID))
	}
}

func (h helper) makeModule(ns *types.Namespace, name string, ff ...*types.ModuleField) *types.Module {
	return h.createModule(ns, &types.Module{
		Name:        name,
		NamespaceID: ns.ID,
		Fields:      ff,
		CreatedAt:   time.Now(),
	})
}

func (h helper) createModule(ns *types.Namespace, res *types.Module) *types.Module {
	if res.ID == 0 {
		res.ID = id.Next()
	}
	res.CreatedAt = time.Now()
	h.noError(store.CreateComposeModule(context.Background(), service.DefaultStore, res))

	if res.Config.DAL.ConnectionID == 0 {
		res.Config.DAL.ConnectionID = defDal.GetConnectionByID(0).ID
	}

	_ = res.Fields.Walk(func(f *types.ModuleField) error {
		f.ID = id.Next()
		f.ModuleID = res.ID
		f.NamespaceID = res.NamespaceID
		f.CreatedAt = time.Now()
		return nil
	})

	h.noError(store.CreateComposeModuleField(context.Background(), service.DefaultStore, res.Fields...))

	h.noError(service.DalModelReplace(context.Background(), service.DefaultStore, nil, defDal, ns, res))

	return res
}

func (h helper) lookupModuleByID(ID uint64) *types.Module {
	res, err := store.LookupComposeModuleByID(context.Background(), service.DefaultStore, ID)
	h.noError(err)

	res.Fields, _, err = store.SearchComposeModuleFields(context.Background(), service.DefaultStore, types.ModuleFieldFilter{ModuleID: []uint64{ID}})
	h.noError(err)

	return res
}

func (h helper) lookupModuleByHandle(handle string) *types.Module {
	set, _, err := store.SearchComposeModules(context.Background(), service.DefaultStore, types.ModuleFilter{Handle: handle})
	h.noError(err)
	h.a.Len(set, 1)

	return h.lookupModuleByID(set[0].ID)
}

func TestModuleRead(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Equal(`$.response.name`, m.Name)).
		Assert(jsonpath.Equal(`$.response.moduleID`, fmt.Sprintf("%d", m.ID))).
		End()
}

func TestModuleReadByHandle(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	ns := h.makeNamespace("some-namespace")
	c := h.makeModule(ns, "some-module")

	cbh, err := service.DefaultModule.FindByHandle(h.secCtx(), ns.ID, c.Handle)

	h.noError(err)
	h.a.NotNil(cbh)
	h.a.Equal(cbh.ID, c.ID)
	h.a.Equal(cbh.Handle, c.Handle)
}

func TestModuleList(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")

	h.makeModule(ns, "app")
	h.makeModule(ns, "app")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestModuleListQuery(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")

	h.createModule(ns, &types.Module{
		Name:        "name",
		Handle:      "handle",
		NamespaceID: ns.ID,
	})

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		Query("query", "handle").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present("$.response.set != null")).
		End()
}

func TestModuleList_filterForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")

	h.makeModule(ns, "module")
	f := h.makeModule(ns, "module_forbidden")

	helpers.DenyMe(h, types.ModuleRbacResource(0, f.ID), "read")

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.NotPresent(`$.response.set[? @.name=="module_forbidden"]`)).
		End()
}

func TestModuleCreateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	ns := h.makeNamespace("some-namespace")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		Header("Accept", "application/json").
		FormData("name", "some-module").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.notAllowedToCreate")).
		End()
}

func TestModuleCreate(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")

	ns := h.makeNamespace("some-namespace")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		FormData("name", "some-module").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

// A default value is stored without a field name — the field it belongs to
// already says which one it is. Only the update path used to canonicalise it,
// so a module created with names in its defaults had them stripped the first
// time anything else about it was edited, and the stored shape changed under
// the caller for a field they had not touched.
func TestModuleCreate_defaultValueIsCanonicalisedLikeUpdate(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")

	ns := h.makeNamespace("some-namespace")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		JSON(`{"name":"defaults-module","handle":"defaults_module","fields":[
			{"name":"title","kind":"String"},
			{"name":"stage","kind":"String","defaultValue":[{"name":"stage","value":"applied"}]}
		]}`).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	m := h.lookupModuleByHandle("defaults_module")
	h.a.NotNil(m)

	created := m.Fields.FindByName("stage")
	h.a.NotNil(created)
	h.a.Len(created.DefaultValue, 1)
	h.a.Equal("applied", created.DefaultValue[0].Value)
	h.a.Equal("", created.DefaultValue[0].Name)

	// Editing an unrelated field must leave the default exactly as created.
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		JSON(fmt.Sprintf(`{"name":"defaults-module","handle":"defaults_module","fields":[
			{"fieldID":"%d","name":"title","kind":"String","label":"Title"},
			{"fieldID":"%d","name":"stage","kind":"String","defaultValue":[{"name":"","value":"applied"}]}
		]}`, m.Fields.FindByName("title").ID, created.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	after := h.lookupModuleByHandle("defaults_module").Fields.FindByName("stage")
	h.a.NotNil(after)
	h.a.Equal(created.DefaultValue[0].Name, after.DefaultValue[0].Name)
	h.a.Equal(created.DefaultValue[0].Value, after.DefaultValue[0].Value)
}

func TestModuleCreateInvalidField(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")

	ns := h.makeNamespace("some-namespace")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		JSON(`{ "name": "mod", "fields": [{ "name": "a", "kind": "Number" }] }`).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.invalidHandle")).
		End()
}

func TestModuleUpdateForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Header("Accept", "application/json").
		FormData("name", "changed-name").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.notAllowedToUpdate")).
		End()
}

func TestModuleUpdate(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		FormData("name", "changed-name").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		Assert(jsonpath.Present("$.response.updatedAt")).
		End()

	m, err := store.LookupComposeModuleByID(context.Background(), service.DefaultStore, m.ID)
	h.noError(err)
	h.a.NotNil(m)
	h.a.Equal("changed-name", m.Name)
}

func TestModuleFieldsUpdate(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "String", Name: "existing"})
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	f := m.Fields[0]
	fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "existing_edited", "kind": "Number" }, { "name": "added", "kind": "DateTime" }] }`, m.Name, f.ID)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	m = h.lookupModuleByID(m.ID)
	h.a.NotNil(m)
	h.a.NotNil(m.Fields)
	h.a.Len(m.Fields, 2)

	h.a.NotNil(m.Fields[0].UpdatedAt)
	h.a.Equal(m.Fields[0].Name, "existing_edited")
	h.a.Equal(m.Fields[0].Kind, "Number")
	h.a.Nil(m.Fields[1].UpdatedAt)
	h.a.Equal(m.Fields[1].Name, "added")
	h.a.Equal(m.Fields[1].Kind, "DateTime")
}

func TestModuleFieldsUpdate_invalidHandle(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	ns := h.makeNamespace("some-namespace")
	mod := h.makeModule(ns, "mod", &types.ModuleField{
		Name: "a",
		Kind: "String",
	})

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, mod.ID)).
		JSON(`{ "name": "mod", "confirmConsequences": true, "fields": [{ "name": "a", "kind": "String" }] }`).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()
}

func TestModuleUpdateWithReservedFieldName(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "String", Name: "ownedBy"})
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	f := m.Fields[0]
	fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "ownedBy", "kind": "Number" }]}`, m.Name, f.ID)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	f = m.Fields[0]
	fjs = fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "updatedBy", "kind": "Number" }]}`, m.Name, f.ID)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.fieldNameReserved")).
		End()
}

func TestModuleCreateWithReservedFieldName(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	fjs := fmt.Sprintf(`{ "name": "foo", "fields": [{ "name": "ownedBy", "kind": "Number" }]}`)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		Header("Accept", "application/json").
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.fieldNameReserved")).
		End()
}

func TestModuleCreateWithSystemAttributeFieldName(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	for _, name := range []string{"id", "ID", "tenantID", "projectID", "createdByAgent", "namespaceID", "moduleID", "new", "old", "or", "Or", "NULL", "desc", "nil", "toJSON", "count", "Count", "COUNT"} {
		t.Run(name, func(t *testing.T) {
			h.apiInit().
				Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
				Header("Accept", "application/json").
				JSON(fmt.Sprintf(`{ "name": "foo", "fields": [{ "name": "%s", "kind": "String" }]}`, name)).
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertError("module.errors.fieldNameReserved")).
				End()
		})
	}
}

func TestModuleFieldNameWithDashOrDot(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")

	for _, name := range []string{"due-date", "due.date"} {
		t.Run("a new field named "+name, func(t *testing.T) {
			h.apiInit().
				Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
				Header("Accept", "application/json").
				JSON(fmt.Sprintf(`{ "name": "foo", "fields": [{ "name": "%s", "kind": "String" }]}`, name)).
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertError("module.errors.fieldNameInvalid")).
				End()
		})
	}

	m := h.makeModule(ns, "saved dotted", &types.ModuleField{Name: "due.date", Kind: "String"})
	f := m.Fields[0]

	t.Run("a saved field keeps its name", func(t *testing.T) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "due.date", "kind": "String" }]}`, m.Name, f.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()
	})

	t.Run("a field added beside it may not", func(t *testing.T) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "due.date", "kind": "String" }, { "name": "end-date", "kind": "String" }]}`, m.Name, f.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("module.errors.fieldNameInvalid")).
			End()
	})
}

// A field's kind is one the platform has: one written in another case is
// stored as the platform writes it, any other is refused, and a field saved
// with an unknown kind keeps it so its module can still be edited.
func TestModuleFieldKinds(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")

	for _, kind := range []string{"date", "NotAKind"} {
		t.Run("a new field of kind "+kind, func(t *testing.T) {
			h.apiInit().
				Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
				Header("Accept", "application/json").
				JSON(fmt.Sprintf(`{ "name": "kinds %s", "fields": [{ "name": "due", "kind": "%s" }]}`, kind, kind)).
				Expect(t).
				Status(http.StatusOK).
				Assert(helpers.AssertError("module.errors.fieldKindUnknown")).
				End()
		})
	}

	t.Run("a kind in another case is stored as the platform writes it", func(t *testing.T) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
			Header("Accept", "application/json").
			JSON(`{ "name": "kinds cased", "fields": [{ "name": "item", "kind": "string" }, { "name": "returned", "kind": "BOOL" }]}`).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Equal(`$.response.fields[0].kind`, "String")).
			Assert(jsonpath.Equal(`$.response.fields[1].kind`, "Bool")).
			End()
	})

	m := h.makeModule(ns, "saved unknown kind", &types.ModuleField{Name: "due", Kind: "date"})
	f := m.Fields[0]

	t.Run("a saved field keeps its kind", func(t *testing.T) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "due", "kind": "date" }]}`, m.Name, f.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()
	})

	t.Run("a field added beside it may not take one", func(t *testing.T) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "due", "kind": "date" }, { "name": "note", "kind": "text" }]}`, m.Name, f.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("module.errors.fieldKindUnknown")).
			End()
	})
}

func TestModuleRefusesDefaultSchemaAlteration(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")

	plain := `{ "name": "plaincol", "kind": "String", "config": { "dal": { "encodingStrategy": { "plain": {} } } } }`

	t.Run("create", func(t *testing.T) {
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "foo", "fields": [%s]}`, plain)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("module.errors.defaultSchemaAlteration")).
			End()
	})

	t.Run("update", func(t *testing.T) {
		m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "String", Name: "name"})
		f := m.Fields[0]

		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "name", "kind": "String" }, %s]}`, m.Name, f.ID, plain)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertError("module.errors.defaultSchemaAlteration")).
			End()

		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "name", "kind": "String" }, { "name": "other", "kind": "String" }]}`, m.Name, f.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()
	})

	t.Run("recover", func(t *testing.T) {
		stuck := &types.ModuleField{ID: id.Next(), Kind: "String", Name: "plaincol"}
		stuck.Config.DAL.EncodingStrategy = &types.EncodingStrategy{EncodingStrategyPlain: &types.EncodingStrategyPlain{}}
		m := h.makeModule(ns, "stuck-module", stuck)
		f := m.Fields[0]

		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "plaincol", "kind": "String" }]}`, m.Name, f.ID)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.NotPresent(`$.response.issues`)).
			End()
	})
}

func TestModuleFieldsUpdate_defaults(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "String", Name: "existing", Required: true, DefaultValue: types.RecordValueSet{&types.RecordValue{Value: "test"}}})

	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	f := m.Fields[0]
	fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "existing_edited", "kind": "String", "isRequired": true, "defaultValue": [{ "value": "test" }] }, { "name": "added", "kind": "Bool", "defaultValue": [{ "value": "1" }] }] }`, m.Name, f.ID)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	m = h.lookupModuleByID(m.ID)
	h.a.NotNil(m)
	h.a.NotNil(m.Fields)
	h.a.Len(m.Fields, 2)

	h.a.Equal(m.Fields[0].Kind, "String")
	h.a.Len(m.Fields[0].DefaultValue, 1)
	h.a.Equal("test", m.Fields[0].DefaultValue[0].Value)

	h.a.Equal(m.Fields[1].Kind, "Bool")
	h.a.Len(m.Fields[1].DefaultValue, 1)
	h.a.Equal("1", m.Fields[1].DefaultValue[0].Value)
}

func TestModuleFieldsDefaultValue(t *testing.T) {
	var ns *types.Namespace

	h := newHelper(t)
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")

	prep := func() {
		h.clearModules()
		ns = h.makeNamespace("some-namespace")
	}

	t.Run("boolean; true", func(t *testing.T) {
		prep()

		m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "Boolean", Name: "boolean"})
		helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

		f := m.Fields[0]
		fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "boolean", "kind": "Boolean", "defaultValue": [{"name": "boolean", "value": "1"}] }] }`, m.Name, f.ID)
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			JSON(fjs).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		m = h.lookupModuleByID(m.ID)
		h.a.NotNil(m)
		h.a.NotNil(m.Fields)
		h.a.Len(m.Fields, 1)

		h.a.NotNil(m.Fields[0].DefaultValue)
		h.a.Len(m.Fields[0].DefaultValue, 1)
		h.a.Equal("1", m.Fields[0].DefaultValue[0].Value)
	})

	t.Run("boolean; false", func(t *testing.T) {
		prep()

		m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "Boolean", Name: "boolean"})
		helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

		f := m.Fields[0]
		fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "boolean", "kind": "Boolean", "defaultValue": [{"name": "boolean", "value": ""}] }] }`, m.Name, f.ID)
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			JSON(fjs).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		m = h.lookupModuleByID(m.ID)
		h.a.NotNil(m)
		h.a.NotNil(m.Fields)
		h.a.Len(m.Fields, 1)

		h.a.NotNil(m.Fields[0].DefaultValue)
		h.a.Len(m.Fields[0].DefaultValue, 1)
		h.a.Equal("", m.Fields[0].DefaultValue[0].Value)
	})

	t.Run("boolean; undefined", func(t *testing.T) {
		prep()

		m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "Boolean", Name: "boolean"})
		helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

		f := m.Fields[0]
		fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "boolean", "kind": "Boolean" }] }`, m.Name, f.ID)
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			JSON(fjs).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		m = h.lookupModuleByID(m.ID)
		h.a.NotNil(m)
		h.a.NotNil(m.Fields)
		h.a.Len(m.Fields, 1)

		h.a.Nil(m.Fields[0].DefaultValue)
		h.a.Len(m.Fields[0].DefaultValue, 0)
	})

	t.Run("boolean; true; compact form", func(t *testing.T) {
		prep()

		m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "Boolean", Name: "boolean"})
		helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

		f := m.Fields[0]
		fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "boolean", "kind": "Boolean", "defaultValue": [{"value": "1"}] }] }`, m.Name, f.ID)
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			JSON(fjs).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		m = h.lookupModuleByID(m.ID)
		h.a.NotNil(m)
		h.a.NotNil(m.Fields)
		h.a.Len(m.Fields, 1)

		h.a.NotNil(m.Fields[0].DefaultValue)
		h.a.Len(m.Fields[0].DefaultValue, 1)
		h.a.Equal("1", m.Fields[0].DefaultValue[0].Value)
	})

	t.Run("record; valid", func(t *testing.T) {
		prep()

		// Prep the related module
		refM := h.makeModule(ns, "ref-mod", &types.ModuleField{
			ID:   id.Next(),
			Kind: "String",
			Name: "string",
		})
		rec := h.makeRecord(refM, &types.RecordValue{
			Name:  "string",
			Value: "val",
		})

		// Prep the module and a field
		m := h.makeModule(ns, "some-module", &types.ModuleField{
			ID:   id.Next(),
			Kind: "String",
			Name: "string",
		})

		// RBAC (make sure to allow record read)
		helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")
		helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read")

		f := m.Fields[0]
		fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "record", "kind": "Record", "options": {"moduleID": "%d"}, "defaultValue": [{"value": "%d"}] }] }`, m.Name, f.ID, refM.ID, rec.ID)
		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			JSON(fjs).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End()

		m = h.lookupModuleByID(m.ID)
		h.a.NotNil(m)
		h.a.NotNil(m.Fields)
		h.a.Len(m.Fields, 1)

		h.a.NotNil(m.Fields[0].DefaultValue)
		h.a.Len(m.Fields[0].DefaultValue, 1)
		h.a.Equal(strconv.FormatUint(rec.ID, 10), m.Fields[0].DefaultValue[0].Value)
	})
}

func TestModuleFieldsUpdate_removed(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "String", Name: "a"}, &types.ModuleField{ID: id.Next(), Kind: "String", Name: "b"})
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	f := m.Fields[0]
	fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "a", "kind": "String" }] }`, m.Name, f.ID)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	m = h.lookupModuleByID(m.ID)
	h.a.NotNil(m)
	h.a.NotNil(m.Fields)
	h.a.Len(m.Fields, 1)

	h.a.NotNil(m.Fields[0].UpdatedAt)
	h.a.Equal(m.Fields[0].Name, "a")
}

func TestModuleFieldsUpdate_removedHasRecords(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "String", Name: "a"}, &types.ModuleField{ID: id.Next(), Kind: "String", Name: "b"})
	h.makeRecord(m, &types.RecordValue{Name: "a", Value: "va"}, &types.RecordValue{Name: "b", Value: "vb"})
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	f := m.Fields[0]
	fjs := fmt.Sprintf(`{ "name": "%s", "confirmConsequences": true, "fields": [{ "fieldID": "%d", "name": "a", "kind": "String" }] }`, m.Name, f.ID)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	m = h.lookupModuleByID(m.ID)
	h.a.NotNil(m)
	h.a.NotNil(m.Fields)
	h.a.Len(m.Fields, 1)

	h.a.NotNil(m.Fields[0].UpdatedAt)
	h.a.Equal(m.Fields[0].Name, "a")
}

func TestModuleFieldsUpdate_lockedByRecords(t *testing.T) {
	const locked = "module.errors.fieldLocked"

	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")
	ns := h.makeNamespace("some-namespace")

	// records is "live", "deleted" or "" for none
	setup := func(records string) (*types.Module, *types.ModuleField) {
		m := h.makeModule(ns, fmt.Sprintf("module-%d", id.Next()), &types.ModuleField{Kind: "String", Name: "amount"})
		switch records {
		case "live":
			h.makeRecord(m, &types.RecordValue{Name: "amount", Value: "not a number"})
		case "deleted":
			rec := h.makeRecord(m, &types.RecordValue{Name: "amount", Value: "not a number"})
			now := time.Now()
			rec.DeletedAt = &now
			h.noError(dalutils.ComposeRecordSoftDelete(context.Background(), defDal, m, rec))
		}
		return m, m.Fields[0]
	}

	update := func(t *testing.T, m *types.Module, fields string) *apitest.Response {
		return h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [%s] }`, m.Name, fields)).
			Expect(t).
			Status(http.StatusOK)
	}

	cases := []struct {
		name    string
		records string
		field   string
		err     string
		kind    string
		fName   string
	}{
		{"kind change with a record", "live", `"name": "amount", "kind": "Number"`, locked, "String", "amount"},
		{"rename with a record", "live", `"name": "total", "kind": "String"`, locked, "String", "amount"},
		{"kind change with a deleted record", "deleted", `"name": "amount", "kind": "Number"`, locked, "String", "amount"},
		{"kind change and rename without records", "", `"name": "total", "kind": "Number"`, "", "Number", "total"},
		{"label change with a record", "live", `"name": "amount", "kind": "String", "label": "Amount"`, "", "String", "amount"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, f := setup(c.records)
			rsp := update(t, m, fmt.Sprintf(`{ "fieldID": "%d", %s }`, f.ID, c.field))
			if c.err != "" {
				rsp.Assert(helpers.AssertError(c.err)).End()
			} else {
				rsp.Assert(helpers.AssertNoErrors).End()
			}

			m = h.lookupModuleByID(m.ID)
			req := require.New(t)
			req.Len(m.Fields, 1)
			req.Equal(c.kind, m.Fields[0].Kind)
			req.Equal(c.fName, m.Fields[0].Name)
		})
	}

	t.Run("new field beside a locked one", func(t *testing.T) {
		m, f := setup("live")
		update(t, m, fmt.Sprintf(`{ "fieldID": "%d", "name": "amount", "kind": "String" }, { "name": "total", "kind": "Number" }`, f.ID)).
			Assert(helpers.AssertNoErrors).
			End()

		require.Len(t, h.lookupModuleByID(m.ID).Fields, 2)
	})

	read := func(t *testing.T, m *types.Module) *apitest.Response {
		return h.apiInit().
			Get(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors)
	}

	t.Run("read flags a module with records", func(t *testing.T) {
		m, _ := setup("deleted")
		read(t, m).Assert(jsonpath.Equal(`$.response.hasRecords`, true)).End()
	})

	t.Run("read does not flag a module without records", func(t *testing.T) {
		m, _ := setup("")
		read(t, m).Assert(jsonpath.NotPresent(`$.response.hasRecords`)).End()
	})

	t.Run("list does not flag modules", func(t *testing.T) {
		setup("live")
		h.apiInit().
			Get(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.NotPresent(`$.response.set[? @.hasRecords]`)).
			End()
	})

	t.Run("read does not flag a module the caller can not update", func(t *testing.T) {
		m, _ := setup("live")
		helpers.DenyMe(h, types.ModuleRbacResource(0, 0), "update")
		read(t, m).Assert(jsonpath.NotPresent(`$.response.hasRecords`)).End()
	})
}

func TestModuleFieldsUpdateExpressions(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")
	ns := h.makeNamespace("some-namespace")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	var (
		m = &types.Module{
			NamespaceID: ns.ID,
		}

		f = &types.ModuleField{
			ID:   id.Next(),
			Kind: "String",
			Name: "existing",
			Expressions: types.ModuleFieldExpr{
				ValueExpr:  `"foo"`,
				Sanitizers: []string{"value"},
				Validators: []types.ModuleFieldValidator{
					{
						Test:  `value != ""`,
						Error: "error",
					},
				},
				DisableDefaultValidators: true,
				Formatters:               []string{`"foo"`},
				DisableDefaultFormatters: false,
			},
		}

		aux = struct{ Response types.Module }{}
	)

	m.Fields = append(m.Fields, f)

	// create module
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/", ns.ID)).
		JSON(helpers.JSON(m)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&aux)

	m = &aux.Response

	h.a.NotEmpty(m.Fields)
	f = m.Fields.FindByName("existing")
	h.a.NotNil(f)
	h.a.Equal(`"foo"`, f.Expressions.ValueExpr)
	h.a.NotEmpty(f.Expressions.Sanitizers)
	h.a.NotEmpty(f.Expressions.Validators)
	h.a.True(f.Expressions.DisableDefaultValidators)
	h.a.NotEmpty(f.Expressions.Formatters)
	h.a.False(f.Expressions.DisableDefaultFormatters)

	f.Expressions = types.ModuleFieldExpr{
		ValueExpr:  `"bar"`,
		Sanitizers: []string{`""`},
		Validators: []types.ModuleFieldValidator{
			{
				Test:  `value == ""`,
				Error: "foo",
			},
		},
		DisableDefaultValidators: false,
		Formatters:               []string{`"bar"`},
		DisableDefaultFormatters: true,
	}

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		JSON(helpers.JSON(m)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.apiInit().
		Get(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(&aux)

	h.a.NotEmpty(aux.Response.Fields)
	f = aux.Response.Fields.FindByName("existing")
	h.a.NotNil(f)
	h.a.Equal(`"bar"`, f.Expressions.ValueExpr)
	h.a.NotEmpty(f.Expressions.Sanitizers)
	h.a.NotEmpty(f.Expressions.Validators)
	h.a.False(f.Expressions.DisableDefaultValidators)
	h.a.NotEmpty(f.Expressions.Formatters)
	h.a.True(f.Expressions.DisableDefaultFormatters)
}

func TestModuleFieldsPreventUpdate_ifRecordExists(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module", &types.ModuleField{ID: id.Next(), Kind: "String", Name: "existing"})
	h.makeRecord(m, &types.RecordValue{Name: "existing", Value: "value"})
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")

	f := m.Fields[0]
	fjs := fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "existing_edited", "kind": "Number" }, { "name": "added", "kind": "DateTime" }] }`, m.Name, f.ID)
	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Header("Accept", "application/json").
		JSON(fjs).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.fieldLocked")).
		End()

	m = h.lookupModuleByID(m.ID)
	h.a.NotNil(m)
	h.a.Len(m.Fields, 1)
	h.a.Equal("existing", m.Fields[0].Name)
	h.a.Equal("String", m.Fields[0].Kind)
}

func TestModuleDeleteForbidden(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	ns := h.makeNamespace("some-namespace")
	m := h.makeModule(ns, "some-module")

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("module.errors.notAllowedToDelete")).
		End()
}

func TestModuleDelete(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "delete")

	ns := h.makeNamespace("some-namespace")
	res := h.makeModule(ns, "some-module")

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, res.ID)).
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	res = h.lookupModuleByID(res.ID)
	h.a.NotNil(res.DeletedAt)
}

func TestModuleLabels(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "module.create")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "update")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "delete")

	var (
		ns          = h.makeNamespace("some-namespace")
		fieldID, ID uint64
	)

	t.Run("create", func(t *testing.T) {
		var (
			req     = require.New(t)
			payload = &types.Module{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			fmt.Sprintf("/namespace/%d/module/", ns.ID),
			types.Module{Labels: map[string]labelTypes.LabelValue{"foo": {Val: "bar"}, "bar": {Val: "42"}}},
			payload,
		)
		req.NotZero(payload.ID)

		h.a.Equal(payload.Labels["foo"].Val, "bar",
			"labels must contain foo with value bar")
		h.a.Equal(payload.Labels["bar"].Val, "42",
			"labels must contain bar with value 42")
		req.Equal(helpers.LabelsToStrings(payload.Labels), helpers.LabelsToStrings(helpers.LoadLabelsFromStore(t, service.DefaultStore, payload.LabelResourceKind(), payload.ID)),
			"response must match stored labels")

		ID = payload.ID
	})

	t.Run("update", func(t *testing.T) {
		if ID == 0 {
			t.Skip("label/create test not ran")
		}

		var (
			req     = require.New(t)
			payload = &types.Module{}
		)

		helpers.SetLabelsViaAPI(h.apiInit(), t,
			fmt.Sprintf("/namespace/%d/module/%d", ns.ID, ID),
			types.Module{Labels: map[string]labelTypes.LabelValue{"foo": {Val: "baz"}, "baz": {Val: "123"}}},
			payload,
		)
		req.NotZero(payload.ID)
		req.NotNil(payload.UpdatedAt, "a label update is an update")

		req.Equal(payload.Labels["foo"].Val, "baz",
			"labels must contain foo with value baz")
		req.NotContains(payload.Labels, "bar",
			"labels must not contain bar")
		req.Equal(payload.Labels["baz"].Val, "123",
			"labels must contain baz with value 123")
		req.Equal(helpers.LabelsToStrings(payload.Labels), helpers.LabelsToStrings(helpers.LoadLabelsFromStore(t, service.DefaultStore, payload.LabelResourceKind(), payload.ID)),
			"response must match stored labels")
	})

	t.Run("search", func(t *testing.T) {
		if ID == 0 {
			t.Skip("label/create test not ran")
		}

		var (
			req = require.New(t)
			set = types.ModuleSet{}
		)

		helpers.SearchWithLabelsViaAPI(h.apiInit(), t,
			fmt.Sprintf("/namespace/%d/module/", ns.ID),
			&set,
			url.Values{"labels": []string{"baz=123"}},
		)
		req.NotEmpty(set)
		req.NotNil(set.FindByID(ID).Labels)
	})

	t.Run("field create", func(t *testing.T) {
		if ID == 0 {
			t.Skip("label/create test not ran")
		}

		var (
			ctx      = context.Background()
			req      = require.New(t)
			mod, err = store.LookupComposeModuleByID(ctx, service.DefaultStore, ID)

			payload = struct{ Response *types.Module }{}
		)

		req.NoError(err)
		req.NotNil(mod)
		mod.Fields = append(mod.Fields, &types.ModuleField{
			Kind:   "String",
			Name:   "labeled",
			Label:  "",
			Labels: map[string]labelTypes.LabelValue{"fldfoo": {Val: "fldbar"}},
		})

		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, ID)).
			JSON(helpers.JSON(mod)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Equal(`$.response.fields[0].labels.fldfoo`, "fldbar")).
			End().
			JSON(&payload)

		fieldID = payload.Response.Fields[0].ID

	})

	t.Run("field update", func(t *testing.T) {
		if fieldID == 0 {
			t.Skip("label/field create test not ran")
		}

		var (
			ctx      = context.Background()
			req      = require.New(t)
			mod, err = store.LookupComposeModuleByID(ctx, service.DefaultStore, ID)
		)

		req.NoError(err)
		req.NotNil(mod)
		mod.Fields = append(mod.Fields, &types.ModuleField{
			ID:     fieldID,
			Kind:   "String",
			Name:   "labeled",
			Label:  "",
			Labels: map[string]labelTypes.LabelValue{"fldfoo": {Val: "fldbaz"}},
		})

		h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, ID)).
			JSON(helpers.JSON(mod)).
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			Assert(jsonpath.Equal(`$.response.fields[0].labels.fldfoo`, "fldbaz")).
			End()
	})
}

// A Record field's linked module locks with its name and kind once the module
// holds records.
func TestModuleFieldsUpdate_linkTargetLocked(t *testing.T) {
	h := newHelper(t)
	h.clearModules()

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read", "modules.search")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "update")
	ns := h.makeNamespace("link-target-" + rs())
	account := h.makeModule(ns, "account")
	contact := h.makeModule(ns, "contact")

	setup := func(records bool) (*types.Module, *types.ModuleField) {
		m := h.makeModule(ns, fmt.Sprintf("deal-%d", id.Next()), &types.ModuleField{
			Kind: "Record", Name: "customer", Options: types.ModuleFieldOptions{"moduleID": fmt.Sprint(account.ID)},
		})
		if records {
			h.makeRecord(m)
		}
		return m, m.Fields[0]
	}
	repoint := func(t *testing.T, m *types.Module, f *types.ModuleField, target uint64) *apitest.Response {
		return h.apiInit().
			Post(fmt.Sprintf("/namespace/%d/module/%d", ns.ID, m.ID)).
			Header("Accept", "application/json").
			JSON(fmt.Sprintf(`{ "name": "%s", "fields": [{ "fieldID": "%d", "name": "customer", "kind": "Record", "options": { "moduleID": "%d" } }] }`, m.Name, f.ID, target)).
			Expect(t).
			Status(http.StatusOK)
	}
	target := func(m *types.Module) uint64 {
		return cast.ToUint64(h.lookupModuleByID(m.ID).Fields[0].Options["moduleID"])
	}

	t.Run("refused once the module has records", func(t *testing.T) {
		m, f := setup(true)
		repoint(t, m, f, contact.ID).Assert(helpers.AssertError("module.errors.fieldLocked")).End()
		h.a.Equal(account.ID, target(m))
	})

	t.Run("free without records", func(t *testing.T) {
		m, f := setup(false)
		repoint(t, m, f, contact.ID).Assert(helpers.AssertNoErrors).End()
		h.a.Equal(contact.ID, target(m))
	})

	t.Run("the same target saves with records", func(t *testing.T) {
		m, f := setup(true)
		repoint(t, m, f, account.ID).Assert(helpers.AssertNoErrors).End()
	})
}

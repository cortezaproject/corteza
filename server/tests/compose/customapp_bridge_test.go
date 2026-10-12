package compose

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/customapp"
	sysTypes "github.com/crusttech/human/server/system/types"
	"github.com/crusttech/human/server/tests/helpers"
)

// bridgeFixture is a public app's namespace: "tasks" (declared, writable),
// "notes" (declared, read only) and "contacts" (not declared, the target of
// the tasks' Record field).
type bridgeFixture struct {
	helper
	ns                     *types.Namespace
	tasks, notes, contacts *types.Module
	meta                   *sysTypes.ApplicationSourceMeta
}

func newBridgeFixture(t *testing.T) *bridgeFixture {
	h := newHelper(t)
	h.clearRecords()

	ns := h.makeNamespace("customapp bridge")
	contacts := h.makeModule(ns, "Contacts", &types.ModuleField{Name: "fullname", Kind: "String"})
	tasks := h.makeModule(ns, "Tasks",
		&types.ModuleField{Name: "title", Kind: "String"},
		&types.ModuleField{Name: "note", Kind: "String"},
		&types.ModuleField{Name: "assignee", Kind: "User"},
		&types.ModuleField{Name: "contact", Kind: "Record", Options: types.ModuleFieldOptions{"moduleID": strconv.FormatUint(contacts.ID, 10)}},
		&types.ModuleField{Name: "doc", Kind: "File"},
	)
	notes := h.makeModule(ns, "Notes", &types.ModuleField{Name: "text", Kind: "String"})

	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read", "update")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read", "record.value.update")
	helpers.AllowMe(h, sysTypes.ComponentRbacResource(), "users.search")
	helpers.AllowMe(h, sysTypes.UserRbacResource(0), "read")

	return &bridgeFixture{
		helper:   h,
		ns:       ns,
		tasks:    tasks,
		notes:    notes,
		contacts: contacts,
		meta: &sysTypes.ApplicationSourceMeta{
			Namespace:   ns.Slug,
			NamespaceID: ns.ID,
			Modules:     []string{"tasks", "notes"},
			Writes:      []string{"tasks"},
			ModuleIDs: map[string]string{
				"tasks": strconv.FormatUint(tasks.ID, 10),
				"notes": strconv.FormatUint(notes.ID, 10),
			},
		},
	}
}

func (f *bridgeFixture) run(op string, args any) (any, error) {
	raw, err := json.Marshal(args)
	f.a.NoError(err)
	return customapp.Run(f.secCtx(), f.meta, op, raw)
}

// asJSON is a result as the page receives it.
func asJSON(t *testing.T, v any) map[string]any {
	enc, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	if err = json.Unmarshal(enc, &out); err != nil {
		t.Fatalf("%s: %v", enc, err)
	}
	return out
}

func TestCustomAppBridge_refusals(t *testing.T) {
	f := newBridgeFixture(t)
	rec := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "one"})
	recID := strconv.FormatUint(rec.ID, 10)
	f.meta.Automations = []string{"flow"}

	cases := []struct {
		op   string
		args any
		want string
	}{
		{"records.list", map[string]any{"module": "contacts"}, `module "contacts" is not declared for this app`},
		{"records.list", map[string]any{}, `no module was named`},
		{"records.read", map[string]any{"module": "tasks", "recordID": recID + "/../1"}, `"` + recID + `/../1" is not a record ID`},
		{"records.read", map[string]any{"module": "tasks", "recordID": "0"}, `"0" is not a record ID`},
		{"records.read", map[string]any{"module": "tasks"}, `records.read needs the recordID`},
		{"records.create", map[string]any{"module": "notes", "values": []any{map[string]any{"name": "text", "value": "x"}}}, `module "notes" is not declared as one this app may change`},
		{"records.create", map[string]any{"module": "contacts"}, `module "contacts" is not declared for this app`},
		{"records.create", map[string]any{"module": "tasks", "values": []any{map[string]any{"name": "nope", "value": "x"}}}, `"nope" is not a field of this module`},
		{"records.update", map[string]any{"module": "tasks", "values": []any{map[string]any{"name": "note", "value": "x"}}}, `records.update needs the recordID of the one record to change`},
		{"records.update", map[string]any{"module": "tasks", "recordID": recID}, `records.update needs at least one value to change`},
		{"records.update", map[string]any{"module": "notes", "recordID": recID, "values": []any{map[string]any{"name": "text", "value": "x"}}}, `module "notes" is not declared as one this app may change`},
		{"records.delete", map[string]any{"module": "tasks", "recordID": recID}, `module "tasks" is not one this app may delete records from`},
		{"records.report", map[string]any{"module": "tasks"}, "a report needs a `dimension`"},
		{"files.list", map[string]any{"module": "tasks", "recordID": recID, "field": "title"}, `field "title" is a String field, not a File field`},
		{"files.upload", map[string]any{"module": "notes", "recordID": recID, "field": "text", "dataURL": "data:,x"}, `module "notes" is not declared as one this app may change`},
		{"automation.run", map[string]any{"automation": "undeclared"}, `automation "undeclared" is not declared for this app`},
		{"automation.run", map[string]any{"automation": "flow", "input": []any{1}}, `an automation input is an object of named values`},
		{"automation.run", map[string]any{"automation": "flow", "input": map[string]any{"x": map[string]any{"y": 1}}}, `input "x" is not a string, number or boolean`},
		{"automation.run", map[string]any{"automation": "flow", "input": map[string]any{"x": "s", "n": 1.5, "b": true}}, `there is no automation "flow" this app can run`},
		{"records.open", map[string]any{"module": "tasks", "recordID": recID}, `operation "records.open" is not available to a public app`},
		{"navigate", map[string]any{"page": "home"}, `operation "navigate" is not available to a public app`},
		{"theme", nil, `operation "theme" is not available to a public app`},
	}

	for _, c := range cases {
		_, err := f.run(c.op, c.args)
		f.a.ErrorContains(err, c.want, "%s %v", c.op, c.args)
	}

	user, err := f.run("user", nil)
	f.a.NoError(err)
	f.a.Nil(user)

	// A page whose namespace was never resolved reads nothing.
	f.meta.NamespaceID = 0
	_, err = f.run("records.list", map[string]any{"module": "tasks"})
	f.a.ErrorContains(err, `module "tasks" was not found in namespace`)

	// Nor does a declared handle without a stored ID.
	f.meta.NamespaceID = f.ns.ID
	delete(f.meta.ModuleIDs, "notes")
	_, err = f.run("records.list", map[string]any{"module": "notes"})
	f.a.ErrorContains(err, `module "notes" was not found in namespace`)
}

func TestCustomAppBridge_updateChangesOneRecordAndListedFields(t *testing.T) {
	f := newBridgeFixture(t)
	one := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "one"}, &types.RecordValue{Name: "note", Value: "old"})
	two := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "two"}, &types.RecordValue{Name: "note", Value: "old"})

	out, err := f.run("records.update", map[string]any{
		"module":   "tasks",
		"recordID": strconv.FormatUint(one.ID, 10),
		"values":   []any{map[string]any{"name": "note", "value": "new"}},
	})
	f.a.NoError(err)

	got := asJSON(t, out)
	f.a.Contains(got, "record")
	f.a.NotContains(got, "refs")

	one = f.lookupRecordByID(f.tasks, one.ID)
	two = f.lookupRecordByID(f.tasks, two.ID)
	f.a.Equal("new", one.Values.Get("note", 0).Value)
	f.a.Equal("one", one.Values.Get("title", 0).Value, "a field not listed stays")
	f.a.Equal("old", two.Values.Get("note", 0).Value, "another record stays")
	f.a.Equal("two", two.Values.Get("title", 0).Value)
}

func TestCustomAppBridge_valueErrorsNameTheField(t *testing.T) {
	f := newBridgeFixture(t)
	rec := f.makeRecord(f.tasks, &types.RecordValue{Name: "note", Value: "old"})
	note := f.tasks.Fields.FindByName("note")
	helpers.DenyMe(f, types.ModuleFieldRbacResource(f.ns.ID, f.tasks.ID, note.ID), "record.value.update")

	_, err := f.run("records.update", map[string]any{
		"module":   "tasks",
		"recordID": strconv.FormatUint(rec.ID, 10),
		"values":   []any{map[string]any{"name": "note", "value": "new"}},
	})
	f.a.EqualError(err, "invalid record value input (note: updateDenied)")
}

func TestCustomAppBridge_listRefs(t *testing.T) {
	f := newBridgeFixture(t)

	ada := f.makeRecord(f.contacts, &types.RecordValue{Name: "fullname", Value: "Ada Lovelace"})
	f.makeRecord(f.tasks,
		&types.RecordValue{Name: "title", Value: "write"},
		&types.RecordValue{Name: "contact", Value: strconv.FormatUint(ada.ID, 10), Ref: ada.ID},
		&types.RecordValue{Name: "assignee", Value: strconv.FormatUint(f.cUser.ID, 10), Ref: f.cUser.ID},
	)

	out, err := f.run("records.list", map[string]any{"module": "tasks", "limit": 10})
	f.a.NoError(err)

	got := asJSON(t, out)
	f.a.Contains(got, "nextPageCursor")
	f.a.Nil(got["nextPageCursor"])

	set := got["set"].([]any)
	f.a.Len(set, 1)
	values := set[0].(map[string]any)["values"].([]any)
	f.a.NotEmpty(values, "records come as the store holds them")
	f.a.Contains(values[0], "name")

	refs := got["refs"].(map[string]any)
	f.a.Equal("Ada Lovelace", refs[strconv.FormatUint(ada.ID, 10)], "an undeclared target module is labelled")
	f.a.Equal(f.cUser.Name, refs[strconv.FormatUint(f.cUser.ID, 10)])

	// A report grouped by the reference is labelled the same way.
	f.allowReports()
	out, err = f.run("records.report", map[string]any{"module": "tasks", "dimensions": "contact"})
	f.a.NoError(err)
	report := asJSON(t, out)
	f.a.Len(report["rows"], 1)
	f.a.Equal("Ada Lovelace", report["refs"].(map[string]any)[strconv.FormatUint(ada.ID, 10)])

	// The undeclared module itself is still out of reach.
	_, err = f.run("records.read", map[string]any{"module": "contacts", "recordID": strconv.FormatUint(ada.ID, 10)})
	f.a.ErrorContains(err, "is not declared for this app")
}

func TestCustomAppBridge_createNeedsThePermission(t *testing.T) {
	f := newBridgeFixture(t)
	args := map[string]any{"module": "tasks", "values": []any{map[string]any{"name": "title", "value": "made"}, map[string]any{"name": "note", "value": 42}}}

	_, err := f.run("records.create", args)
	f.a.EqualError(err, "not allowed to create records")

	helpers.AllowMe(f, types.ModuleRbacResource(0, 0), "record.create")
	out, err := f.run("records.create", args)
	f.a.NoError(err)

	rec := asJSON(t, out)["record"].(map[string]any)
	f.a.NotEmpty(rec["recordID"])
	id, _ := strconv.ParseUint(rec["recordID"].(string), 10, 64)
	stored := f.lookupRecordByID(f.tasks, id)
	f.a.Equal("made", stored.Values.Get("title", 0).Value)
	f.a.Equal("42", stored.Values.Get("note", 0).Value)
}

func TestCustomAppBridge_deleteDeclared(t *testing.T) {
	f := newBridgeFixture(t)
	f.meta.Deletes = []string{"tasks"}
	keep := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "keep"})
	gone := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "gone"})
	helpers.AllowMe(f, types.RecordRbacResource(0, 0, 0), "delete")

	out, err := f.run("records.delete", map[string]any{"module": "tasks", "recordID": strconv.FormatUint(gone.ID, 10)})
	f.a.NoError(err)
	f.a.Equal(true, out)

	f.a.NotNil(f.lookupRecordByID(f.tasks, gone.ID).DeletedAt)
	f.a.Nil(f.lookupRecordByID(f.tasks, keep.ID).DeletedAt)
}

func TestCustomAppBridge_modules(t *testing.T) {
	f := newBridgeFixture(t)

	out, err := f.run("modules", nil)
	f.a.NoError(err)

	enc, _ := json.Marshal(out)
	var mods []map[string]any
	f.a.NoError(json.Unmarshal(enc, &mods))
	f.a.Len(mods, 2)

	f.a.Equal("tasks", mods[0]["handle"])
	f.a.Equal(strconv.FormatUint(f.tasks.ID, 10), mods[0]["moduleID"])
	f.a.Equal("Tasks", mods[0]["name"])
	f.a.Equal(true, mods[0]["writable"])
	fields := mods[0]["fields"].([]any)
	f.a.Len(fields, 5)
	f.a.Equal("title", fields[0].(map[string]any)["name"])
	f.a.Equal("String", fields[0].(map[string]any)["kind"])
	f.a.Contains(fields[3].(map[string]any)["options"], "moduleID")

	f.a.Equal("notes", mods[1]["handle"])
	f.a.Equal(false, mods[1]["writable"])
}

func TestCustomAppBridge_usersSearchBounds(t *testing.T) {
	f := newBridgeFixture(t)

	tag := fmt.Sprintf("bridgeuser%d", id.Next())
	for i := 0; i < 55; i++ {
		f.a.NoError(store.CreateUser(context.Background(), defStore, &sysTypes.User{
			ID:     id.Next(),
			Handle: fmt.Sprintf("%s_%d", tag, i),
			Email:  fmt.Sprintf("%s_%d@example.test", tag, i),
			Name:   fmt.Sprintf("%s %d", tag, i),
		}))
	}

	_, err := f.run("users.search", map[string]any{"query": "b"})
	f.a.ErrorContains(err, "at least two characters")

	count := func(limit any) int {
		out, err := f.run("users.search", map[string]any{"query": tag, "limit": limit})
		f.a.NoError(err)
		enc, _ := json.Marshal(out)
		var users []map[string]any
		f.a.NoError(json.Unmarshal(enc, &users))
		if len(users) > 0 {
			f.a.NotEmpty(users[0]["userID"])
			f.a.True(strings.HasPrefix(users[0]["name"].(string), tag))
			f.a.Contains(users[0], "email")
		}
		return len(users)
	}

	f.a.Equal(3, count(3))
	f.a.Equal(10, count(nil), "ten when no limit is named")
	f.a.Equal(50, count(1000), "at most fifty")
	f.a.Equal(1, count(-4), "at least one")
}

func TestCustomAppBridge_files(t *testing.T) {
	f := newBridgeFixture(t)
	rec := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "with a file"})
	recID := strconv.FormatUint(rec.ID, 10)

	upload := func(data []byte) (any, error) {
		return f.run("files.upload", map[string]any{
			"module":   "tasks",
			"recordID": recID,
			"field":    "doc",
			"name":     "../notes.txt",
			"dataURL":  "data:text/plain;base64," + base64.StdEncoding.EncodeToString(data),
		})
	}

	_, err := upload(make([]byte, customapp.MaxUpload+1))
	f.a.ErrorContains(err, fmt.Sprintf("an upload is at most %d bytes", customapp.MaxUpload))

	out, err := upload([]byte("hello, file"))
	f.a.NoError(err)
	stored := asJSON(t, out)
	f.a.Equal("-notes.txt", stored["name"], "one file name, no leading dot")
	f.a.EqualValues(len("hello, file"), stored["size"])

	held := f.lookupRecordByID(f.tasks, rec.ID).Values.Get("doc", 0)
	f.a.NotNil(held)
	f.a.Equal(stored["attachmentID"], held.Value, "the field names the stored file")
	f.a.Equal("with a file", f.lookupRecordByID(f.tasks, rec.ID).Values.Get("title", 0).Value)

	out, err = f.run("files.list", map[string]any{"module": "tasks", "recordID": recID, "field": "doc"})
	f.a.NoError(err)
	enc, _ := json.Marshal(out)
	f.a.Contains(string(enc), stored["attachmentID"].(string))

	out, err = f.run("files.read", map[string]any{"module": "tasks", "recordID": recID, "field": "doc"})
	f.a.NoError(err)
	read := asJSON(t, out)
	f.a.True(strings.HasSuffix(read["dataURL"].(string), ";base64,"+base64.StdEncoding.EncodeToString([]byte("hello, file"))), read["dataURL"])

	_, err = f.run("files.read", map[string]any{"module": "tasks", "recordID": recID, "field": "doc", "attachmentID": "123"})
	f.a.ErrorContains(err, `file 123 is not one field "doc"`)
}

package compose

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	autoService "github.com/crusttech/human/server/automation/service"
	autoTypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service/values"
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
		{"records.open", map[string]any{"module": "tasks", "recordID": recID}, `operation "records.open" is not available to an app here`},
		{"navigate", map[string]any{"page": "home"}, `operation "navigate" is not available to an app here`},
		{"theme", nil, `operation "theme" is not available to an app here`},
		{"records.purge", map[string]any{"module": "tasks"}, `operation "records.purge" is not available to an app here`},
		{"files.list", map[string]any{"module": "contacts", "recordID": recID, "field": "doc"}, `module "contacts" is not declared for this app`},
		{"files.upload", map[string]any{"module": "tasks", "recordID": recID, "field": "doc", "dataURL": "https://x.test/a.txt"}, `a file is uploaded as a data: URL`},
	}

	for _, c := range cases {
		_, err := f.run(c.op, c.args)
		f.a.ErrorContains(err, c.want, "%s %v", c.op, c.args)
	}

	user, err := f.run("user", nil)
	f.a.NoError(err)
	f.a.Nil(user)

	// A page that declares nothing reads nothing.
	for _, meta := range []*sysTypes.ApplicationSourceMeta{nil, {NamespaceID: f.ns.ID, ModuleIDs: f.meta.ModuleIDs}} {
		_, err = customapp.Run(f.secCtx(), meta, "records.list", json.RawMessage(`{"module":"tasks"}`))
		f.a.ErrorContains(err, `module "tasks" is not declared for this app`)
	}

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
		"filter":   "true",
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

	// A page that declares no module is told of none.
	f.meta.Modules = nil
	out, err = f.run("modules", nil)
	f.a.NoError(err)
	enc, _ = json.Marshal(out)
	f.a.JSONEq(`[]`, string(enc))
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
	f.a.Equal(10, count("NaN"), "ten when the limit is not a number")
	f.a.Equal(10, count("lots"))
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

// makeRecordBy is a record owned and created by the users named.
func (f *bridgeFixture) makeRecordBy(m *types.Module, owner, creator uint64, rvs ...*types.RecordValue) *types.Record {
	recID := id.Next()
	for _, rv := range rvs {
		rv.RecordID = recID
	}
	rec := &types.Record{
		ID:          recID,
		CreatedAt:   time.Now(),
		ModuleID:    m.ID,
		NamespaceID: m.NamespaceID,
		OwnedBy:     owner,
		CreatedBy:   creator,
		Values:      values.Formatter().Run(m, rvs),
	}
	rec.SetModule(m)
	_, err := dalutils.ComposeRecordCreate(context.Background(), defDal, m, rec)
	f.a.NoError(err)
	return rec
}

func (f *bridgeFixture) makeUser(u *sysTypes.User) *sysTypes.User {
	u.ID = id.Next()
	u.Handle = fmt.Sprintf("bridge_%d", u.ID)
	f.a.NoError(store.CreateUser(context.Background(), defStore, u))
	return u
}

// declare adds a module to what the page reads, and to what it changes when
// writable.
func (f *bridgeFixture) declare(handle string, m *types.Module, writable bool) {
	f.meta.Modules = append(f.meta.Modules, handle)
	f.meta.ModuleIDs[handle] = strconv.FormatUint(m.ID, 10)
	if writable {
		f.meta.Writes = append(f.meta.Writes, handle)
	}
}

func recordField(name string, target *types.Module, opts map[string]any) *types.ModuleField {
	o := types.ModuleFieldOptions{"moduleID": strconv.FormatUint(target.ID, 10)}
	for k, v := range opts {
		o[k] = v
	}
	return &types.ModuleField{Name: name, Kind: "Record", Options: o}
}

func ref(name string, rec *types.Record) *types.RecordValue {
	return &types.RecordValue{Name: name, Value: strconv.FormatUint(rec.ID, 10), Ref: rec.ID}
}

// Every call that names a record takes digits and nothing else: a recordID
// is never a path, a query or a list.
func TestCustomAppBridge_recordIDs(t *testing.T) {
	f := newBridgeFixture(t)
	f.meta.Deletes = []string{"tasks"}
	helpers.AllowMe(f, types.RecordRbacResource(0, 0, 0), "delete")

	rec := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "keep"})
	recID := strconv.FormatUint(rec.ID, 10)

	calls := map[string]map[string]any{
		"records.read":   {},
		"records.update": {"values": []any{map[string]any{"name": "title", "value": "changed"}}},
		"records.delete": {},
		"files.list":     {"field": "doc"},
		"files.read":     {"field": "doc"},
		"files.upload":   {"field": "doc", "name": "a.txt", "dataURL": "data:text/plain;base64,aGk="},
	}
	bad := []any{"../../3/record/4", "%2e%2e/3", recID + "/../10", recID + "?x=1", recID + "#", recID + " or 1=1", []any{recID, recID}}

	for op, extra := range calls {
		for _, recordID := range bad {
			args := map[string]any{"module": "tasks", "recordID": recordID}
			for k, v := range extra {
				args[k] = v
			}
			_, err := f.run(op, args)
			f.a.ErrorContains(err, "is not a record ID", "%s %v", op, recordID)
		}
	}

	kept := f.lookupRecordByID(f.tasks, rec.ID)
	f.a.Nil(kept.DeletedAt)
	f.a.Equal("keep", kept.Values.Get("title", 0).Value)
	f.a.Nil(kept.Values.Get("doc", 0))

	// A number names the record as well as its digits do.
	out, err := f.run("records.read", map[string]any{"module": "tasks", "recordID": rec.ID})
	f.a.NoError(err)
	f.a.Equal(recID, asJSON(t, out)["record"].(map[string]any)["recordID"])
}

// A listing is at most MaxLimit records, whatever the page asks for.
func TestCustomAppBridge_listLimit(t *testing.T) {
	f := newBridgeFixture(t)
	for i := 0; i <= customapp.MaxLimit; i++ {
		f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: strconv.Itoa(i)})
	}

	list := func(limit any) (int, bool) {
		args := map[string]any{"module": "tasks"}
		if limit != nil {
			args["limit"] = limit
		}
		out, err := f.run("records.list", args)
		f.a.NoError(err)
		got := asJSON(t, out)
		return len(got["set"].([]any)), got["nextPageCursor"] != nil
	}

	n, more := list(5000)
	f.a.Equal(customapp.MaxLimit, n, "capped")
	f.a.True(more)

	n, _ = list(50)
	f.a.Equal(50, n)
	n, _ = list("50")
	f.a.Equal(50, n)

	for _, asked := range []any{nil, 0, -3, 0.5, "lots", "NaN", "Infinity"} {
		n, _ = list(asked)
		f.a.Equal(customapp.MaxLimit, n, "%v", asked)
	}
}

// Owners, authors and the people a User field names are labelled by name,
// beside the records a listing references.
func TestCustomAppBridge_userLabels(t *testing.T) {
	f := newBridgeFixture(t)
	owner := f.makeUser(&sysTypes.User{Name: "Olga Owner", Email: "olga@example.test"})
	author := f.makeUser(&sysTypes.User{Name: "Ari Author", Email: "ari@example.test"})
	assignee := f.makeUser(&sysTypes.User{Email: "nameless@example.test"})

	rec := f.makeRecordBy(f.tasks, owner.ID, author.ID,
		&types.RecordValue{Name: "title", Value: "labelled"},
		&types.RecordValue{Name: "assignee", Value: strconv.FormatUint(assignee.ID, 10), Ref: assignee.ID},
	)

	want := map[string]any{
		strconv.FormatUint(owner.ID, 10):    "Olga Owner",
		strconv.FormatUint(author.ID, 10):   "Ari Author",
		strconv.FormatUint(assignee.ID, 10): "nameless@example.test",
	}

	out, err := f.run("records.list", map[string]any{"module": "tasks"})
	f.a.NoError(err)
	f.a.Equal(want, asJSON(t, out)["refs"])

	out, err = f.run("records.read", map[string]any{"module": "tasks", "recordID": strconv.FormatUint(rec.ID, 10)})
	f.a.NoError(err)
	f.a.Equal(want, asJSON(t, out)["refs"])
}

// A referenced record is labelled by the field its reference names, else its
// target's first field; a label that is itself a reference is followed one
// level, to the field recordLabelField names or else the first. What the
// viewer cannot read stays unlabelled and fails nothing.
func TestCustomAppBridge_referenceLabels(t *testing.T) {
	f := newBridgeFixture(t)

	owners := f.makeModule(f.ns, "Owners",
		&types.ModuleField{Name: "title", Kind: "String"},
		&types.ModuleField{Name: "code", Kind: "String"},
	)
	companies := f.makeModule(f.ns, "Companies",
		&types.ModuleField{Name: "name", Kind: "String"},
		&types.ModuleField{Name: "code", Kind: "String"},
	)
	suppliers := f.makeModule(f.ns, "Suppliers", &types.ModuleField{Name: "name", Kind: "String"})
	branches := f.makeModule(f.ns, "Branches", recordField("owner", owners, nil))
	sites := f.makeModule(f.ns, "Sites", recordField("owner", owners, nil))
	deals := f.makeModule(f.ns, "Deals",
		recordField("company", companies, map[string]any{"labelField": "code"}),
		recordField("supplier", suppliers, map[string]any{"labelField": "gone"}),
		recordField("branch", branches, nil),
		recordField("site", sites, map[string]any{"recordLabelField": "code"}),
	)
	f.declare("deals", deals, false)

	globex := f.makeRecord(owners, &types.RecordValue{Name: "title", Value: "Globex"}, &types.RecordValue{Name: "code", Value: "GX"})
	acme := f.makeRecord(companies, &types.RecordValue{Name: "name", Value: "Acme"}, &types.RecordValue{Name: "code", Value: "AC"})
	initech := f.makeRecord(suppliers, &types.RecordValue{Name: "name", Value: "Initech"})
	branch := f.makeRecord(branches, ref("owner", globex))
	site := f.makeRecord(sites, ref("owner", globex))
	f.makeRecord(deals, ref("company", acme), ref("supplier", initech), ref("branch", branch), ref("site", site))
	f.makeRecord(deals, &types.RecordValue{Name: "company", Value: "0"})

	refsOf := func() map[string]any {
		out, err := f.run("records.list", map[string]any{"module": "deals"})
		f.a.NoError(err)
		refs := asJSON(t, out)["refs"].(map[string]any)
		delete(refs, strconv.FormatUint(f.cUser.ID, 10))
		return refs
	}
	idOf := func(r *types.Record) string { return strconv.FormatUint(r.ID, 10) }

	f.a.Equal(map[string]any{
		idOf(acme):    "AC",
		idOf(initech): "Initech",
		idOf(branch):  "Globex",
		idOf(site):    "GX",
	}, refsOf())

	helpers.DenyMe(f, types.ModuleRbacResource(f.ns.ID, suppliers.ID), "read")
	helpers.DenyMe(f, types.RecordRbacResource(f.ns.ID, companies.ID, acme.ID), "read")
	f.a.Equal(map[string]any{
		idOf(branch): "Globex",
		idOf(site):   "GX",
	}, refsOf())
}

// One call labels at most MaxRefs referenced records.
func TestCustomAppBridge_referenceLabelsCap(t *testing.T) {
	f := newBridgeFixture(t)

	tags := f.makeModule(f.ns, "Tags", &types.ModuleField{Name: "name", Kind: "String"})
	field := recordField("tags", tags, nil)
	field.Multi = true
	posts := f.makeModule(f.ns, "Posts", field)
	f.declare("posts", posts, false)

	var vv []*types.RecordValue
	for i := 0; i <= customapp.MaxRefs; i++ {
		tag := f.makeRecord(tags, &types.RecordValue{Name: "name", Value: fmt.Sprintf("tag %d", i)})
		vv = append(vv, &types.RecordValue{Name: "tags", Value: strconv.FormatUint(tag.ID, 10), Ref: tag.ID, Place: uint(i)})
	}
	f.makeRecord(posts, vv...)

	out, err := f.run("records.list", map[string]any{"module": "posts"})
	f.a.NoError(err)
	refs := asJSON(t, out)["refs"].(map[string]any)

	labelled := 0
	for _, v := range vv {
		if _, ok := refs[v.Value]; ok {
			labelled++
		}
	}
	f.a.Equal(customapp.MaxRefs, labelled)
}

// A report grouped by a Record or User field carries the labels of what it is
// keyed by, under `dimension` or `dimensions`; one grouped by anything else
// carries none.
func TestCustomAppBridge_reportLabels(t *testing.T) {
	f := newBridgeFixture(t)
	f.allowReports()
	petra := f.makeUser(&sysTypes.User{Name: "Petra Person", Email: "petra@example.test"})
	paul := f.makeUser(&sysTypes.User{Email: "paul@example.test"})
	ada := f.makeRecord(f.contacts, &types.RecordValue{Name: "fullname", Value: "Ada Lovelace"})
	alan := f.makeRecord(f.contacts, &types.RecordValue{Name: "fullname", Value: "Alan Turing"})

	f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "one"},
		&types.RecordValue{Name: "assignee", Value: strconv.FormatUint(petra.ID, 10), Ref: petra.ID},
		ref("contact", ada))
	f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "two"},
		&types.RecordValue{Name: "assignee", Value: strconv.FormatUint(paul.ID, 10), Ref: paul.ID},
		ref("contact", alan))

	report := func(key, field string) (rows []any, refs map[string]any) {
		out, err := f.run("records.report", map[string]any{"module": "tasks", key: field})
		f.a.NoError(err)
		got := asJSON(t, out)
		return got["rows"].([]any), got["refs"].(map[string]any)
	}

	for _, key := range []string{"dimension", "dimensions"} {
		rows, refs := report(key, "assignee")
		f.a.Len(rows, 2, key)
		f.a.Equal(map[string]any{
			strconv.FormatUint(petra.ID, 10): "Petra Person",
			strconv.FormatUint(paul.ID, 10):  "paul@example.test",
		}, refs, key)

		rows, refs = report(key, "contact")
		f.a.Len(rows, 2, key)
		f.a.Equal(map[string]any{
			strconv.FormatUint(ada.ID, 10):  "Ada Lovelace",
			strconv.FormatUint(alan.ID, 10): "Alan Turing",
		}, refs, key)
	}

	rows, refs := report("dimension", "title")
	f.a.Len(rows, 2)
	f.a.Empty(refs)
}

// files.read hands back at most MaxFile bytes, refused by the size the file
// is stored with.
func TestCustomAppBridge_fileReadCap(t *testing.T) {
	f := newBridgeFixture(t)
	rec := f.makeRecord(f.tasks, &types.RecordValue{Name: "title", Value: "big"})
	recID := strconv.FormatUint(rec.ID, 10)

	_, err := f.run("files.upload", map[string]any{
		"module": "tasks", "recordID": recID, "field": "doc", "name": "big.bin",
		"dataURL": "data:application/octet-stream;base64," + base64.StdEncoding.EncodeToString(make([]byte, customapp.MaxFile+1)),
	})
	f.a.NoError(err)

	_, err = f.run("files.read", map[string]any{"module": "tasks", "recordID": recID, "field": "doc"})
	f.a.EqualError(err, fmt.Sprintf("a file read is at most %d bytes; big.bin is %d", customapp.MaxFile, customapp.MaxFile+1))
}

// An upload to a single-value File field takes the place of what it held; to
// a multi-value one it joins what is there.
func TestCustomAppBridge_uploadSingleAndMulti(t *testing.T) {
	f := newBridgeFixture(t)
	album := f.makeModule(f.ns, "Albums",
		&types.ModuleField{Name: "cover", Kind: "File"},
		&types.ModuleField{Name: "photos", Kind: "File", Multi: true},
	)
	f.declare("albums", album, true)
	rec := f.makeRecord(album)
	recID := strconv.FormatUint(rec.ID, 10)

	upload := func(field, text string) string {
		out, err := f.run("files.upload", map[string]any{
			"module": "albums", "recordID": recID, "field": field, "name": text + ".txt",
			"dataURL": "data:text/plain;base64," + base64.StdEncoding.EncodeToString([]byte(text)),
		})
		f.a.NoError(err)
		return asJSON(t, out)["attachmentID"].(string)
	}
	held := func(field string) (ids []string) {
		for _, v := range f.lookupRecordByID(album, rec.ID).Values.FilterByName(field) {
			ids = append(ids, v.Value)
		}
		return
	}
	listed := func(field string) (ids []string) {
		out, err := f.run("files.list", map[string]any{"module": "albums", "recordID": recID, "field": field})
		f.a.NoError(err)
		enc, _ := json.Marshal(out)
		var files []map[string]any
		f.a.NoError(json.Unmarshal(enc, &files))
		for _, file := range files {
			ids = append(ids, file["attachmentID"].(string))
		}
		return
	}

	upload("cover", "first")
	second := upload("cover", "second")
	f.a.Equal([]string{second}, held("cover"))
	f.a.Equal([]string{second}, listed("cover"))

	a := upload("photos", "a")
	b := upload("photos", "b")
	f.a.Equal([]string{a, b}, held("photos"))
	f.a.Equal([]string{a, b}, listed("photos"))

	out, err := f.run("files.read", map[string]any{"module": "albums", "recordID": recID, "field": "photos", "attachmentID": b})
	f.a.NoError(err)
	read := asJSON(t, out)
	f.a.Equal(b, read["attachmentID"])
	f.a.True(strings.HasSuffix(read["dataURL"].(string), ";base64,"+base64.StdEncoding.EncodeToString([]byte("b"))), read["dataURL"])
}

// sessions runs workflow sessions, which the test app does not start.
var sessions sync.Once

// makeWorkflow stores an enabled workflow that adds one to its input `n`,
// started by a manual trigger when manual is set.
func (f *bridgeFixture) makeWorkflow(handle string, projectID uint64, manual bool) *autoTypes.Workflow {
	return f.makeWorkflowExpr(handle, projectID, manual, &autoTypes.Expr{Target: "out", Type: "Integer", Expr: "n + 1"})
}

func (f *bridgeFixture) makeWorkflowExpr(handle string, projectID uint64, manual bool, step *autoTypes.Expr) *autoTypes.Workflow {
	ctx := context.Background()
	wf := &autoTypes.Workflow{
		ID:        id.Next(),
		ProjectID: projectID,
		Handle:    handle,
		Meta:      &autoTypes.WorkflowMeta{Name: handle},
		Enabled:   true,
		Steps: autoTypes.WorkflowStepSet{{
			ID:        1,
			Kind:      "expressions",
			Arguments: []*autoTypes.Expr{step},
		}},
		CreatedAt: time.Now(),
	}
	f.a.NoError(store.CreateAutomationWorkflow(ctx, defStore, wf))

	if manual {
		f.a.NoError(store.CreateAutomationTrigger(ctx, defStore, &autoTypes.Trigger{
			ID:           id.Next(),
			ProjectID:    projectID,
			WorkflowID:   wf.ID,
			StepID:       1,
			Enabled:      true,
			EventType:    "onManual",
			ResourceType: "compose",
			Meta:         &autoTypes.TriggerMeta{},
			CreatedAt:    time.Now(),
		}))
	}
	return wf
}

// A declared automation runs with the page's input; the one a handle names is
// the namespace's project's, never the same handle in another project.
func TestCustomAppBridge_automationRun(t *testing.T) {
	f := newBridgeFixture(t)
	sessions.Do(func() { autoService.Watchers(context.Background()) })
	helpers.AllowMe(f, autoTypes.ComponentRbacResource(), "workflows.search", "triggers.search")
	helpers.AllowMe(f, autoTypes.WorkflowRbacResource(0), "read", "execute")

	handle := fmt.Sprintf("bridge_flow_%d", id.Next())
	elsewhere := fmt.Sprintf("bridge_elsewhere_%d", id.Next())
	f.makeWorkflow(handle, 990, false)
	f.makeWorkflow(handle, 0, true)
	f.makeWorkflow(elsewhere, 990, true)
	f.a.NoError(autoService.DefaultWorkflow.Load(context.Background()))
	f.meta.Automations = []string{handle, elsewhere}

	out, err := f.run("automation.run", map[string]any{"automation": handle, "input": map[string]any{"n": 41}})
	f.a.NoError(err)
	f.a.Equal(map[string]any{"ok": true}, asJSON(t, out))

	_, err = f.run("automation.run", map[string]any{"automation": handle})
	f.a.ErrorContains(err, "no such key 'n'", "the input is what the workflow reads")

	_, err = f.run("automation.run", map[string]any{"automation": elsewhere})
	f.a.EqualError(err, fmt.Sprintf("there is no automation %q this app can run", elsewhere))
}

// A page shown on a record hands an automation that record as its `record`
// input; shown on none, the automation gets no record.
func TestCustomAppBridge_automationGetsTheRecordItIsShownOn(t *testing.T) {
	f := newBridgeFixture(t)
	sessions.Do(func() { autoService.Watchers(context.Background()) })
	helpers.AllowMe(f, autoTypes.ComponentRbacResource(), "workflows.search", "triggers.search")
	helpers.AllowMe(f, autoTypes.WorkflowRbacResource(0), "read", "execute")

	handle := fmt.Sprintf("bridge_on_record_%d", id.Next())
	f.makeWorkflowExpr(handle, 0, true, &autoTypes.Expr{Target: "title", Type: "String", Expr: "record.values.title"})
	f.a.NoError(autoService.DefaultWorkflow.Load(context.Background()))
	f.meta.Automations = []string{handle}

	task := f.makeRecordBy(f.tasks, f.cUser.ID, f.cUser.ID, &types.RecordValue{Name: "title", Value: "Call Ada"})
	raw, err := json.Marshal(map[string]any{"automation": handle})
	f.a.NoError(err)

	out, err := customapp.RunAt(f.secCtx(), f.meta, "automation.run", raw, customapp.Where{ModuleID: f.tasks.ID, RecordID: task.ID})
	f.a.NoError(err)
	f.a.Equal(map[string]any{"ok": true}, asJSON(t, out))

	_, err = f.run("automation.run", map[string]any{"automation": handle})
	f.a.ErrorContains(err, "no such key 'record'", "shown on no record, there is none to read")
}

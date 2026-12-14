package compose

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/service"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/actionlog"
	"github.com/crusttech/human/server/pkg/eventbus"
	"github.com/crusttech/human/server/pkg/filter"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/crusttech/human/server/tests/testdb"
)

type (
	// bulkEvents counts the record events of one type and keeps what the
	// records held, read outside the bulk, when each fired
	bulkEvents struct {
		mux  sync.Mutex
		seen []*types.Record
	}
)

// skipBulkAtomicOnSQLite skips a test of the bulk transaction where the store
// runs no transactions
func skipBulkAtomicOnSQLite(t *testing.T) {
	if testdb.IsSQLite() {
		t.Skip("SQLite runs no transactions (drivers/sqlite TxRetryLimit -1, the DAL follows it); a bulk edit there stops where it fails, as before; run with INTEGRATION_DSN on PostgreSQL")
	}
}

// onRecordEvent registers a handler for a record event; refuse, when it
// answers an error, refuses the record
func onRecordEvent(eventType string, refuse func(r *types.Record) error) (unregister func()) {
	ptr := eventBus.Register(func(ctx context.Context, ev eventbus.Event) error {
		e := ev.(interface {
			Record() *types.Record
			OldRecord() *types.Record
		})

		// a delete and an undelete carry the record as the old one
		if r := e.Record(); r != nil {
			return refuse(r)
		}
		return refuse(e.OldRecord())
	}, eventbus.For("compose:record"), eventbus.On(eventType))

	return func() { eventBus.Unregister(ptr) }
}

// count registers a handler counting eventType on the module's records,
// reading each record back outside any transaction when it fires
func (e *bulkEvents) count(h helper, module *types.Module, eventType string) (unregister func()) {
	return onRecordEvent(eventType, func(r *types.Record) error {
		if r.ModuleID != module.ID {
			return nil
		}

		stored, err := dalutils.ComposeRecordsFind(context.Background(), defDal, module, r.ID)
		if err != nil {
			stored = nil
		}

		e.mux.Lock()
		defer e.mux.Unlock()
		e.seen = append(e.seen, stored)
		return nil
	})
}

func (e *bulkEvents) len() int {
	e.mux.Lock()
	defer e.mux.Unlock()
	return len(e.seen)
}

func bulkAtomicModule(h helper, ff ...*types.ModuleField) *types.Module {
	ns := h.makeNamespace("bulk atomic namespace")
	helpers.AllowMe(h, types.NamespaceRbacResource(0), "read")
	helpers.AllowMe(h, types.ModuleRbacResource(0, 0), "read", "records.search")
	helpers.AllowMe(h, types.RecordRbacResource(0, 0, 0), "read", "update", "delete", "undelete", "revisions.search")
	helpers.AllowMe(h, types.ModuleFieldRbacResource(0, 0, 0), "record.value.read", "record.value.update")

	return h.createModule(ns, &types.Module{
		Name:        "bulk atomic module",
		NamespaceID: ns.ID,
		Fields:      ff,
		Config:      types.ModuleConfig{RecordRevisions: types.ModuleConfigRecordRevisions{Enabled: true}},
	})
}

func bulkAtomicRecords(h helper, module *types.Module, n int) (rr types.RecordSet) {
	for i := 0; i < n; i++ {
		rr = append(rr, h.makeRecord(module,
			&types.RecordValue{Name: "code", Value: fmt.Sprintf("c%d", i)},
			&types.RecordValue{Name: "note", Value: "before"},
		))
	}

	return
}

func bulkAtomicFields() []*types.ModuleField {
	return []*types.ModuleField{
		{Name: "code", Kind: "String", Options: types.ModuleFieldOptions{"isUnique": true}},
		{Name: "note", Kind: "String"},
	}
}

// requireUnchanged checks every record holds what it was made with, is not
// deleted, and has no revision
func (h helper) requireUnchanged(module *types.Module, rr types.RecordSet) {
	for i, r := range rr {
		stored := h.lookupRecordByID(module, r.ID)
		h.a.Equal(fmt.Sprintf("c%d", i), stored.Values.Get("code", 0).Value, "record %d keeps its code", i)
		h.a.Equal("before", stored.Values.Get("note", 0).Value, "record %d keeps its note", i)
		h.a.Nil(stored.DeletedAt, "record %d is not deleted", i)
		h.a.Zero(h.revisionCount(module, r.ID), "record %d has no revision", i)
	}
}

func (h helper) revisionCount(module *types.Module, recordID uint64) (n int) {
	iter, err := service.DefaultRecord.SearchRevisions(h.secCtx(), module.NamespaceID, module.ID, recordID, filter.Sorting{})
	h.noError(err)
	defer iter.Close()

	for iter.Next(context.Background()) {
		n++
	}

	h.noError(iter.Err())
	return
}

// loggedAsDone counts the module's record entries of action that the event
// log keeps as done, not failed
func (h helper) loggedAsDone(module *types.Module, action string) (n int) {
	aa, _, err := store.SearchActionlogs(context.Background(), defStore, actionlog.Filter{
		Action: action,
		Limit:  1000,
	})
	h.noError(err)

	prefix := fmt.Sprintf("%s/%d/%d/", types.RecordResourceType, module.NamespaceID, module.ID)
	for _, a := range aa {
		if len(a.Resource) > len(prefix) && a.Resource[:len(prefix)] == prefix && a.Error == "" {
			n++
		}
	}

	return
}

// A bulk patch that gives four records one value of a unique field is
// refused, and none of the four changes
func TestRecordBulkAtomic_patchUniqueRefusedChangesNothing(t *testing.T) {
	skipBulkAtomicOnSQLite(t)

	h := newHelper(t)
	h.clearRecords()

	module := bulkAtomicModule(h, bulkAtomicFields()...)
	rr := bulkAtomicRecords(h, module, 4)

	after := &bulkEvents{}
	defer after.count(h, module, "afterUpdate")()

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/module/%d/record/", module.NamespaceID, module.ID)).
		JSON(`{"query": "", "values": [{"name": "code", "value": "SAME"}, {"name": "note", "value": "patched"}]}`).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("1 issue(s) found")).
		End()

	h.requireUnchanged(module, rr)
	h.a.Zero(after.len(), "no after-update automation ran")
	h.a.Zero(h.loggedAsDone(module, "patch"), "the event log keeps no record as patched")
}

// A before-update handler refusing the third of five records leaves all
// five as they were
func TestRecordBulkAtomic_patchRefusedByBeforeHandler(t *testing.T) {
	skipBulkAtomicOnSQLite(t)

	h := newHelper(t)
	h.clearRecords()

	module := bulkAtomicModule(h, bulkAtomicFields()...)
	rr := bulkAtomicRecords(h, module, 5)

	defer onRecordEvent("beforeUpdate", func(r *types.Record) error {
		if r.ID == rr[2].ID {
			return fmt.Errorf("refused by a before-update handler")
		}
		return nil
	})()

	after := &bulkEvents{}
	defer after.count(h, module, "afterUpdate")()

	err := service.DefaultRecord.BulkModifyByFilter(h.secCtx(), types.RecordFilter{
		NamespaceID: module.NamespaceID,
		ModuleID:    module.ID,
	}, types.RecordValueSet{{Name: "note", Value: "patched"}}, types.OperationTypePatch)
	h.a.ErrorContains(err, "refused by a before-update handler")

	h.requireUnchanged(module, rr)
	h.a.Zero(after.len(), "no after-update automation ran")
	h.a.Zero(h.loggedAsDone(module, "patch"), "the event log keeps no record as patched")
}

// A bulk delete where a before-delete handler refuses one record deletes none
func TestRecordBulkAtomic_deleteRefusedDeletesNone(t *testing.T) {
	skipBulkAtomicOnSQLite(t)

	h := newHelper(t)
	h.clearRecords()

	module := bulkAtomicModule(h, bulkAtomicFields()...)
	rr := bulkAtomicRecords(h, module, 5)

	defer onRecordEvent("beforeDelete", func(r *types.Record) error {
		if r.ID == rr[3].ID {
			return fmt.Errorf("refused by a before-delete handler")
		}
		return nil
	})()

	after := &bulkEvents{}
	defer after.count(h, module, "afterDelete")()

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d/module/%d/record/", module.NamespaceID, module.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("refused by a before-delete handler")).
		End()

	h.requireUnchanged(module, rr)
	h.a.Zero(after.len(), "no after-delete automation ran")
	h.a.Zero(h.loggedAsDone(module, "delete"), "the event log keeps no record as deleted")
}

// A bulk undelete where a before-undelete handler refuses one record
// undeletes none
func TestRecordBulkAtomic_undeleteRefusedUndeletesNone(t *testing.T) {
	skipBulkAtomicOnSQLite(t)

	h := newHelper(t)
	h.clearRecords()

	module := bulkAtomicModule(h, bulkAtomicFields()...)
	rr := bulkAtomicRecords(h, module, 5)

	// all five deleted by records written straight to the DAL: no revision
	for _, r := range rr {
		stored := h.lookupRecordByID(module, r.ID)
		stored.SetModule(module)
		deletedAt := time.Now().UTC()
		stored.DeletedAt = &deletedAt
		h.noError(dalutils.ComposeRecordSoftDelete(context.Background(), defDal, module, stored))
	}

	defer onRecordEvent("beforeUndelete", func(r *types.Record) error {
		if r.ID == rr[1].ID {
			return fmt.Errorf("refused by a before-undelete handler")
		}
		return nil
	})()

	after := &bulkEvents{}
	defer after.count(h, module, "afterUndelete")()

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/module/%d/record/undelete", module.NamespaceID, module.ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertError("refused by a before-undelete handler")).
		End()

	for i, r := range rr {
		stored := h.lookupRecordByID(module, r.ID)
		h.a.NotNil(stored.DeletedAt, "record %d stays deleted", i)
		h.a.Zero(h.revisionCount(module, r.ID), "record %d has no revision", i)
	}
	h.a.Zero(after.len(), "no after-undelete automation ran")
	h.a.Zero(h.loggedAsDone(module, "undelete"), "the event log keeps no record as undeleted")
}

// A bulk patch that succeeds changes every record, and each after-update
// handler runs once, after the change is committed
func TestRecordBulkAtomic_patchSucceeds(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := bulkAtomicModule(h, bulkAtomicFields()...)
	rr := bulkAtomicRecords(h, module, 5)

	after := &bulkEvents{}
	defer after.count(h, module, "afterUpdate")()

	h.apiInit().
		Patch(fmt.Sprintf("/namespace/%d/module/%d/record/", module.NamespaceID, module.ID)).
		JSON(`{"query": "", "values": [{"name": "note", "value": "patched"}]}`).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	for i, r := range rr {
		stored := h.lookupRecordByID(module, r.ID)
		h.a.Equal("patched", stored.Values.Get("note", 0).Value, "record %d is patched", i)
		h.a.Equal(1, h.revisionCount(module, r.ID), "record %d has its revision", i)
	}

	h.a.Equal(len(rr), after.len(), "one after-update per record")
	for i, s := range after.seen {
		h.a.NotNil(s)
		h.a.Equal("patched", s.Values.Get("note", 0).Value, "after-update %d sees the committed change", i)
	}
	h.a.Equal(len(rr), h.loggedAsDone(module, "patch"), "the event log keeps every record as patched")
}

// Single-record update and delete, outside a bulk, run their after-handlers
// as each record is written
func TestRecordBulkAtomic_singleRecordUnchanged(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := bulkAtomicModule(h, bulkAtomicFields()...)
	rr := bulkAtomicRecords(h, module, 2)

	var (
		order []string
		mux   sync.Mutex
	)
	note := func(s string) func(*types.Record) error {
		return func(r *types.Record) error {
			if r.ModuleID == module.ID {
				mux.Lock()
				order = append(order, s)
				mux.Unlock()
			}
			return nil
		}
	}
	defer onRecordEvent("beforeUpdate", note("beforeUpdate"))()
	defer onRecordEvent("afterUpdate", note("afterUpdate"))()
	defer onRecordEvent("beforeDelete", note("beforeDelete"))()
	defer onRecordEvent("afterDelete", note("afterDelete"))()

	h.apiInit().
		Post(fmt.Sprintf("/namespace/%d/module/%d/record/%d", module.NamespaceID, module.ID, rr[0].ID)).
		JSON(`{"values": [{"name": "code", "value": "c0"}, {"name": "note", "value": "updated"}]}`).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.apiInit().
		Delete(fmt.Sprintf("/namespace/%d/module/%d/record/%d", module.NamespaceID, module.ID, rr[1].ID)).
		Header("Accept", "application/json").
		Expect(t).
		Status(http.StatusOK).
		Assert(helpers.AssertNoErrors).
		End()

	h.a.Equal("updated", h.lookupRecordByID(module, rr[0].ID).Values.Get("note", 0).Value)
	h.a.NotNil(h.lookupRecordByID(module, rr[1].ID).DeletedAt)
	h.a.Equal([]string{"beforeUpdate", "afterUpdate", "beforeDelete", "afterDelete"}, order)
	h.a.Equal(1, h.loggedAsDone(module, "update"))
	h.a.Equal(1, h.loggedAsDone(module, "delete"))
}

package compose

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/tests/helpers"
)

type importFailLog struct {
	Errors map[string]int `json:"errors"`
	Rows   []struct {
		Entry   int      `json:"entry"`
		Errors  []string `json:"errors"`
		Matches []struct {
			Field     string   `json:"field"`
			ModuleID  string   `json:"moduleID"`
			RecordIDs []string `json:"recordIDs"`
		} `json:"matches"`
	} `json:"rows"`
}

// importCSV imports csv into the module with the given column to field
// mapping and returns the number of failed rows and why they failed
func importCSV(h helper, module *types.Module, csv, fields, onError string) (failed uint64, log importFailLog) {
	url := fmt.Sprintf("/namespace/%d/module/%d/record/import", module.NamespaceID, module.ID)

	ses := &rImportSession{}
	h.apiInitRecordImport(h.apiInit(), url, "records.csv", []byte(csv)).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(ses)

	h.apiRunRecordImport(h.apiInit(), url+"/"+ses.Response.SessionID, `{"fields":`+fields+`,"onError":"`+onError+`","multiValueDelimiter":";"}`).
		End()

	var progress struct {
		Response struct {
			Progress struct {
				FinishedAt *time.Time    `json:"finishedAt"`
				Failed     uint64        `json:"failed"`
				FailLog    importFailLog `json:"failLog"`
			} `json:"progress"`
		} `json:"response"`
	}

	for i := 0; i < 50 && progress.Response.Progress.FinishedAt == nil; i++ {
		time.Sleep(100 * time.Millisecond)
		h.apiInit().
			Get(url+"/"+ses.Response.SessionID).
			Header("Accept", "application/json").
			Expect(h.t).
			Status(http.StatusOK).
			End().
			JSON(&progress)
	}

	h.a.NotNil(progress.Response.Progress.FinishedAt, "import must finish")
	return progress.Response.Progress.Failed, progress.Response.Progress.FailLog
}

func moduleRecords(h helper, module *types.Module) types.RecordSet {
	set, _, err := dalutils.ComposeRecordsList(context.Background(), defDal, module, types.RecordFilter{
		ModuleID:    module.ID,
		NamespaceID: module.NamespaceID,
	})
	h.noError(err)
	return set
}

// Multi-line text and quotes survive the import as they are; a number with a
// decimal comma fails the row instead of being stored as 0.
func TestRecordImportCellValues(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("record import cell values module",
		&types.ModuleField{Name: "name", Kind: "String"},
		&types.ModuleField{Name: "num", Kind: "Number", Options: types.ModuleFieldOptions{"precision": 2}},
	)
	helpers.AllowMe(h, module.RbacResource(), "records.search", "record.create", "records.import")

	const fields = `{"fname":"name","fnum":"num"}`

	failed, _ := importCSV(h, module, "fname,fnum\n\"line 1\nline 2\",1.5\n\"5\"\" pipe\",2\n", fields, "fail")
	h.a.Zero(failed)

	set := moduleRecords(h, module)
	h.a.Len(set, 2)
	names := []string{set[0].Values.Get("name", 0).Value, set[1].Values.Get("name", 0).Value}
	h.a.ElementsMatch([]string{"line 1\nline 2", `5" pipe`}, names)

	failed, _ = importCSV(h, module, "fname,fnum\ncomma,\"1,5\"\n", fields, "fail")
	h.a.NotZero(failed)
	h.a.Len(moduleRecords(h, module), 2, "row with a decimal comma must not be imported")
}

// A Record field cell holds a record ID or the label the record selector
// shows; a label that matches no record or more than one fails the row, and
// an empty cell leaves the field blank.
func TestRecordImportRecordFieldByLabel(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	lead := h.repoMakeRecordModuleWithFields("record import lead module",
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	note := h.makeRecordModuleWithFieldsOnNs("record import note module", &types.Namespace{ID: lead.NamespaceID},
		&types.ModuleField{Name: "subject", Kind: "String"},
		&types.ModuleField{Name: "lead", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":   strconv.FormatUint(lead.ID, 10),
			"labelField": "name",
		}},
	)
	helpers.AllowMe(h, note.RbacResource(), "records.search", "record.create", "records.import")

	acme := h.makeRecord(lead, &types.RecordValue{Name: "name", Value: "Acme Ltd"})
	globex := h.makeRecord(lead, &types.RecordValue{Name: "name", Value: "Globex"})
	twin1 := h.makeRecord(lead, &types.RecordValue{Name: "name", Value: "Twin"})
	twin2 := h.makeRecord(lead, &types.RecordValue{Name: "name", Value: "Twin"})

	csv := "subject,lead\n" +
		"by label,Acme Ltd\n" +
		"by padded label, Acme Ltd \n" +
		"by id," + strconv.FormatUint(globex.ID, 10) + "\n" +
		"unknown label,Nobody\n" +
		"shared label,Twin\n" +
		"empty,\n"

	failed, log := importCSV(h, note, csv, `{"subject":"subject","lead":"lead"}`, "SKIP")
	h.a.Equal(uint64(2), failed)
	h.a.Len(log.Rows, 2)

	row := log.Rows[0]
	h.a.Equal(4, row.Entry)
	h.a.Equal([]string{`lead: no record import lead module record is named "Nobody"; check the spelling or put the record ID in this row's lead column`}, row.Errors)
	h.a.Empty(row.Matches)

	twinIDs := []string{strconv.FormatUint(twin1.ID, 10), strconv.FormatUint(twin2.ID, 10)}
	row = log.Rows[1]
	h.a.Equal(5, row.Entry)
	h.a.Len(row.Errors, 1)
	h.a.Contains(row.Errors[0], `lead: more than one record import lead module record is named "Twin"`)
	h.a.Contains(row.Errors[0], "put the correct record ID in this row's lead column")
	h.a.Len(row.Matches, 1)
	h.a.Equal("lead", row.Matches[0].Field)
	h.a.Equal(strconv.FormatUint(lead.ID, 10), row.Matches[0].ModuleID)
	h.a.ElementsMatch(twinIDs, row.Matches[0].RecordIDs)

	got := make(map[string]uint64)
	for _, r := range moduleRecords(h, note) {
		if v := r.Values.Get("lead", 0); v != nil {
			got[r.Values.Get("subject", 0).Value] = v.Ref
		} else {
			got[r.Values.Get("subject", 0).Value] = 0
		}
	}

	h.a.Equal(map[string]uint64{
		"by label":        acme.ID,
		"by padded label": acme.ID,
		"by id":           globex.ID,
		"empty":           0,
	}, got)
}

// Failed rows are reported by their place in the file, counting the rows that
// failed before them.
func TestRecordImportFailedRowEntries(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("record import failed rows module",
		&types.ModuleField{Name: "name", Kind: "String"},
		&types.ModuleField{Name: "num", Kind: "Number", Options: types.ModuleFieldOptions{"precision": 2}},
	)
	helpers.AllowMe(h, module.RbacResource(), "records.search", "record.create", "records.import")

	csv := "fname,fnum\n" +
		"first,\"1,5\"\n" +
		"second,2\n" +
		"third,\"3,5\"\n" +
		"fourth,\"4,5\"\n"

	failed, log := importCSV(h, module, csv, `{"fname":"name","fnum":"num"}`, "SKIP")
	h.a.Equal(uint64(3), failed)
	h.a.Len(moduleRecords(h, module), 1)

	var entries []int
	for _, r := range log.Rows {
		entries = append(entries, r.Entry)
		h.a.NotEmpty(r.Errors)
	}
	h.a.Equal([]int{1, 3, 4}, entries)
}

// labelImportRefs maps each imported note's subject to the record its field
// links, 0 when blank
func labelImportRefs(h helper, module *types.Module, field string) map[string]uint64 {
	got := make(map[string]uint64)
	for _, r := range moduleRecords(h, module) {
		got[r.Values.Get("subject", 0).Value] = 0
		if v := r.Values.Get(field, 0); v != nil {
			got[r.Values.Get("subject", 0).Value] = v.Ref
		}
	}
	return got
}

// Digits are a record ID only when such a record exists; otherwise they are a
// label, and neither fails the row.
func TestRecordImportRecordFieldDigitLabel(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	lead := h.repoMakeRecordModuleWithFields("record import coded lead module",
		&types.ModuleField{Name: "code", Kind: "String"},
	)
	note := h.makeRecordModuleWithFieldsOnNs("record import coded note module", &types.Namespace{ID: lead.NamespaceID},
		&types.ModuleField{Name: "subject", Kind: "String"},
		&types.ModuleField{Name: "lead", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":   strconv.FormatUint(lead.ID, 10),
			"labelField": "code",
		}},
	)
	helpers.AllowMe(h, note.RbacResource(), "records.search", "record.create", "records.import")

	coded := h.makeRecord(lead, &types.RecordValue{Name: "code", Value: "10045"})
	other := h.makeRecord(lead, &types.RecordValue{Name: "code", Value: "A-7"})

	csv := "subject,lead\n" +
		"by code,10045\n" +
		"by id," + strconv.FormatUint(other.ID, 10) + "\n" +
		"neither,99999\n"

	failed, log := importCSV(h, note, csv, `{"subject":"subject","lead":"lead"}`, "SKIP")
	h.a.Equal(uint64(1), failed)
	h.a.Len(log.Rows, 1)
	h.a.Equal(3, log.Rows[0].Entry)
	h.a.Equal([]string{`lead: no record import coded lead module record is named "99999"; check the spelling or put the record ID in this row's lead column`}, log.Rows[0].Errors)

	h.a.Equal(map[string]uint64{"by code": coded.ID, "by id": other.ID}, labelImportRefs(h, note, "lead"))
}

// Only records the importer may read are matched, and an error never names a
// record it may not read.
func TestRecordImportRecordFieldReadAccess(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	lead := h.repoMakeRecordModuleWithFields("record import guarded lead module",
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	note := h.makeRecordModuleWithFieldsOnNs("record import guarded note module", &types.Namespace{ID: lead.NamespaceID},
		&types.ModuleField{Name: "subject", Kind: "String"},
		&types.ModuleField{Name: "lead", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":   strconv.FormatUint(lead.ID, 10),
			"labelField": "name",
		}},
	)
	helpers.AllowMe(h, note.RbacResource(), "records.search", "record.create", "records.import")

	secret := h.makeRecord(lead, &types.RecordValue{Name: "name", Value: "Secret Corp"})
	hiddenTwin := h.makeRecord(lead, &types.RecordValue{Name: "name", Value: "Twin"})
	visibleTwin := h.makeRecord(lead, &types.RecordValue{Name: "name", Value: "Twin"})
	for _, r := range []*types.Record{secret, hiddenTwin} {
		helpers.DenyMe(h, types.RecordRbacResource(lead.NamespaceID, lead.ID, r.ID), "read")
	}

	csv := "subject,lead\n" +
		"hidden label,Secret Corp\n" +
		"hidden id," + strconv.FormatUint(secret.ID, 10) + "\n" +
		"shared label,Twin\n"

	failed, log := importCSV(h, note, csv, `{"subject":"subject","lead":"lead"}`, "SKIP")
	h.a.Equal(uint64(2), failed)
	h.a.Len(log.Rows, 2)

	h.a.Equal(1, log.Rows[0].Entry)
	h.a.Equal([]string{`lead: you may not read the record import guarded lead module record named "Secret Corp"`}, log.Rows[0].Errors)
	h.a.Equal(2, log.Rows[1].Entry)
	h.a.Equal([]string{"lead: you may not read record import guarded lead module record " + strconv.FormatUint(secret.ID, 10)}, log.Rows[1].Errors)

	for _, row := range log.Rows {
		h.a.Empty(row.Matches)
		for _, msg := range row.Errors {
			h.a.NotContains(msg, strconv.FormatUint(hiddenTwin.ID, 10))
			if row.Entry == 1 {
				h.a.NotContains(msg, strconv.FormatUint(secret.ID, 10))
			}
		}
	}

	h.a.Equal(map[string]uint64{"shared label": visibleTwin.ID}, labelImportRefs(h, note, "lead"))
}

// A label field that is itself a Record field is matched through the
// recordLabelField of the record it links, as the record selector shows it.
func TestRecordImportRecordFieldTwoLevelLabel(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	account := h.repoMakeRecordModuleWithFields("record import account module",
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	ns := &types.Namespace{ID: account.NamespaceID}
	contact := h.makeRecordModuleWithFieldsOnNs("record import contact module", ns,
		&types.ModuleField{Name: "account", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":   strconv.FormatUint(account.ID, 10),
			"labelField": "name",
		}},
	)
	note := h.makeRecordModuleWithFieldsOnNs("record import contact note module", ns,
		&types.ModuleField{Name: "subject", Kind: "String"},
		&types.ModuleField{Name: "contact", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":         strconv.FormatUint(contact.ID, 10),
			"labelField":       "account",
			"recordLabelField": "name",
		}},
	)
	helpers.AllowMe(h, note.RbacResource(), "records.search", "record.create", "records.import")

	acme := h.makeRecord(account, &types.RecordValue{Name: "name", Value: "Acme Ltd"})
	h.makeRecord(account, &types.RecordValue{Name: "name", Value: "Globex"})
	acmeContact := h.makeRecord(contact, &types.RecordValue{Name: "account", Value: strconv.FormatUint(acme.ID, 10)})

	csv := "subject,contact\n" +
		"by account name,Acme Ltd\n" +
		"no contact,Globex\n"

	failed, log := importCSV(h, note, csv, `{"subject":"subject","contact":"contact"}`, "SKIP")
	h.a.Equal(uint64(1), failed)
	h.a.Len(log.Rows, 1)
	h.a.Equal(2, log.Rows[0].Entry)
	h.a.Contains(log.Rows[0].Errors[0], `contact: no record import contact module record is named "Globex"`)

	h.a.Equal(map[string]uint64{"by account name": acmeContact.ID}, labelImportRefs(h, note, "contact"))
}

// The report counts as imported exactly the rows that were saved: under Fail
// a bad row cancels the import and saves none of them, however many batches
// came before it; under Skip the import carries on past it.
func TestRecordImportReportsWhatItSaved(t *testing.T) {
	rows := func(before, after int) string {
		var b strings.Builder
		b.WriteString("fname,fnum\n")
		for i := 0; i < before; i++ {
			fmt.Fprintf(&b, "r%d,%d\n", i, i)
		}
		b.WriteString("bad,\"1,5\"\n")
		for i := 0; i < after; i++ {
			fmt.Fprintf(&b, "s%d,%d\n", i, i)
		}
		return b.String()
	}

	for name, c := range map[string]struct {
		csv       string
		onError   string
		wantSaved int
		badRow    int
	}{
		"fail":                    {rows(2, 1), "FAIL", 0, 3},
		"skip":                    {rows(2, 1), "SKIP", 3, 3},
		"fail after a full batch": {rows(150, 5), "FAIL", 0, 151},
		"skip after a full batch": {rows(150, 5), "SKIP", 155, 151},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHelper(t)
			h.clearRecords()

			module := h.repoMakeRecordModuleWithFields("record import report module",
				&types.ModuleField{Name: "name", Kind: "String"},
				&types.ModuleField{Name: "num", Kind: "Number", Options: types.ModuleFieldOptions{"precision": 2}},
			)
			helpers.AllowMe(h, module.RbacResource(), "records.search", "record.create", "records.import")

			url := fmt.Sprintf("/namespace/%d/module/%d/record/import", module.NamespaceID, module.ID)
			ses := &rImportSession{}
			h.apiInitRecordImport(h.apiInit(), url, "records.csv", []byte(c.csv)).
				Assert(helpers.AssertNoErrors).
				End().
				JSON(ses)

			h.apiRunRecordImport(h.apiInit(), url+"/"+ses.Response.SessionID, `{"fields":{"fname":"name","fnum":"num"},"onError":"`+c.onError+`","multiValueDelimiter":";"}`).
				End()

			var progress struct {
				Response struct {
					Progress struct {
						FinishedAt *time.Time `json:"finishedAt"`
						Completed  uint64     `json:"completed"`
						Failed     uint64     `json:"failed"`
						FailLog    *struct {
							Records [][]int `json:"records"`
						} `json:"failLog"`
					} `json:"progress"`
				} `json:"response"`
			}
			for i := 0; i < 50 && progress.Response.Progress.FinishedAt == nil; i++ {
				time.Sleep(100 * time.Millisecond)
				h.apiInit().
					Get(url+"/"+ses.Response.SessionID).
					Header("Accept", "application/json").
					Expect(t).
					Status(http.StatusOK).
					End().
					JSON(&progress)
			}
			h.a.NotNil(progress.Response.Progress.FinishedAt, "import must finish")

			set, _, err := dalutils.ComposeRecordsList(context.Background(), defDal, module, types.RecordFilter{
				ModuleID:    module.ID,
				NamespaceID: module.NamespaceID,
			})
			h.noError(err)

			h.a.Len(set, c.wantSaved, "rows saved")
			h.a.EqualValues(c.wantSaved, progress.Response.Progress.Completed, "rows reported as imported")
			h.a.EqualValues(1, progress.Response.Progress.Failed)
			h.a.NotNil(progress.Response.Progress.FailLog)
			h.a.Equal([][]int{{c.badRow, c.badRow}}, progress.Response.Progress.FailLog.Records, "the bad row is named")
		})
	}
}

// Opening and running a record import take records import on the module, on
// top of record create
func TestRecordImportTakesRecordsImport(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	module := h.repoMakeRecordModuleWithFields("record import permission module",
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	helpers.AllowMe(h, module.RbacResource(), "records.search", "record.create")
	url := fmt.Sprintf("/namespace/%d/module/%d/record/import", module.NamespaceID, module.ID)
	csv := []byte("fname,fnote\nAda,first\n")

	h.apiInitRecordImport(h.apiInit(), url, "records.csv", csv).
		Assert(helpers.AssertError("record.errors.notAllowedToImport")).
		End()

	helpers.AllowMe(h, module.RbacResource(), "records.import")
	ses := &rImportSession{}
	h.apiInitRecordImport(h.apiInit(), url, "records.csv", csv).
		Assert(helpers.AssertNoErrors).
		End().
		JSON(ses)

	helpers.DenyMe(h, module.RbacResource(), "records.import")
	h.apiRunRecordImport(h.apiInit(), url+"/"+ses.Response.SessionID, `{"fields":{"fname":"name"},"onError":"fail"}`).
		Assert(helpers.AssertError("record.errors.notAllowedToImport")).
		End()
}

// A two-level label is not matched on a second-level field the importer may
// not read, as a one-level label is not.
func TestRecordImportRecordFieldTwoLevelLabelHiddenField(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	account := h.repoMakeRecordModuleWithFields("record import hidden account module",
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	ns := &types.Namespace{ID: account.NamespaceID}
	contact := h.makeRecordModuleWithFieldsOnNs("record import hidden contact module", ns,
		&types.ModuleField{Name: "account", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":   strconv.FormatUint(account.ID, 10),
			"labelField": "name",
		}},
	)
	note := h.makeRecordModuleWithFieldsOnNs("record import hidden contact note module", ns,
		&types.ModuleField{Name: "subject", Kind: "String"},
		&types.ModuleField{Name: "contact", Kind: "Record", Options: types.ModuleFieldOptions{
			"moduleID":         strconv.FormatUint(contact.ID, 10),
			"labelField":       "account",
			"recordLabelField": "name",
		}},
	)
	helpers.AllowMe(h, note.RbacResource(), "records.search", "record.create", "records.import")

	acme := h.makeRecord(account, &types.RecordValue{Name: "name", Value: "Acme Ltd"})
	h.makeRecord(contact, &types.RecordValue{Name: "account", Value: strconv.FormatUint(acme.ID, 10)})

	nameField := account.Fields.FindByName("name")
	helpers.DenyMe(h, types.ModuleFieldRbacResource(account.NamespaceID, account.ID, nameField.ID), "record.value.read")

	failed, log := importCSV(h, note, "subject,contact\nhidden name,Acme Ltd\n", `{"subject":"subject","contact":"contact"}`, "SKIP")
	h.a.Equal(uint64(1), failed)
	h.a.Len(log.Rows, 1)
	h.a.Equal([]string{`contact: you may not read the record import hidden contact module record named "Acme Ltd"`}, log.Rows[0].Errors)
	h.a.Empty(log.Rows[0].Matches)

	h.a.Empty(moduleRecords(h, note), "the row must not be imported")
}

package compose

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/dalutils"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/tests/helpers"
)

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

	url := fmt.Sprintf("/namespace/%d/module/%d/record/import", module.NamespaceID, module.ID)

	importRows := func(csv string) (failed uint64) {
		ses := &rImportSession{}
		h.apiInitRecordImport(h.apiInit(), url, "records.csv", []byte(csv)).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(ses)

		h.apiRunRecordImport(h.apiInit(), url+"/"+ses.Response.SessionID, `{"fields":{"fname":"name","fnum":"num"},"onError":"fail","multiValueDelimiter":";"}`).
			End()

		var progress struct {
			Response struct {
				Progress struct {
					FinishedAt *time.Time `json:"finishedAt"`
					Failed     uint64     `json:"failed"`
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
		return progress.Response.Progress.Failed
	}

	records := func() types.RecordSet {
		set, _, err := dalutils.ComposeRecordsList(context.Background(), defDal, module, types.RecordFilter{
			ModuleID:    module.ID,
			NamespaceID: module.NamespaceID,
		})
		h.noError(err)
		return set
	}

	h.a.Zero(importRows("fname,fnum\n\"line 1\nline 2\",1.5\n\"5\"\" pipe\",2\n"))

	set := records()
	h.a.Len(set, 2)
	names := []string{set[0].Values.Get("name", 0).Value, set[1].Values.Get("name", 0).Value}
	h.a.ElementsMatch([]string{"line 1\nline 2", `5" pipe`}, names)

	h.a.NotZero(importRows("fname,fnum\ncomma,\"1,5\"\n"))
	h.a.Len(records(), 2, "row with a decimal comma must not be imported")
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

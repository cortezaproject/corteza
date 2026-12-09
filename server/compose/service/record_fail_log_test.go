package service

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// Only the row cap marks the failed rows as cut short; the error cap drops
// error messages but keeps every row.
func TestFailLogAddRowCaps(t *testing.T) {
	t.Run("error cap", func(t *testing.T) {
		var (
			req  = require.New(t)
			fl   = &FailLog{Errors: make(ErrorIndex)}
			rows = IMPORT_ERROR_MAX_ERROR_COUNT/2 + 1
		)

		for i := 1; i <= rows; i++ {
			fl.AddRow(FailedRow{Entry: i, Errors: []string{fmt.Sprintf("a%d", i), fmt.Sprintf("b%d", i)}})
		}

		req.True(fl.RecordsTruncated, "errors past the cap are dropped")
		req.False(fl.RowsTruncated, "every row is kept")
		req.Len(fl.Rows, rows)
	})

	t.Run("row cap", func(t *testing.T) {
		var (
			req = require.New(t)
			fl  = &FailLog{Errors: make(ErrorIndex)}
		)

		for i := 1; i <= IMPORT_ERROR_MAX_ROW_COUNT+1; i++ {
			fl.AddRow(FailedRow{Entry: i, Errors: []string{"same error"}})
		}

		req.True(fl.RowsTruncated)
		req.Len(fl.Rows, IMPORT_ERROR_MAX_ROW_COUNT)
		req.False(fl.RecordsTruncated, "the row index and the errors are within their caps")
	})
}

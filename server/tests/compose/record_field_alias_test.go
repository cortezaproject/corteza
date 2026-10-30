package compose

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/tests/helpers"
	"github.com/stretchr/testify/require"
)

// A user field named like a system attribute's alias (module, created_at) is
// the field in record filters and report dimensions; without such a field the
// alias still names the system attribute.
func TestRecordFieldNamedLikeAnAlias(t *testing.T) {
	h := newHelper(t)
	h.clearRecords()

	ns := h.makeNamespace("record field alias")
	mod := h.makeRecordModuleWithFieldsOnNs(
		"record field alias module",
		ns,
		&types.ModuleField{Name: "module", Kind: "String"},
		&types.ModuleField{Name: "created_at", Kind: "String"},
	)
	plain := h.makeRecordModuleWithFieldsOnNs(
		"record field alias plain module",
		ns,
		&types.ModuleField{Name: "name", Kind: "String"},
	)
	h.allowReports()

	jan := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	for _, m := range []string{"a", "b"} {
		h.makeRecordAt(mod, jan, &types.RecordValue{Name: "module", Value: m}, &types.RecordValue{Name: "created_at", Value: "2020-01-01"})
	}
	h.makeRecordAt(plain, jan, &types.RecordValue{Name: "name", Value: "x"})

	matching := func(m *types.Module, query string) int {
		var aux struct {
			Response struct {
				Set []any
			}
		}

		h.apiInit().
			Get(fmt.Sprintf("/namespace/%d/module/%d/record/", m.NamespaceID, m.ID)).
			Query("query", query).
			Header("Accept", "application/json").
			Expect(t).
			Status(http.StatusOK).
			Assert(helpers.AssertNoErrors).
			End().
			JSON(&aux)

		return len(aux.Response.Set)
	}

	t.Run("filters read the user field", func(t *testing.T) {
		require.Equal(t, 1, matching(mod, "module = 'a'"))
		require.Equal(t, 2, matching(mod, "created_at = '2020-01-01'"))
		require.Equal(t, 2, matching(mod, "createdAt > '2026-01-01'"))
	})

	t.Run("report dimensions read the user field", func(t *testing.T) {
		require.Equal(t, []reportDimRow{
			{"dimension_0": "a", "count": float64(1)},
			{"dimension_0": "b", "count": float64(1)},
		}, h.reportRows(mod, "", "module"))
		require.Equal(t, []reportDimRow{
			{"dimension_0": "2020-01-01", "count": float64(2)},
		}, h.reportRows(mod, "", "created_at"))
	})

	t.Run("without such a field the alias is the system attribute", func(t *testing.T) {
		require.Equal(t, 1, matching(plain, "created_at > '2026-01-01'"))
		require.Equal(t, []reportDimRow{
			{"dimension_0": "2026-01-15", "count": float64(1)},
		}, h.reportRows(plain, "", "DATE_FORMAT(created_at, '%Y-%m-%d')"))
	})
}

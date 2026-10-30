package resourceref

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFieldsInFilter(t *testing.T) {
	cases := []struct {
		name string
		q    string
		want []string
		form string
	}{
		{"comparison", "amount > 1000", []string{"amount"}, FieldInFilter},
		{"several and a reference path", "status = 'open' AND account.industry LIKE '%x%'", []string{"status", "account"}, FieldInFilter},
		{"a hole is a value", "owner = ${record.values.manager} AND status = 'open'", []string{"owner", "status"}, FieldInFilter},
		{"a hole inside quotes", "name = '${record.values.title}'", []string{"name"}, FieldInFilter},
		{"empty", "  ", nil, FieldInFilter},
		{"unparsed falls back to a scan", "amount >>> 3 AND", []string{"amount"}, FieldInExpression},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, form := FieldsInFilter(c.q)
			require.Equal(t, c.want, got)
			require.Equal(t, c.form, form)
		})
	}
}

func TestFieldsInExpression(t *testing.T) {
	cases := []struct {
		name string
		expr string
		bare bool
		want []string
	}{
		{"record values", `record.values.amount > 5 && record.values.status == "x"`, false, []string{"amount", "status"}},
		{"new and old", `new.values.total != old.values.total`, false, []string{"total"}},
		{"bare names are not fields by default", `amount > 5`, false, nil},
		{"bare names are siblings in a field's own expression", `price * quantity`, true, []string{"price", "quantity"}},
		{"strings and calls are not names", `concat(first, " ", "last") + values.title`, true, []string{"first", "title"}},
		{"keywords are not names", `value > 0 && true`, true, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, FieldsInExpression(c.expr, c.bare))
		})
	}
}

func TestFieldRefNames(t *testing.T) {
	byName := FieldRef{ModuleID: 7, Field: "Amount", Form: FieldInSetting}
	require.True(t, byName.Names(7, "invoice", "amount", 99), "names match case-insensitively")
	require.False(t, byName.Names(8, "invoice", "amount", 99), "another module")

	byHandle := FieldRef{ModuleHandle: "invoice", Field: "amount"}
	require.True(t, byHandle.Names(7, "invoice", "amount", 99))
	require.True(t, FieldRef{ModuleHandle: "Invoice", Field: "amount"}.Names(7, "invoice", "amount", 99), "handles match case-insensitively")

	byID, ok := FieldByID("99", "Config.Validation.RequiredFields.0.Field")
	require.True(t, ok)
	require.True(t, byID.Names(0, "", "", 99))
	require.False(t, byID.Names(0, "", "", 98))

	_, ok = FieldByID("createdAt", "")
	require.False(t, ok, "a system field's name is not an ID")
}

func TestFieldsInTemplate(t *testing.T) {
	require.Equal(t, []string{"number", "total"},
		FieldsInTemplate("Invoice ${record.values.number}: ${record.values.total * 1.2} EUR"))
	require.Nil(t, FieldsInTemplate("No holes, record.values.number is text"))
	require.Equal(t, []string{"title"}, FieldsInTemplate("${record.values.title"), "an unclosed hole")
}

package actionlog

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSubject(t *testing.T) {
	type meta struct {
		Labels map[string]string
		Ref    *string
	}

	for name, tc := range map[string]struct {
		fields []any
		want   string
	}{
		"first non-empty string":       {[]any{"", "Tickets", uint64(7)}, "Tickets"},
		"a struct never names":         {[]any{"", meta{}, uint64(0), uint64(9)}, "attachment 9"},
		"string fields empty, ID kept": {[]any{"", "", uint64(52074)}, "attachment 52074"},
		"named only by ID":             {[]any{uint64(52074), uint64(3)}, "52074"},
		"nothing known":                {[]any{"", uint64(0)}, "attachment"},
		"no fields":                    {nil, "attachment"},
		"bools and slices skipped":     {[]any{true, []string{"x"}, "", uint64(4)}, "attachment 4"},
		"signed integers":              {[]any{"", int64(12)}, "attachment 12"},
	} {
		require.Equal(t, tc.want, Subject("attachment", tc.fields...), name)
	}
}

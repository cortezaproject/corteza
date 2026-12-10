package filter

import (
	"encoding/base64"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type (
	simpleGetter map[string][]any
)

func (g simpleGetter) GetValue(name string, pos uint) (any, error) {
	if g[name] == nil {
		return nil, fmt.Errorf("not found")
	}

	if int(pos) >= len(g[name]) {
		return nil, fmt.Errorf("out of bounds")
	}

	return g[name][pos], nil
}

func (g simpleGetter) CountValues() map[string]uint {
	out := make(map[string]uint)
	for k := range g {
		out[k]++
	}
	return out
}

func Test_cursorEncDec(t *testing.T) {
	var (
		req = require.New(t)

		id = uint64(201244712307261628)

		enc string
		cur = &PagingCursor{}
		dec = &PagingCursor{}
	)

	{
		cur.Set("uint64", id, true)
		cur.Set("string", "foo", false)
		req.Len(cur.values, 2)
		req.Equal(id, cur.values[0])
		req.Equal(fmt.Sprintf("<uint64: %d DESC, string: foo, [FWD,>]>", id), cur.String())
	}

	{
		enc = cur.Encode()
		req.NotEmpty(enc)
	}
	{
		req.NoError(dec.Decode(enc[1 : len(enc)-1]))
		req.Len(dec.values, 2)
		req.Equal(id, dec.values[0])
		req.Equal("foo", dec.values[1])
		req.Equal(fmt.Sprintf("<uint64: %d DESC, string: foo, [FWD,>]>", id), cur.String())
	}
}

func Test_cursorValueUnmarshal(t *testing.T) {
	var (
		req = require.New(t)
		pcv = &pagingCursorValue{}
	)

	req.NoError(pcv.UnmarshalJSON([]byte("201244712307261628")))
	req.Equal(pcv.v, uint64(201244712307261628))

	req.NoError(pcv.UnmarshalJSON([]byte("42")))
	req.Equal(pcv.v, uint64(42))

	req.NoError(pcv.UnmarshalJSON([]byte("-42")))
	req.Equal(pcv.v, int64(-42))

	req.NoError(pcv.UnmarshalJSON([]byte("true")))
	req.Equal(pcv.v, true)

	req.NoError(pcv.UnmarshalJSON([]byte("42.42")))
	req.Equal(pcv.v, 42.42)

	req.NoError(pcv.UnmarshalJSON([]byte(`"foo"`)))
	req.Equal(pcv.v, "foo")

	req.NoError(pcv.UnmarshalJSON([]byte(`null`)))
	req.Nil(pcv.v)
}

func Test_cursorUnmarshal(t *testing.T) {
	var (
		tt = []struct {
			name   string
			json   string
			cursor *PagingCursor
		}{
			{
				"null",
				`{"K":["StageName","id"],"KK":[["StageName"],["id"]],"V":[null,210277506916442116],"M":["",""],"D":[false,false],"R":false,"LT":false}`,
				&PagingCursor{
					keys:     []string{"StageName", "id"},
					kk:       [][]string{{"StageName"}, {"id"}},
					values:   []interface{}{nil, uint64(210277506916442116)},
					modifier: []string{"", ""},
					desc:     []bool{false, false},
					ROrder:   false,
					LThen:    false,
				},
			},
		}
	)

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			var (
				req = require.New(t)
				cur = &PagingCursor{}
			)

			req.NoError(cur.UnmarshalJSON([]byte(tc.json)))
			req.Equal(cur, tc.cursor)
		})
	}

}

func TestPagingCursorFromValueGetter(t *testing.T) {
	tcc := []struct {
		name      string
		vals      simpleGetter
		ss        SortExprSet
		primaries []string

		out *PagingCursor
		err bool
	}{
		{
			name:      "no pk",
			primaries: []string{},
			vals:      simpleGetter{"k1": {"a"}},
			err:       true,
		},

		{
			name:      "simple without sorting",
			primaries: []string{"k1"},
			vals:      simpleGetter{"k1": {"a"}},
			out: &PagingCursor{
				keys:     []string{"k1"},
				kk:       [][]string{{"k1"}},
				values:   []any{"a"},
				modifier: []string{""},
				desc:     []bool{false},
			},
		},
		{
			name:      "complex without sorting",
			primaries: []string{"k1", "k2"},
			vals:      simpleGetter{"k1": {"a"}, "k2": {"b"}, "something": {10}},
			out: &PagingCursor{
				keys:     []string{"k1", "k2"},
				kk:       [][]string{{"k1"}, {"k2"}},
				values:   []any{"a", "b"},
				modifier: []string{"", ""},
				desc:     []bool{false, false},
			},
		},

		{
			name:      "simple with sorting",
			primaries: []string{"k1"},
			vals:      simpleGetter{"k1": {"a"}, "something": {42}},
			ss:        SortExprSet{{Column: "something"}},
			out: &PagingCursor{
				keys:     []string{"something", "k1"},
				kk:       [][]string{{"something"}, {"k1"}},
				values:   []any{42, "a"},
				modifier: []string{"", ""},
				desc:     []bool{false, false},
			},
		},
		{
			name:      "complex with sorting",
			primaries: []string{"k1", "k2"},
			vals:      simpleGetter{"k1": {"a"}, "k2": {"b"}, "something": {10}},
			ss:        SortExprSet{{Column: "something"}, {Column: "k2"}},
			out: &PagingCursor{
				keys:     []string{"something", "k2", "k1"},
				kk:       [][]string{{"something"}, {"k2"}, {"k1"}},
				values:   []any{10, "b", "a"},
				modifier: []string{"", "", ""},
				desc:     []bool{false, false, false},
			},
		},

		{
			name:      "complex mix and match",
			primaries: []string{"k1", "k2"},
			vals:      simpleGetter{"k1": {"a"}, "k2": {"b"}, "something": {10}, "another_thing": {"qwerty"}},
			ss:        SortExprSet{{Column: "something", Descending: true}, {Column: "k2", Descending: false}, {Column: "another_thing", Descending: true}},
			out: &PagingCursor{
				keys:     []string{"something", "k2", "another_thing", "k1"},
				kk:       [][]string{{"something"}, {"k2"}, {"another_thing"}, {"k1"}},
				values:   []any{10, "b", "qwerty", "a"},
				modifier: []string{"", "", "", ""},
				desc:     []bool{true, false, true, false},
				LThen:    true,
			},
		},
	}

	for _, c := range tcc {
		t.Run(c.name, func(t *testing.T) {
			out, err := PagingCursorFrom(c.ss, c.vals, c.primaries...)
			if c.err {
				require.Error(t, err)
			}
			require.Equal(t, c.out, out)
		})
	}
}

func TestPagingCursor_ToAST(t *testing.T) {
	t.Skip("TODO")
}

// A cursor value must come back as the instant it went in. RFC3339 writes a
// zone offset as hours and minutes, so a zone whose offset carries seconds
// loses them; the cursor's equality test then never matches the row it was
// built from, and paging over a block of rows sharing that value skips the
// block ascending and repeats it forever descending.
func TestPagingCursor_timeSurvivesEncoding(t *testing.T) {
	// +00:58:04 — Ljubljana's LMT, the zone Go's zero time lands in on a
	// machine set to Europe/Ljubljana.
	lmt := time.FixedZone("LMT", 58*60+4)

	tcc := []struct {
		name string
		in   time.Time
	}{
		{"go zero time in a sub-minute-offset zone", time.Time{}.In(lmt)},
		{"ordinary time in a sub-minute-offset zone", time.Date(2026, 8, 26, 13, 4, 5, 0, lmt)},
		{"time already in UTC", time.Date(2026, 8, 26, 13, 4, 5, 0, time.UTC)},
	}

	for _, c := range tcc {
		t.Run(c.name, func(t *testing.T) {
			enc := &PagingCursor{}
			enc.Set("created_at", c.in, true)

			raw, err := enc.MarshalJSON()
			require.NoError(t, err)

			dec := &PagingCursor{}
			require.NoError(t, dec.UnmarshalJSON(raw))

			// Timestamps ride the cursor as RFC3339 strings and are handed to
			// the database as such, so what matters is the instant they denote.
			enc0, ok := dec.Values()[0].(string)
			require.True(t, ok, "cursor value decoded as %T, not a string", dec.Values()[0])

			got, err := time.Parse(time.RFC3339Nano, enc0)
			require.NoError(t, err, "cursor value %q is not RFC3339", enc0)

			require.True(t, c.in.Equal(got),
				"cursor shifted the instant: put in %s, encoded as %q, got back %s (%s off)",
				c.in.UTC(), enc0, got.UTC(), got.Sub(c.in))
		})
	}
}

// A cursor whose lists disagree with its keys — one a caller made up or cut
// short — is refused, not read past its end, and so is one carrying a modifier
// no sort has.
func TestPagingCursorRefusesMalformedCursors(t *testing.T) {
	enc := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

	for name, cursor := range map[string]string{
		"columns for fewer keys":          enc(`{"K":["ID","name"],"KK":[["ID"]],"V":[1,"a"],"M":["",""],"D":[false,false]}`),
		"keys without directions":         enc(`{"K":["ID"],"KK":[["ID"]],"V":[1],"M":[""]}`),
		"keys without values":             enc(`{"K":["ID"],"KK":[["ID"]],"M":[""],"D":[false]}`),
		"keys without columns, modifiers": enc(`{"K":["id"],"V":[1],"D":[false],"R":false,"LT":false}`),
		"keys without modifiers":          enc(`{"K":["id"],"KK":[["id"]],"V":[1],"D":[false]}`),
		"keys without columns":            enc(`{"K":["id"],"V":[1],"M":[""],"D":[false]}`),
		"unknown modifier":                enc(`{"K":["id"],"KK":[["id"]],"V":[1],"M":["lower"],"D":[false]}`),
		"coalesce without columns":        enc(`{"K":["id"],"KK":[[]],"V":[1],"M":["coalesce"],"D":[false]}`),
		"isnull over two columns":         enc(`{"K":["id"],"KK":[["id","name"]],"V":[1],"M":["isnull"],"D":[false]}`),
		"not JSON":                        enc(`K=id`),
		"not base64":                      `{"K":["id"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewPaging(1, cursor)
			require.ErrorIs(t, err, ErrInvalidCursor)
		})
	}

	p := &PagingCursor{}
	require.ErrorIs(t, p.UnmarshalJSON(nil), ErrInvalidCursor)

	ok := enc(`{"K":["ID"],"KK":[["ID"]],"V":[510738942318542849],"M":[""],"D":[false],"R":false,"LT":false}`)
	_, err := NewPaging(1, ok)
	require.NoError(t, err, "a cursor the server made still reads")
}

// A cursor is checked against the sort it pages: the sort's own keys, in its
// order and direction, with their modifiers and columns, then the primaries
// the list appends. Anything more, less or different is refused.
func TestPagingCursorSortRefusesKeysOutsideTheSort(t *testing.T) {
	sort := func(s string) SortExprSet {
		ss, err := parseSort(s)
		require.NoError(t, err)
		return ss
	}

	made := func(ss SortExprSet) *PagingCursor {
		c := &PagingCursor{}
		for _, s := range ss {
			if s.Modifier() != "" {
				c.SetModifier(s.Column, 1, s.Descending, s.Modifier(), s.Columns()...)
			} else {
				c.Set(s.Column, 1, s.Descending)
			}
		}
		return c
	}

	decoded := func(js string) *PagingCursor {
		c := &PagingCursor{}
		require.NoError(t, c.UnmarshalJSON([]byte(js)))
		return c
	}

	t.Run("a cursor made for the sort", func(t *testing.T) {
		for _, tc := range []struct{ sort, made string }{
			{"id", "id"},
			{"name", "name, id"},
			{"createdAt DESC", "createdAt DESC, id"},
			{"name, id DESC", "name, id DESC"},
			{"isnull(deletedAt), name", "isnull(deletedAt), name, id"},
			{"coalesce(updatedAt,createdAt) DESC", "coalesce(updatedAt,createdAt) DESC, id"},
		} {
			ss, err := made(sort(tc.made)).Sort(sort(tc.sort), "id")
			require.NoError(t, err, "sort %q, cursor %q", tc.sort, tc.made)
			require.Equal(t, sort(tc.sort).String(), ss.String())
		}
	})

	t.Run("a list with several primaries", func(t *testing.T) {
		_, err := made(sort("composeModuleID, node_id, federationModuleID")).
			Sort(sort("composeModuleID"), "node_id", "federationModuleID")
		require.NoError(t, err)
	})

	t.Run("an empty sort takes the cursor's", func(t *testing.T) {
		ss, err := made(sort("name DESC, id")).Sort(nil, "id")
		require.NoError(t, err)
		require.Equal(t, "name DESC, id", ss.String())
	})

	for name, tc := range map[string]struct {
		sort string
		cur  *PagingCursor
	}{
		"a key after the sort's":        {"id", decoded(`{"K":["id","(SELECT count(*) FROM credentials)"],"KK":[["id"],["(SELECT count(*) FROM credentials)"]],"V":[1,0],"M":["",""],"D":[false,false]}`)},
		"a quoted key after the sort's": {"id", decoded(`{"K":["id","id\" IS NOT NULL OR \"id"],"KK":[["id"],["id"]],"V":[1,0],"M":["",""],"D":[false,false]}`)},
		"a key after the primary":       {"name", made(sort("name, id, handle"))},
		"a different key":               {"name", made(sort("handle, id"))},
		"a different direction":         {"name", made(sort("name DESC, id"))},
		"fewer keys than the sort":      {"name, handle", made(sort("name"))},
		"the primary missing":           {"name", made(sort("name"))},
		"a plain key reading a column":  {"name", decoded(`{"K":["name","id"],"KK":[["(SELECT 1)"],["id"]],"V":["a",1],"M":["",""],"D":[false,false]}`)},
		"a modifier the sort lacks":     {"name", decoded(`{"K":["name","id"],"KK":[["(SELECT 1)"],["id"]],"V":["a",1],"M":["coalesce",""],"D":[false,false]}`)},
		"other columns for a modifier":  {"isnull(deletedAt)", decoded(`{"K":["deletedAt","id"],"KK":[["updatedAt"],["id"]],"V":[1,1],"M":["isnull",""],"D":[false,false]}`)},
		"a modifier on the primary":     {"name", decoded(`{"K":["name","id"],"KK":[["name"],["(SELECT 1)"]],"V":["a",1],"M":["","isnull"],"D":[false,false]}`)},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tc.cur.Sort(sort(tc.sort), "id")
			require.ErrorIs(t, err, ErrIncompatibleSort)
		})
	}

	t.Run("a cursor built without its lists", func(t *testing.T) {
		c := &PagingCursor{keys: []string{"id"}, values: []any{1}, desc: []bool{false}}
		_, err := c.Sort(nil, "id")
		require.ErrorIs(t, err, ErrInvalidCursor)
	})
}

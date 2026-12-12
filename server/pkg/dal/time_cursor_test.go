package dal

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/filter"
	"github.com/stretchr/testify/require"
)

// A pipeline step paged in Go on a timestamp walks forward to the end with the
// rows one big page holds, its cursors travelling encoded as the API hands them
// out. The rows hold the time as a database source decodes it: a UTC string in
// the attribute's layout.
func TestStepJoin_pagingOnTimestamp(t *testing.T) {
	var (
		ctx = context.Background()

		at = func(min int) string {
			return time.Date(2026, 12, 1, 10, min, 0, 0, time.UTC).Format("2006-01-02T15:04:05")
		}

		leftAttrs = []simpleAttribute{
			{ident: "l_pk", t: TypeID{}},
			{ident: "l_ts", t: TypeTimestamp{}},
		}
		rightAttrs = []simpleAttribute{
			{ident: "f_pk", t: TypeID{}},
			{ident: "f_fk", t: TypeRef{}},
		}
		outAttrs = []simpleAttribute{
			{ident: "l_pk", primary: true},
			{ident: "l_ts"},
			{ident: "f_pk", primary: true},
			{ident: "f_fk"},
		}

		// two rows share a time, one has none
		lIn = []simpleRow{
			{"l_pk": 1, "l_ts": at(5)},
			{"l_pk": 2, "l_ts": at(1)},
			{"l_pk": 3, "l_ts": at(3)},
			{"l_pk": 4, "l_ts": at(3)},
			{"l_pk": 5, "l_ts": nil},
			{"l_pk": 6, "l_ts": at(2)},
			{"l_pk": 7, "l_ts": at(4)},
		}
	)

	// a cursor as a client sends it back: encoded, then decoded
	roundTrip := func(t *testing.T, c *filter.PagingCursor) *filter.PagingCursor {
		out := &filter.PagingCursor{}
		require.NoError(t, out.UnmarshalJSON([]byte(c.Encode())))
		return out
	}

	for _, desc := range []bool{false, true} {
		name := "ascending"
		if desc {
			name = "descending"
		}

		t.Run(name, func(t *testing.T) {
			req := require.New(t)

			sort := filter.SortExprSet{
				{Column: "l_ts", Descending: desc},
				{Column: "l_pk", Descending: desc},
				{Column: "f_pk", Descending: desc},
			}

			run := func(limit uint, cur *filter.PagingCursor) (rows []simpleRow, it *joinLeft) {
				buffL := InMemoryBuffer()
				for _, r := range lIn {
					req.NoError(buffL.Add(ctx, r))
				}
				buffR := InMemoryBuffer()
				for _, r := range lIn {
					req.NoError(buffR.Add(ctx, simpleRow{"f_pk": r["l_pk"], "f_fk": r["l_pk"]}))
				}

				d := Join{
					Filter:          internalFilter{limit: limit, orderBy: sort, cursor: cur},
					On:              JoinPredicate{Left: "l_pk", Right: "f_fk"},
					OutAttributes:   saToMapping(outAttrs...),
					LeftAttributes:  saToMapping(leftAttrs...),
					RightAttributes: saToMapping(rightAttrs...),
				}

				aa, err := d.iterator(ctx, buffL, buffR)
				req.NoError(err)

				for aa.Next(ctx) {
					out := simpleRow{}
					req.NoError(aa.Scan(out))
					rows = append(rows, out)
				}
				req.NoError(aa.Err())

				return rows, aa.(*joinLeft)
			}

			all, _ := run(0, nil)
			req.Len(all, len(lIn))

			// forward to the end
			var (
				fwd  []simpleRow
				page []simpleRow
				it   *joinLeft
				cur  *filter.PagingCursor
			)

			for pages := 0; pages == 0 || len(page) == 2; pages++ {
				req.Less(pages, 10, "the forward walk does not end")

				page, it = run(2, cur)
				fwd = append(fwd, page...)

				if len(page) > 0 {
					c, err := it.ForwardCursor(page[len(page)-1])
					req.NoError(err)
					cur = roundTrip(t, c)
				}
			}

			req.Equal(all, fwd, "the forward walk holds one big page's rows")
		})
	}
}

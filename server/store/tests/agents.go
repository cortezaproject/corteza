package tests

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/pkg/rand"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testAgents(t *testing.T, s store.Agents) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(handle string) *types.Agent {
			return &types.Agent{
				ID:        id.Next(),
				CreatedAt: time.Now(),
				Handle:    handle,
				Status:    "active",
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.Agent) {
			req := require.New(t)
			req.NoError(s.TruncateAgents(ctx))
			res := makeNew(string(rand.Bytes(10)))
			req.NoError(s.CreateAgent(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateAgents(ctx))
		agent := makeNew("AgentCRUD")
		req.NoError(s.CreateAgent(ctx, agent))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, agent := truncAndCreate(t)
		fetched, err := s.LookupAgentByID(ctx, agent.ID)
		req.NoError(err)
		req.Equal(agent.Handle, fetched.Handle)
		req.Equal(agent.ID, fetched.ID)
	})

	t.Run("update", func(t *testing.T) {
		req, agent := truncAndCreate(t)
		agent.Status = "disabled"
		req.NoError(s.UpdateAgent(ctx, agent))
		fetched, err := s.LookupAgentByID(ctx, agent.ID)
		req.NoError(err)
		req.Equal("disabled", fetched.Status)
	})

	t.Run("delete", func(t *testing.T) {
		req, agent := truncAndCreate(t)
		req.NoError(s.DeleteAgentByID(ctx, agent.ID))
	})

	t.Run("paging sorted by a name held in JSON", func(t *testing.T) {
		// a cursor walk returns the rows one big page does, in its order,
		// forward and back; names repeat and some are empty
		req := require.New(t)
		req.NoError(s.TruncateAgents(ctx))

		const items = 11
		for i := 0; i < items; i++ {
			a := makeNew(fmt.Sprintf("walk_%02d", i))
			a.CreatedAt = time.Date(2026, 1, 1, 0, 0, i%5, 0, time.UTC)
			if i%3 != 0 {
				a.Meta.Short = fmt.Sprintf("name %d", i%4)
			}
			req.NoError(s.CreateAgent(ctx, a))
		}

		ids := func(set types.AgentSet) (out []uint64) {
			for _, a := range set {
				out = append(out, a.ID)
			}
			return
		}

		for _, sort := range []string{"name", "name DESC", "name, handle DESC", "createdAt DESC"} {
			t.Run(sort, func(t *testing.T) {
				req := require.New(t)

				f := types.AgentFilter{}
				req.NoError(f.Sort.Set(sort))
				all, _, err := store.SearchAgents(ctx, s, f)
				req.NoError(err)
				req.Len(all, items)

				var (
					walked []uint64
					last   types.AgentSet
					out    types.AgentFilter
				)

				f.Limit = 3
				for page := 0; ; page++ {
					req.Less(page, items, "paging ends")

					last, out, err = store.SearchAgents(ctx, s, f)
					req.NoError(err)
					walked = append(walked, ids(last)...)

					if out.NextPage == nil {
						break
					}

					f.PageCursor = out.NextPage
				}

				req.Equal(ids(all), walked, "the walk forward returns the big page")

				// back from the last page to the first
				var back []uint64
				for page := 0; out.PrevPage != nil; page++ {
					req.Less(page, items, "paging back ends")

					f.PageCursor = out.PrevPage
					set, prev, err := store.SearchAgents(ctx, s, f)
					req.NoError(err)
					back = append(ids(set), back...)
					out = prev
				}

				req.Equal(walked[:len(walked)-len(last)], back, "the walk back returns the big page")
			})
		}
	})
}

package tests

import (
	"context"
	"testing"
	"time"

	"github.com/crusttech/human/server/pkg/id"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
	"github.com/stretchr/testify/require"
)

func testProjectPwas(t *testing.T, s store.ProjectPwas) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectPwa {
			return &types.ProjectPwa{
				ID:        id.Next(),
				ProjectID: projectID,
				Name:      "Field inspections",
				URL:       "https://inspect.example.com",
				Access:    types.ExternalAccessSignIn,
				ClientID:  id.Next(),
				Meta: types.ProjectPwaMeta{
					Controls:   []string{"https", "bot"},
					Stores:     []types.ProjectPwaStore{{Name: "inspections", Kind: types.PwaStoreIndexedDB, Encryption: types.PwaEncryptionSession}},
					Maintainer: types.ProjectExternalMaintainer{Type: types.ExternalMaintainerOrg, Name: "Acme"},
					Source:     types.ProjectExternalSource{Version: "v1.0.0", Repo: "https://git.example.com/forms", Ref: "v1.0.0"},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectPwa) {
			req := require.New(t)
			req.NoError(s.TruncateProjectPwas(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectPwa(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectPwas(ctx))
		req.NoError(s.CreateProjectPwa(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectPwaByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.URL, fetched.URL)
		req.Equal(res.ClientID, fetched.ClientID)
		req.Equal([]string{"https", "bot"}, fetched.Meta.Controls)
		req.Equal("Acme", fetched.Meta.Maintainer.Name)
		req.Equal("v1.0.0", fetched.Meta.Source.Ref)
		req.Equal("inspections", fetched.Meta.Stores[0].Name)
	})

	t.Run("search by project and access", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectPwas(ctx, types.ProjectPwaFilter{ProjectID: res.ProjectID, Access: types.ExternalAccessSignIn})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectPwas(ctx, types.ProjectPwaFilter{ProjectID: res.ProjectID, Access: types.ExternalAccessPublic})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectPwa(ctx, res))
		fetched, err := s.LookupProjectPwaByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectPwaByID(ctx, res.ID))
	})
}

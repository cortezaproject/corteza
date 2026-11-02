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

func testProjectExternalForms(t *testing.T, s store.ProjectExternalForms) {
	var (
		ctx = context.Background()
		req = require.New(t)

		makeNew = func(projectID uint64) *types.ProjectExternalForm {
			return &types.ProjectExternalForm{
				ID:        id.Next(),
				ProjectID: projectID,
				Name:      "Supplier registration",
				URL:       "https://forms.example.com/suppliers",
				Access:    types.ExternalFormAccessPublic,
				ClientID:  id.Next(),
				Meta: types.ProjectExternalFormMeta{
					Controls:   []string{"https", "bot"},
					Maintainer: types.ProjectExternalFormMaintainer{Type: types.ExternalFormMaintainerOrg, Name: "Acme"},
					Source:     types.ProjectExternalFormSource{Version: "v1.0.0", Repo: "https://git.example.com/forms", Ref: "v1.0.0"},
				},
				CreatedAt: time.Now(),
			}
		}

		truncAndCreate = func(t *testing.T) (*require.Assertions, *types.ProjectExternalForm) {
			req := require.New(t)
			req.NoError(s.TruncateProjectExternalForms(ctx))
			res := makeNew(id.Next())
			req.NoError(s.CreateProjectExternalForm(ctx, res))
			return req, res
		}
	)

	t.Run("create", func(t *testing.T) {
		req.NoError(s.TruncateProjectExternalForms(ctx))
		req.NoError(s.CreateProjectExternalForm(ctx, makeNew(id.Next())))
	})

	t.Run("lookup by ID", func(t *testing.T) {
		req, res := truncAndCreate(t)
		fetched, err := s.LookupProjectExternalFormByID(ctx, res.ID)
		req.NoError(err)
		req.Equal(res.URL, fetched.URL)
		req.Equal(res.ClientID, fetched.ClientID)
		req.Equal([]string{"https", "bot"}, fetched.Meta.Controls)
		req.Equal("Acme", fetched.Meta.Maintainer.Name)
		req.Equal("v1.0.0", fetched.Meta.Source.Ref)
	})

	t.Run("search by project and access", func(t *testing.T) {
		req, res := truncAndCreate(t)
		set, _, err := s.SearchProjectExternalForms(ctx, types.ProjectExternalFormFilter{ProjectID: res.ProjectID, Access: types.ExternalFormAccessPublic})
		req.NoError(err)
		req.Len(set, 1)
		set, _, err = s.SearchProjectExternalForms(ctx, types.ProjectExternalFormFilter{ProjectID: res.ProjectID, Access: types.ExternalFormAccessSignIn})
		req.NoError(err)
		req.Empty(set)
	})

	t.Run("update", func(t *testing.T) {
		req, res := truncAndCreate(t)
		res.Name = "updated"
		req.NoError(s.UpdateProjectExternalForm(ctx, res))
		fetched, err := s.LookupProjectExternalFormByID(ctx, res.ID)
		req.NoError(err)
		req.Equal("updated", fetched.Name)
	})

	t.Run("delete", func(t *testing.T) {
		req, res := truncAndCreate(t)
		req.NoError(s.DeleteProjectExternalFormByID(ctx, res.ID))
	})
}

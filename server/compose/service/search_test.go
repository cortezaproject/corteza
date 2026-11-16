package service

import (
	"testing"

	composeTypes "github.com/crusttech/human/server/compose/types"
	systemTypes "github.com/crusttech/human/server/system/types"
	"github.com/jmoiron/sqlx/types"
	"github.com/stretchr/testify/require"
)

func TestSearchTiles(t *testing.T) {
	page := func(icon *composeTypes.PageConfigIcon) *composeTypes.Page {
		p := &composeTypes.Page{}
		p.Config.NavItem.Icon = icon
		return p
	}
	tile := func(h *systemTypes.SearchHit) [3]string { return [3]string{h.Icon, h.Color, h.Image} }

	t.Run("page", func(t *testing.T) {
		req := require.New(t)
		req.Equal([3]string{"pi pi-book", "teal", ""}, tile(pageTile(&systemTypes.SearchHit{}, page(&composeTypes.PageConfigIcon{
			Type: composeTypes.IconTypeLibrary, Src: "pi pi-book", Style: map[string]string{"hue": "teal"},
		}))))
		req.Equal([3]string{"", "", "https://x.test/i.png"}, tile(pageTile(&systemTypes.SearchHit{}, page(&composeTypes.PageConfigIcon{
			Type: composeTypes.IconTypeLink, Src: "https://x.test/i.png",
		}))))
		req.Equal([3]string{"", "", "/attachment/page/1/original/i.png"}, tile(pageTile(&systemTypes.SearchHit{}, page(&composeTypes.PageConfigIcon{
			Type: composeTypes.IconTypeAttachment, Src: "/attachment/page/1/original/i.png",
		}))))
		req.Equal([3]string{}, tile(pageTile(&systemTypes.SearchHit{}, page(&composeTypes.PageConfigIcon{
			Type: composeTypes.IconTypeLibrary, Src: "fa fa-book",
		}))))
		req.Equal([3]string{}, tile(pageTile(&systemTypes.SearchHit{}, page(&composeTypes.PageConfigIcon{}))))
		req.Equal([3]string{}, tile(pageTile(&systemTypes.SearchHit{}, page(nil))))
	})

	t.Run("namespace", func(t *testing.T) {
		req := require.New(t)
		ns := &composeTypes.Namespace{}
		ns.Meta.Icon, ns.Meta.Color = "pi pi-box", "rose"
		req.Equal([3]string{"pi pi-box", "rose", ""}, tile(namespaceTile(&systemTypes.SearchHit{}, ns)))

		ns.Meta.Icon, ns.Meta.Logo = "", "/logo.png"
		req.Equal([3]string{}, tile(namespaceTile(&systemTypes.SearchHit{}, ns)))

		ns.Meta.LogoEnabled = true
		req.Equal([3]string{"", "", "/logo.png"}, tile(namespaceTile(&systemTypes.SearchHit{}, ns)))
	})

	t.Run("module", func(t *testing.T) {
		req := require.New(t)
		req.Equal([3]string{"pi pi-table", "amber", ""}, tile(moduleTile(&systemTypes.SearchHit{}, &composeTypes.Module{
			Meta: types.JSONText(`{"icon":"pi pi-table","color":"amber"}`),
		})))
		req.Equal([3]string{}, tile(moduleTile(&systemTypes.SearchHit{}, &composeTypes.Module{})))
	})
}

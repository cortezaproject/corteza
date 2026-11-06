package types

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplicationSetDefaultTile(t *testing.T) {
	bare := &Application{}
	bare.SetDefaultTile()
	require.Equal(t, DefaultApplicationIcon, bare.Meta.Icon)
	require.Equal(t, DefaultApplicationColor, bare.Meta.Color)

	colored := &Application{Meta: &ApplicationMeta{Color: "rose"}}
	colored.SetDefaultTile()
	require.Equal(t, DefaultApplicationIcon, colored.Meta.Icon)
	require.Equal(t, "rose", colored.Meta.Color)

	own := &Application{Meta: &ApplicationMeta{Icon: "pi pi-heart"}}
	own.SetDefaultTile()
	require.Equal(t, "pi pi-heart", own.Meta.Icon)
	require.Empty(t, own.Meta.Color)

	uploaded := &Application{Unify: &ApplicationUnify{LogoID: 9}}
	uploaded.SetDefaultTile()
	require.Empty(t, uploaded.Meta.Icon)

	linked := &Application{Unify: &ApplicationUnify{Logo: "https://example.com/logo.png"}}
	linked.SetDefaultTile()
	require.Empty(t, linked.Meta.Icon)
}

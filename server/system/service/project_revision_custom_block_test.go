package service

import (
	"testing"

	composeTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/resourceref"
	"github.com/stretchr/testify/require"
)

// A Custom block on a draft's page names the draft's copies: the application
// it shows and the modules its inline source declared. Left alone, the draft
// page runs the live version's app and reads the live version's records.
func TestRepointBlockCustom(t *testing.T) {
	c := &projectClone{ids: make(projectCloneIDs)}
	c.ids.set(resourceref.KindApplication, 10, 110)
	c.ids.set(resourceref.KindComposeModule, 20, 120)

	app := composeTypes.PageBlock{Kind: "Custom", Options: map[string]interface{}{"applicationID": "10"}}
	require.True(t, c.repointBlock(&app))
	require.Equal(t, "110", app.Options["applicationID"])

	inline := composeTypes.PageBlock{Kind: "Custom", Options: map[string]interface{}{
		"source":    "<p>x</p>",
		"modules":   []interface{}{"ticket", "outside"},
		"moduleIDs": map[string]interface{}{"ticket": "20", "outside": "99"},
	}}
	require.True(t, c.repointBlock(&inline))
	require.Equal(t, map[string]interface{}{"ticket": "120", "outside": "99"}, inline.Options["moduleIDs"])

	none := composeTypes.PageBlock{Kind: "Custom", Options: map[string]interface{}{"source": "<p>x</p>"}}
	require.False(t, c.repointBlock(&none))
}

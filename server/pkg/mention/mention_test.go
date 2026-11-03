package mention

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUserIDs(t *testing.T) {
	content := `<p>hi <span data-type="mention" class="mention" data-id="12" data-label="Ana">@Ana</span>, ` +
		`<span data-label="Bo" data-id="34" data-type="mention">@Bo</span> and again ` +
		`<span data-type="mention" data-id="12">@Ana</span></p><span data-id="56">not a mention</span>`

	require.Equal(t, []uint64{12, 34}, UserIDs(content))
	require.Empty(t, UserIDs("<p>no one</p>"))
}

func TestPlainText(t *testing.T) {
	require.Equal(t,
		"Hey @Ana, look & see second line",
		PlainText(`<p>Hey <span data-type="mention">@Ana</span>, <b>look</b> &amp; see</p><p>second<br>line</p>`),
	)
}

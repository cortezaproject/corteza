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

func TestEveryone(t *testing.T) {
	require.True(t, Everyone(`<p><span data-type="mention" data-id="0">@room</span> hi</p>`))
	require.False(t, Everyone(`<p><span data-type="mention" data-id="10">@ana</span> hi</p>`))
	require.False(t, Everyone(`<p>data-id="0" is not a mention</p>`))
	require.False(t, Everyone(`<span data-id="0">@room</span>`))
}

func TestAssistant(t *testing.T) {
	require.True(t, Assistant(`<p><span data-type="mention" data-id="human">@Human</span> hi</p>`))
	require.False(t, Assistant(`<p>@Human hi, data-id="human" typed out</p>`))
	require.False(t, Assistant(`<span data-id="human">@Human</span>`))
	require.False(t, Assistant(`<p><span data-type="mention" data-id="10">@Human</span></p>`))
	require.Empty(t, UserIDs(`<p><span data-type="mention" data-id="human">@Human</span></p>`))
}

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

// TL;DR: a person chip reads with the ID it names; a chip for everyone or
// for the assistant reads as its text.
// Example: chip 12 "@Ana" reads "@Ana (user 12)".
func TestPlainTextWithIDs(t *testing.T) {
	require.Equal(t,
		"@Human which roles do @Ana (user 12) and @Bo (user 34) have, @room? a & b",
		PlainTextWithIDs(`<p><span data-type="mention" data-id="human">@Human</span> which roles do `+
			`<span data-type="mention" class="mention" data-id="12" data-label="Ana">@Ana</span> and `+
			`<span data-type="mention" data-id="34"><span>@Bo</span></span> have, `+
			`<span data-type="mention" data-id="0">@room</span>? a &amp; b</p>`),
	)
	require.Equal(t, "no chips here", PlainTextWithIDs("<p>no chips <b>here</b></p>"))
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

// TL;DR: a chip says the name of the person it names, and a chip for nobody
// known is plain text.
// Example: a chip for 12 written "@Boss" reads "@Ana"; one for 34, who has
// no name to give, reads "@Bo <3" as text; @room and @Human stay as written.
func TestRelabel(t *testing.T) {
	names := func(id uint64) (string, bool) {
		if id == 12 {
			return `Ana "A"`, true
		}
		return "", false
	}

	require.Equal(t,
		`<p>hi <span data-type="mention" class="mention" data-id="12" data-label="Ana &#34;A&#34;">@Ana &#34;A&#34;</span>, `+
			`@Bo &lt;3 and <span data-type="mention" data-id="0">@room</span> `+
			`<span data-type="mention" data-id="human">@Human</span> <span data-id="56">x</span></p>`,
		Relabel(`<p>hi <span data-type="mention" class="mention" data-id="12" data-label="Boss">@Boss</span>, `+
			`<span data-type="mention" data-id="34">@Bo <b>&lt;3</b></span> and <span data-type="mention" data-id="0">@room</span> `+
			`<span data-type="mention" data-id="human">@Human</span> <span data-id="56">x</span></p>`, names),
	)
	require.Equal(t, []uint64{12}, UserIDs(Relabel(`<span data-type="mention" data-id="12">@x</span><span data-type="mention" data-id="34">@y</span>`, names)))
}

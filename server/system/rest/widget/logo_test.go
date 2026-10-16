package widget

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/system/service"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: a chatbot with no logo of its own shows the theme's, in the variant
// that reads on its header; an uploaded one wins, and one with the logo
// switched off shows none.
func TestPublicConfigChatbotLogo(t *testing.T) {
	t.Setenv("DOMAIN", "h.test")
	prev := service.CurrentSettings
	t.Cleanup(func() { service.CurrentSettings = prev })
	service.CurrentSettings = &types.AppSettings{}

	logo := func(cb *types.Chatbot) string {
		return publicConfigChatbot(cb)["styling"].(types.ChatbotStyling).LogoURL
	}

	require.Equal(t, "http://h.test/assets/logo-dark.svg", logo(&types.Chatbot{WidgetKey: "k"}), "the default coral header takes the logo for dark backgrounds")

	light := &types.Chatbot{WidgetKey: "k"}
	light.Styling.Colors.Header = "#ffffff"
	require.Equal(t, "http://h.test/assets/logo.png", logo(light), "a light header takes the light logo")

	navy := &types.Chatbot{WidgetKey: "k"}
	navy.Styling.Colors.Header = "#09344E"
	require.Equal(t, "http://h.test/assets/logo-dark.svg", logo(navy))

	own := &types.Chatbot{WidgetKey: "k"}
	own.Styling.LogoAttachmentID = 7
	require.Equal(t, "/api/widget/v1/asset/7?widgetKey=k", logo(own))

	hidden := &types.Chatbot{WidgetKey: "k"}
	hidden.Styling.LogoAttachmentID = 7
	hidden.Styling.LogoHidden = true
	require.Empty(t, logo(hidden))
}

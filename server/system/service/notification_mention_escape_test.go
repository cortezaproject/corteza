package service

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	yaml "gopkg.in/yaml.v3"

	"github.com/crusttech/human/server/pkg/mention"
	"github.com/crusttech/human/server/store"
	"github.com/crusttech/human/server/system/types"
)

// TL;DR: markup a user typed as text in a comment, or put in their name or a
// page title, reaches the mention email as text, never as HTML; the subject
// keeps it as typed.
func TestNotification_MentionEmailEscapesUserText(t *testing.T) {
	ctx, s, svc := mentionRenderTest(t)

	// The shipped mention templates, as the provisioned-templates test stores them.
	raw, err := os.ReadFile("../../provision/002_templates/notification.yml")
	require.NoError(t, err)
	var doc struct {
		Templates map[string]struct {
			Type     string `yaml:"type"`
			Template string `yaml:"template"`
		} `yaml:"templates"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	for handle, def := range doc.Templates {
		if _, err := store.LookupTemplateByHandle(ctx, s, handle); err == nil {
			continue
		}
		require.NoError(t, store.CreateTemplate(ctx, s, &types.Template{
			ID: nextID(), Handle: handle, Type: types.DocumentType(def.Type), Template: def.Template, CreatedAt: *now(),
		}))
	}

	// As the comment editor stores typed text: tags escaped as entities.
	excerpt := mention.PlainText(`<p><span data-type="mention" data-id="1">@Bo</span> look &lt;img src=x onerror=alert(1)&gt;</p>`)
	require.Contains(t, excerpt, "<img src=x onerror=alert(1)>", "the excerpt is plain text, entities decoded")

	subject, content, err := svc.renderMentionEmail(ctx, map[string]interface{}{
		"Headline":    `Eve <i>x</i> mentioned you on Q&A`,
		"MentionedBy": "Eve",
		"Excerpt":     excerpt,
		"URL":         "http://h.test/compose/ns/crm/pages/1?comment=3&x=1",
	}, mentionEmailTemplateID(false))
	require.NoError(t, err)

	require.Equal(t, `Eve <i>x</i> mentioned you on Q&A`, strings.TrimSpace(subject))
	require.NotContains(t, content, "<img src=x")
	require.NotContains(t, content, "<i>x</i>")
	require.Contains(t, content, "&lt;img src=x onerror=alert(1)&gt;")
	require.Contains(t, content, "Eve &lt;i&gt;x&lt;/i&gt; mentioned you on Q&amp;A")
	require.Contains(t, content, `href="http://h.test/compose/ns/crm/pages/1?comment=3&amp;x=1"`)
	require.Contains(t, content, "<header>HEAD</header>", "the shipped template rendered, not the fallback")
}

// TL;DR: a mention template picked in the settings gets the same escaped
// values as the shipped one.
func TestNotification_MentionPickedTemplateEscapesUserText(t *testing.T) {
	ctx, s, svc := mentionRenderTest(t)

	picked := &types.Template{ID: nextID(), Handle: "our_escaped_mention", Type: "text/html", Template: `ours: {{ .Excerpt }}`, CreatedAt: *now()}
	require.NoError(t, store.CreateTemplate(ctx, s, picked))
	CurrentSettings.Notification.MentionEmailTemplateID = strconv.FormatUint(picked.ID, 10)

	_, content, err := svc.renderMentionEmail(ctx, map[string]interface{}{"Headline": "Bo mentioned you", "Excerpt": "<b>hi</b>"}, mentionEmailTemplateID(false))
	require.NoError(t, err)
	require.Equal(t, "ours: &lt;b&gt;hi&lt;/b&gt;", content)
}

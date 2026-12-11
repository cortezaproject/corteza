package renderer

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/crusttech/human/server/pkg/options"
	"github.com/crusttech/human/server/system/types"
)

func renderVia(t *testing.T, tplType, dstType types.DocumentType, src string, vars map[string]interface{}, partials ...*TemplatePartial) string {
	t.Helper()
	out, err := Renderer(options.TemplateOpt{}).Render(context.Background(), &RendererPayload{
		Template:     bytes.NewBufferString(src),
		TemplateType: tplType,
		TargetType:   dstType,
		Variables:    vars,
		Partials:     partials,
	})
	if err != nil {
		t.Fatal(err)
	}
	bb, _ := io.ReadAll(out)
	return string(bb)
}

// TL;DR: a value printed into an HTML template is escaped whatever output the
// caller asks for; safeHTML prints markup on purpose; a plain-text template
// prints its values as they are.
func TestRender_HTMLTemplateEscapesValues(t *testing.T) {
	vars := map[string]interface{}{"name": `<b>x</b><script>`, "body": `<p>ok</p>`}
	src := `<p>{{ .name }}</p>{{ .body | safeHTML }}`
	want := `<p>&lt;b&gt;x&lt;/b&gt;&lt;script&gt;</p><p>ok</p>`

	for _, dst := range []types.DocumentType{types.DocumentTypePlain, types.DocumentTypeHTML} {
		if got := renderVia(t, types.DocumentTypeHTML, dst, src, vars); got != want {
			t.Fatalf("html template to %s: got %q", dst, got)
		}
	}

	if got := renderVia(t, types.DocumentTypePlain, types.DocumentTypePlain, `Hi {{ .name }} & co`, vars); got != `Hi <b>x</b><script> & co` {
		t.Fatalf("plain template: got %q", got)
	}
}

// TL;DR: a plain-text template renders beside HTML partials that print markup
// with safeHTML, and an HTML template's partials escape what they print.
func TestRender_PartialsAcrossTypes(t *testing.T) {
	vars := map[string]interface{}{"name": `<i>Ana</i>`}
	layout := &TemplatePartial{
		Handle:       "layout",
		TemplateType: types.DocumentTypeHTML,
		Template:     bytes.NewBufferString(`{{define "layout"}}<div>{{ .name }}</div>{{ "<hr>" | safeHTML }}{{end}}`),
	}

	if got := renderVia(t, types.DocumentTypePlain, types.DocumentTypePlain, `Hello {{ .name }}`, vars, layout); got != `Hello <i>Ana</i>` {
		t.Fatalf("plain template: got %q", got)
	}

	layout.Template = bytes.NewBufferString(`{{define "layout"}}<div>{{ .name }}</div>{{ "<hr>" | safeHTML }}{{end}}`)
	if got := renderVia(t, types.DocumentTypeHTML, types.DocumentTypePlain, `{{template "layout" .}}`, vars, layout); got != `<div>&lt;i&gt;Ana&lt;/i&gt;</div><hr>` {
		t.Fatalf("html template: got %q", got)
	}
}

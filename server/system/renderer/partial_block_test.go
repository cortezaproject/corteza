package renderer

import (
	"bytes"
	"context"
	"io"
	"testing"
)

// TL;DR: a template that defines the content of a partial's {{block}} gets
// its own content rendered; rendered alone, the partial shows its default.
func TestPartialBlockFilledByTemplate(t *testing.T) {
	render := func(d interface {
		Render(context.Context, *driverPayload) (io.ReadSeeker, error)
	}, src string) string {
		out, err := d.Render(context.Background(), &driverPayload{
			Template:  bytes.NewBufferString(src),
			Variables: map[string]interface{}{"name": "Ana"},
			Partials: map[string]io.Reader{
				"layout": bytes.NewBufferString(`{{define "layout"}}<card>{{block "content" .}}default{{end}}</card>{{end}}`),
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		bb, _ := io.ReadAll(out)
		return string(bb)
	}

	for name, d := range map[string]interface {
		Render(context.Context, *driverPayload) (io.ReadSeeker, error)
	}{"html": &genericHTMLDriver{}, "text": &genericTextDriver{}} {
		if got := render(d, `{{define "content"}}hi {{.name}}{{end}}{{template "layout" .}}`); got != "<card>hi Ana</card>" {
			t.Fatalf("%s: got %q", name, got)
		}
		if got := render(d, `{{template "layout" .}}`); got != "<card>default</card>" {
			t.Fatalf("%s alone: got %q", name, got)
		}
	}
}

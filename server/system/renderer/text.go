package renderer

import (
	"fmt"
	"io"
	"io/ioutil"
	"text/template"

	"github.com/Masterminds/sprig"
)

func preprocPlainTemplate(tpl io.Reader, pp map[string]io.Reader) (*template.Template, error) {
	bb, err := ioutil.ReadAll(tpl)
	if err != nil {
		return nil, err
	}

	gtpl := template.New("text/plain_render").
		Funcs(sprig.TxtFuncMap()).
		Funcs(template.FuncMap{
			"env": envGetter(),
			// nothing is escaped in plain text; defined so a template or an
			// HTML partial that marks markup with it parses here too
			"safeHTML": func(v any) string {
				if v == nil {
					return ""
				}

				return fmt.Sprintf("%v", v)
			},
		})

	// Partials first, so a template the rendered one defines (say, the
	// content of a partial's {{block}}) replaces the partial's default
	for _, p := range pp {
		pb, err := ioutil.ReadAll(p)
		if err != nil {
			return nil, err
		}

		if _, err = gtpl.Parse(string(pb)); err != nil {
			return nil, err
		}
	}

	return gtpl.Parse(string(bb))
}

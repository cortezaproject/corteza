package errors

import (
	"encoding/json"

	"github.com/crusttech/human/server/pkg/locale"
)

func (e Error) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Message string   `json:"message"`
		Meta    meta     `json:"meta,omitempty"`
		Stack   []*frame `json:"stack,omitempty"`
		Wrap    error    `json:"wrap,omitempty"`
	}{
		Message: e.Error(),
		Meta:    e.meta,
		Stack:   e.stack,
		Wrap:    e.wrap,
	})
}

// propsFormatter is the action props a generated error carries; it fills the
// `{{name}}` placeholders of a text from the values the error was raised with.
type propsFormatter interface {
	Format(in string, err error) string
}

func (e Error) Translate(tr func(string, string, ...string) string) error {
	if msg := tr(e.meta.AsString(locale.ErrorMetaNamespace{}), e.meta.AsString(locale.ErrorMetaKey{}), e.meta.pairs()...); len(msg) > 0 {
		for _, v := range e.meta {
			if p, ok := v.(propsFormatter); ok {
				msg = p.Format(msg, e.wrap)
			}
		}
		e.message = msg
	}

	return &e
}

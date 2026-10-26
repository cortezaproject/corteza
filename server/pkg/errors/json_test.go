package errors

import (
	"strings"
	"testing"

	"github.com/crusttech/human/server/pkg/locale"
)

type (
	testPropsKey struct{}
	testProps    struct{ field string }
)

func (p *testProps) Format(in string, err error) string {
	return strings.NewReplacer("{{field}}", p.field).Replace(in)
}

func TestTranslateFillsPlaceholdersFromProps(t *testing.T) {
	e := New(KindInternal, "no such field Price",
		Meta(testPropsKey{}, &testProps{field: "Price"}),
		Meta(locale.ErrorMetaNamespace{}, "compose"),
		Meta(locale.ErrorMetaKey{}, "record.errors.fieldNotFound"),
	)

	got := e.Translate(func(ns, key string, rr ...string) string {
		return "The field {{field}} does not exist."
	})

	if got.Error() != "The field Price does not exist." {
		t.Errorf("got %q", got.Error())
	}
}

package agentic

import (
	"strings"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/ql"
)

func TestFieldsParamDocNamesReservedFieldNames(t *testing.T) {
	names := append(append(cmpTypes.ModuleReservedFieldNames, cmpTypes.ModuleReservedFieldNamesAnyCase...), ql.Keywords...)
	for _, name := range names {
		if !strings.Contains(fieldsParamDoc, name) {
			t.Errorf("fields documentation does not name reserved field %q", name)
		}
	}
}

package envoy

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	systemTypes "github.com/crusttech/human/server/system/types"
)

func TestKindLabelNamesATAQAsPeopleKnowIt(t *testing.T) {
	for rt, want := range map[string]string{
		types.NgAutomationResourceType:               "taq",
		types.WorkflowResourceType:                   "workflow",
		systemTypes.ConfiguredConnectionResourceType: "configured-connection",
		"corteza::compose:module":                    "module",
	} {
		if got := kindLabel(rt); got != want {
			t.Errorf("kindLabel(%q) = %q, want %q", rt, got, want)
		}
	}
}

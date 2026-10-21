package service

import (
	"testing"

	"github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/pkg/cli"
	"github.com/crusttech/human/server/pkg/id"
	"github.com/stretchr/testify/require"
)

// A step that cannot be built reports its own issue, and the paths into and
// out of it report nothing more.
func TestConvert_DroppedStepPathsAddNoIssue(t *testing.T) {
	ctx := cli.Context()
	id.Init(ctx)

	a := &types.NgAutomation{
		ID:    1,
		RunAs: 1,
		Triggers: types.NgAutomationTriggerSet{
			{ID: 11, Handle: "go", Enabled: true, ResourceType: "compose:record", EventType: "onManual"},
		},
		Steps: types.NgAutomationStepSet{
			{ID: 21, Handle: "lookup", Kind: "function", Ref: "noSuchFn"},
			{ID: 22, Handle: "after", Kind: "error", Ref: "error"},
			{ID: 23, Handle: "end", Kind: "termination"},
		},
		Paths: types.NgAutomationPathSet{
			{ParentID: 11, ChildID: 21},
			{ParentID: 21, ChildID: 22},
			{ParentID: 22, ChildID: 23},
		},
	}

	_, issues := ConvertNgAutomation(ctx, nil, a)

	var codes []string
	for _, is := range issues {
		codes = append(codes, is.Code)
	}
	require.Equal(t, []string{types.IssueCodeFunctionUnknown}, codes)
}

package rest

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/system/rest/request"
)

type (
	labelSetStub   types.LabelSet
	labelSearchYes struct{}
)

func (s labelSetStub) List(context.Context, types.LabelFilter) (types.LabelSet, types.LabelFilter, error) {
	return types.LabelSet(s), types.LabelFilter{}, nil
}
func (labelSetStub) Delete(context.Context, string, string) error { return nil }
func (labelSearchYes) CanSearchLabels(context.Context) bool       { return true }

func TestLabelListCountsPerKind(t *testing.T) {
	ctrl := Label{
		label: labelSetStub{
			{Kind: "agent", ResourceID: 1, Name: "gdpr"},
			{Kind: "agent", ResourceID: 2, Name: "gdpr"},
			{Kind: "workflow", ResourceID: 3, Name: "gdpr"},
			{Kind: "agent", ResourceID: 1, Name: "tier"},
		},
		ac: labelSearchYes{},
	}

	out, err := ctrl.List(context.Background(), &request.LabelList{})
	require.NoError(t, err)

	set := out.(*LabelSetPayload).Set
	require.Len(t, set, 2)
	require.Equal(t, 3, set[0].ResourceCount)
	require.Equal(t, map[string]int{"agent": 2, "workflow": 1}, set[0].Kinds)
	require.Equal(t, map[string]int{"agent": 1}, set[1].Kinds)
}

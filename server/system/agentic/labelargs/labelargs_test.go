package labelargs

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/crusttech/human/server/pkg/label"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/mcpkit/toolkit"
	sysTypes "github.com/crusttech/human/server/system/types"
)

// fakeCatalogue holds global labels and one project's own.
type fakeCatalogue struct {
	asked []sysTypes.LabelDefinitionFilter
}

func (c *fakeCatalogue) Search(_ context.Context, f sysTypes.LabelDefinitionFilter) (sysTypes.LabelDefinitionSet, sysTypes.LabelDefinitionFilter, error) {
	c.asked = append(c.asked, f)
	set := sysTypes.LabelDefinitionSet{{Key: "gdpr"}, {Key: "high-priority"}}
	if f.ProjectID == 7 && f.IncludeGlobal {
		set = append(set, &sysTypes.LabelDefinition{Key: "onboarding", ProjectID: 7})
	}
	return set, f, nil
}

func useCatalogue(t *testing.T) *fakeCatalogue {
	c := &fakeCatalogue{}
	prev := catalogue
	catalogue = func() Catalogue { return c }
	t.Cleanup(func() { catalogue = prev })
	return c
}

// res is a labelled resource; a stored one (ID > 0) has its labels in the
// fake store, not on itself.
type res struct {
	id     uint64
	labels map[string]labelTypes.LabelValue
}

func (r *res) GetLabels() map[string]labelTypes.LabelValue { return r.labels }
func (r *res) SetLabel(k string, v labelTypes.LabelValue) {
	if r.labels == nil {
		r.labels = map[string]labelTypes.LabelValue{}
	}
	r.labels[k] = v
}
func (r *res) LabelResourceKind() string { return "test" }
func (r *res) LabelResourceID() uint64   { return r.id }

// useStore holds current as resource 1's stored labels.
func useStore(t *testing.T) {
	prev := stored
	stored = func(_ context.Context, r label.LabeledResource) (map[string]labelTypes.LabelValue, error) {
		if r.LabelResourceID() == 1 {
			return current, nil
		}
		return nil, nil
	}
	t.Cleanup(func() { stored = prev })
}

var current = map[string]labelTypes.LabelValue{
	"gdpr":                  {},
	"human/connection-id":   {Val: "42"},
	"installedByProject":    {Val: "1"},
	"retired-catalogue-key": {},
}

func TestApplyReplacesCatalogueKeysAndKeepsBookkeeping(t *testing.T) {
	useCatalogue(t)
	useStore(t)

	// Loaded without its labels, as some lookups return a resource.
	out, err := Apply(context.Background(), map[string]any{"labels": `["high-priority"]`}, 0, &res{id: 1})
	require.NoError(t, err)
	require.Equal(t, map[string]labelTypes.LabelValue{
		"high-priority":       {},
		"human/connection-id": {Val: "42"},
		"installedByProject":  {Val: "1"},
	}, out)
}

func TestApplyLeavesLabelsAloneWhenNoneAreNamed(t *testing.T) {
	c := useCatalogue(t)

	out, err := Apply(context.Background(), map[string]any{}, 0, &res{id: 2, labels: current})
	require.NoError(t, err)
	require.Equal(t, current, out)
	require.Empty(t, c.asked, "nothing named, nothing looked up")
}

func TestApplyWithAnEmptyListClearsTheCatalogueKeys(t *testing.T) {
	useCatalogue(t)
	useStore(t)

	out, err := Apply(context.Background(), map[string]any{"labels": []any{}}, 0, &res{id: 1})
	require.NoError(t, err)
	require.Equal(t, map[string]labelTypes.LabelValue{
		"human/connection-id": {Val: "42"},
		"installedByProject":  {Val: "1"},
	}, out)
}

func TestApplyRefusesAKeyOutsideTheCatalogue(t *testing.T) {
	useCatalogue(t)

	_, err := Apply(context.Background(), map[string]any{"labels": `["gdpr","vip"]`}, 0, &res{})
	require.Error(t, err)
	require.Contains(t, err.Error(), `"vip" is not in the label catalogue`)
	require.Contains(t, err.Error(), "gdpr, high-priority")

	var coded interface{ ToolErrorNext() string }
	require.ErrorAs(t, err, &coded)
	require.Contains(t, coded.ToolErrorNext(), "system_label_create")
}

func TestApplyOffersAProjectItsOwnLabels(t *testing.T) {
	c := useCatalogue(t)

	out, err := Apply(context.Background(), map[string]any{"labels": `["onboarding","gdpr"]`}, 7, &res{})
	require.NoError(t, err)
	require.Equal(t, map[string]labelTypes.LabelValue{"onboarding": {}, "gdpr": {}}, out)
	require.True(t, c.asked[0].IncludeGlobal)

	_, err = Apply(context.Background(), map[string]any{"labels": `["onboarding"]`}, 0, &res{})
	require.Error(t, err, "outside the project its labels are not offered")
	_, err = Apply(context.Background(), map[string]any{"labels": `["onboarding"]`}, 8, &res{})
	require.Error(t, err, "another project's labels are not offered")
}

func TestApplyRefusesABookkeepingKeyAndAMalformedList(t *testing.T) {
	useCatalogue(t)

	_, err := Apply(context.Background(), map[string]any{"labels": `["human/connection-id"]`}, 0, &res{})
	require.ErrorContains(t, err, "bookkeeping")

	_, err = Apply(context.Background(), map[string]any{"labels": `"gdpr"`}, 0, &res{})
	require.ErrorContains(t, err, "JSON array of label keys")

	var coded interface{ ToolErrorCode() string }
	require.ErrorAs(t, err, &coded)
	require.Equal(t, toolkit.CodeInvalidArgument, coded.ToolErrorCode())
}

func TestFilterAndKeys(t *testing.T) {
	f, err := Filter(map[string]any{"labels": `["gdpr","gdpr"]`})
	require.NoError(t, err)
	require.Equal(t, map[string]labelTypes.LabelValue{"gdpr": {}}, f)

	f, err = Filter(map[string]any{"labels": `[]`})
	require.NoError(t, err)
	require.Nil(t, f, "an empty list filters nothing")

	require.Equal(t, []string{"gdpr", "retired-catalogue-key"}, Keys(current))
	require.Nil(t, Keys(map[string]labelTypes.LabelValue{"human/x": {}}))
}

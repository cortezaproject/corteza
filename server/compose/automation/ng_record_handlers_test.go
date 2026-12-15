package automation

import (
	"context"
	"testing"

	atypes "github.com/crusttech/human/server/automation/types"
	"github.com/crusttech/human/server/compose/types"
	"github.com/crusttech/human/server/pkg/expr"
	"github.com/stretchr/testify/require"
)

type recordTypes map[string]expr.Type

func (t recordTypes) Type(ref string) expr.Type { return t[ref] }

// savedRecords keeps the record a handler hands to the store
type savedRecords struct {
	recordService
	saved *types.Record
}

func (s *savedRecords) Create(_ context.Context, r *types.Record) (*types.Record, *types.RecordValueErrorSet, error) {
	s.saved = r
	return r, nil, nil
}

func (s *savedRecords) Update(_ context.Context, r *types.Record) (*types.Record, *types.RecordValueErrorSet, error) {
	s.saved = r
	return r, nil, nil
}

func recordHandler() (ngRecordsHandler, *savedRecords) {
	s := &savedRecords{}
	return ngRecordsHandler{tReg: recordTypes{"KV": &expr.KV{}, "KVV": &expr.KVV{}}, rec: s}, s
}

func valuesOf(set types.RecordValueSet) map[string][]string {
	out := map[string][]string{}
	for _, v := range set {
		for uint(len(out[v.Name])) <= v.Place {
			out[v.Name] = append(out[v.Name], "")
		}
		out[v.Name][v.Place] = v.Value
	}
	return out
}

func tagged(tags ...string) *types.Record {
	r := &types.Record{ID: 7, Values: types.RecordValueSet{{Name: "title", Value: "old"}}}
	for i, t := range tags {
		r.Values = append(r.Values, &types.RecordValue{Name: "tags", Value: t, Place: uint(i)})
	}
	return r
}

// TL;DR: A record step's arguments are read by name, in any order, and every
// value for one field is kept.
// Example: a TAQ that lists its values before the record still updates it.
func TestNgRecordsArgs_ReadByName(t *testing.T) {
	h, _ := recordHandler()
	kv := expr.Must(expr.NewKV(map[string]string{"title": "new"}))

	in, err := h.mergeRecordArgs(atypes.ExprSet{
		{ArgumentName: "values"},
		{ArgumentName: "namespace"},
		{ArgumentName: "values", Target: "tags"},
		{ArgumentName: "module"},
		{ArgumentName: "values", Target: "tags"},
		{ArgumentName: "record"},
	}, []expr.TypedValue{
		kv,
		expr.Must(expr.NewID(1)),
		expr.Must(expr.NewString("x")),
		expr.Must(expr.NewID(2)),
		expr.Must(expr.NewString("y")),
		expr.Must(expr.NewID(7)),
	})
	require.NoError(t, err)

	for name, want := range map[string]uint64{"namespace": 1, "module": 2, "record": 7} {
		got, err := expr.CastToID(expr.Must(expr.Select(in, name)).Get())
		require.NoError(t, err, name)
		require.Equal(t, want, got, name)
	}
	require.Equal(t,
		map[string][]string{"title": {"new"}, "tags": {"x", "y"}},
		expr.Must(expr.Select(in, "values")).Get())
}

// TL;DR: A step with no values arguments hands no values.
func TestNgRecordsArgs_NoValues(t *testing.T) {
	h, _ := recordHandler()
	in, err := h.mergeRecordArgs(atypes.ExprSet{{ArgumentName: "record"}}, []expr.TypedValue{expr.Must(expr.NewID(7))})
	require.NoError(t, err)
	require.False(t, in.Has("values"))
}

// TL;DR: The values an Update gives a field become all of its values.
// Example: tags a, b, c updated to x, y read x, y, not x, y, c.
func TestNgRecordsUpdate_ReplacesAFieldsValues(t *testing.T) {
	h, s := recordHandler()

	_, err := h.update(context.Background(), &ngRecordsUpdateArgs{
		hasRecord: true, recordRes: tagged("a", "b", "c"),
		hasValues: true, ValuesKVV: map[string][]string{"tags": {"x", "y"}},
	})
	require.NoError(t, err)
	require.Equal(t, map[string][]string{"title": {"old"}, "tags": {"x", "y"}}, valuesOf(s.saved.Values))
}

// TL;DR: A Clone keeps the values it sets, for fields the source has and
// fields it lacks, and leaves the source as it was.
// Example: cloning an item with a new title gives the copy that title.
func TestNgRecordsClone_KeepsTheValuesItSets(t *testing.T) {
	h, s := recordHandler()
	src := tagged("a", "b")

	_, err := h.clone(context.Background(), &ngRecordsCloneArgs{
		hasRecord: true, recordRes: src,
		hasValues: true, ValuesKVV: map[string][]string{"title": {"copy"}, "note": {"cloned"}, "tags": {"z"}},
	})
	require.NoError(t, err)
	require.Zero(t, s.saved.ID)
	require.Equal(t,
		map[string][]string{"title": {"copy"}, "note": {"cloned"}, "tags": {"z"}},
		valuesOf(s.saved.Values))
	require.Equal(t, map[string][]string{"title": {"old"}, "tags": {"a", "b"}}, valuesOf(src.Values))
}

// valuesInput is the input a record step's form shows for its values argument
func valuesInput(fn atypes.ConstructFunction) atypes.SectionElementInput {
	for _, seg := range fn.Segments {
		for _, sec := range seg.Sections {
			for _, el := range sec.Elements {
				if el.Input.Argument == "values" {
					return el.Input
				}
			}
		}
	}
	return atypes.SectionElementInput{}
}

func TestNgRecords_ValuesListFieldsOnCreateOnly(t *testing.T) {
	h, _ := recordHandler()
	req := require.New(t)

	req.True(valuesInput(h.Create()).Context.ListFields)
	req.Equal("FieldValueMap", valuesInput(h.Update()).Type)
	req.False(valuesInput(h.Update()).Context.ListFields)
	req.Equal("FieldValueMap", valuesInput(h.Clone()).Type)
	req.False(valuesInput(h.Clone()).Context.ListFields)
}

package toolkit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type res struct {
	ID    string `json:"id"`
	Inner *res   `json:"inner,omitempty"`
}

func (r res) RbacResource() string { return "thing/" + r.ID }

type summary struct {
	src  Resource
	Name string `json:"name"`
}

func (s summary) ItemSource() Resource { return s.src }

type base struct {
	List []res `json:"list"`
}

type page struct {
	base
	Items  []summary       `json:"items"`
	ByKey  map[string]*res `json:"byKey"`
	Hidden *res            `json:"-"`
	Plain  res             `json:"plain"`
	Field  res
	Raw    []byte `json:"raw"`
	Nil    *res   `json:"nil"`
}

func paths(ii []Item) map[string]string {
	out := map[string]string{}
	for _, it := range ii {
		key := ""
		for _, p := range it.Path {
			switch v := p.(type) {
			case string:
				key += "." + v
			case int:
				key += "[" + string(rune('0'+v)) + "]"
			}
		}
		out[key] = it.Value.RbacResource()
	}
	return out
}

// Items follows the paths encoding/json writes, stops at the outermost
// resource, and takes a summary's source in its place.
func TestItemsFindsOutermostResourcesAtTheirJSONPaths(t *testing.T) {
	v := map[string]any{
		"page": page{
			base:   base{List: []res{{ID: "a", Inner: &res{ID: "nested"}}}},
			Items:  []summary{{src: res{ID: "s"}, Name: "x"}, {Name: "no source"}},
			ByKey:  map[string]*res{"k": {ID: "m"}},
			Hidden: &res{ID: "hidden"},
			Plain:  res{ID: "p"},
			Field:  res{ID: "f"},
		},
	}

	assert.Equal(t, map[string]string{
		".page.list[0]":  "thing/a",
		".page.items[0]": "thing/s",
		".page.byKey.k":  "thing/m",
		".page.plain":    "thing/p",
		".page.Field":    "thing/f",
	}, paths(Items(v)))
}

func TestItemsOfATopLevelResourceIsTheRoot(t *testing.T) {
	ii := Items(&res{ID: "r"})
	require.Len(t, ii, 1)
	assert.Empty(t, ii[0].Path)
}

// JSONResult records the items for the registry, and the With variants
// record them from v, not from the map they rebuild it into.
func TestJSONResultRecordsItems(t *testing.T) {
	r, err := JSONResult(map[string]any{"items": []res{{ID: "1"}, {ID: "2"}}})
	require.NoError(t, err)
	assert.Len(t, ItemsOf(r), 2)

	r, err = JSONResultWith(res{ID: "1"}, map[string]string{"url": "u"})
	require.NoError(t, err)
	require.Len(t, ItemsOf(r), 1)
	assert.Empty(t, ItemsOf(r)[0].Path)

	DropItems(r)
	assert.Nil(t, r.Meta, "an emptied _meta is removed")

	r, err = JSONResult(map[string]any{"n": 1})
	require.NoError(t, err)
	assert.Nil(t, r.Meta, "a result without items carries no _meta")
}

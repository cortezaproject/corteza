package toolkit

import (
	"encoding"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

// MetaItems is the result _meta key carrying the items a result holds that
// name an access-controlled resource. mcpkit reads it and removes it before
// the result leaves the registry; it never reaches a caller.
const MetaItems = "human.dev/items"

// Resource is a value naming the access-controlled resource it describes.
type Resource interface {
	RbacResource() string
}

// Sourced is a value standing for a Resource it was made from — a summary of
// it, say. The item found is the source, nil meaning there is none.
type Sourced interface {
	ItemSource() Resource
}

// Item is one Resource found in a result: the value and where its JSON object
// sits, as object keys (string) and array indexes (int) from the top.
type Item struct {
	Path  []any
	Value Resource
}

var (
	resourceType   = reflect.TypeOf((*Resource)(nil)).Elem()
	sourcedType    = reflect.TypeOf((*Sourced)(nil)).Elem()
	marshalerType  = reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	textMarshaler  = reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem()
	rawMessageType = reflect.TypeOf(json.RawMessage(nil))
)

// Items finds the outermost Resources in v, following the paths
// encoding/json writes them at. A Resource's own fields are not searched: a
// module's fields belong to the module, they are not items of the result.
func Items(v any) []Item {
	var out []Item
	walkItems(reflect.ValueOf(v), nil, &out, 0)
	return out
}

// ItemsOf returns the items a result carries, as JSONResult recorded them.
func ItemsOf(res *mcp.CallToolResult) []Item {
	if res == nil || res.Meta == nil {
		return nil
	}
	ii, _ := res.Meta.AdditionalFields[MetaItems].([]Item)
	return ii
}

// DropItems removes the recorded items from a result's _meta, and the _meta
// itself when nothing else is in it.
func DropItems(res *mcp.CallToolResult) {
	if res == nil || res.Meta == nil {
		return
	}
	delete(res.Meta.AdditionalFields, MetaItems)
	if len(res.Meta.AdditionalFields) == 0 && res.Meta.ProgressToken == nil {
		res.Meta = nil
	}
}

// AsItem records a whole result as the one item src stands for: a result
// marshalled from a map, which cannot name what it was made from.
func AsItem(res *mcp.CallToolResult, src Resource) *mcp.CallToolResult {
	if src == nil {
		return res
	}
	return withItems(res, []Item{{Path: nil, Value: src}})
}

func withItems(res *mcp.CallToolResult, ii []Item) *mcp.CallToolResult {
	if res == nil || len(ii) == 0 {
		return res
	}
	if res.Meta == nil {
		res.Meta = &mcp.Meta{}
	}
	if res.Meta.AdditionalFields == nil {
		res.Meta.AdditionalFields = map[string]any{}
	}
	res.Meta.AdditionalFields[MetaItems] = ii
	return res
}

// maxItemDepth bounds the walk; results are trees, but a cycle through a
// pointer would otherwise never end.
const maxItemDepth = 32

func walkItems(v reflect.Value, path []any, out *[]Item, depth int) {
	if depth > maxItemDepth || !v.IsValid() {
		return
	}

	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		if v.Kind() == reflect.Pointer && isItem(v.Type()) {
			break
		}
		v = v.Elem()
	}

	if isItem(v.Type()) {
		if r := itemOf(v); r != nil {
			*out = append(*out, Item{Path: append([]any(nil), path...), Value: r})
		}
		return
	}

	if v.Type() == rawMessageType || v.Type().Implements(marshalerType) ||
		reflect.PointerTo(v.Type()).Implements(marshalerType) {
		return
	}

	switch v.Kind() {
	case reflect.Struct:
		walkFields(v, path, out, depth)

	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 {
			return
		}
		for i := 0; i < v.Len(); i++ {
			walkItems(v.Index(i), append(path, i), out, depth+1)
		}

	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			k, ok := mapKey(iter.Key())
			if !ok {
				continue
			}
			walkItems(iter.Value(), append(path, k), out, depth+1)
		}
	}
}

func isItem(t reflect.Type) bool {
	return t.Implements(sourcedType) || t.Implements(resourceType)
}

// itemOf is the Resource a value is an item for: its source when it names
// one, else itself.
func itemOf(v reflect.Value) Resource {
	var r Resource
	if s, ok := v.Interface().(Sourced); ok {
		r = s.ItemSource()
	} else {
		r, _ = v.Interface().(Resource)
	}
	if r == nil {
		return nil
	}
	if rv := reflect.ValueOf(r); rv.Kind() == reflect.Pointer && rv.IsNil() {
		return nil
	}
	return r
}

// walkFields follows a struct's fields as encoding/json names them; an
// untagged embedded struct's fields sit in the same object.
func walkFields(v reflect.Value, path []any, out *[]Item, depth int) {
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if strings.Contains(","+opts+",", ",string,") {
			continue
		}

		fv := v.Field(i)
		if f.Anonymous && name == "" {
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct {
				for fv.Kind() == reflect.Pointer {
					if fv.IsNil() {
						break
					}
					fv = fv.Elem()
				}
				if fv.Kind() == reflect.Struct {
					walkFields(fv, path, out, depth+1)
				}
				continue
			}
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		walkItems(fv, append(path, name), out, depth+1)
	}
}

func mapKey(k reflect.Value) (string, bool) {
	if k.Kind() == reflect.String {
		return k.String(), true
	}
	if k.Type().Implements(textMarshaler) {
		b, err := k.Interface().(encoding.TextMarshaler).MarshalText()
		return string(b), err == nil
	}
	switch k.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(k.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(k.Uint(), 10), true
	}
	return "", false
}

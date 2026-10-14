package drivers

import (
	"database/sql"
	"encoding/json"

	"github.com/crusttech/human/server/pkg/dal"
	"github.com/crusttech/human/server/pkg/errors"
	"github.com/spf13/cast"
	"github.com/valyala/fastjson"
)

type (
	Column interface {
		Name() string
		Attribute() *dal.Attribute
		IsPrimaryKey() bool
		Encode(dal.ValueGetter) (any, error)
		Decode(any, dal.ValueSetter) error
		Type() Type
	}

	SingleValueColumn struct {
		typ  Type
		name string
		attr *dal.Attribute
	}

	SimpleJsonDocColumn struct {
		name       string
		attributes []*dal.Attribute
	}
)

func NewSingleValueColumn(d Dialect, a *dal.Attribute) *SingleValueColumn {
	return &SingleValueColumn{
		typ:  d.TypeWrap(a.Type),
		attr: a,
		name: a.StoreIdent(),
	}
}

func (c *SingleValueColumn) Name() string {
	return c.name
}

func (c *SingleValueColumn) IsPrimaryKey() bool {
	return c.attr.PrimaryKey
}

func (c *SingleValueColumn) Attribute() *dal.Attribute {
	return c.attr
}

func (c *SingleValueColumn) Type() Type {
	return c.typ
}

func (c *SingleValueColumn) Encode(r dal.ValueGetter) (any, error) {
	val, err := r.GetValue(c.attr.Ident, 0)
	if err != nil {
		return nil, err
	}

	return c.typ.Encode(val)
}

func (c *SingleValueColumn) Decode(raw any, r dal.ValueSetter) error {
	value, valid, err := c.typ.Decode(raw)
	if err != nil {
		return err
	}

	// now, encode the value according to JSON format constraints
	switch c.attr.Type.(type) {
	case *dal.TypeBoolean:
		// for backward compatibility reasons
		// we need to cast true bool values to "1"
		// and use "" for other (false) values
		if cast.ToBool(value) {
			value = "1"
		} else {
			value = ""
		}
	}

	ident := c.attr.Ident
	if !valid {
		return r.SetValue(ident, 0, nil)
	}

	return r.SetValue(ident, 0, value)
}

func (c *SimpleJsonDocColumn) Name() string {
	return c.name
}

func (c *SimpleJsonDocColumn) IsPrimaryKey() bool {
	return false
}

func (c *SimpleJsonDocColumn) Attribute() *dal.Attribute {
	return c.attributes[0]
}

func (c *SimpleJsonDocColumn) Type() Type {
	return &TypeJSON{}
}

// Encode returns the attributes' values as a JSON object of arrays; the
// dialect serialises the request body, so the object is returned unencoded.
func (c *SimpleJsonDocColumn) Encode(r dal.ValueGetter) (_ any, err error) {
	var (
		aux   = make(map[string][]any)
		value any
		place uint

		// nil means each attribute holds exactly one value
		count      = r.CountValues()
		size  uint = 1
	)

	for _, attr := range c.attributes {
		if count != nil {
			size = count[attr.Ident]
		}

		aux[attr.Ident] = make([]any, size)

		for place = 0; place < size; place++ {
			value, err = r.GetValue(attr.Ident, place)
			if err != nil {
				return nil, err
			}

			switch attr.Type.(type) {
			case *dal.TypeBoolean:
				aux[attr.Ident][place] = cast.ToBool(value)
			default:
				aux[attr.Ident][place] = value
			}

			if !attr.MultiValue {
				break
			}
		}
	}

	return aux, nil
}

// Decode reads a JSON object of arrays, given as raw JSON or as the value
// already decoded from the response body, into the attributes' values.
func (c *SimpleJsonDocColumn) Decode(raw any, r dal.ValueSetter) (err error) {
	var buf []byte
	switch v := raw.(type) {
	case nil:
		return
	case *sql.RawBytes:
		buf = *v
	case []byte:
		buf = v
	case string:
		buf = []byte(v)
	default:
		if buf, err = json.Marshal(v); err != nil {
			return
		}
	}

	if len(buf) == 0 {
		return
	}

	var (
		root, auxvv *fastjson.Value
		vv          []*fastjson.Value
		val         string
		obj         *fastjson.Object
	)

	if root, err = fastjson.ParseBytes(buf); err != nil {
		return
	}

	if root.Type() == fastjson.TypeNull {
		return
	}

	if root.Type() != fastjson.TypeObject {
		return errors.InvalidData("expecting valid JSON object for record-values")
	}

	if obj, err = root.Object(); err != nil {
		return
	}

	for _, attr := range c.attributes {
		auxvv = obj.Get(attr.Ident)
		if auxvv == nil || auxvv.Type() == fastjson.TypeNull {
			continue
		}

		if auxvv.Type() != fastjson.TypeArray {
			return errors.InvalidData("expecting valid JSON array for record-values at key %s, got %s", attr.Ident, auxvv.Type())
		}

		if vv, err = auxvv.Array(); err != nil {
			return
		}

		for pos, item := range vv {
			switch item.Type() {
			case fastjson.TypeString:
				val = string(item.GetStringBytes())
			default:
				val = item.String()
			}

			if _, is := attr.Type.(*dal.TypeBoolean); is {
				// booleans are stored as "1" and ""
				if cast.ToBool(val) {
					val = "1"
				} else {
					val = ""
				}
			}

			if err = r.SetValue(attr.Ident, uint(pos), val); err != nil {
				return
			}

			if !attr.MultiValue {
				break
			}
		}
	}

	return
}

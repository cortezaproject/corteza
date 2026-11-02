package actionlog

import (
	"reflect"
	"strconv"
)

// Subject is how an action's text names what it acted on, from the fields
// its yaml lists for it: the first non-empty string; else, when it has string
// fields, the noun and its first non-zero integer ("namespace 5207…"); else
// that integer alone, for what is only ever named by ID (a record); else the
// noun. Structs, maps, slices, pointers and bools never name anything.
func Subject(noun string, fields ...any) string {
	var (
		hasString bool
		id        string
	)

	for _, f := range fields {
		v := reflect.ValueOf(f)
		if !v.IsValid() {
			continue
		}

		switch v.Kind() {
		case reflect.String:
			if s := v.String(); s != "" {
				return s
			}
			hasString = true
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if id == "" && v.Int() != 0 {
				id = strconv.FormatInt(v.Int(), 10)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if id == "" && v.Uint() != 0 {
				id = strconv.FormatUint(v.Uint(), 10)
			}
		}
	}

	switch {
	case id == "":
		return noun
	case hasString:
		return noun + " " + id
	default:
		return id
	}
}

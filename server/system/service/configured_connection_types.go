package service

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/crusttech/human/server/pkg/expr"
	"github.com/crusttech/human/server/pkg/logger"
	"github.com/crusttech/human/server/system/types"
	"go.uber.org/zap"
)

// declaredValue is v as the scalar type a connector declares for an output
// or a trigger field: Integer, Float, Boolean, String or DateTime. ok is
// false when v does not fit that type; v then comes back as it was. nil, ""
// and every other declared type come back as they are.
func declaredValue(typ string, v any) (out any, ok bool) {
	raw := v
	if tv, is := v.(expr.TypedValue); is {
		if tv.Type() == typ {
			return v, true
		}
		raw = tv.Get()
	}
	if raw == nil {
		return v, true
	}
	if s, is := raw.(string); is && s == "" {
		return v, true
	}

	switch typ {
	case "Integer":
		if i, fits := toInteger(raw); fits {
			return i, true
		}
	case "Float":
		if f, fits := toFloat(raw); fits {
			return f, true
		}
	case "Boolean":
		switch b := raw.(type) {
		case bool:
			return b, true
		case string:
			if p, err := strconv.ParseBool(strings.TrimSpace(b)); err == nil {
				return p, true
			}
		}
	case "String":
		switch s := raw.(type) {
		case string:
			return s, true
		case json.Number:
			return s.String(), true
		case bool:
			return strconv.FormatBool(s), true
		case int64, int, uint64:
			return fmt.Sprint(s), true
		case float64:
			return strconv.FormatFloat(s, 'f', -1, 64), true
		}
	case "DateTime":
		if s, is := raw.(string); is {
			if t, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(s)); err == nil {
				return t, true
			}
		}
		if t, is := raw.(time.Time); is {
			return t, true
		}
	default:
		return v, true
	}
	return v, false
}

func toInteger(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case uint64:
		return int64(n), n <= math.MaxInt64
	case float64:
		return int64(n), n == math.Trunc(n) && math.Abs(n) < 1<<63
	case json.Number:
		i, err := n.Int64()
		return i, err == nil
	case string:
		i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
		return i, err == nil
	}
	return 0, false
}

func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int64:
		return float64(n), true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	}
	return 0, false
}

// declaredField is v as field's declared type, logging a value that does not
// fit it: kept as it came, it means the catalog declares the field wrong.
func declaredField(where, field, typ string, v any) any {
	out, ok := declaredValue(typ, v)
	if !ok {
		logger.Default().Warn("connector value does not fit its declared type",
			zap.String("in", where),
			zap.String("field", field),
			zap.String("declared", typ),
			zap.String("got", fmt.Sprintf("%T", expr.UntypedValue(v))),
		)
	}
	return out
}

// typeOutputs sets every output of op in out to its declared type.
func typeOutputs(connHandle string, op types.ConnectionOperation, out *expr.Vars) {
	if out == nil {
		return
	}
	where := connHandle + " " + op.Handle
	for _, f := range op.Output {
		v, err := out.Select(f.Name)
		if err != nil || v == nil {
			continue
		}
		_ = out.Set(f.Name, declaredField(where, f.Name, f.Type, v))
	}
}

package expr

// Plain is v with every typed value unwrapped, for handing to JSON: nested
// vars, arrays and maps alike. A resource (a record, a module) stays itself
// and marshals as the API's own JSON; unlike Vars.Dict it is never turned into
// the dict permission checks read.
func Plain(v any) any {
	switch v := v.(type) {
	case *Vars:
		if v == nil {
			return nil
		}
		return Plain(v.GetValue())
	case TypedValue:
		if v == nil {
			return nil
		}
		return Plain(v.Get())
	case map[string]TypedValue:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = Plain(item)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, item := range v {
			out[k] = Plain(item)
		}
		return out
	case []TypedValue:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = Plain(item)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = Plain(item)
		}
		return out
	default:
		return v
	}
}

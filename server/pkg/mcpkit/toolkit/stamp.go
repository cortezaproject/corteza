package toolkit

import (
	"fmt"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
)

// UpdatedAtArg is the name of the optimistic-lock stamp an update tool accepts.
const UpdatedAtArg = "updatedAt"

// WithUpdatedAt declares the optional stamp on an update tool's schema. The
// value is what the lookup returned, so the service can refuse the write when
// someone saved in between.
func WithUpdatedAt() mcp.ToolOption {
	return mcp.WithString(UpdatedAtArg, mcp.Description(
		"The updatedAt the lookup returned (its createdAt when it was never updated). "+
			"When given, the update is refused with a staleData error if someone saved "+
			"in between, so a decision made on an older view is not written over theirs. "+
			"Omit to write regardless."))
}

// OptTime reads an optional RFC 3339 timestamp argument. Absent or null is nil;
// a value that does not parse is an invalid-argument error, never silently
// dropped, since the caller sent it to be protected by it.
func OptTime(args map[string]any, key string) (*time.Time, error) {
	v, ok := args[key]
	if !ok || v == nil {
		return nil, nil
	}
	s, _ := v.(string)
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		if t, err = time.Parse(time.RFC3339, s); err != nil {
			return nil, WithCode(fmt.Errorf("%s must be an RFC 3339 timestamp, got %q", key, s), CodeInvalidArgument, "")
		}
	}
	return &t, nil
}

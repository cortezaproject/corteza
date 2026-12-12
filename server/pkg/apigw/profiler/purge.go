package profiler

type (
	// PurgeFilter picks the hits to purge: those on a route, those on a
	// request path, or every hit when neither is set
	PurgeFilter struct {
		RouteID uint64
		Path    string
	}
)

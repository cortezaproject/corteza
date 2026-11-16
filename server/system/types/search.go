package types

type (
	// SearchHit is one named thing a search found and the webapp path it opens at
	SearchHit struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
		Link string `json:"link"`
	}

	SearchResult struct {
		Set []*SearchHit `json:"set"`
	}
)

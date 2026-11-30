package types

type (
	// SearchHit is one named thing a search found and the webapp path it opens at
	SearchHit struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
		Link string `json:"link"`

		// the tile its resource was given: a preset icon with its colour, or
		// an image (a URL, or a path under the resource's API); none is empty
		Icon  string `json:"icon,omitempty"`
		Color string `json:"color,omitempty"`
		Image string `json:"image,omitempty"`

		// the text that matched when it was not the name, cut to the words
		// around the match
		Sub string `json:"sub,omitempty"`

		// the name of the project it belongs to, for a caller who reads that
		// project
		Project string `json:"project,omitempty"`

		// the project version a hit of a kind each version copies belongs
		// to; 0 for anything kept once whatever the version
		ProjectID uint64 `json:"-"`

		// the revision chain, by its root, a hit kept once for the whole
		// chain belongs to
		ChainID uint64 `json:"-"`

		// set on a workflow, TAQ or chatbot that is switched off
		Disabled bool `json:"disabled,omitempty"`
	}

	SearchResult struct {
		Set []*SearchHit `json:"set"`

		// kinds whose search broke down, so the set may be missing their hits
		Failed []string `json:"failed,omitempty"`
	}
)

package types

type (
	// ProjectConnector is an installed connector as a project sees it: the
	// definition, and whether the project may use it.
	ProjectConnector struct {
		Connection *Connection `json:"connection"`
		Permitted  bool        `json:"permitted"`

		// Configured counts the project's own configured connections of it.
		Configured int `json:"configured"`

		// Missing marks a permitted connector that is no longer installed;
		// Connection then holds only what the permit recorded.
		Missing bool `json:"missing,omitempty"`
	}

	ProjectConnectorSet []*ProjectConnector
)

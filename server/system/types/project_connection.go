package types

type (
	// ProjectConnector is a connector as a project sees it: the definition,
	// and whether the project may use it.
	ProjectConnector struct {
		Connection *Connection `json:"connection"`
		Permitted  bool        `json:"permitted"`

		// Configured counts the project's own configured connections of it.
		Configured int `json:"configured"`

		// Missing marks a permitted connector that is no longer installed;
		// Connection then holds only what the permit recorded.
		Missing bool `json:"missing,omitempty"`

		// Installable marks an app-store connector not installed yet;
		// permitting it installs it.
		Installable bool `json:"installable,omitempty"`

		// InstallID is the app-store connector a missing one is installed
		// again from, when the app store still has it.
		InstallID string `json:"installID,omitempty"`

		// CanInstall is whether the person may install an Installable
		// connector, or one with an InstallID.
		CanInstall bool `json:"canInstall,omitempty"`

		// CanUpdate is whether the person may update the connector to a newer
		// catalog definition, shown on Connection as UpdateAvailable.
		CanUpdate bool `json:"canUpdate,omitempty"`

		// OAuthApp names the OAuth app the connector signs in with, and
		// OAuthReady whether that app is registered on the instance.
		OAuthApp   string `json:"oauthApp,omitempty"`
		OAuthReady bool   `json:"oauthReady,omitempty"`
	}

	ProjectConnectorSet []*ProjectConnector
)

package types

// ChartColorScheme is a chart palette the instance defines, kept in the
// ui.charts.colorSchemes setting. Its ID holds "custom", which is how the
// webapp tells it from a built-in scheme. A scheme tied to a project carries the
// project's root ID, so every revision of the project sees it; one without is
// offered everywhere.
type ChartColorScheme struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Colors    []string `json:"colors"`
	ProjectID uint64   `json:"projectID,string,omitempty"`
}

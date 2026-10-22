package actionlog

// CatalogueEntry is one action a service logs.
type CatalogueEntry struct {
	// "<resource type>.<action>", e.g. "compose:record.update"
	Event     string `json:"event"`
	Component string `json:"component"`
	Resource  string `json:"resource"`
	Action    string `json:"action"`
	// "Update Record", listed under the category "Record Actions"
	Title    string `json:"title"`
	Category string `json:"category"`
	Log      string `json:"log"`
	Severity string `json:"severity"`
}

var catalogueIndex = func() map[string]bool {
	m := make(map[string]bool, len(Catalogue))
	for _, e := range Catalogue {
		m[e.Event] = true
	}
	return m
}()

// InCatalogue reports whether an event is one the services log.
func InCatalogue(event string) bool {
	return catalogueIndex[event]
}

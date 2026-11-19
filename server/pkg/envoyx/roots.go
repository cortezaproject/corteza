package envoyx

// partResourceTypes are written only inside the resource they belong to: a
// field in its module, a layout in its page
var partResourceTypes = map[string]bool{
	"corteza::compose:module-field": true,
	"corteza::compose:page-layout":  true,
}

// writtenRoots are the nodes an encode starts from: the graph's roots, and
// what is scoped to a root that is only a placeholder. A module whose
// namespace is found on the target, not carried, is written at the top,
// naming its namespace.
func writtenRoots(dg *DepGraph) (out NodeSet) {
	seen := make(map[*Node]bool)
	for _, r := range dg.Roots() {
		out = append(out, r)
		if !r.Placeholder {
			continue
		}

		for _, c := range dg.Children(r) {
			if c.Placeholder || seen[c] || partResourceTypes[c.ResourceType] {
				continue
			}
			if c.Scope.ResourceType != r.ResourceType || !c.Scope.Identifiers.HasIntersection(r.Identifiers) {
				continue
			}
			seen[c] = true
			out = append(out, c)
		}
	}
	return
}

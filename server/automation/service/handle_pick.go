package service

// PickByHandle picks, of the resources answering to one handle, the one in the
// caller's project, else the one outside any project; a project's own is
// reached from outside it by ID only. It reports how many resources were
// candidates: none is not found, more than one is ambiguous.
func PickByHandle[T any](set []T, projectOf func(T) uint64, projectID uint64) (out T, candidates int) {
	for _, scope := range []uint64{projectID, 0} {
		for _, r := range set {
			if projectOf(r) == scope {
				out = r
				candidates++
			}
		}

		if candidates > 0 || scope == 0 {
			return
		}
	}

	return
}

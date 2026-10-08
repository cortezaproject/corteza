package types

// ScopeSegments are the segments with only the options an automation of
// project projectID may pick; unscoped options stay. The input is not changed.
func ScopeSegments(ss []ConstructSegment, projectID uint64) []ConstructSegment {
	if ss == nil {
		return nil
	}

	out := make([]ConstructSegment, len(ss))
	for i, seg := range ss {
		out[i] = seg
		if seg.Sections == nil {
			continue
		}

		out[i].Sections = make([]ConstructSection, len(seg.Sections))
		for j, sec := range seg.Sections {
			out[i].Sections[j] = sec
			if sec.Elements == nil {
				continue
			}

			out[i].Sections[j].Elements = make([]SectionElement, len(sec.Elements))
			for k, el := range sec.Elements {
				el.Input.Options = scopeOptions(el.Input.Options, projectID)
				out[i].Sections[j].Elements[k] = el
			}
		}
	}
	return out
}

func scopeOptions(oo []SelectItem, projectID uint64) []SelectItem {
	if oo == nil {
		return nil
	}

	out := make([]SelectItem, 0, len(oo))
	for _, o := range oo {
		if !o.Scoped || o.ProjectID == projectID {
			out = append(out, o)
		}
	}
	return out
}

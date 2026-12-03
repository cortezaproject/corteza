// The name of the person `userOf(id)` gives; empty for nobody and for a
// person the reader cannot see (no entry, or one named by its own ID), so a
// line leaves them out rather than show their ID.
export const personName = (id, userOf) => {
  if (!id || String(id) === '0') return ''
  const name = userOf(String(id))?.name || ''
  return name === String(id) ? '' : name
}

// The name of a person who stays listed: theirs, or `hidden` ("Someone you
// cannot see") when the reader cannot see them.
export const listedName = (id, userOf, hidden) => personName(id, userOf) || hidden

// The message key of a line that names a person: `key` with the person the
// reader can see, `nameless` otherwise, and the name it takes.
export const namedLine = (key, nameless, id, userOf) => {
  const name = personName(id, userOf)
  return name ? { key, name } : { key: nameless, name: '' }
}

// People as listed, each without a name the reader can see given `hidden` and
// marked so, for an avatar of a '?'.
export const withNames = (people, hidden) =>
  (people || []).map(p => (p.name && p.name !== p.id ? p : { ...p, name: hidden, hidden: true }))

// Whether `id` names someone the reader cannot see, for an avatar of a '?'.
export const isHidden = (id, userOf) => !!id && String(id) !== '0' && !personName(id, userOf)

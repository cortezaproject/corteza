// A namespace's initials, for its tile when it shows neither a logo nor an
// icon: a short name, else the first letters of its words, at most three, in
// capitals.
export function namespaceInitials(ns) {
  const base = ns?.name || ns?.slug || ''
  if (base.length <= 3) return base.toUpperCase()
  const initials = base
    .split(/\s+/)
    .map(w => w[0])
    .filter(c => /[a-zA-Z]/.test(c))
    .join('')
  return (initials.slice(0, 3) || base.slice(0, 3)).toUpperCase()
}

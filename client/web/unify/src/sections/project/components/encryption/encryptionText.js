// What an encryption row reads as and the note under it, for the rows
// `encryption()` builds: the server's own words, what the organisation
// declared, or not known.
const BASE = 'project.console.encryption'

export function encryptionText(t, te) {
  const value = r => {
    if (r.unknown) return t(`${BASE}.unknown`)
    if (r.declared) return r.declared
    return t(`${BASE}.rows.${r.key}.says.${r.says}`, r.params || {})
  }

  const note = r => {
    if (r.unknown) return ''
    if (r.declared) return t(`${BASE}.declared`)
    const key = `${BASE}.rows.${r.key}.notes.${r.note || r.says}`
    return te(key) ? t(key) : ''
  }

  return { value, note }
}

// What the public access checklist shows for one module the stored page
// declares, from what the server checked as the user visitors run as.

// The checks a module's row shows; `needed` marks what the page declares it
// does there, so a missing right reads as a gap rather than a fact.
export function operations(m) {
  return [
    { name: 'read', allowed: !!m.read, needed: true },
    { name: 'list', allowed: !!m.list, needed: false },
    { name: 'create', allowed: !!m.create, needed: !!m.writes },
    { name: 'update', allowed: !!m.update, needed: !!m.writes },
    { name: 'delete', allowed: !!m.delete, needed: !!m.deletes },
  ]
}

// The rights the page needs and the user lacks, worded by `t`.
export function gaps(m, t) {
  const name = m.name || m.handle
  if (m.missing) return [t('app.publicAccess.gap.missing', { name })]

  const out = []
  if (!m.read) out.push(t('app.publicAccess.gap.read', { name }))
  if (m.writes && !m.create && !m.update) out.push(t('app.publicAccess.gap.write', { name }))
  if (m.deletes && !m.delete) out.push(t('app.publicAccess.gap.delete', { name }))
  if (m.writes) {
    const fields = (m.fields || []).filter(f => !f.write).map(f => f.label || f.name)
    if (fields.length)
      out.push(t('app.publicAccess.gap.fields', { name, fields: fields.join(', ') }))
  }

  // What a visitor sends is owned by the user they run as, so what that user
  // may do with records it owns, every visitor may do with everybody's.
  if (m.writes) {
    const rights = [m.ownRead && 'read', m.ownUpdate && 'update', m.ownDelete && 'delete'].filter(
      Boolean,
    )
    if (rights.length) {
      const words = rights.map(r => t(`app.publicAccess.op.${r}`).toLowerCase()).join(', ')
      out.push(t('app.publicAccess.gap.others', { name, rights: words }))
    }
  }
  return out
}

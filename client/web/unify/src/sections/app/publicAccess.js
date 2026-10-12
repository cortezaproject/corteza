// What the public access checklist shows for one module the stored page
// declares, from what the server checked as the user visitors run as.

// The checks a module's row shows; `needed` marks what the page declares it
// does there, so a missing right reads as a gap rather than a fact. Reading is
// needed where the page only reads: a module it writes to may be a form's.
export function operations(m) {
  const writesBlocked = !!m.writes && !m.create && !m.update
  return [
    { name: 'read', allowed: !!m.read, needed: !m.writes },
    { name: 'list', allowed: !!m.list, needed: false },
    // A page that writes needs to create or to change, not both: a form only
    // creates, an editor of existing records only changes.
    { name: 'create', allowed: !!m.create, needed: writesBlocked },
    { name: 'update', allowed: !!m.update, needed: writesBlocked },
    { name: 'delete', allowed: !!m.delete, needed: !!m.deletes },
  ]
}

// The rights the page needs and the user lacks, worded by `t`.
export function gaps(m, t) {
  const name = m.name || m.handle
  if (m.missing) return [t('app.publicAccess.gap.missing', { name })]

  const out = []
  // A module the page writes to may be write-only, a form's; one it only
  // reads is declared for reading.
  if (!m.read && !m.writes) out.push(t('app.publicAccess.gap.read', { name }))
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

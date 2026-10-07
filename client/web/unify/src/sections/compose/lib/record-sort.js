import { compose } from '@planetcrust/human-js'

// Sort expression for the record API: the columns the user picked, in order.
// No list at all (the user has not sorted) means the block's presort; an empty
// one (the user cleared every column) means no sort. Reference paths
// (account.industry) cannot be sorted on and are left out of either.
export function sortExpression(multiSortMeta, presort = '') {
  if (multiSortMeta == null) return withoutPaths(presort || '')

  return multiSortMeta
    .filter(({ field }) => !compose.isFieldPath(field))
    .map(({ field, order }) => `${field} ${order === 1 ? 'ASC' : 'DESC'}`)
    .join(', ')
}

function withoutPaths(raw) {
  const parts = raw.split(',')
  const kept = parts.filter(part => !compose.isFieldPath(part.trim().split(/\s+/)[0]))
  return kept.length === parts.length ? raw : kept.map(p => p.trim()).join(', ')
}

// A sort expression (`name, other DESC`) as [{ field, order }], order 1 or -1.
export function parseSortExpression(raw) {
  return String(raw || '')
    .split(',')
    .map(s => s.trim())
    .filter(Boolean)
    .map(part => {
      const [field, dir] = part.split(/\s+/)
      return { field, order: (dir || '').toUpperCase() === 'DESC' ? -1 : 1 }
    })
}

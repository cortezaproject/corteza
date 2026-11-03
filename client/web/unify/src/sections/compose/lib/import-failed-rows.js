// Builds a file of the source entries a record import failed on, in the
// format of the uploaded file, with an `error` column naming why each failed.
// Entries are numbered from 1 in file order, as the import's fail log has them.

function stripBom(text) {
  return text.charCodeAt(0) === 0xfeff ? text.slice(1) : text
}

// splitCsvRecords returns each CSV record as it is written in the file, the
// header first; a quoted cell may hold separators and line breaks. Blank lines
// are skipped, as the import skips them.
export function splitCsvRecords(text) {
  const out = []
  let start = 0
  let quoted = false

  const push = end => {
    const rec = text.slice(start, end)
    if (rec.trim() !== '') out.push(rec)
  }

  for (let i = 0; i < text.length; i++) {
    const c = text[i]
    if (c === '"') {
      quoted = !quoted
    } else if (!quoted && (c === '\n' || c === '\r')) {
      push(i)
      if (c === '\r' && text[i + 1] === '\n') i++
      start = i + 1
    }
  }
  push(text.length)

  if (out.length) out[0] = stripBom(out[0])
  return out
}

// splitJsonEntries returns each entry of a JSON array, or of a stream of
// objects one after another
export function splitJsonEntries(text) {
  const trimmed = stripBom(text).trim()
  if (trimmed.startsWith('[')) return JSON.parse(trimmed)

  const out = []
  let depth = 0
  let start = -1
  let inString = false

  for (let i = 0; i < trimmed.length; i++) {
    const c = trimmed[i]
    if (inString) {
      if (c === '\\') i++
      else if (c === '"') inString = false
      continue
    }
    if (c === '"') inString = true
    else if (c === '{') {
      if (depth === 0) start = i
      depth++
    } else if (c === '}') {
      depth--
      if (depth === 0) out.push(JSON.parse(trimmed.slice(start, i + 1)))
    }
  }
  return out
}

function csvCell(v) {
  return /[",\r\n]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v
}

function rowError(row) {
  return (row.errors || []).join('; ')
}

// failedRowsFile returns the failed entries of text as { content, type, ext },
// or null when none of them can be found in it
export function failedRowsFile(text, fileName, rows) {
  const isJson = /\.json$/i.test(fileName || '')

  if (isJson) {
    const entries = splitJsonEntries(text)
    const lines = rows
      .filter(r => entries[r.entry - 1])
      .map(r => JSON.stringify({ ...entries[r.entry - 1], error: rowError(r) }))
    if (!lines.length) return null
    return { content: lines.join('\n') + '\n', type: 'application/json', ext: 'json' }
  }

  const [header, ...records] = splitCsvRecords(text)
  const lines = rows
    .filter(r => records[r.entry - 1] !== undefined)
    .map(r => `${records[r.entry - 1]},${csvCell(rowError(r))}`)
  if (!lines.length) return null
  return { content: [`${header},error`, ...lines].join('\n') + '\n', type: 'text/csv', ext: 'csv' }
}

// matchesByMessage maps each failed row's error message to the records it
// names as matches
export function matchesByMessage(rows) {
  const out = {}
  for (const row of rows || []) {
    if (!row.matches?.length) continue
    for (const msg of row.errors || []) {
      out[msg] = row.matches
    }
  }
  return out
}

// messageSegments splits an error message into its text and the record IDs
// its matches name, so each of those IDs can be linked
export function messageSegments(message, matches = []) {
  const moduleOf = new Map()
  for (const m of matches || []) {
    for (const id of m.recordIDs || []) moduleOf.set(id, m.moduleID)
  }
  if (!moduleOf.size) return [{ text: message }]

  const out = []
  const digits = /\d+/g
  let last = 0
  let found
  while ((found = digits.exec(message))) {
    const id = found[0]
    if (!moduleOf.has(id)) continue
    if (found.index > last) out.push({ text: message.slice(last, found.index) })
    out.push({ id, moduleID: moduleOf.get(id) })
    last = found.index + id.length
  }
  if (last < message.length) out.push({ text: message.slice(last) })
  return out
}

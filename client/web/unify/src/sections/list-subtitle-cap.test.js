import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { globSync } from 'node:fs'
import { join, dirname, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

// A list's name cell carries the resource name over a muted subtitle. The
// list holds every column at its natural width except one that would wrap
// (CResourceList's `fit`), and that one takes the room the others leave — so a
// subtitle wraps, carries no width cap of its own (a fixed one wraps early on a
// wide screen), and wraps anywhere, since one long unbroken string would
// otherwise hold the column open. It sets `whitespace-normal`, since a list's
// cells are `nowrap`, keeps an end margin so it wraps short of the next
// column, and never truncates.

const here = dirname(fileURLToPath(import.meta.url))
const files = globSync('**/*.vue', { cwd: here })
  .map(f => join(here, f))
  .filter(f => readFileSync(f, 'utf8').includes('#body-name'))

const CLASS_ATTR = /class="([^"]*)"/g

function subtitleFaults(source) {
  const bad = []
  for (const [, classes] of source.matchAll(CLASS_ATTR)) {
    const list = classes.split(/\s+/)
    if (!list.includes('text-xs') || !list.includes('text-muted-color')) continue
    const wraps = ['[overflow-wrap:anywhere]', 'break-all']
    if (!list.some(c => ['truncate', 'break-words', ...wraps].includes(c))) continue
    if (list.includes('truncate')) bad.push(`truncated: ${classes}`)
    else if (list.some(c => c.startsWith('max-w-'))) bad.push(`width cap: ${classes}`)
    else if (!list.some(c => wraps.includes(c))) bad.push(`not wrapping anywhere: ${classes}`)
    else if (!list.includes('whitespace-normal')) bad.push(`inherits the cell's nowrap: ${classes}`)
    else if (!list.some(c => /^m[er]-\d+$/.test(c)))
      bad.push(`runs into the next column: ${classes}`)
  }
  return bad
}

describe('list name-cell subtitles', () => {
  it('covers every list view that renders a name cell', () => {
    expect(files.length).toBeGreaterThan(15)
  })

  it.each(files.map(f => [relative(here, f), f]))(
    '%s wraps its subtitle to the room its column has',
    (_name, file) => {
      expect(subtitleFaults(readFileSync(file, 'utf8'))).toEqual([])
    },
  )
})

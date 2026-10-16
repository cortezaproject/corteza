import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { globSync } from 'node:fs'
import { join, dirname, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

// A list's name cell carries the resource name over a muted subtitle. The
// list's table grows to fit its content (resizable columns in expand mode), so
// an uncapped subtitle's one-line width becomes the column's width and pushes
// every later column off the right-hand edge. The cap is a share of the view
// container (`cqw`), so the subtitle wraps at the room the list has; a fixed
// cap wraps it early on a wide screen. It wraps, never truncates.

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
    if (!list.some(c => ['truncate', 'break-words', 'break-all'].includes(c))) continue
    if (list.includes('truncate')) bad.push(`truncated: ${classes}`)
    else if (!list.some(c => /^max-w-\[\d+cqw\]$/.test(c))) bad.push(`no cqw cap: ${classes}`)
  }
  return bad
}

describe('list name-cell subtitles', () => {
  it('covers every list view that renders a name cell', () => {
    expect(files.length).toBeGreaterThan(15)
  })

  it.each(files.map(f => [relative(here, f), f]))(
    '%s wraps its subtitle within a share of the list',
    (_name, file) => {
      expect(subtitleFaults(readFileSync(file, 'utf8'))).toEqual([])
    },
  )
})

import { readdirSync, readFileSync } from 'node:fs'
import { join, relative } from 'node:path'
import { describe, expect, it } from 'vitest'

// Every project list names its rows the way a card names itself: an icon tile
// resting in its tint that fills while the row is hovered. A row is a hover
// group through LIST_PT; the label in it lifts.
const ROOT = __dirname

const vueFiles = dir =>
  readdirSync(dir, { withFileTypes: true }).flatMap(e =>
    e.isDirectory()
      ? vueFiles(join(dir, e.name))
      : e.name.endsWith('.vue')
        ? [join(dir, e.name)]
        : [],
  )

const tables = () =>
  vueFiles(ROOT).flatMap(file =>
    [...readFileSync(file, 'utf8').matchAll(/<DataTable\b[\s\S]*?<\/DataTable>/g)].map(m => ({
      file: relative(ROOT, file),
      source: m[0],
    })),
  )

describe('project list rows', () => {
  it('lift the icon tile of every label in a row', () => {
    const still = tables().flatMap(({ file, source }) =>
      [...source.matchAll(/<CEntityLabel\b[^>]*>/g)]
        .filter(m => !/\slift[\s/>]/.test(m[0]))
        .map(() => file),
    )
    expect(still).toEqual([])
  })

  it('are hover groups wherever a label lifts in them', () => {
    const ungrouped = tables()
      .filter(({ source }) => /<CEntityLabel\b/.test(source) && !/:pt="LIST_PT"/.test(source))
      .map(({ file }) => file)
    expect(ungrouped).toEqual([])
  })
})

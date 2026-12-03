import { describe, it, expect } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join, dirname, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

// A person the reader cannot see is named through config/people.js: left out
// of a line, or listed as "Someone you cannot see". No project screen falls
// back to the person's ID.

const here = dirname(fileURLToPath(import.meta.url))

const sources = dir =>
  readdirSync(dir, { withFileTypes: true }).flatMap(e =>
    e.isDirectory()
      ? sources(join(dir, e.name))
      : /\.(vue|js)$/.test(e.name) && !/\.test\.js$/.test(e.name)
        ? [join(dir, e.name)]
        : [],
  )

// A person's name looked up in the user directory or a member list, falling
// back to the ID it was looked up by, or a stand-in named by that ID.
const PERSON = /userById|members?\b|names\.value/
const ID_FALLBACK = /\?\.name\s*\|\|\s*(String\()?(id|key|userID)\b\)?\s*(:|\)|,|$)/
const NAMED_BY_ID = /\bname:\s*(String\()?(id|key|userID)\b\)?\s*[,}]/

const offenders = () =>
  sources(here).flatMap(file =>
    readFileSync(file, 'utf8')
      .split('\n')
      .map((line, i) => [line, i + 1])
      .filter(([line]) => PERSON.test(line) && (ID_FALLBACK.test(line) || NAMED_BY_ID.test(line)))
      .map(([line, n]) => `${relative(here, file)}:${n}: ${line.trim()}`),
  )

describe('a person the reader cannot see', () => {
  it('reads the project sources', () => {
    expect(sources(here).length).toBeGreaterThan(200)
  })

  it('never shows as their ID', () => {
    expect(offenders()).toEqual([])
  })
})

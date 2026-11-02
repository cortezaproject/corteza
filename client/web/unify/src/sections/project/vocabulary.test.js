import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'

// A project calls its namespace its native app; "namespace" is admin wording
// and no project text says it.

const here = dirname(fileURLToPath(import.meta.url))
const repo = join(here, '..', '..', '..', '..', '..', '..')
const project = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))

const texts = (node, path = 'project') =>
  node && typeof node === 'object'
    ? Object.entries(node).flatMap(([k, v]) => texts(v, `${path}.${k}`))
    : typeof node === 'string'
      ? [[path, node]]
      : []

describe('project vocabulary', () => {
  it('reads every project text', () => {
    expect(texts(project).length).toBeGreaterThan(1000)
  })

  it('never says namespace', () => {
    expect(texts(project).filter(([, text]) => /namespace/i.test(text))).toEqual([])
  })
})

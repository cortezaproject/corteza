import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'

// Every operation a component declares on itself (component.cue) has a title
// in the Permissions dialog; one without shows its raw key there.

const root = join(dirname(fileURLToPath(import.meta.url)), '../../../..')
const labels = yaml.load(
  readFileSync(join(root, 'locale/en/human-webapp/permissions.yaml'), 'utf8'),
).resources

describe('component permission labels', () => {
  it.each(['system', 'compose', 'automation', 'federation'])('%s titles every operation', comp => {
    const cue = readFileSync(join(root, `server/${comp}/component.cue`), 'utf8')
    const ops = [...cue.matchAll(/"([a-z0-9-]+)\.([a-z0-9-]+)":\s*description/g)]
    expect(ops.length).toBeGreaterThan(3)

    const titled = labels[comp].component.operations
    const missing = ops
      .map(([, type, op]) => `${type}.${op}`)
      .filter(key => {
        const [type, op] = key.split('.')
        return !titled[type]?.[op]?.title
      })
    expect(missing).toEqual([])
  })
})

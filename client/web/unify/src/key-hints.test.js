import { describe, it, expect } from 'vitest'
import { readFileSync, readdirSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import yaml from 'js-yaml'

// A message that names a key writes it in square brackets, "[Enter] to save",
// and the screen draws it as a keycap (CKeysText). The key names themselves
// are general.keys. What cannot hold a keycap is listed below; the list may
// only shrink.

const here = dirname(fileURLToPath(import.meta.url))
const dir = join(here, '../../../../locale/en/human-webapp')

const KEY_NAME = /\b(?:Ctrl|Esc|Shift|Cmd|Alt)\b|[⌘↵⎋⇧⌥]/
const PRESS = /\bpress (?:Enter|Tab|Esc|Escape)\b/i

// Tooltips are plain text, and a placeholder is an input's own text.
const PLAIN = [
  'block.recordList.sort.tooltip',
  'block.recordList.sort.tooltipByID',
  'project.console.monitoringRules.actions.tagsPlaceholder',
  'project.console.sensitiveData.placeholders.roles',
  'project.console.sensitiveData.placeholders.controls',
  'project.console.sensitiveData.placeholders.recipients',
  'project.console.sensitiveData.placeholders.countries',
  'project.console.companion.dataLayer.fields.optionsPlaceholder',
  'project.console.companion.chatbots.identity.originList.placeholder',
]

function messages() {
  const all = {}
  const walk = (value, path) => {
    if (typeof value === 'string') all[path] = value
    else if (value && typeof value === 'object')
      for (const [k, v] of Object.entries(value)) walk(v, `${path}.${k}`)
  }
  for (const file of readdirSync(dir).filter(f => f.endsWith('.yaml')))
    walk(yaml.load(readFileSync(join(dir, file), 'utf8')), file.replace(/\.yaml$/, ''))
  return all
}

const namesKey = text => {
  const outside = text.replace(/\[[^\]\n]+\]/g, '')
  return KEY_NAME.test(outside) || PRESS.test(outside)
}

describe('key hints in the locale', () => {
  const all = messages()
  const offending = Object.keys(all).filter(
    path => !path.startsWith('general.keys.') && namesKey(all[path]),
  )

  it('reads the messages', () => {
    expect(Object.keys(all).length).toBeGreaterThan(1000)
    expect(all['messaging.thread.editHint']).toContain('[Enter]')
  })

  it('writes every key a message names in square brackets', () => {
    expect(offending.filter(path => !PLAIN.includes(path))).toEqual([])
  })

  it('lists only messages that still name a key as plain text', () => {
    expect(PLAIN.filter(path => !offending.includes(path))).toEqual([])
  })
})

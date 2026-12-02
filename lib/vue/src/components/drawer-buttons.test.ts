import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

// The shell's right drawers draw their buttons square, as the panes do; a
// `rounded` Button inside them reads as a different control.

const COMPONENTS = dirname(fileURLToPath(import.meta.url))

// The drawers' own folders, and the single drawer files that live elsewhere.
const DIRS = ['messaging', 'agent', 'notifications']
const FILES = ['navigation/CAppListSidebar.vue', 'editor/CEditorAside.vue']

// Round on purpose, each with what it is.
const ROUND = {
  'agent/CChatComposer.vue': "the composer's emoji, attach and send",
  'agent/CAgentSidebarButton.vue': "the topbar's trigger, beside the round avatar",
  'messaging/CMessagingSidebarButton.vue': "the topbar's trigger, beside the round avatar",
  'notifications/CNotificationButton.vue': "the topbar's trigger, beside the round avatar",
}

const drawerFiles = () => [
  ...DIRS.flatMap(d =>
    readdirSync(join(COMPONENTS, d))
      .filter(f => f.endsWith('.vue'))
      .map(f => `${d}/${f}`),
  ),
  ...FILES,
]

// The opening tags of the file's Buttons that carry the `rounded` prop.
const roundedButtons = (text: string) =>
  [...text.matchAll(/<Button\b(?:[^>"']|"[^"]*"|'[^']*')*>/g)]
    .map(m => m[0])
    .filter(tag => /\s(:?rounded)[\s=/>]/.test(tag))

describe('drawer buttons', () => {
  it('draws no rounded Button in a drawer', () => {
    const found = drawerFiles()
      .filter(f => !(f in ROUND))
      .flatMap(f =>
        roundedButtons(readFileSync(join(COMPONENTS, f), 'utf8')).map(
          tag => `${f}: ${tag.match(/(?:data-testid|icon)="[^"]+"/)?.[0] ?? tag.slice(0, 60)}`,
        ),
      )
    expect(found).toEqual([])
  })

  it('names only files that exist and still have a round Button', () => {
    const files = drawerFiles()
    for (const f of FILES) expect(files).toContain(f)
    for (const f of Object.keys(ROUND)) {
      expect(roundedButtons(readFileSync(join(COMPONENTS, f), 'utf8')).length, f).toBeGreaterThan(0)
    }
  })
})

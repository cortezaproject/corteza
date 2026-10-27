import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'
import {
  sources,
  dialogs,
  footerViolations,
  confirmViolations,
  describeViolation,
} from '../test/dialogFooters'

const SRC = join(dirname(fileURLToPath(import.meta.url)), '..')
const all = sources(SRC, ['.vue', '.ts', '.js'])
const vue = all.filter(s => s.name.endsWith('.vue'))

describe('dialog footers in lib/vue', () => {
  it('finds the dialogs, so the sweep below means something', () => {
    const withFooter = vue.flatMap(s => dialogs(s.text)).filter(d => d.footer)
    expect(withFooter.length).toBeGreaterThan(5)
  })

  it('every footer action is a small button and no dialog pads its own footer', () => {
    expect(vue.flatMap(footerViolations).map(describeViolation)).toEqual([])
  })

  it('every confirm prompt asks for small buttons', () => {
    expect(all.flatMap(confirmViolations).map(describeViolation)).toEqual([])
  })

  it('the theme draws every footer with a divider and an even inset', () => {
    const theme = readFileSync(join(SRC, 'composables/useTheme.ts'), 'utf8')
    const rule = theme.match(/\.p-dialog-footer\s*\{([^}]*)\}/)?.[1] ?? ''
    expect(rule).toMatch(/border-top:\s*1px solid var\(--p-content-border-color\)/)
    expect(rule).toMatch(/padding:\s*0\.75rem !important/)
  })
})

describe('the dialog footer scanner', () => {
  const scan = (text: string) => footerViolations({ name: 'X.vue', text })

  it('flags a default-size button in a dialog footer, and only there', () => {
    const text = `<template>
  <Card><template #footer><Button label="a" /></template></Card>
  <Dialog visible>
    <template #footer>
      <Button size="small" label="ok" />
      <Button label="cancel" />
    </template>
  </Dialog>
</template>`
    expect(scan(text).map(v => v.line)).toEqual([6])
  })

  it('reads a CDialog footer the same way', () => {
    const text = `<template>
  <CDialog visible title="t">
    <template #footer>
      <Button size="small" label="cancel" />
      <Button label="ok" />
    </template>
  </CDialog>
</template>`
    expect(scan(text).map(v => v.line)).toEqual([5])
  })

  it('flags a footer padding override', () => {
    const text = `<template>
  <Dialog :pt="{ footer: { class: 'p-3' } }" />
</template>`
    expect(scan(text)).toHaveLength(1)
  })

  it('flags a confirm prompt missing small on either button', () => {
    const text = `confirm.require({
  rejectProps: { label: 'No', size: 'small' },
  acceptProps: { label: 'Yes' },
})`
    expect(confirmViolations({ name: 'x.ts', text }).map(v => v.what)).toEqual([
      "confirm acceptProps is not size: 'small'",
    ])
  })
})

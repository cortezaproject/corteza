import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { load } from 'js-yaml'
import { createI18n } from 'vue-i18n'
import PrimeVue from 'primevue/config'
import CConsequencesDialog from './CConsequencesDialog.vue'
import type { ModuleConsequence } from './CConsequencesDialog.vue'

const general = load(
  readFileSync(resolve(__dirname, '../../../../../locale/en/human-webapp/general.yaml'), 'utf8'),
)
const i18n = createI18n({ legacy: false, locale: 'en', messages: { en: { general } } })

const amount: ModuleConsequence = {
  kind: 'fieldDeleted',
  fieldID: '11',
  field: 'amount',
  label: 'Amount',
  records: 0,
  liveRecords: 1248,
  uses: [
    {
      resourceType: 'corteza::compose:page',
      resourceID: '1',
      name: 'Invoices',
      path: 'Blocks.0.Options.fields.0',
      form: 'setting',
    },
    {
      resourceType: 'corteza::compose:page',
      resourceID: '1',
      name: 'Invoices',
      path: 'Blocks.1.Options.prefilter',
      form: 'filter',
    },
    { resourceType: 'corteza::system:agent', resourceID: '2', name: 'Clerk', form: 'mention' },
  ],
}
const note: ModuleConsequence = {
  kind: 'fieldDeleted',
  fieldID: '12',
  field: 'note',
  records: 3,
  liveRecords: 0,
  uses: [],
}

async function mountDialog(props: Record<string, unknown>) {
  const w = mount(CConsequencesDialog, {
    props: { visible: true, title: 'Delete the field?', changes: [amount], ...props },
    attachTo: document.body,
    global: { plugins: [i18n, PrimeVue] },
  })
  await flushPromises()
  await w.vm.$nextTick()
  return w
}

const q = (id: string) =>
  document.body.querySelector(`[data-test-id="${id}"]`) as HTMLElement | null
const qq = (id: string) =>
  [...document.body.querySelectorAll(`[data-test-id="${id}"]`)] as HTMLElement[]
const text = (id: string) => q(id)?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
const confirmButton = () => q('consequences-confirm') as HTMLButtonElement

describe('CConsequencesDialog', () => {
  it('counts the live records and lists each configuration once, with how it uses the field', async () => {
    const w = await mountDialog({})
    expect(document.body.querySelector('[data-test-id="consequences-dialog"] h3')).toBeNull()
    expect(text('consequences-live-records')).toBe(
      '1248 records in the live version hold a value in it; the values go when this draft is published',
    )
    expect(q('consequences-records')).toBeNull()

    const uses = qq('consequences-use').map(e =>
      [...e.children].map(c => c.textContent?.trim()).join(' '),
    )
    expect(uses).toEqual(['Page Invoices in 2 places Fix by hand', 'Agent Clerk May use it'])
    w.unmount()
  })

  it('needs the values dropped explicitly, then asks once more before breaking what uses it', async () => {
    const w = await mountDialog({})
    expect(confirmButton().disabled).toBe(true)
    expect(confirmButton().textContent).toContain('Delete anyway')

    q('consequences-drop')?.querySelector('input')?.click()
    await flushPromises()
    expect(confirmButton().disabled).toBe(false)

    confirmButton().click()
    await flushPromises()
    expect(w.emitted('confirm')).toBeUndefined()
    expect(text('consequences-still-broken')).toBe(
      '3 uses will stay broken until they are fixed by hand. Go ahead anyway?',
    )

    q('consequences-back')?.click()
    await flushPromises()
    expect(q('consequences-still-broken')).toBeNull()

    confirmButton().click()
    await flushPromises()
    confirmButton().click()
    expect(w.emitted('confirm')).toEqual([[[]]])
    w.unmount()
  })

  it('confirms at once when nothing uses what goes', async () => {
    const w = await mountDialog({ changes: [note] })
    q('consequences-drop')?.querySelector('input')?.click()
    await flushPromises()
    expect(confirmButton().textContent).toContain('Delete')
    expect(confirmButton().textContent).not.toContain('anyway')

    confirmButton().click()
    expect(q('consequences-still-broken')).toBeNull()
    expect(w.emitted('confirm')).toEqual([[[]]])
    w.unmount()
  })

  it('lets a save keep a field, handing back the ones kept', async () => {
    const w = await mountDialog({ changes: [amount, note], keepable: true, action: 'save' })
    expect(
      [...document.body.querySelectorAll('[data-test-id="consequences-dialog"] h3')].map(h =>
        h.textContent?.trim(),
      ),
    ).toEqual(['The field "Amount"', 'The field "note"'])
    const keeps = qq('consequences-keep')
    const drops = qq('consequences-drop')
    expect(keeps).toHaveLength(2)

    keeps[0].querySelector('input')?.click()
    await flushPromises()
    expect(confirmButton().disabled).toBe(true)

    drops[1].querySelector('input')?.click()
    await flushPromises()
    expect(confirmButton().textContent).toContain('Save')
    expect(confirmButton().textContent).not.toContain('anyway')

    confirmButton().click()
    expect(w.emitted('confirm')).toEqual([[['11']]])
    w.unmount()
  })

  it('discards on Discard', async () => {
    const w = await mountDialog({})
    q('consequences-discard')?.click()
    expect(w.emitted('discard')).toHaveLength(1)
    expect(w.emitted('confirm')).toBeUndefined()
    w.unmount()
  })
})

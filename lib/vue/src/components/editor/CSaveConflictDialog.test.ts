import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import PrimeVue from 'primevue/config'
import CSaveConflictDialog from './CSaveConflictDialog.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      general: {
        editor: {
          conflict: {
            title: 'This {subject} was changed while you were editing',
            body: 'Someone else saved this {subject} after you opened it.',
            bodyAt: 'Someone else saved this {subject} at {time}.',
            bodyBy: '{who} saved this {subject} at {time}.',
            hint: 'Reload or overwrite.',
            keep: 'Keep editing',
            overwrite: 'Overwrite with mine',
            reload: 'Reload',
          },
        },
      },
    },
  },
})

// The dialog teleports its content to the body and mounts it on the next
// tick, so the wrapper is handed back once that has happened.
async function mountDialog(props: Record<string, unknown>) {
  const w = mount(CSaveConflictDialog, {
    props: { visible: true, subject: 'module', ...props },
    attachTo: document.body,
    global: { plugins: [i18n, PrimeVue] },
  })
  await flushPromises()
  await w.vm.$nextTick()
  return w
}

const body = () =>
  document.body.querySelector('[data-test-id="save-conflict-body"]')?.textContent ?? ''

describe('CSaveConflictDialog', () => {
  it('says who saved and when, as far as the conflict knows', async () => {
    const w = await mountDialog({ conflict: {} })
    expect(body()).toBe('Someone else saved this module after you opened it.')

    await w.setProps({ conflict: { updatedAt: '2026-10-20T10:26:39Z' } })
    expect(body()).toMatch(/^Someone else saved this module at .+\.$/)

    await w.setProps({ conflict: { updatedAt: '2026-10-20T10:26:39Z', updatedBy: 'Ana Novak' } })
    expect(body()).toMatch(/^Ana Novak saved this module at .+\.$/)
    w.unmount()
  })

  it('hands each decision back to the screen', async () => {
    const w = await mountDialog({ conflict: {} })
    for (const action of ['keep', 'overwrite', 'reload'] as const) {
      ;(
        document.body.querySelector(`[data-test-id="save-conflict-${action}"]`) as HTMLButtonElement
      ).click()
      await w.vm.$nextTick()
      expect(w.emitted(action)).toHaveLength(1)
    }
    w.unmount()
  })

  it('treats dismissing the dialog as keep editing', async () => {
    const w = await mountDialog({ conflict: {} })
    const dialog = w.findComponent({ name: 'Dialog' })
    dialog.vm.$emit('update:visible', false)
    await w.vm.$nextTick()
    expect(w.emitted('keep')).toHaveLength(1)
    w.unmount()
  })
})

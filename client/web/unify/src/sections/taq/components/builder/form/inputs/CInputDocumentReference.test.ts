import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'

// "Attach a document from an earlier step": a prompt while nothing is attached
// (the field's wrapper opens the reference panel on click), and typed content
// saved on an older step as a summary that can be removed, never hidden.

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (k: string, p?: Record<string, unknown>) => (p ? `${k} ${JSON.stringify(p)}` : k),
  }),
}))

import CInputDocumentReference from './CInputDocumentReference.vue'
import CViewDocumentReference from '../viewers/CViewDocumentReference.vue'

function mountInput(modelValue: string | null, args: unknown[] = []) {
  return mount(CInputDocumentReference, {
    props: { modelValue },
    global: {
      provide: { 'taq-arguments': ref(args) },
      stubs: { Button: { template: '<button v-bind="$attrs" />' } },
    },
  })
}

describe('CInputDocumentReference', () => {
  it('shows a prompt to pick a document while nothing is attached', () => {
    const w = mountInput(null)
    expect(w.find('[data-test-id="taq-document-reference-pick"]').text()).toContain(
      'builder.documentReference.pick',
    )
    expect(w.find('[data-test-id="taq-document-reference-typed"]').exists()).toBe(false)
  })

  it('shows typed content as its name and length, never its text', () => {
    const w = mountInput('old attachment text', [{ argumentName: 'attachName', value: 'old.txt' }])
    const typed = w.find('[data-test-id="taq-document-reference-typed"]')
    expect(typed.text()).toContain('builder.documentReference.typedNamed')
    expect(typed.text()).toContain('"name":"old.txt"')
    expect(typed.text()).toContain('"count":19')
    expect(typed.text()).not.toContain('old attachment text')
  })

  it('shows typed content without a name by its length alone', () => {
    const w = mountInput('abc')
    expect(w.find('[data-test-id="taq-document-reference-typed"]').text()).toContain(
      'builder.documentReference.typed {"count":3}',
    )
  })

  it('removes typed content without opening the reference panel', async () => {
    const opened = vi.fn()
    const w = mount(
      {
        components: { CInputDocumentReference },
        template:
          '<div @click="opened"><CInputDocumentReference model-value="abc" @update:model-value="v => removed = v" /></div>',
        data: () => ({ removed: 'unset' }),
        methods: { opened },
      },
      {
        global: {
          provide: { 'taq-arguments': ref([]) },
          stubs: { Button: { template: '<button v-bind="$attrs" />' } },
        },
      },
    )
    await w.find('[data-test-id="taq-document-reference-remove"]').trigger('click')
    expect((w.vm as unknown as { removed: unknown }).removed).toBeNull()
    expect(opened).not.toHaveBeenCalled()
  })
})

describe('CViewDocumentReference', () => {
  it('previews typed content by its length, never its raw text', () => {
    const w = mount(CViewDocumentReference, { props: { modelValue: '%PDF-1.4 secret bytes' } })
    expect(w.text()).toContain('builder.documentReference.typed {"count":21}')
    expect(w.text()).not.toContain('%PDF')
  })

  it('previews an empty attachment as not set', () => {
    const w = mount(CViewDocumentReference, { props: { modelValue: null } })
    expect(w.text()).toContain('builder.preview.notSet')
  })
})

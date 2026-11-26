import { beforeAll, describe, it, expect } from 'vitest'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import CFieldStringEditor from './CFieldStringEditor.vue'
import { CRichTextInput } from '../../input'

// The editor loads on demand; loaded once here, it renders on the first pass.
beforeAll(() => (CRichTextInput as any).__asyncLoader())

const RichTextStub = defineComponent({
  name: 'CRichTextInput',
  props: { minBodyHeight: { type: String, default: '4rem' } },
  template: '<div data-testid="rte" :data-min-body-height="minBodyHeight" />',
})

function mountRichText(props: Record<string, unknown> = {}) {
  return mount(CFieldStringEditor, {
    props: { field: { kind: 'String', options: { useRichTextEditor: true } }, ...props },
    global: { stubs: { CRichTextInput: RichTextStub } },
  })
}

const bodyHeight = (w: ReturnType<typeof mountRichText>) =>
  w.get('[data-testid="rte"]').attributes('data-min-body-height')

describe('CFieldStringEditor rich text height', () => {
  it('gives the rich text body the height the form asks for', () => {
    expect(bodyHeight(mountRichText({ richTextMinHeight: 'min(8rem, 25vh)' }))).toBe(
      'min(8rem, 25vh)',
    )
  })

  it("keeps the editor's own compact default otherwise", () => {
    expect(bodyHeight(mountRichText())).toBe('4rem')
  })
})

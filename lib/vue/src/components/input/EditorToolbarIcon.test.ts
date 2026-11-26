import { describe, expect, it } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import CMarkdownEditor from './CMarkdownEditor.vue'
import CRichTextInput from './CRichTextInput.vue'

// The editor toolbars draw PrimeIcons, and a letter or mark where the set
// has no glyph; nothing else draws an icon there.

const icons = (w: VueWrapper, toolbar: string) =>
  w.findAll(`${toolbar} .c-editor-toolbar-icon`).map(i => {
    const glyph = i.classes().find(c => c.startsWith('pi-'))
    return glyph || i.text()
  })

describe('editor toolbar icons', () => {
  it('draws the Markdown toolbar from PrimeIcons and letters', async () => {
    const w = mount(CMarkdownEditor, { props: { modelValue: 'text' }, attachTo: document.body })
    await flushPromises()
    expect(icons(w, '[data-test-id="markdown-toolbar"]')).toEqual([
      'H',
      'B',
      'I',
      'pi-list',
      '1.',
      '“',
      'pi-link',
    ])
    expect(w.find('[data-test-id="markdown-toolbar"] svg').exists()).toBe(false)
    w.unmount()
  })

  it('draws the rich text toolbar from PrimeIcons and letters', async () => {
    const w = mount(CRichTextInput, {
      props: { modelValue: '<p>text</p>' },
      attachTo: document.body,
    })
    await flushPromises()
    expect(icons(w, '.rt-toolbar')).toEqual([
      'B',
      'I',
      'U',
      'S',
      '“',
      'pi-code',
      '¶',
      '1.',
      'pi-list',
      'pi-list-check',
      'pi-align-left',
      'pi-table',
      'pi-link',
      'pi-eraser',
    ])
    expect(w.find('.rt-toolbar svg').exists()).toBe(false)
    w.unmount()
  })
})

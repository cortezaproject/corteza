import { afterEach, describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { EditorView } from '@codemirror/view'
import CCodeEditor from './CCodeEditor.vue'
import { currentTheme } from '../../composables/useTheme'

// The class the tag name `script` is painted with.
const tagClass = (view: EditorView) =>
  [...view.contentDOM.querySelectorAll('.cm-line span')].find(s => s.textContent === 'script')
    ?.className || 'none'

describe('CCodeEditor theme', () => {
  afterEach(() => {
    currentTheme.value = 'light'
  })

  it('colours the code for the theme the app shows, and follows a switch', async () => {
    const w = mount(CCodeEditor, {
      props: { modelValue: '<script>const a = 1</script>' },
      attachTo: document.body,
    })
    const view = EditorView.findFromDOM(w.element)!
    const light = tagClass(view)
    expect(view.state.facet(EditorView.darkTheme)).toBe(false)

    currentTheme.value = 'dark'
    await nextTick()
    expect(view.state.facet(EditorView.darkTheme)).toBe(true)
    expect(tagClass(view)).not.toBe(light)

    currentTheme.value = 'light'
    await nextTick()
    expect(view.state.facet(EditorView.darkTheme)).toBe(false)
    expect(tagClass(view)).toBe(light)
    w.unmount()
  })

  it('starts dark when the app already is', () => {
    currentTheme.value = 'dark'
    const w = mount(CCodeEditor, { props: { modelValue: '<p>a</p>' }, attachTo: document.body })
    expect(EditorView.findFromDOM(w.element)!.state.facet(EditorView.darkTheme)).toBe(true)
    w.unmount()
  })
})

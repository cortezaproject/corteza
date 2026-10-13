import { VueRenderer } from '@tiptap/vue-3'
import MentionList from './MentionList.vue'

const MAX_ITEMS = 10

function place(element, clientRect) {
  const rect = clientRect?.()
  if (!element || !rect) return
  element.style.left = `${rect.left}px`
  element.style.top = `${rect.bottom + 4}px`
}

/**
 * The `@` suggestion of the mention extension.
 *
 * `source(query)` resolves to `[{ id, label, hint? }]`; `onActive(bool)` reports
 * whether the list is open, so the editor's own Enter handling can stand aside.
 */
export default function mentionSuggestion({ source, onActive = () => {} }) {
  return {
    char: '@',
    debounce: 200,

    items: async ({ query }) => {
      try {
        const items = await source(query || '')
        return (items || []).filter(i => i && i.id && i.label).slice(0, MAX_ITEMS)
      } catch (e) {
        console.warn('Mention suggestions not loaded:', e)
        return []
      }
    },

    render: () => {
      let renderer
      let popup

      return {
        onStart: props => {
          onActive(true)
          renderer = new VueRenderer(MentionList, {
            props,
            editor: props.editor,
          })

          popup = renderer.element
          if (!popup) return

          popup.style.position = 'fixed'
          popup.style.zIndex = '1100'
          popup.style.minWidth = '200px'
          popup.style.pointerEvents = 'auto'
          place(popup, props.clientRect)
          document.body.appendChild(popup)
        },

        onUpdate(props) {
          renderer?.updateProps(props)
          place(popup, props.clientRect)
        },

        onKeyDown(props) {
          if (props.event.key === 'Escape') return true

          return renderer?.ref?.onKeyDown(props) || false
        },

        onExit() {
          onActive(false)
          popup?.remove()
          renderer?.destroy()
          renderer = undefined
          popup = undefined
        },
      }
    },
  }
}

import { computed, nextTick, ref, toValue, type MaybeRefOrGetter, type Ref } from 'vue'
import {
  emojiQueryAt,
  insertEmoji,
  matchEmoji,
  type EmojiEntry,
  type EmojiPick,
} from '../utils/emoji'

// The ":" list of a plain-text box: typing ":" and two letters before the
// caret opens it over `emojis`; ↑ ↓ move, Enter or Tab picks, Esc closes it
// until the caret leaves that word. A pick puts the emoji and a space in
// place of the ":word".
export function useEmojiShortcodes(opts: {
  text: Ref<string>
  textarea: () => HTMLTextAreaElement | null | undefined
  emojis: MaybeRefOrGetter<EmojiEntry[]>
  enabled: MaybeRefOrGetter<boolean>
}) {
  const at = ref<{ start: number; query: string } | null>(null)
  const dismissed = ref(-1)
  const active = ref(0)

  const items = computed<EmojiPick[]>(() =>
    at.value && toValue(opts.enabled) ? matchEmoji(toValue(opts.emojis), at.value.query) : [],
  )
  const open = computed(
    () => !!at.value && dismissed.value !== at.value.start && items.value.length > 0,
  )

  // Reads the :word at the caret again; called on input, click and caret keys.
  function update() {
    const el = opts.textarea()
    if (!toValue(opts.enabled) || !el || el.selectionStart !== el.selectionEnd) {
      at.value = null
      return
    }
    const next = emojiQueryAt(opts.text.value, el.selectionStart ?? opts.text.value.length)
    if (next?.start !== at.value?.start || next?.query !== at.value?.query) active.value = 0
    if (dismissed.value !== next?.start) dismissed.value = -1
    at.value = next
  }

  function pick(item: EmojiPick) {
    const el = opts.textarea()
    if (!at.value) return
    const caret = el?.selectionStart ?? opts.text.value.length
    const done = insertEmoji(opts.text.value, at.value.start, caret, item.emoji)
    opts.text.value = done.text
    at.value = null
    nextTick(() => {
      const box = opts.textarea()
      if (!box) return
      box.focus()
      box.setSelectionRange(done.caret, done.caret)
    })
  }

  // Handles a key while the list is open; true when the box should ignore it.
  function onKeydown(e: KeyboardEvent): boolean {
    if (!open.value || e.isComposing) return false
    const n = items.value.length
    switch (e.key) {
      case 'ArrowDown':
        active.value = (active.value + 1) % n
        break
      case 'ArrowUp':
        active.value = (active.value - 1 + n) % n
        break
      case 'Enter':
      case 'Tab':
        if (e.shiftKey || e.ctrlKey || e.altKey || e.metaKey) return false
        pick(items.value[active.value])
        break
      case 'Escape':
        dismissed.value = at.value?.start ?? -1
        break
      default:
        return false
    }
    e.preventDefault()
    e.stopPropagation()
    return true
  }

  function reset() {
    at.value = null
    dismissed.value = -1
    active.value = 0
  }

  return { open, items, active, update, pick, onKeydown, reset }
}

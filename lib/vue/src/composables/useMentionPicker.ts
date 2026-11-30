import { computed, nextTick, ref, toValue, type MaybeRefOrGetter, type Ref } from 'vue'
import { insertMention, matchMentions, mentionQueryAt, type MentionPick } from '../utils/mentions'
import type { AgentFace } from '../components/agent/agentFace'

// Someone the list offers: a person, everyone (`EVERYONE`, drawn as the
// room's tile when given its room) or the assistant (`ASSISTANT`, drawn with
// the face of the agent that answers), with an optional handle to match on
// and a hint shown after the name.
export interface Mentionable extends MentionPick {
  handle?: string
  hint?: string
  face?: AgentFace
  room?: any
}

// The @ list of a plain-text box: typing "@" and letters before the caret
// opens it over `candidates`; ↑ ↓ move, Enter or Tab picks, Esc closes it
// until the caret leaves that word. A pick puts "@Name " in the text and is
// remembered in `picks`, which turn back into mentions when the text is sent.
export function useMentionPicker(opts: {
  text: Ref<string>
  textarea: () => HTMLTextAreaElement | null | undefined
  candidates: MaybeRefOrGetter<Mentionable[]>
}) {
  const at = ref<{ start: number; query: string } | null>(null)
  const dismissed = ref(-1)
  const active = ref(0)
  const picks = ref<MentionPick[]>([])

  const items = computed(() =>
    at.value ? matchMentions(toValue(opts.candidates), at.value.query) : [],
  )
  const open = computed(
    () => !!at.value && dismissed.value !== at.value.start && items.value.length > 0,
  )

  // Reads the @word at the caret again; called on input, click and caret keys.
  function update() {
    const el = opts.textarea()
    if (!el || el.selectionStart !== el.selectionEnd) {
      at.value = null
      return
    }
    const next = mentionQueryAt(opts.text.value, el.selectionStart ?? opts.text.value.length)
    if (next?.start !== at.value?.start || next?.query !== at.value?.query) active.value = 0
    if (dismissed.value !== next?.start) dismissed.value = -1
    at.value = next
  }

  function pick(item: Mentionable) {
    const el = opts.textarea()
    if (!at.value) return
    const caret = el?.selectionStart ?? opts.text.value.length
    const done = insertMention(opts.text.value, at.value.start, caret, item.label)
    opts.text.value = done.text
    if (!picks.value.some(p => p.userID === item.userID && p.label === item.label)) {
      picks.value = [...picks.value, { userID: item.userID, label: item.label }]
    }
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
        pick(items.value[Math.min(active.value, n - 1)])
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

  // Starts over: no list, and the picks given (an edit's own mentions).
  function reset(initial: MentionPick[] = []) {
    at.value = null
    dismissed.value = -1
    active.value = 0
    picks.value = [...initial]
  }

  return { open, items, active, picks, update, pick, onKeydown, reset }
}

import { defineStore } from 'pinia'
import { computed, markRaw, ref, type Component } from 'vue'

export type ToastKind = 'success' | 'error' | 'warn' | 'info' | 'notification' | 'reminder'

export interface ToastAction {
  label: string
  run: () => unknown
}

export interface ToastInput {
  /** Stable id for an item its owner updates or removes; generated otherwise. */
  id?: string
  kind: ToastKind
  /** The card's icon and hue in place of its kind's, such as a notification's source. */
  icon?: string
  hue?: string
  title: string
  detail?: string
  /** Milliseconds on screen; none, or an error, stays until closed. */
  life?: number
  /** Ahead of every item that does not lead: a prompt waiting for an answer. */
  leads?: boolean
  /** Rendered inside the card under the text, with what `bind` returns. */
  component?: Component
  bind?: () => Record<string, unknown>
  on?: Record<string, (...args: any[]) => unknown>
  action?: ToastAction
  /** Called when the person closes it or its time runs out, never on `remove(id, { silent })`. */
  onClose?: () => unknown
  /** What the item stands for elsewhere, e.g. the PrimeVue message it mirrors. */
  source?: unknown
}

export interface ToastItem extends ToastInput {
  id: string
  count: number
  seq: number
}

interface Timer {
  handle?: ReturnType<typeof setTimeout>
  remaining: number
  startedAt: number
}

let nextID = 0
let nextSeq = 0

// The one stack of toasts the app shows: messages, workflow prompts and
// arriving notifications. A repeat of an item on screen counts up instead of
// adding a card. Timers stop while the stack is paused (hovered or focused).
export const useToastStackStore = defineStore('toastStack', () => {
  const items = ref<ToastItem[]>([])
  const paused = ref(false)
  const timers = new Map<string, Timer>()

  // Leading items first, then the newest first.
  const ordered = computed(() =>
    [...items.value].sort((a, b) => Number(!!b.leads) - Number(!!a.leads) || b.seq - a.seq),
  )

  const lifeOf = (item: ToastInput) => (item.kind === 'error' ? undefined : item.life)

  function arm(id: string, life?: number) {
    disarm(id)
    if (!life || life <= 0) return
    const timer: Timer = { remaining: life, startedAt: Date.now() }
    timers.set(id, timer)
    if (!paused.value) start(id, timer)
  }

  function start(id: string, timer: Timer) {
    timer.startedAt = Date.now()
    timer.handle = setTimeout(() => close(id), timer.remaining)
  }

  function disarm(id: string) {
    const timer = timers.get(id)
    if (timer?.handle) clearTimeout(timer.handle)
    timers.delete(id)
  }

  function push(input: ToastInput): string {
    const same =
      !input.component &&
      items.value.find(
        it =>
          (input.id && it.id === input.id) ||
          (!it.component &&
            it.kind === input.kind &&
            it.title === input.title &&
            (it.detail || '') === (input.detail || '')),
      )

    if (same) {
      same.count++
      same.seq = ++nextSeq
      if (input.source !== undefined) same.source = input.source
      arm(same.id, lifeOf(same))
      return same.id
    }

    const id = input.id ?? `toast-${++nextID}`
    const item: ToastItem = {
      ...input,
      id,
      count: 1,
      seq: ++nextSeq,
      ...(input.component ? { component: markRaw(input.component) } : {}),
    }
    items.value.push(item)
    arm(id, lifeOf(item))
    return id
  }

  function remove(id: string, { silent = false } = {}) {
    const item = items.value.find(it => it.id === id)
    if (!item) return
    disarm(id)
    items.value = items.value.filter(it => it.id !== id)
    if (!silent) item.onClose?.()
  }

  // The person closed it, or its time ran out.
  function close(id: string) {
    remove(id)
  }

  function clear(filter: (item: ToastItem) => boolean = () => true) {
    items.value.filter(filter).forEach(it => remove(it.id, { silent: true }))
  }

  function pause() {
    if (paused.value) return
    paused.value = true
    timers.forEach(timer => {
      if (!timer.handle) return
      clearTimeout(timer.handle)
      timer.handle = undefined
      timer.remaining = Math.max(0, timer.remaining - (Date.now() - timer.startedAt))
    })
  }

  function resume() {
    if (!paused.value) return
    paused.value = false
    timers.forEach((timer, id) => start(id, timer))
  }

  return { items, ordered, paused, push, remove, close, clear, pause, resume }
})

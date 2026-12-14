<template>
  <section
    v-if="items.length"
    ref="region"
    class="toast-tray fixed left-1/2 top-2 z-[1200] flex w-[min(49rem,calc(100vw-1rem))] -translate-x-1/2 flex-col rounded-2xl p-2 shadow-2xl backdrop-blur-xl"
    :aria-label="$t('general.toasts')"
    data-toast-stack
    :data-expanded="expanded || undefined"
    @mouseenter="open"
    @mouseleave="fold"
    @focusin="open"
    @focusout="onFocusOut"
  >
    <!-- Grows open with the fan-out: 42px, the panel's border and an 8px gap
         make the 52px the scroller's cap leaves for it. -->
    <div
      v-if="hasHeader"
      class="grid transition-[grid-template-rows,opacity] duration-[450ms] ease-[cubic-bezier(0.32,0.72,0,1)] motion-reduce:transition-none"
      :class="expanded ? 'grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
      :inert="expanded ? undefined : true"
      data-toast-header-row
    >
      <div class="min-h-0 overflow-hidden">
        <CPanel flush class="pointer-events-auto mb-2 shadow-sm" data-toast-header>
          <div
            class="flex h-[2.625rem] items-center justify-between gap-3 px-3 text-sm text-muted-color"
          >
            <span data-toast-total>
              {{ $t('general.toastStack.total', { n: items.length }, items.length) }}
            </span>
            <Button
              :label="$t('general.toastStack.clearAll')"
              severity="secondary"
              outlined
              size="small"
              data-toast-clear-all
              @click="clearAll"
            />
          </div>
        </CPanel>
      </div>
    </div>
    <!-- Reaches 8px into the tray's padding, room for the cards' shadow and
         ring, and clips to it the same way folded or fanned out: it only
         scrolls once the list stands still and is taller than the window. -->
    <div
      class="pointer-events-auto relative isolate -m-2 overscroll-contain p-2"
      :class="scrollable ? 'overflow-y-auto' : 'overflow-y-hidden'"
      :style="{ maxHeight: `calc(100dvh - ${reserved}px)` }"
      data-toast-scroller
    >
      <TransitionGroup
        tag="div"
        class="relative transition-[height] duration-[450ms] ease-[cubic-bezier(0.32,0.72,0,1)] motion-reduce:transition-none"
        :style="{ height: `${stackHeight}px` }"
        leave-active-class="transition-opacity duration-200"
        leave-to-class="opacity-0"
        @click="onStackClick"
      >
        <!-- The list item itself never moves: TransitionGroup clears the
             transform of an item it animates, so the placement is on the slot. -->
        <div
          v-for="(card, i) in items"
          :key="card.id"
          class="absolute inset-x-0 top-0"
          :style="{ zIndex: items.length - i }"
        >
          <div
            class="transition-[transform,opacity] duration-[450ms] ease-[cubic-bezier(0.32,0.72,0,1)] motion-reduce:transition-none"
            :style="placement(i)"
            :aria-hidden="!expanded && i >= PEEK ? 'true' : undefined"
            data-toast-slot
          >
            <CCard
              :ref="el => measure(card.id, el)"
              role="alert"
              :icon="card.icon || KIND[card.kind].icon"
              :hue="card.hue || KIND[card.kind].hue"
              class="toast-drop overflow-hidden !gap-2 !p-3 !shadow-sm ring-1 transition-[height] duration-[450ms] ease-[cubic-bezier(0.32,0.72,0,1)] motion-reduce:animate-none motion-reduce:transition-none"
              :class="[
                hueOf(card.hue || KIND[card.kind].hue).ring,
                '[&>*]:transition-[opacity,visibility] [&>*]:duration-[450ms] motion-reduce:[&>*]:transition-none',
                { '[&>*]:invisible [&>*]:opacity-0': !expanded && i > 0 },
              ]"
              :style="{ height: cardHeight(card.id, i) }"
              :data-toast="card.kind"
              :data-toast-prompt="card.component ? '' : undefined"
            >
              <template #title>
                <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <span data-toast-title>{{ card.title }}</span>
                  <span
                    v-if="card.count > 1"
                    class="rounded-full bg-emphasis px-2 text-xs font-semibold text-muted-color"
                    data-toast-count
                  >
                    ×{{ card.count }}
                  </span>
                </span>
              </template>
              <template v-if="card.detail" #subtitle>
                <span
                  class="whitespace-pre-line"
                  :class="expanded ? '' : 'line-clamp-3'"
                  data-toast-detail
                >
                  {{ card.detail }}
                </span>
              </template>
              <template #menu>
                <Button
                  icon="pi pi-times"
                  severity="secondary"
                  variant="text"
                  rounded
                  size="small"
                  :aria-label="$t('general.label.close')"
                  data-toast-close
                  @click="stack.close(card.id)"
                />
              </template>
              <template v-if="card.component" #default>
                <component :is="card.component" v-bind="card.bind?.() ?? {}" v-on="card.on ?? {}" />
              </template>
              <template v-if="card.action" #buttons>
                <Button
                  :label="card.action.label"
                  size="small"
                  class="text-sm"
                  data-toast-action
                  @click="runAction(card)"
                />
              </template>
            </CCard>
          </div>
        </div>
      </TransitionGroup>
    </div>
    <!-- On the tray's top-left corner. -->
    <Transition
      enter-active-class="transition-[opacity,transform] duration-300 ease-out motion-reduce:transition-none"
      leave-active-class="transition-[opacity,transform] duration-200 ease-in motion-reduce:transition-none"
      enter-from-class="scale-75 opacity-0"
      leave-to-class="scale-75 opacity-0"
    >
      <span
        v-if="!expanded && items.length > PEEK"
        class="pointer-events-none absolute -start-2 -top-1.5 z-10 rounded-full bg-emphasis px-2 text-xs font-semibold text-color shadow ring-1 ring-surface-200 dark:ring-surface-700"
        data-toast-more
      >
        +{{ items.length - PEEK }}
      </span>
    </Transition>
  </section>
</template>

<script setup lang="ts">
import ToastEventBus from 'primevue/toasteventbus'
import { computed, onBeforeUnmount, onMounted, reactive, ref, toRaw, watch } from 'vue'
import { useToastStackStore, type ToastItem, type ToastKind } from '../../stores/useToastStackStore'
import CCard from '../card/CCard.vue'
import CPanel from '../card/CPanel.vue'
import { hue as hueOf } from '../../utils/hues'
import { resourceKind } from '../../utils/resourceKinds'
import { fromPrimeMessage } from './primeMessage'

// The app's toasts as one deck of cards on a frosted card at the top centre,
// over the top bar's empty middle: the newest in front with up to two peeking
// beneath and a count of the rest, fanned out into a list while hovered or
// focused, when every timer stops. Fanned out, the list keeps inside the
// window and scrolls, under a row with the total and Clear all; folded, a long
// detail shows three lines. A card drops in as it arrives and stands on the
// tray on a ring in its kind's hue. It shows what the stack
// store holds and takes PrimeVue's toast messages into it, so `$toast` and
// `useToast()` both land here.
defineOptions({ name: 'CToastStack' })

const PEEK = 3
const PEEK_OFFSET = 10
const GAP = 8
// A card's border, which scrollHeight leaves out.
const BORDER = 2
// Cards from which the fanned-out list gets its total and Clear all.
const HEADER_FROM = 3

const KIND: Record<ToastKind, { icon: string; hue: string }> = {
  success: { icon: 'pi pi-check', hue: 'green' },
  error: { icon: 'pi pi-exclamation-circle', hue: 'red' },
  warn: { icon: 'pi pi-exclamation-triangle', hue: 'amber' },
  info: { icon: 'pi pi-info-circle', hue: 'blue' },
  notification: resourceKind('system:notification')!,
  reminder: resourceKind('system:reminder')!,
}

const stack = useToastStackStore()
const items = computed(() => stack.ordered)

const hasHeader = computed(() => items.value.length >= HEADER_FROM)

// The window height the scroller leaves out: the tray's 8px off the top and
// bottom, its border and the 8px the scroller reaches into its padding, and
// the header row's 52px.
const reserved = computed(() => (hasHeader.value ? 70 : 18))
const viewport = ref(typeof window === 'undefined' ? 0 : window.innerHeight)
const onResize = () => (viewport.value = window.innerHeight)

const region = ref<HTMLElement>()
const expanded = ref(false)
const heights = reactive<Record<string, number>>({})
const observers = new Map<string, { el: HTMLElement; ro: ResizeObserver }>()

// How long the deck takes to fan out or fold.
const MOTION = 450
// Fanning out, the cards behind the front one grow to a height in pixels, and
// are let go to their own height once there: a height from auto never animates.
const pinned = ref(false)
let unpin: ReturnType<typeof setTimeout> | undefined

// A card's natural height. A card held at a height reads it only when its
// content runs past it; otherwise the height last read stands.
function remeasure(id: string, el: HTMLElement) {
  if (el.style.height && el.scrollHeight <= el.clientHeight) return
  heights[id] = el.scrollHeight + BORDER
}

const scrollable = computed(
  () => expanded.value && !pinned.value && stackHeight.value > viewport.value - reserved.value - 16,
)

function cardHeight(id: string, i: number) {
  if (i === 0) return undefined
  if (!expanded.value) return `${frontHeight.value}px`
  return pinned.value ? `${heights[id] ?? 0}px` : undefined
}

function measure(id: string, card: unknown) {
  const el = ((card as any)?.$el ?? null) as HTMLElement | null
  const known = observers.get(id)
  if (known?.el === el) return
  known?.ro.disconnect()
  observers.delete(id)
  if (!el) return
  remeasure(id, el)
  if (typeof ResizeObserver === 'undefined') return
  const ro = new ResizeObserver(() => remeasure(id, el))
  ro.observe(el)
  observers.set(id, { el, ro })
}

const frontHeight = computed(() => heights[items.value[0]?.id] ?? 0)

const offsets = computed(() => {
  let y = 0
  return items.value.map(card => {
    const at = y
    y += (heights[card.id] ?? 0) + GAP
    return at
  })
})

const stackHeight = computed(() => {
  const n = items.value.length
  if (!n) return 0
  if (expanded.value) return offsets.value[n - 1] + (heights[items.value[n - 1].id] ?? 0)
  return frontHeight.value + (Math.min(n, PEEK) - 1) * PEEK_OFFSET
})

function placement(i: number) {
  if (expanded.value) {
    return { transform: `translateY(${offsets.value[i]}px)` }
  }
  const hidden = i >= PEEK
  const depth = Math.min(i, PEEK - 1)
  return {
    transform: `translateY(${depth * PEEK_OFFSET}px) scale(${1 - depth * 0.05})`,
    transformOrigin: 'bottom center',
    opacity: hidden ? 0 : 1,
    visibility: hidden ? ('hidden' as const) : undefined,
  }
}

function open() {
  if (!expanded.value) {
    pinned.value = true
    clearTimeout(unpin)
    unpin = setTimeout(() => (pinned.value = false), MOTION)
  }
  expanded.value = true
  stack.pause()
}

// Folding starts each card behind the front one from its height in pixels.
function close() {
  if (!pinned.value) {
    items.value.forEach((card, i) => {
      const el = observers.get(card.id)?.el
      if (!el || i === 0) return
      el.style.height = `${heights[card.id] ?? 0}px`
      void el.offsetHeight
    })
  }
  clearTimeout(unpin)
  pinned.value = false
  expanded.value = false
  stack.resume()
}

function fold() {
  if (region.value?.contains(document.activeElement)) return
  close()
}

function onFocusOut(e: FocusEvent) {
  if (region.value?.contains(e.relatedTarget as Node)) return
  if (region.value?.matches(':hover')) return
  close()
}

// A tap fans the deck out on a touch screen, where nothing hovers.
function onStackClick(e: MouseEvent) {
  if (!expanded.value && !(e.target as HTMLElement).closest('button')) open()
}

// Every card but a prompt still waiting for its answer.
function clearAll() {
  stack.items.filter(it => !it.leads).forEach(it => stack.close(it.id))
}

async function runAction(card: ToastItem) {
  stack.remove(card.id, { silent: true })
  await card.action?.run()
}

watch(
  () => items.value.length,
  n => {
    if (n) return
    expanded.value = false
    stack.resume()
  },
)

watch(
  () => items.value.map(c => c.id),
  ids => {
    observers.forEach((o, id) => {
      if (ids.includes(id)) return
      o.ro.disconnect()
      observers.delete(id)
      delete heights[id]
    })
  },
)

const onAdd = (message: any) => {
  // A grouped message belongs to a <Toast group> of its own.
  if (message.group) return
  stack.push(fromPrimeMessage(message))
}
const onRemove = (message: any) => {
  stack.items
    .filter(it => toRaw(it.source) === toRaw(message))
    .forEach(it => stack.remove(it.id, { silent: true }))
}
const onRemoveAll = () => stack.clear(it => it.source !== undefined)

onMounted(() => {
  window.addEventListener('resize', onResize)
  ToastEventBus.on('add', onAdd)
  ToastEventBus.on('remove', onRemove)
  ToastEventBus.on('remove-all-groups', onRemoveAll)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  clearTimeout(unpin)
  ToastEventBus.off('add', onAdd)
  ToastEventBus.off('remove', onRemove)
  ToastEventBus.off('remove-all-groups', onRemoveAll)
  observers.forEach(o => o.ro.disconnect())
  observers.clear()
})
</script>

<style>
/* The frosted card the deck stands on. */
.toast-tray {
  background: color-mix(in srgb, var(--p-text-color) 12%, transparent);
  border: 1px solid var(--p-content-border-color);
}

.toast-drop {
  animation: toast-drop 420ms cubic-bezier(0.2, 0.9, 0.3, 1.15) both;
}

@keyframes toast-drop {
  from {
    opacity: 0;
    transform: translateY(-14px) scale(0.98);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
</style>

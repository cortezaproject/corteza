<template>
  <section
    v-if="items.length"
    ref="region"
    class="pointer-events-none fixed left-1/2 top-2 z-[1200] flex w-[min(48rem,calc(100vw-2rem))] -translate-x-1/2 flex-col gap-2"
    :aria-label="$t('general.toasts')"
    data-toast-stack
    :data-expanded="expanded || undefined"
    @mouseenter="open"
    @mouseleave="fold"
    @focusin="open"
    @focusout="onFocusOut"
  >
    <CPanel
      v-if="expanded && hasHeader"
      flush
      class="pointer-events-auto shrink-0 shadow-xl"
      data-toast-header
    >
      <!-- 42px and the panel's border: the 44px the scroller's cap leaves for it. -->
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
    <div
      class="pointer-events-auto relative"
      :class="expanded ? 'overflow-y-auto overscroll-contain' : ''"
      :style="expanded ? { maxHeight: `calc(100dvh - ${hasHeader ? 68 : 16}px)` } : undefined"
      data-toast-scroller
    >
      <TransitionGroup
        tag="div"
        class="relative transition-[height] duration-300 ease-out motion-reduce:transition-none"
        :style="{ height: `${stackHeight}px` }"
        leave-active-class="transition-opacity duration-200"
        leave-to-class="opacity-0"
        @click="onStackClick"
      >
        <!-- The list item itself never moves: TransitionGroup clears the
             transform of an item it animates, so the placement is on the slot. -->
        <div
          v-for="(card, i) in cards"
          :key="card.id"
          class="absolute inset-x-0 top-0"
          :style="{ zIndex: cards.length - i }"
        >
          <div
            class="transition-[transform,opacity] duration-300 ease-out motion-reduce:transition-none"
            :style="placement(i)"
            :aria-hidden="!expanded && i >= PEEK ? 'true' : undefined"
            data-toast-slot
          >
            <CCard
              :ref="el => measure(card.id, el)"
              role="alert"
              :icon="card.icon || KIND[card.kind].icon"
              :hue="card.hue || KIND[card.kind].hue"
              class="toast-drop overflow-hidden !gap-2 !p-3 !shadow-xl ring-1 transition-[height] duration-300 ease-out motion-reduce:animate-none motion-reduce:transition-none"
              :class="[
                hueOf(card.hue || KIND[card.kind].hue).ring,
                { '[&>*]:invisible': !expanded && i > 0 },
              ]"
              :style="{ height: !expanded && i > 0 ? `${frontHeight}px` : undefined }"
              :data-toast="card.kind"
              :data-toast-prompt="card.component ? '' : undefined"
              :data-toast-group="card.members.length > 1 ? card.members.length : undefined"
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
                  @click="closeCard(card)"
                />
              </template>
              <template v-if="card.component" #default>
                <component :is="card.component" v-bind="card.bind?.() ?? {}" v-on="card.on ?? {}" />
              </template>
              <template v-if="card.action" #buttons>
                <Button
                  :label="card.action.label"
                  size="small"
                  data-toast-action
                  @click="runAction(card)"
                />
              </template>
            </CCard>
          </div>
        </div>
      </TransitionGroup>
    </div>
    <span
      v-if="!expanded && cards.length > PEEK"
      class="pointer-events-none absolute end-4 rounded-full bg-emphasis px-2 text-xs font-semibold text-color shadow"
      :style="{ top: `${stackHeight - 6}px` }"
      data-toast-more
    >
      +{{ cards.length - PEEK }}
    </span>
  </section>
</template>

<script setup lang="ts">
import ToastEventBus from 'primevue/toasteventbus'
import { computed, onBeforeUnmount, onMounted, reactive, ref, toRaw, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  useToastStackStore,
  type ToastAction,
  type ToastItem,
  type ToastKind,
} from '../../stores/useToastStackStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import CCard from '../card/CCard.vue'
import CPanel from '../card/CPanel.vue'
import { hue as hueOf } from '../../utils/hues'
import { resourceKind } from '../../utils/resourceKinds'
import { fromPrimeMessage } from './primeMessage'

// The app's toasts as one deck of cards at the top centre, over the top bar's
// empty middle: the newest in front with up to two peeking beneath and a count
// of the rest, fanned out into a list while hovered or focused, when every
// timer stops. Fanned out, the list keeps inside the window and scrolls, under
// a row with the total and Clear all; folded, a long detail shows three lines.
// Two or more notifications, or reminders, stand as one card that opens their
// panel. A card drops in as it arrives and stands off the bar on a deep shadow
// and a ring in its kind's hue. It shows what the stack store holds and takes
// PrimeVue's toast messages into it, so `$toast` and `useToast()` both land here.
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

// Kinds that stand as one card from two on, and the panel that card opens.
const GROUPED: Partial<Record<ToastKind, string>> = {
  notification: 'notifications',
  reminder: 'reminders',
}

// What one card on screen shows: a stack item, or a group of them.
interface Card extends Omit<ToastItem, 'action'> {
  members: ToastItem[]
  action?: ToastAction
}

const { t } = useI18n()
const stack = useToastStackStore()
const rightSidebar = useRightSidebarStore()
const items = computed(() => stack.ordered)

const cards = computed<Card[]>(() => {
  const byKind = new Map<ToastKind, ToastItem[]>()
  items.value.forEach(it => {
    if (it.leads || !GROUPED[it.kind]) return
    byKind.set(it.kind, [...(byKind.get(it.kind) ?? []), it])
  })

  const out: Card[] = []
  items.value.forEach(it => {
    const members = byKind.get(it.kind)
    if (!members || members.length < 2 || it.leads) {
      out.push({ ...it, members: [it] })
      return
    }
    // The group stands where its newest member would.
    if (members[0] !== it) return
    const n = members.length
    out.push({
      id: `group:${it.kind}`,
      kind: it.kind,
      title: t(`general.toastStack.groups.${it.kind}`, { n }, n),
      detail: members.map(m => m.title).join(' · '),
      count: 1,
      seq: it.seq,
      members,
      action: {
        label: t('general.toastStack.showAll'),
        run: () => rightSidebar.open(GROUPED[it.kind]!),
      },
    })
  })
  return out
})

const hasHeader = computed(() => cards.value.length >= HEADER_FROM)

const region = ref<HTMLElement>()
const expanded = ref(false)
const heights = reactive<Record<string, number>>({})
const observers = new Map<string, { el: HTMLElement; ro: ResizeObserver }>()

// A card's natural height, also while a peeking card is cut to the front one's.
const natural = (el: HTMLElement) => el.scrollHeight + BORDER

function measure(id: string, card: unknown) {
  const el = ((card as any)?.$el ?? null) as HTMLElement | null
  const known = observers.get(id)
  if (known?.el === el) return
  known?.ro.disconnect()
  observers.delete(id)
  if (!el) return
  heights[id] = natural(el)
  if (typeof ResizeObserver === 'undefined') return
  const ro = new ResizeObserver(() => (heights[id] = natural(el)))
  ro.observe(el)
  observers.set(id, { el, ro })
}

const frontHeight = computed(() => heights[cards.value[0]?.id] ?? 0)

const offsets = computed(() => {
  let y = 0
  return cards.value.map(card => {
    const at = y
    y += (heights[card.id] ?? 0) + GAP
    return at
  })
})

const stackHeight = computed(() => {
  const n = cards.value.length
  if (!n) return 0
  if (expanded.value) return offsets.value[n - 1] + (heights[cards.value[n - 1].id] ?? 0)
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
  expanded.value = true
  stack.pause()
}

function fold() {
  if (region.value?.contains(document.activeElement)) return
  expanded.value = false
  stack.resume()
}

function onFocusOut(e: FocusEvent) {
  if (region.value?.contains(e.relatedTarget as Node)) return
  if (region.value?.matches(':hover')) return
  expanded.value = false
  stack.resume()
}

// A tap fans the deck out on a touch screen, where nothing hovers.
function onStackClick(e: MouseEvent) {
  if (!expanded.value && !(e.target as HTMLElement).closest('button')) open()
}

function closeCard(card: Card) {
  card.members.forEach(m => stack.close(m.id))
}

// Every card but a prompt still waiting for its answer.
function clearAll() {
  stack.items.filter(it => !it.leads).forEach(it => stack.close(it.id))
}

async function runAction(card: Card) {
  if (card.members.length > 1) closeCard(card)
  else stack.remove(card.id, { silent: true })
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
  () => cards.value.map(c => c.id),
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
  ToastEventBus.on('add', onAdd)
  ToastEventBus.on('remove', onRemove)
  ToastEventBus.on('remove-all-groups', onRemoveAll)
})

onBeforeUnmount(() => {
  ToastEventBus.off('add', onAdd)
  ToastEventBus.off('remove', onRemove)
  ToastEventBus.off('remove-all-groups', onRemoveAll)
  observers.forEach(o => o.ro.disconnect())
  observers.clear()
})
</script>

<style>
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

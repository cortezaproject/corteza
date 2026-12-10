<template>
  <section
    v-if="items.length"
    ref="region"
    class="pointer-events-none fixed left-1/2 top-2 z-[1200] w-[min(48rem,calc(100vw-2rem))] -translate-x-1/2"
    :aria-label="$t('general.toasts')"
    data-toast-stack
    :data-expanded="expanded || undefined"
    @mouseenter="open"
    @mouseleave="fold"
    @focusin="open"
    @focusout="onFocusOut"
  >
    <TransitionGroup
      tag="div"
      class="pointer-events-auto relative transition-[height] duration-300 ease-out motion-reduce:transition-none"
      :style="{ height: `${stackHeight}px` }"
      leave-active-class="transition-opacity duration-200"
      leave-to-class="opacity-0"
      @click="onStackClick"
    >
      <!-- The list item itself never moves: TransitionGroup clears the
           transform of an item it animates, so the placement is on the slot. -->
      <div
        v-for="(item, i) in items"
        :key="item.id"
        class="absolute inset-x-0 top-0"
        :style="{ zIndex: items.length - i }"
      >
        <div
          class="transition-[transform,opacity] duration-300 ease-out motion-reduce:transition-none"
          :style="placement(i)"
          :aria-hidden="!expanded && i >= PEEK ? 'true' : undefined"
          data-toast-slot
        >
          <CCard
            :ref="card => measure(item.id, card)"
            role="alert"
            :icon="item.icon || KIND[item.kind].icon"
            :hue="item.hue || KIND[item.kind].hue"
            class="toast-drop overflow-hidden !gap-2 !p-3 !shadow-xl ring-1 transition-[height] duration-300 ease-out motion-reduce:animate-none motion-reduce:transition-none"
            :class="hueOf(item.hue || KIND[item.kind].hue).ring"
            :style="{ height: !expanded && i > 0 ? `${frontHeight}px` : undefined }"
            :data-toast="item.kind"
            :data-toast-prompt="item.component ? '' : undefined"
          >
            <template #title>
              <span class="flex flex-wrap items-center gap-x-2 gap-y-1">
                <span data-toast-title>{{ item.title }}</span>
                <span
                  v-if="item.count > 1"
                  class="rounded-full bg-emphasis px-2 text-xs font-semibold text-muted-color"
                  data-toast-count
                >
                  ×{{ item.count }}
                </span>
              </span>
            </template>
            <template v-if="item.detail" #subtitle>
              <span class="whitespace-pre-line" data-toast-detail>{{ item.detail }}</span>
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
                @click="stack.close(item.id)"
              />
            </template>
            <template v-if="item.component" #default>
              <component :is="item.component" v-bind="item.bind?.() ?? {}" v-on="item.on ?? {}" />
            </template>
            <template v-if="item.action" #buttons>
              <Button
                :label="item.action.label"
                size="small"
                data-toast-action
                @click="runAction(item)"
              />
            </template>
          </CCard>
        </div>
      </div>
    </TransitionGroup>
  </section>
</template>

<script setup lang="ts">
import ToastEventBus from 'primevue/toasteventbus'
import { computed, onBeforeUnmount, onMounted, reactive, ref, toRaw, watch } from 'vue'
import { useToastStackStore, type ToastItem, type ToastKind } from '../../stores/useToastStackStore'
import CCard from '../card/CCard.vue'
import { hue as hueOf } from '../../utils/hues'
import { resourceKind } from '../../utils/resourceKinds'
import { fromPrimeMessage } from './primeMessage'

// The app's toasts as one deck of cards at the top centre, over the top bar's
// empty middle: the newest in front with up to two peeking beneath, fanned out
// into a list while hovered or focused, when every timer stops. A card drops
// in as it arrives and stands off the bar on a deep shadow and a ring in its
// kind's hue. It shows what the stack store holds and
// takes PrimeVue's toast messages into it, so `$toast` and `useToast()` both
// land here.
defineOptions({ name: 'CToastStack' })

const PEEK = 3
const PEEK_OFFSET = 10
const GAP = 8
// A card's border, which scrollHeight leaves out.
const BORDER = 2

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

const frontHeight = computed(() => heights[items.value[0]?.id] ?? 0)

const offsets = computed(() => {
  let y = 0
  return items.value.map(item => {
    const at = y
    y += (heights[item.id] ?? 0) + GAP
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

async function runAction(item: ToastItem) {
  stack.remove(item.id, { silent: true })
  await item.action?.run()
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
  () => items.value.map(it => it.id),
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

<template>
  <div
    ref="root"
    class="c-editor-sections flex flex-col min-w-0"
    :class="{ 'h-full min-h-0': filled }"
    data-editor-sections
  >
    <div
      :class="
        filled
          ? 'flex-1 min-h-0 overflow-y-auto -mx-4 px-4 md:-mx-6 md:px-6 -mb-4 pb-4 md:-mb-6 md:pb-6'
          : undefined
      "
      :data-editor-sections-scroller="filled ? '' : undefined"
    >
      <div class="c-editor-sections__row">
        <nav
          v-if="showRail"
          class="c-editor-sections__rail flex-col gap-1.5 w-64 shrink-0 mr-6 self-start max-h-full overflow-y-auto bg-surface border border-surface rounded-xl p-2"
          :class="filled ? 'sticky top-0' : 'sticky top-4 md:top-6'"
          :aria-label="$t('general.editor.sections')"
          data-editor-sections-rail
        >
          <button
            v-for="section in sections"
            :key="section.id"
            type="button"
            class="w-full flex items-center gap-3 min-h-10 py-1.5 px-2 rounded-lg border text-left text-sm transition-colors"
            :class="
              section.id === activeID
                ? 'bg-emphasis border-surface font-semibold'
                : 'border-transparent text-muted-color hover:bg-emphasis'
            "
            :aria-current="section.id === activeID ? 'true' : undefined"
            :data-editor-sections-item="section.id"
            @click="jump(section.id)"
          >
            <span
              v-if="section.icon"
              class="w-7 h-7 rounded-md grid place-items-center shrink-0 text-xs"
              :class="section.id === activeID ? 'bg-primary text-primary-contrast' : 'bg-emphasis'"
            >
              <i :class="section.icon" />
            </span>
            <span
              class="min-w-0 whitespace-normal break-words leading-tight"
              :class="section.id === activeID ? 'text-primary' : undefined"
            >
              {{ section.title }}
            </span>
          </button>
        </nav>

        <div
          class="c-editor-sections__cards min-w-0 flex flex-col gap-4"
          :class="{ 'c-editor-sections__cards--railed': showRail }"
          data-editor-sections-content
        >
          <div
            v-if="$slots.toolbar"
            ref="toolbar"
            class="body-bg sticky top-0 z-10 shrink-0 pb-4 -mb-4"
            data-editor-sections-toolbar
          >
            <slot name="toolbar" />
          </div>
          <slot />
        </div>

        <div
          v-if="showRail"
          class="c-editor-sections__balance"
          aria-hidden="true"
          data-editor-sections-balance
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  provide,
  ref,
  shallowRef,
  useSlots,
} from 'vue'
import { editorSectionsKey, type EditorSectionEntry } from './context'

// An editor's stack of CEditorSection cards with a rail that names each
// section, jumps to it and marks the one in view. The rail shows from
// `minSections` sections. The cards take the list column of CViewContainer,
// so an editor lines up with its list: up to 1392px with no rail, or, once
// the stack is 1549px wide, up to 1296px centred, between the rail (240px
// plus its 22.5px gap) and an empty column as wide when there is one. With
// `fill` or a `toolbar` slot the stack fills its parent's height and scrolls
// on its own: the scroller spans the rail and the page padding, so the wheel
// works anywhere on the page. The toolbar (a CEditorToolbar) heads the cards
// and the rail starts level with it; both stay put while the cards scroll. "In view" is
// measured against the nearest scrolling ancestor of the sections, so the
// stack works in a page, in a scrolling tab panel and under a toolbar alike.
const props = defineProps({
  minSections: { type: Number, default: 2 },
  // Fill a fixed-height parent and scroll the sections on their own, with or
  // without a toolbar; a toolbar slot implies it
  fill: { type: Boolean, default: false },
})

const slots = useSlots()
const filled = computed(() => props.fill || !!slots.toolbar)

// How far a section's top may scroll above the scroller's top edge, or sit
// above its bottom edge, and still count as a header in view.
const HEADER = 32

const root = ref<HTMLElement | null>(null)
const toolbar = ref<HTMLElement | null>(null)
const sections = shallowRef<EditorSectionEntry[]>([])
const activeID = ref<string | null>(null)

const showRail = computed(() => sections.value.length >= props.minSections)

let scroller: HTMLElement | null = null
// A section picked in the rail stays current until the reader scrolls by hand,
// so a section picked while a lower header is in view is still the one marked.
let pickedID: string | null = null

const domOrder = (a: EditorSectionEntry, b: EditorSectionEntry) => {
  if (!a.el.value || !b.el.value) return 0
  return a.el.value.compareDocumentPosition(b.el.value) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1
}

provide(editorSectionsKey, {
  register(entry) {
    const rest = sections.value.filter(s => s.id !== entry.id)
    sections.value = [...rest, entry].sort(domOrder)
    nextTick(() => {
      bind()
      update()
    })
  },
  unregister(id) {
    sections.value = sections.value.filter(s => s.id !== id)
    if (activeID.value === id) activeID.value = null
    nextTick(update)
  },
  currentID: computed(() => (showRail.value ? activeID.value : null)),
})

const findScroller = (el: HTMLElement | null): HTMLElement | null => {
  for (let node = el?.parentElement; node; node = node.parentElement) {
    const { overflowY } = getComputedStyle(node)
    if (overflowY === 'auto' || overflowY === 'scroll') return node
  }
  return null
}

function update() {
  const list = sections.value
  if (!list.length) {
    activeID.value = null
    return
  }

  // The first section whose header is in view; while a long section fills the
  // view with no header showing, that section.
  const box = scroller?.getBoundingClientRect()
  const top = (box ? box.top : 0) + (toolbar.value?.offsetHeight ?? 0) - HEADER
  const bottom = (box ? box.bottom : window.innerHeight) - HEADER
  const tops = list.map(s => s.el.value?.getBoundingClientRect().top ?? -Infinity)
  const next = tops.findIndex(t => t >= top)
  let index = list.length - 1
  if (next === 0) index = 0
  else if (next > 0) index = tops[next] <= bottom ? next : next - 1
  const current = list[index].id

  if (pickedID) {
    if (current === pickedID || !list.some(s => s.id === pickedID)) pickedID = null
    else return
  }
  activeID.value = current
}

function jump(id: string) {
  const entry = sections.value.find(s => s.id === id)
  if (!entry?.el.value) return
  pickedID = id
  activeID.value = id
  entry.el.value.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const release = () => {
  pickedID = null
}

const MANUAL = ['wheel', 'touchstart', 'keydown'] as const
let bound: HTMLElement | Window | null = null

// Listens on the scroller around the sections: the nearest scrolling ancestor
// of the first one, which is the page's unless the content scrolls itself.
function bind() {
  const first = sections.value[0]?.el.value
  scroller = (first && findScroller(first)) || findScroller(root.value)
  const next = scroller ?? window
  if (next === bound) return
  unbind()
  next.addEventListener('scroll', update, { passive: true })
  MANUAL.forEach(e => next.addEventListener(e, release, { passive: true }))
  bound = next
}

function unbind() {
  bound?.removeEventListener('scroll', update)
  MANUAL.forEach(e => bound?.removeEventListener(e, release))
  bound = null
}

// The toolbar's height, gap included, is how far below the scroller's top a
// card jumped to from the rail lands.
let toolbarObserver: ResizeObserver | null = null

function measureToolbar() {
  root.value?.style.setProperty(
    '--editor-sections-toolbar',
    `${toolbar.value?.offsetHeight ?? 0}px`,
  )
}

onMounted(() => {
  bind()
  update()
  if (toolbar.value) {
    measureToolbar()
    if (typeof ResizeObserver !== 'undefined') {
      toolbarObserver = new ResizeObserver(measureToolbar)
      toolbarObserver.observe(toolbar.value)
    }
  }
})

onBeforeUnmount(() => {
  unbind()
  toolbarObserver?.disconnect()
})

defineExpose({ activeID, jump })
</script>

<style>
.c-editor-sections {
  container-type: inline-size;
}
/* A card jumped to from the rail lands below the sticky toolbar */
.c-editor-sections__cards:has(> [data-editor-sections-toolbar]) [data-editor-section] {
  scroll-margin-top: var(--editor-sections-toolbar, 5rem);
}
.c-editor-sections__row {
  display: flex;
  min-width: 0;
}
.c-editor-sections__rail,
.c-editor-sections__balance {
  display: none;
}
.c-editor-sections__cards {
  flex: none;
  width: min(1392px, 100%);
  margin-inline: auto;
}
@container (min-width: 1549px) {
  .c-editor-sections__rail {
    display: flex;
    margin-left: auto;
  }
  .c-editor-sections__balance {
    display: block;
    flex: none;
    width: 262.5px;
    margin-right: auto;
  }
  .c-editor-sections__cards {
    width: min(1296px, 100% - 525px);
  }
  .c-editor-sections__cards--railed {
    margin-inline: 0;
  }
}
</style>

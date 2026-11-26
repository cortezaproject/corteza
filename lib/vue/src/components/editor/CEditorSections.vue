<template>
  <div
    ref="root"
    class="c-editor-sections flex flex-col min-w-0"
    :class="{ 'h-full min-h-0': filled }"
    :style="hasViews ? { '--editor-sections-aside': `${aside}px` } : undefined"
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
      <div
        class="c-editor-sections__row"
        :class="{ 'c-editor-sections__row--views': hasViews, 'h-full': !!view }"
      >
        <nav
          v-if="showRail"
          ref="rail"
          class="c-editor-sections__rail flex-col gap-1.5 w-64 shrink-0 me-6 self-start overflow-y-auto bg-surface border border-surface rounded-xl p-2"
          :class="
            filled
              ? 'c-editor-sections__rail--filled sticky top-0'
              : 'c-editor-sections__rail--paged sticky top-4 md:top-6'
          "
          :aria-label="$t('general.editor.sections')"
          data-editor-sections-rail
        >
          <template v-for="(section, index) in sections" :key="section.id">
            <div
              v-if="showGroups && (index === 0 || section.group !== sections[index - 1].group)"
              class="c-editor-sections__group"
              :class="{ 'c-editor-sections__group--ruled border-t border-surface': index > 0 }"
              data-editor-sections-group
            >
              {{ section.group || $t('general.editor.configure') }}
            </div>
            <button
              type="button"
              class="group w-full flex items-center gap-3 min-h-10 py-1.5 px-2 rounded-lg border text-start text-sm transition-colors"
              :class="
                isCurrent(section.id)
                  ? 'bg-emphasis border-surface font-semibold'
                  : 'border-transparent text-muted-color hover:bg-emphasis'
              "
              :aria-current="isCurrent(section.id) ? 'true' : undefined"
              :data-editor-sections-item="section.id"
              @click="pick(section.id)"
            >
              <span
                v-if="section.icon"
                class="w-7 h-7 rounded-md grid place-items-center shrink-0 text-xs transition-colors"
                :class="isCurrent(section.id) ? 'bg-primary text-primary-contrast' : RESTING_TILE"
              >
                <i :class="section.icon" />
              </span>
              <span
                class="min-w-0 whitespace-normal break-words leading-tight"
                :class="isCurrent(section.id) ? 'text-primary' : undefined"
              >
                {{ section.title }}
              </span>
              <span
                v-if="section.attention"
                class="w-1.5 h-1.5 rounded-full bg-amber-500 shrink-0"
                role="img"
                :aria-label="$t('general.editor.needsAttention')"
                data-editor-sections-attention
              />
            </button>
          </template>

          <template v-if="hasViews">
            <div
              class="c-editor-sections__group c-editor-sections__group--ruled border-t border-surface"
              data-editor-sections-group
            >
              {{ $t('general.editor.operate') }}
            </div>
            <button
              v-for="item in views"
              :key="item.id"
              type="button"
              class="group w-full flex items-center gap-3 min-h-10 py-1.5 px-2 rounded-lg border text-start text-sm transition-colors"
              :class="
                item.id === view
                  ? 'bg-emphasis border-surface font-semibold'
                  : 'border-transparent text-muted-color hover:bg-emphasis'
              "
              :aria-current="item.id === view ? 'page' : undefined"
              :data-editor-sections-view="item.id"
              @click="emit('update:view', item.id)"
            >
              <span
                v-if="item.icon"
                class="w-7 h-7 rounded-md grid place-items-center shrink-0 text-xs transition-colors"
                :class="item.id === view ? 'bg-primary text-primary-contrast' : RESTING_TILE"
              >
                <i :class="item.icon" />
              </span>
              <span
                class="min-w-0 whitespace-normal break-words leading-tight"
                :class="item.id === view ? 'text-primary' : undefined"
              >
                {{ item.title }}
              </span>
            </button>
          </template>
        </nav>

        <div
          class="c-editor-sections__cards min-w-0 flex flex-col gap-4"
          :class="{
            'c-editor-sections__cards--railed': showRail,
          }"
          data-editor-sections-content
        >
          <div
            v-if="$slots.toolbar"
            v-show="!view"
            ref="toolbar"
            class="body-bg sticky top-0 z-10 shrink-0 pb-4 -mb-4"
            data-editor-sections-toolbar
          >
            <slot name="toolbar" />
          </div>
          <div v-show="!view" class="contents" data-editor-sections-cards>
            <slot />
          </div>
          <div
            v-if="view && openView?.bare"
            class="flex min-h-0 flex-1 flex-col"
            :data-editor-sections-view-panel="view"
          >
            <slot :name="`view-${view}`" />
          </div>
          <CPanel
            v-else-if="view"
            fill
            current
            :flush="openView?.flush"
            :icon="openView?.icon"
            :title="openView?.title"
            :description="openView?.description"
            class="flex-1"
            :data-editor-sections-view-panel="view"
          >
            <slot :name="`view-${view}`" />
          </CPanel>
        </div>

        <div
          v-if="showRail && !hasViews"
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
  watch,
  type PropType,
} from 'vue'
import { editorSectionsKey, type EditorSectionEntry, type EditorSectionsView } from './context'
import CPanel from '../card/CPanel.vue'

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
  // Rail entries under the sections that each swap the cards and the toolbar
  // for the `view-<id>` slot, drawn in a card headed by the view's icon,
  // title and description; the rail then always shows, with the sections'
  // groups (Configure where a section names none) and Operate, beside the
  // cards from 1000px and above them below that
  views: { type: Array as PropType<EditorSectionsView[]>, default: () => [] },
  // Width in px of the page's own column right of the stack (a preview, a
  // chat): with views the rail and cards sit where they would on a page that
  // wide with no such column, the cards narrowed only to clear it
  aside: { type: Number, default: 0 },
  // The open view's id; null shows the sections
  view: { type: String as PropType<string | null>, default: null },
  // Each section keeps its header pinned under the toolbar while its body
  // scrolls by: the section spanning the line under the toolbar is current
  pinnedHeaders: { type: Boolean, default: false },
})

// A rail entry's tile: grey, filled in the primary colour while its row is
// hovered, as the current entry's is.
const RESTING_TILE = 'bg-emphasis group-hover:bg-primary group-hover:text-primary-contrast'

const emit = defineEmits<{ 'update:view': [id: string | null] }>()

const slots = useSlots()
const filled = computed(() => props.fill || !!slots.toolbar)
const hasViews = computed(() => props.views.length > 0)
// The open view, headed in the cards' own look: its icon and title in the
// current colours, as the section in view has them, and its description.
const openView = computed(() => props.views.find(v => v.id === props.view) || null)
// Rail headings show with views or once a section names its group.
const showGroups = computed(() => hasViews.value || sections.value.some(s => s.group))

// How far a section's top may scroll above the scroller's top edge, or sit
// above its bottom edge, and still count as a header in view.
const HEADER = 32

const root = ref<HTMLElement | null>(null)
const toolbar = ref<HTMLElement | null>(null)
const rail = ref<HTMLElement | null>(null)
const sections = shallowRef<EditorSectionEntry[]>([])
const activeID = ref<string | null>(null)

const showRail = computed(() => hasViews.value || sections.value.length >= props.minSections)

// A section is marked current only while the sections, not a view, are open.
const isCurrent = (id: string) => !props.view && id === activeID.value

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
  currentID: computed(() => (showRail.value && !props.view ? activeID.value : null)),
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
  // view with no header showing, that section. With pinned headers, the first
  // section not yet scrolled wholly past the line under the toolbar.
  const box = scroller?.getBoundingClientRect()
  const line = (box ? box.top : 0) + (toolbar.value?.offsetHeight ?? 0)
  const top = line - HEADER
  const bottom = (box ? box.bottom : window.innerHeight) - HEADER
  const rects = list.map(s => s.el.value?.getBoundingClientRect())
  let index = list.length - 1
  if (props.pinnedHeaders) {
    const spanning = rects.findIndex(r => (r?.bottom ?? -Infinity) > line)
    if (spanning >= 0) index = spanning
  } else {
    const tops = rects.map(r => r?.top ?? -Infinity)
    const next = tops.findIndex(t => t >= top)
    if (next === 0) index = 0
    else if (next > 0) index = tops[next] <= bottom ? next : next - 1
  }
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

// A section picked while a view is open closes the view first.
function pick(id: string) {
  if (!props.view) return jump(id)
  emit('update:view', null)
  nextTick(() => {
    bind()
    jump(id)
  })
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
  if (scroller) observer?.observe(scroller)
  measure()
  next.addEventListener('scroll', update, { passive: true })
  MANUAL.forEach(e => next.addEventListener(e, release, { passive: true }))
  bound = next
}

function unbind() {
  bound?.removeEventListener('scroll', update)
  MANUAL.forEach(e => bound?.removeEventListener(e, release))
  bound = null
}

// The toolbar's height, gap included, and on a narrow stack the pinned rail's
// above it, are how far below the scroller's top a card jumped to lands. The
// scroller's visible height caps the rail, which scrolls on its own past it.
let observer: ResizeObserver | null = null

function measure() {
  root.value?.style.setProperty(
    '--editor-sections-viewport',
    `${scroller?.clientHeight || window.innerHeight}px`,
  )
  root.value?.style.setProperty(
    '--editor-sections-toolbar',
    `${toolbar.value?.offsetHeight ?? 0}px`,
  )
  root.value?.style.setProperty('--editor-sections-rail', `${rail.value?.offsetHeight ?? 0}px`)
}

// A one-line rail (on a phone) wider than its strip scrolls sideways to show
// the current entry; a rail that fits or wraps has nothing to scroll.
function revealCurrent() {
  const strip = rail.value
  const id = activeID.value
  if (!strip || !id || strip.scrollWidth <= strip.clientWidth) return
  const item = strip.querySelector<HTMLElement>(`[data-editor-sections-item="${id}"]`)
  if (!item) return
  const box = strip.getBoundingClientRect()
  const at = item.getBoundingClientRect()
  const pad = 8
  if (at.left < box.left + pad) strip.scrollLeft -= box.left + pad - at.left
  else if (at.right > box.right - pad) strip.scrollLeft += at.right - (box.right - pad)
}

watch(activeID, () => nextTick(revealCurrent))

onMounted(() => {
  if (typeof ResizeObserver !== 'undefined') {
    observer = new ResizeObserver(measure)
    if (toolbar.value) observer.observe(toolbar.value)
    if (rail.value) observer.observe(rail.value)
  }
  bind()
  update()
  measure()
})

onBeforeUnmount(() => {
  unbind()
  observer?.disconnect()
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
/* The rail is no taller than the scroller's visible height, less its sticky
   top and the padding below it */
.c-editor-sections__rail--filled {
  max-height: calc(var(--editor-sections-viewport, 100vh) - 1rem);
}
.c-editor-sections__rail--paged {
  max-height: calc(var(--editor-sections-viewport, 100vh) - 2rem);
}
@media (min-width: 768px) {
  .c-editor-sections__rail--filled {
    max-height: calc(var(--editor-sections-viewport, 100vh) - 1.5rem);
  }
  .c-editor-sections__rail--paged {
    max-height: calc(var(--editor-sections-viewport, 100vh) - 3rem);
  }
}
.c-editor-sections__cards {
  flex: none;
  width: min(1392px, 100%);
  margin-inline: auto;
}
@container (min-width: 1549px) {
  .c-editor-sections__rail {
    display: flex;
    margin-inline-start: auto;
  }
  .c-editor-sections__balance {
    display: block;
    flex: none;
    width: 262.5px;
    margin-inline-end: auto;
  }
  .c-editor-sections__cards {
    width: min(1296px, 100% - 525px);
  }
  .c-editor-sections__cards--railed {
    margin-inline: 0;
  }
}
/* With views the rail always shows: a wrapping row pinned above the cards,
   the toolbar pinned under it, then from 1000px a column beside them, placed
   as the rail above places it on a stack as wide as this one plus the aside
   column, the cards filling the rest of this one. Its outline in the page
   colour hides cards scrolling under its corners and the gap below it. */
@container (max-width: 999.98px) {
  .c-editor-sections__row--views {
    flex-direction: column;
    gap: 1rem;
  }
  .c-editor-sections__row--views > .c-editor-sections__rail {
    display: flex;
    flex-direction: row;
    flex-wrap: wrap;
    align-self: stretch;
    width: auto;
    margin-inline-end: 0;
    z-index: 20;
    outline: 1rem solid var(--body-bg);
  }
  .c-editor-sections__row--views > .c-editor-sections__rail > button {
    width: auto;
  }
  .c-editor-sections__row--views [data-editor-sections-toolbar] {
    top: calc(var(--editor-sections-rail, 0px) + 1rem);
  }
  .c-editor-sections__row--views [data-editor-section] {
    scroll-margin-top: calc(var(--editor-sections-rail, 0px) + 1rem);
  }
  .c-editor-sections__row--views
    .c-editor-sections__cards:has(> [data-editor-sections-toolbar])
    [data-editor-section] {
    scroll-margin-top: calc(
      var(--editor-sections-rail, 0px) + 1rem + var(--editor-sections-toolbar, 5rem)
    );
  }
  .c-editor-sections__row--views > .c-editor-sections__cards {
    flex: 1 1 auto;
    width: 100%;
  }
}
/* On a phone the rail is one line that scrolls sideways, shadowed at an edge
   only while entries lie past it */
@media (max-width: 639.98px) {
  .c-editor-sections__row--views > .c-editor-sections__rail {
    flex-wrap: nowrap;
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: none;
    background:
      linear-gradient(to right, var(--p-content-background) 30%, transparent) left / 2rem 100%
        no-repeat local,
      linear-gradient(to left, var(--p-content-background) 30%, transparent) right / 2rem 100%
        no-repeat local,
      radial-gradient(farthest-side at 0 50%, rgb(0 0 0 / 0.2), transparent) left / 0.75rem 100%
        no-repeat scroll,
      radial-gradient(farthest-side at 100% 50%, rgb(0 0 0 / 0.2), transparent) right / 0.75rem 100%
        no-repeat scroll,
      var(--p-content-background);
  }
  .c-editor-sections__row--views > .c-editor-sections__rail::-webkit-scrollbar {
    display: none;
  }
  .c-editor-sections__row--views > .c-editor-sections__rail > button {
    flex: none;
  }
  .c-editor-sections__row--views > .c-editor-sections__rail > button > span:last-child {
    white-space: nowrap;
  }
}
@container (min-width: 1000px) {
  .c-editor-sections__row--views {
    --page: calc(100cqw + var(--editor-sections-aside, 0px));
    --lead: max(0px, (var(--page) - 1821px) / 2);
  }
  .c-editor-sections__row--views > .c-editor-sections__rail {
    display: flex;
    flex-direction: column;
    flex-wrap: nowrap;
    align-self: flex-start;
    margin-inline-start: var(--lead);
    position: sticky;
  }
  .c-editor-sections__row--views > .c-editor-sections__cards {
    flex: none;
    width: min(1296px, 100cqw - var(--lead) - 262.5px);
    margin-inline: 0;
  }
}
.c-editor-sections__group {
  display: none;
}
@container (min-width: 1000px) {
  .c-editor-sections__group {
    display: block;
    padding: 0.25rem 0.5rem;
    font-size: 0.75rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--p-text-muted-color);
  }
  .c-editor-sections__group--ruled {
    margin-top: 0.25rem;
    padding-top: 0.75rem;
  }
}
</style>

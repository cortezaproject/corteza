<template>
  <div class="flex flex-col min-h-0">
    <CInputSearch
      v-if="searchPlaceholder"
      v-model="query"
      :placeholder="searchPlaceholder"
      size="small"
      class="my-2 shrink-0"
      data-testid="grouped-nav-search"
    />

    <nav ref="nav" class="flex flex-col flex-1 min-h-0 overflow-y-auto" data-grouped-nav>
      <div
        v-for="group in shown"
        :key="group.key"
        :class="{ 'mt-auto': group.foot }"
        :data-nav-group="group.key"
      >
        <div
          v-if="group.label"
          class="flex items-baseline justify-between gap-2 px-2 pt-4 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
          data-nav-part="heading"
        >
          <span>{{ group.label }}</span>
          <span
            v-if="group.count !== undefined"
            class="tracking-normal font-semibold tabular-nums"
            data-nav-part="count"
          >
            {{ group.count }}
          </span>
        </div>
        <template v-for="(item, i) in group.items" :key="item.key">
          <CGroupedNavRow
            :item="item"
            :hue="group.hue || 'gray'"
            :current-key="current"
            :expanded-keys="expanded"
            :force-open="!!query.trim()"
            @select="emit('select', $event)"
            @toggle="toggle"
          />
          <div
            v-if="i < group.items.length - 1"
            class="h-2.5 ms-[22px] border-s-2 border-surface"
            data-nav-part="rail"
          />
        </template>
      </div>

      <p
        v-if="query && !shown.length"
        class="px-3 py-4 text-sm text-muted-color"
        data-nav-part="no-results"
      >
        {{ noResultsLabel }}
      </p>
    </nav>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useTemplateRef, watch } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import CInputSearch from '../input/CInputSearch.vue'
import CGroupedNavRow from './CGroupedNavRow.vue'

// A section's navigation drawn the way a project step's menu is: groups under
// uncoloured uppercase headings, a count beside a heading that has one, each
// row an icon tile in its group's hue (an item's own hue wins; a `bare` item's
// icon has no tile) with a rail
// between the rows of a group. A row may carry rows nested under it. The current row is the theme's highlight with a solid tile;
// every other tile is soft. An item with `to` is a router link, one without a
// button that only emits `select`. With a search placeholder a search box
// heads the nav: a match keeps the rows above it and everything under it, and
// a heading that matches keeps its group, and every row it keeps is unfolded.
// Rows nested under another start folded, except those on the way to the
// current row; a fold made by hand holds. A foot group sits at the bottom of a
// nav given more height than its rows take. The current row is scrolled into
// view when the nav opens and whenever it changes.
defineOptions({ name: 'CGroupedNav' })

export interface GroupedNavItem {
  key: string
  label: string
  /** No icon and no image: the row has no tile. */
  icon?: string
  hue?: string
  /** The icon drawn bare, with no tile behind it and no hue of the group's. */
  bare?: boolean
  /** An image drawn in the tile in place of the icon. */
  image?: string
  /** The image fills the tile edge to edge, as a logo on its own ground does. */
  fill?: boolean
  to?: RouteLocationRaw
  /** Greyed and inert: listed, but it cannot be opened. */
  disabled?: boolean
  /** Text the search matches besides the label, a handle say. */
  search?: string
  /** A square chip after the label in the theme's primary: what @Human itself provides. */
  brand?: { label: string; icon?: string }
  children?: GroupedNavItem[]
}

export interface GroupedNavGroup {
  key: string
  /** No label: the rows open the nav without a heading. */
  label?: string
  hue?: string
  count?: number
  /** Sits at the nav's foot while the rows above leave room. */
  foot?: boolean
  items: GroupedNavItem[]
}

const props = withDefaults(
  defineProps<{
    groups: GroupedNavGroup[]
    /** The key of the item the viewer is on. */
    current?: string
    searchPlaceholder?: string
    noResultsLabel?: string
  }>(),
  { current: '', searchPlaceholder: '', noResultsLabel: '' },
)

const emit = defineEmits<{ select: [item: GroupedNavItem] }>()

const query = ref('')

const matches = (text: string | undefined, q: string) => (text || '').toLowerCase().includes(q)

function keep(items: GroupedNavItem[], q: string): GroupedNavItem[] {
  return items.flatMap(item => {
    if (matches(item.label, q) || matches(item.search, q)) return [item]
    const children = keep(item.children || [], q)
    return children.length ? [{ ...item, children }] : []
  })
}

const shown = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return props.groups
  return props.groups.flatMap(group => {
    if (matches(group.label, q)) return [group]
    const items = keep(group.items, q)
    return items.length ? [{ ...group, items }] : []
  })
})

const expanded = ref(new Set<string>())

function toggle(key: string) {
  const next = new Set(expanded.value)
  if (!next.delete(key)) next.add(key)
  expanded.value = next
}

// The keys of the rows above `key`, or null when no row has it.
function pathTo(items: GroupedNavItem[], key: string): string[] | null {
  for (const item of items) {
    if (item.key === key) return []
    const below = pathTo(item.children || [], key)
    if (below) return [item.key, ...below]
  }
  return null
}

// Unfolds the way to the current row once per row, waiting for the groups to
// hold it, so a later fold of that path holds.
let revealed = ''
watch(
  [() => props.current, () => props.groups],
  () => {
    if (!props.current || props.current === revealed) return
    for (const group of props.groups) {
      const path = pathTo(group.items, props.current)
      if (!path) continue
      revealed = props.current
      if (path.length) expanded.value = new Set([...expanded.value, ...path])
      return
    }
  },
  { immediate: true },
)

const nav = useTemplateRef<HTMLElement>('nav')

async function revealCurrent() {
  await nextTick()
  nav.value?.querySelector('[aria-current="page"]')?.scrollIntoView?.({ block: 'nearest' })
}

onMounted(revealCurrent)
watch(() => props.current, revealCurrent)
</script>

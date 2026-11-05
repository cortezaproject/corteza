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
          class="flex items-baseline justify-between gap-2 px-3 pt-4 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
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
            @select="emit('select', $event)"
          />
          <div
            v-if="i < group.items.length - 1"
            class="h-2.5 ml-[27px] border-l-2 border-surface"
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
import type { LabelSet } from '../label/labels'

// A section's navigation drawn the way a project step's menu is: groups under
// uncoloured uppercase headings, a count beside a heading that has one, each
// row an icon tile in its group's hue (an item's own hue wins) with a rail
// between the rows of a group. A row may carry labels under its name and rows
// nested under it, drawn compact. The current row is teal with a solid tile;
// every other tile is soft. An item with `to` is a router link, one without a
// button that only emits `select`. With a search placeholder a search box
// heads the nav: a match keeps the rows above it and everything under it, and
// a heading that matches keeps its group. A foot group sits at the bottom of a
// nav given more height than its rows take. The current row is scrolled into
// view when the nav opens and whenever it changes.
defineOptions({ name: 'CGroupedNav' })

export interface GroupedNavItem {
  key: string
  label: string
  /** No icon and no image: the row has no tile. */
  icon?: string
  hue?: string
  /** An image drawn in the tile in place of the icon. */
  image?: string
  to?: RouteLocationRaw
  labels?: LabelSet
  projectID?: string | number | null
  /** Text the search matches besides the label, a handle say. */
  search?: string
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

const nav = useTemplateRef<HTMLElement>('nav')

async function revealCurrent() {
  await nextTick()
  nav.value?.querySelector('[aria-current="page"]')?.scrollIntoView?.({ block: 'nearest' })
}

onMounted(revealCurrent)
watch(() => props.current, revealCurrent)
</script>

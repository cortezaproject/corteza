<template>
  <nav ref="nav" class="flex flex-col" data-grouped-nav>
    <div v-for="group in groups" :key="group.key" :data-nav-group="group.key">
      <div
        v-if="group.label"
        class="px-3 pt-4 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
        data-nav-part="heading"
      >
        {{ group.label }}
      </div>
      <template v-for="(item, i) in group.items" :key="item.key">
        <component
          :is="item.to ? RouterLink : 'button'"
          v-bind="item.to ? { to: item.to } : { type: 'button' }"
          class="w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-left transition-colors"
          :class="
            isCurrent(item)
              ? 'bg-teal-50 border-teal-200 dark:bg-teal-950/30 dark:border-teal-800/60'
              : 'border-transparent hover:bg-emphasis'
          "
          :aria-current="isCurrent(item) ? 'page' : undefined"
          :data-nav-item="item.key"
          @click="emit('select', item)"
        >
          <CEntityLabel
            :icon="item.icon"
            :hue="item.hue || group.hue || 'gray'"
            :tile="isCurrent(item) ? 'solid' : 'soft'"
            size="sm"
            class="flex-1 min-w-0"
          >
            <template #title>
              <span
                class="whitespace-normal break-words"
                :class="isCurrent(item) ? 'font-semibold' : 'font-medium'"
              >
                {{ item.label }}
              </span>
            </template>
          </CEntityLabel>
        </component>
        <div
          v-if="i < group.items.length - 1"
          class="h-2.5 ml-[27px] border-l-2 border-surface"
          data-nav-part="rail"
        />
      </template>
    </div>
  </nav>
</template>

<script setup lang="ts">
import { nextTick, onMounted, useTemplateRef, watch } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import CEntityLabel from '../card/CEntityLabel.vue'

// A section's navigation drawn the way a project step's menu is: groups under
// uncoloured uppercase headings, each row an icon tile in its group's hue (an
// item's own hue wins) with a rail between the rows of a group. The current
// row is teal with a solid tile; every other tile is soft. An item with `to`
// is a router link, one without a button that only emits `select`. The current
// row is scrolled into view when the nav opens and whenever it changes.
defineOptions({ name: 'CGroupedNav' })

export interface GroupedNavItem {
  key: string
  label: string
  icon: string
  hue?: string
  to?: RouteLocationRaw
}

export interface GroupedNavGroup {
  key: string
  /** No label: the rows open the nav without a heading. */
  label?: string
  hue?: string
  items: GroupedNavItem[]
}

const props = withDefaults(
  defineProps<{
    groups: GroupedNavGroup[]
    /** The key of the item the viewer is on. */
    current?: string
  }>(),
  { current: '' },
)

const emit = defineEmits<{ select: [item: GroupedNavItem] }>()

const isCurrent = (item: GroupedNavItem) => item.key === props.current

const nav = useTemplateRef<HTMLElement>('nav')

async function revealCurrent() {
  await nextTick()
  nav.value?.querySelector('[aria-current="page"]')?.scrollIntoView?.({ block: 'nearest' })
}

onMounted(revealCurrent)
watch(() => props.current, revealCurrent)
</script>

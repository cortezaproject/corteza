<template>
  <div class="flex flex-col" :data-nav-depth="depth">
    <component
      :is="item.to ? RouterLink : 'button'"
      v-bind="item.to ? { to: item.to } : { type: 'button' }"
      class="w-full flex items-center rounded-lg border text-left transition-colors"
      :class="[
        depth ? 'gap-2 min-h-9 py-1 px-2' : 'gap-3 min-h-12 py-2 px-3',
        current
          ? 'bg-teal-50 border-teal-200 dark:bg-teal-950/30 dark:border-teal-800/60'
          : 'border-transparent hover:bg-emphasis',
      ]"
      :aria-current="current ? 'page' : undefined"
      :data-nav-item="item.key"
      @click="emit('select', item)"
    >
      <CEntityLabel
        v-if="!depth"
        :icon="item.icon"
        :hue="tint"
        :tile="current ? 'solid' : 'soft'"
        size="sm"
        class="flex-1 min-w-0"
      >
        <template v-if="item.image" #icon>
          <img :src="item.image" alt="" class="w-full h-full object-contain p-1" />
        </template>
        <template #title>
          <span
            class="whitespace-normal break-words"
            :class="current ? 'font-semibold' : 'font-medium'"
          >
            {{ item.label }}
          </span>
        </template>
        <template v-if="hasLabels" #subtitle>
          <CLabelList :labels="item.labels" :project-i-d="item.projectID" data-nav-part="labels" />
        </template>
      </CEntityLabel>

      <template v-else>
        <CIconTile
          v-if="item.icon || item.image"
          :icon="item.icon"
          :hue="tint"
          :tile="current ? 'solid' : 'soft'"
          size="xs"
          data-entity-part="tile"
        >
          <img v-if="item.image" :src="item.image" alt="" class="w-full h-full object-contain" />
        </CIconTile>
        <span
          class="flex-1 min-w-0 text-sm whitespace-normal break-words"
          :class="current ? 'font-semibold' : 'text-muted-color'"
        >
          {{ item.label }}
        </span>
      </template>
    </component>

    <div
      v-if="item.children?.length"
      class="border-l-2 border-surface pl-2 py-1 flex flex-col gap-0.5"
      :class="depth ? 'ml-[17px]' : 'ml-[27px]'"
      data-nav-part="children"
    >
      <CGroupedNavRow
        v-for="child in item.children"
        :key="child.key"
        :item="child"
        :depth="depth + 1"
        :hue="tint"
        :current-key="currentKey"
        @select="emit('select', $event)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import CEntityLabel from '../card/CEntityLabel.vue'
import CIconTile from '../card/CIconTile.vue'
import CLabelList from '../label/CLabelList.vue'
import type { GroupedNavItem } from './CGroupedNav.vue'

// One row of a CGroupedNav and the rows nested under it. A top-level row is
// the project nav's 48 px row, its labels under the name; a nested row is a
// compact one, indented on a rail from its parent's tile. The tile is the
// item's image, else its icon, in the item's hue, else the one it inherits;
// an item with neither has no tile.
defineOptions({ name: 'CGroupedNavRow' })

const props = withDefaults(
  defineProps<{
    item: GroupedNavItem
    depth?: number
    hue?: string
    currentKey?: string
  }>(),
  { depth: 0, hue: 'gray', currentKey: '' },
)

const emit = defineEmits<{ select: [item: GroupedNavItem] }>()

const current = computed(() => props.item.key === props.currentKey)
const tint = computed(() => props.item.hue || props.hue)
const hasLabels = computed(() => Object.keys(props.item.labels || {}).length > 0)
</script>

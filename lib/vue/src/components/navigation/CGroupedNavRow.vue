<template>
  <div class="flex flex-col" :data-nav-depth="depth">
    <div
      class="flex items-center rounded-lg border transition-colors"
      :class="
        current
          ? 'bg-teal-50 border-teal-200 dark:bg-teal-950/30 dark:border-teal-800/60'
          : 'border-transparent hover:bg-emphasis'
      "
    >
      <component
        :is="item.to ? RouterLink : 'button'"
        v-bind="item.to ? { to: item.to } : { type: 'button' }"
        class="flex-1 min-w-0 flex items-center text-left"
        :class="depth ? 'gap-2 min-h-9 py-1 px-2' : 'gap-3 min-h-12 py-2 px-3'"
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
          <template v-else-if="letter" #icon>
            <span class="font-semibold" data-nav-part="letter">{{ letter }}</span>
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
            <CLabelList
              :labels="item.labels"
              :project-i-d="item.projectID"
              data-nav-part="labels"
            />
          </template>
        </CEntityLabel>

        <template v-else>
          <CIconTile
            v-if="item.icon || item.image || letter"
            :icon="item.icon"
            :hue="tint"
            :tile="current ? 'solid' : 'soft'"
            size="xs"
            data-entity-part="tile"
          >
            <img v-if="item.image" :src="item.image" alt="" class="w-full h-full object-contain" />
            <span v-else-if="letter" class="text-[0.6rem] font-semibold" data-nav-part="letter">
              {{ letter }}
            </span>
          </CIconTile>
          <span
            class="flex-1 min-w-0 text-sm whitespace-normal break-words"
            :class="current ? 'font-semibold' : 'text-muted-color'"
          >
            {{ item.label }}
          </span>
        </template>
      </component>
      <button
        v-if="hasChildren"
        type="button"
        class="shrink-0 grid place-items-center w-8 h-8 mr-1 rounded-md text-muted-color hover:bg-emphasis"
        :aria-expanded="open"
        :aria-label="item.label"
        data-nav-part="toggle"
        @click="emit('toggle', item.key)"
      >
        <i
          class="text-xs"
          :class="open ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
          aria-hidden="true"
        />
      </button>
    </div>

    <div
      v-if="hasChildren && open"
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
        :expanded-keys="expandedKeys"
        :force-open="forceOpen"
        @select="emit('select', $event)"
        @toggle="emit('toggle', $event)"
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
import { initialOf } from '../../utils/avatars'

// One row of a CGroupedNav and the rows nested under it. A top-level row is
// the project nav's 48 px row, its labels under the name; a nested row is a
// compact one, indented on a rail from its parent's tile. The tile is the
// item's image, else its icon, else the first letter of its label, in the
// item's hue, else the one it inherits. A row with rows under it ends in a chevron
// that folds them without following the row's link.
defineOptions({ name: 'CGroupedNavRow' })

const props = withDefaults(
  defineProps<{
    item: GroupedNavItem
    depth?: number
    hue?: string
    currentKey?: string
    /** The keys of the rows unfolded. */
    expandedKeys?: Set<string>
    /** Unfolds every row, as a search does. */
    forceOpen?: boolean
  }>(),
  {
    depth: 0,
    hue: 'gray',
    currentKey: '',
    expandedKeys: () => new Set<string>(),
    forceOpen: false,
  },
)

const emit = defineEmits<{ select: [item: GroupedNavItem]; toggle: [key: string] }>()

const current = computed(() => props.item.key === props.currentKey)
const tint = computed(() => props.item.hue || props.hue)
const hasChildren = computed(() => !!props.item.children?.length)
const open = computed(() => props.forceOpen || props.expandedKeys.has(props.item.key))
const letter = computed(() =>
  props.item.icon || props.item.image ? '' : initialOf(props.item.label),
)
const hasLabels = computed(() => Object.keys(props.item.labels || {}).length > 0)
</script>

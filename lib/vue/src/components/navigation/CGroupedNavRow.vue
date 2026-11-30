<template>
  <div class="flex flex-col" :data-nav-depth="depth">
    <div
      class="flex items-center rounded-lg transition-colors"
      :class="current ? 'bg-highlight' : item.disabled ? 'opacity-50' : 'hover:bg-emphasis'"
    >
      <component
        :is="item.to && !item.disabled ? RouterLink : NativeButton"
        v-bind="
          item.to && !item.disabled ? { to: item.to } : { type: 'button', disabled: item.disabled }
        "
        class="flex-1 min-w-0 flex items-center gap-2 min-h-10 py-1.5 px-2 text-start"
        :class="item.disabled ? 'cursor-not-allowed' : 'group'"
        :aria-current="current ? 'page' : undefined"
        :data-nav-item="item.key"
        @click="!item.disabled && emit('select', item)"
      >
        <span
          v-if="item.icon || item.image"
          class="w-7 h-7 rounded-md grid place-items-center shrink-0 overflow-hidden"
          :class="tileClass"
          data-entity-part="tile"
        >
          <img
            v-if="item.image"
            :src="item.image"
            alt=""
            :class="item.fill ? 'h-full w-full' : 'h-4 w-4 object-contain'"
          />
          <i v-else :class="item.icon" aria-hidden="true" />
        </span>
        <span
          class="flex-1 min-w-0 text-sm whitespace-normal break-words"
          :class="current ? 'text-primary' : 'text-muted-color'"
          data-nav-part="label"
        >
          {{ item.label }}
          <CTypeChip
            v-if="item.brand"
            brand
            :icon="item.brand.icon"
            :label="item.brand.label"
            class="ms-1 align-middle"
            data-nav-part="brand"
          />
        </span>
      </component>
      <button
        v-if="hasChildren"
        type="button"
        class="shrink-0 grid place-items-center w-8 h-8 me-1 rounded-md text-muted-color hover:bg-emphasis"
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
      class="ms-[22px] border-s-2 border-surface ps-2 py-1 flex flex-col gap-0.5"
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
import { computed, h, type FunctionalComponent } from 'vue'
import { RouterLink } from 'vue-router'
import CTypeChip from '../chip/CTypeChip.vue'
import type { GroupedNavItem } from './CGroupedNav.vue'
import { hue as hueOf, tile } from '../../utils/hues'

// One row of a CGroupedNav and the rows nested under it, drawn as the project
// sidebar draws its rows: a 28 px tile in the item's hue, else the one it
// inherits, then the name in regular weight. The open
// row is the theme's highlight with its tile solid; every other row is muted
// with its tile soft, filling while the row is hovered. The tile
// is the item's image, else its icon; an item with neither has no tile.
// Nested rows match, indented on a rail from their parent's tile. A row with
// rows under it ends in a chevron that folds them without following the
// row's link. A disabled row is greyed and inert: shown, but neither a link
// nor a button that selects.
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

// A plain <button>: `:is="'button'"` resolves to a registered Button component
// first, PrimeVue's where the app registers it.
const NativeButton: FunctionalComponent = (_, { attrs, slots }) =>
  h('button', attrs, slots.default?.())

const current = computed(() => props.item.key === props.currentKey)
const tint = computed(() => props.item.hue || props.hue)
const hasChildren = computed(() => !!props.item.children?.length)
const open = computed(() => props.forceOpen || props.expandedKeys.has(props.item.key))
const tileClass = computed(() => {
  if (props.item.image && props.item.fill) return 'border border-[#EADFD8]'
  if (props.item.image) return 'bg-emphasis'
  if (props.item.bare) return current.value ? 'text-primary' : 'text-muted-color'
  if (current.value) return tile(tint.value)
  const h = hueOf(tint.value)
  return props.item.disabled ? h.tint : `${h.tint} ${h.lift} transition-colors duration-150`
})
</script>

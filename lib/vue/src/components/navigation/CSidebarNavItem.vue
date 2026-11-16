<template>
  <div class="w-full">
    <Divider v-if="showDivider" class="my-1" />

    <!-- Root level items styled as PrimeVue text buttons -->
    <Button
      severity="secondary"
      text
      size="small"
      class="group w-full justify-between"
      :class="{
        'bg-highlight !text-primary': itemIsActive,
        '!w-[calc(100%-0.5rem)] ms-2': depth > 0,
      }"
      @click="handleAction($event)"
    >
      <template #default>
        <div class="flex items-center gap-2 flex-1 cursor-pointer overflow-hidden">
          <span
            v-if="itemIcon"
            class="w-7 h-7 rounded-md grid place-items-center shrink-0 text-xs transition-colors"
            :class="tileClass"
            data-nav-part="icon"
          >
            <img
              v-if="itemIconIsImage"
              :src="itemIcon"
              class="h-4 w-4 object-contain"
              :alt="label"
            />
            <i v-else :class="itemIcon" />
          </span>
          <span class="min-w-0 text-start whitespace-normal break-words" data-nav-part="label">
            {{ label }}
          </span>
        </div>
        <!-- Trailing marker. The default is the value/severity pill the badge
             contract describes; a caller whose marker carries its own palette
             (a domain status indicator, say) fills this slot instead, so this
             component still knows nothing about what the marker means. -->
        <slot name="badge" :node="node">
          <CPill
            v-if="badge"
            :tone="severityMeaning(badge.severity)"
            :title="badge.title"
            class="shrink-0"
          >
            {{ badge.value }}
          </CPill>
        </slot>
        <i
          v-if="hasChildren"
          class="text-xs cursor-pointer transition-transform ms-auto p-2 -m-2"
          :class="isExpanded ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
          @click.stop="$emit('toggle', node[idKey])"
        />
      </template>
    </Button>

    <Transition
      v-if="hasChildren"
      @before-enter="onBeforeEnter"
      @enter="onEnter"
      @after-enter="onAfterEnter"
      @before-leave="onBeforeLeave"
      @leave="onLeave"
    >
      <div v-if="isExpanded" class="overflow-hidden ms-3 border-s">
        <CSidebarNavItem
          v-for="child in node._children"
          :key="child[idKey]"
          :node="child"
          :id-key="idKey"
          :label-key="labelKey"
          :icon-key="iconKey"
          :hue-key="hueKey"
          :icon="icon"
          :divider-key="dividerKey"
          :route-key="routeKey"
          :badge-key="badgeKey"
          :active-id="activeId"
          :expanded-ids="expandedIds"
          :depth="depth + 1"
          :match-type="matchType"
          class="my-1"
          @select="$emit('select', $event)"
          @toggle="$emit('toggle', $event)"
        >
          <template v-if="$slots.item" #item="slotProps">
            <slot name="item" v-bind="slotProps" />
          </template>
          <template v-if="$slots.badge" #badge="slotProps">
            <slot name="badge" v-bind="slotProps" />
          </template>
        </CSidebarNavItem>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import CPill from '../chip/CPill.vue'
import { severityMeaning } from '../chip/pillTones'
import { isHue, tile } from '../../utils/hues'
import { useRoute, useRouter } from 'vue-router'

const props = defineProps({
  node: {
    type: Object,
    required: true,
  },
  idKey: {
    type: String,
    required: true,
  },
  labelKey: {
    type: String,
    required: true,
  },
  iconKey: {
    type: String,
    default: undefined,
  },
  // node[hueKey] names a palette hue the icon tile is filled with
  hueKey: {
    type: String,
    default: undefined,
  },
  icon: {
    type: String,
    default: undefined,
  },
  dividerKey: {
    type: String,
    default: undefined,
  },
  routeKey: {
    type: String,
    default: undefined,
  },
  badgeKey: {
    type: String,
    default: undefined,
  },
  activeId: {
    type: String,
    default: null,
  },
  expandedIds: {
    type: Object,
    required: true,
  },
  depth: {
    type: Number,
    default: 0,
  },
  matchType: {
    type: String,
    default: 'exact', // 'exact' or 'prefix'
  },
})

const emit = defineEmits(['select', 'toggle'])

const hasChildren = computed(() => props.node._children?.length > 0)
const isExpanded = computed(() => props.expandedIds.has(props.node[props.idKey]))

const nodeRoute = computed(() => {
  return props.routeKey ? props.node[props.routeKey] : null
})

const router = useRouter()
const currentRoute = useRoute()

// Safely resolve the item's route, returning null if params are missing
const resolvedRoute = computed(() => {
  if (!nodeRoute.value) return null
  try {
    return router.resolve(nodeRoute.value)
  } catch {
    return null
  }
})

// A node is the open item: its route resolves to the current path exactly, or,
// routeless, its id is the activeId.
function nodeIsOpen(node) {
  const nodeRoute = props.routeKey ? node[props.routeKey] : null
  if (!nodeRoute) return props.activeId === node[props.idKey]
  try {
    return router.resolve(nodeRoute).path === currentRoute.path
  } catch {
    return false
  }
}

function hasOpenDescendant(node) {
  return (node._children || []).some(child => nodeIsOpen(child) || hasOpenDescendant(child))
}

// Unified active state: route-based when routeKey is set, otherwise prop-based
const itemIsActive = computed(() => {
  if (nodeRoute.value) {
    if (props.matchType === 'prefix') {
      if (nodeRoute.value.name && currentRoute.name?.startsWith(nodeRoute.value.name)) {
        return true
      }
    }

    const resolved = resolvedRoute.value
    if (!resolved) return false

    if (hasChildren.value) {
      // Root items with children: highlight when current path starts with this
      // item's path, unless an item under it is the open one
      return currentRoute.path.startsWith(resolved.path) && !hasOpenDescendant(props.node)
    }
    // Leaf items: highlight only on exact match
    return currentRoute.path === resolved.path
  }
  return props.activeId === props.node[props.idKey]
})

// Unified click action: navigate (route) or emit select (non-route)
function handleAction() {
  if (nodeRoute.value) {
    // Items with route: auto-expand but never collapse
    if (hasChildren.value && !isExpanded.value) {
      emit('toggle', props.node[props.idKey])
    }
    router.push(nodeRoute.value)
  } else {
    // Items without route: toggle collapse/expand
    if (hasChildren.value) {
      emit('toggle', props.node[props.idKey])
    }
    emit('select', props.node)
  }
}

// Expand/collapse transition hooks
function onBeforeEnter(el) {
  el.style.height = '0'
  el.style.opacity = '0'
}
function onEnter(el) {
  el.style.transition = 'height 150ms ease-out, opacity 150ms ease-out'
  el.style.height = el.scrollHeight + 'px'
  el.style.opacity = '1'
}
function onAfterEnter(el) {
  el.style.height = ''
  el.style.transition = ''
}
function onBeforeLeave(el) {
  el.style.height = el.scrollHeight + 'px'
  el.style.opacity = '1'
}
function onLeave(el) {
  el.style.transition = 'height 150ms ease-in, opacity 150ms ease-in'
  // Force reflow
  el.offsetHeight
  el.style.height = '0'
  el.style.opacity = '0'
}

const showDivider = computed(() => {
  return props.dividerKey && props.node[props.dividerKey]
})

// Optional trailing badge: node[badgeKey] is { value, severity?, title? }
const badge = computed(() => {
  return (props.badgeKey && props.node[props.badgeKey]) || null
})

const label = computed(() => {
  return props.node[props.labelKey] || props.node.handle || props.node[props.idKey]
})

const itemIcon = computed(() => {
  if (props.iconKey && props.node[props.iconKey]) {
    return props.node[props.iconKey]
  }
  return props.icon
})

const tileClass = computed(() => {
  const name = props.hueKey && props.node[props.hueKey]
  if (isHue(name)) return tile(name)
  // Grey, filled in the primary colour while the row is hovered.
  return itemIsActive.value
    ? 'bg-primary text-primary-contrast'
    : 'bg-emphasis group-hover:bg-primary group-hover:text-primary-contrast'
})

const itemIconIsImage = computed(() => {
  const v = itemIcon.value
  return typeof v === 'string' && (v.startsWith('http') || v.startsWith('/'))
})
</script>

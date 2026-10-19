<template>
  <div class="flex flex-col h-[600px]">
    <!-- Search Bar -->
    <div class="p-4 border-b border-surface shrink-0 space-y-3">
      <IconField>
        <InputIcon class="pi pi-search" />
        <InputText
          v-model="searchQuery"
          :placeholder="
            filterCategory === 'trigger'
              ? $t('builder.nodePicker.searchTriggers')
              : $t('builder.nodePicker.searchSteps')
          "
          class="w-full"
          autofocus
          @keydown="onSearchKeydown"
        />
      </IconField>

      <!-- Flow-control constructs, one click away -->
      <div
        v-if="pinnedNodes.length > 0"
        class="flex flex-wrap items-center gap-2"
        role="group"
        :aria-label="$t('builder.nodePicker.pinned')"
      >
        <span class="text-xs text-muted-color">{{ $t('builder.nodePicker.pinned') }}</span>
        <button
          v-for="node in pinnedNodes"
          :key="node.id"
          type="button"
          class="pinned-node flex items-center gap-2 px-2 py-1 rounded-border border border-surface text-sm text-color transition-colors"
          :class="node.disabled ? 'opacity-60 cursor-not-allowed' : 'hover:bg-emphasis'"
          :data-pinned-ref="node.ref"
          :aria-disabled="node.disabled"
          :title="node.description"
          @click="selectNode(node)"
        >
          <TaqIcon :icon="node.icon" class="text-primary" />
          <span class="whitespace-normal break-words text-left">{{ node.label }}</span>
        </button>
      </div>
    </div>

    <!-- Panes -->
    <div class="flex flex-1 overflow-hidden">
      <!-- Left Pane: Groups -->
      <div class="w-1/3 border-r border-surface p-4 overflow-y-auto">
        <!-- Searching: the groups holding a match, with their match counts -->
        <div v-if="isSearching" class="space-y-1">
          <div
            v-for="category in filteredCategories"
            :key="category.id"
            class="search-group w-full flex items-center gap-3 px-3 py-2 rounded-border text-color"
          >
            <TaqIcon :icon="category.icon" class="text-lg" />
            <span class="flex-1 font-medium whitespace-normal break-words">
              {{ category.label }}
            </span>
            <span class="search-group-count text-xs text-muted-color">
              {{ category.nodes.length }}
            </span>
          </div>
        </div>

        <!-- Browsing: pick a group -->
        <div v-else class="space-y-1">
          <button
            v-for="category in filteredCategories"
            :key="category.id"
            class="w-full flex items-center gap-3 px-3 py-2 rounded-border text-left transition-colors"
            :class="
              selectedGroup === category.id
                ? 'bg-primary text-primary-contrast'
                : 'hover:bg-emphasis text-color'
            "
            @click="selectedGroup = category.id"
          >
            <TaqIcon :icon="category.icon" class="text-lg" />
            <span class="flex-1 font-medium whitespace-normal break-words">
              {{ category.label }}
            </span>
          </button>
        </div>
      </div>

      <!-- Right Pane: Items -->
      <div class="flex-1 flex flex-col p-4 overflow-hidden">
        <!-- Items Grid/List -->
        <div class="flex-1 overflow-y-auto pr-2">
          <div v-if="visibleNodes.length > 0" class="space-y-2" role="listbox">
            <div
              v-for="({ key, groupLabel, node }, index) in visibleNodes"
              :key="key"
              :ref="el => (rowEls[index] = el)"
              role="option"
              class="node-item p-3 rounded-border border border-surface transition-colors"
              :class="[
                node.disabled
                  ? 'opacity-60 cursor-not-allowed'
                  : 'cursor-pointer hover:bg-emphasis',
                index === highlighted ? 'bg-emphasis' : '',
              ]"
              :aria-disabled="node.disabled"
              :aria-selected="index === highlighted ? 'true' : 'false'"
              @mousemove="!node.disabled && (highlighted = index)"
              @click="selectNode(node)"
            >
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-border flex items-center justify-center shrink-0">
                  <TaqIcon :icon="node.icon" class="text-lg text-primary" />
                </div>
                <div class="flex-1 min-w-0">
                  <div class="font-medium text-color">{{ node.label }}</div>
                  <div class="text-sm text-muted-color whitespace-normal break-words">
                    {{ node.description }}
                  </div>
                  <div v-if="node.disabled" class="node-disabled-hint text-xs text-muted-color">
                    {{ disabledHint(node) }}
                  </div>
                </div>
                <CTypeChip
                  v-if="isSearching"
                  class="node-group-chip shrink-0"
                  :label="groupLabel"
                />
              </div>
            </div>
          </div>

          <!-- Empty state for search -->
          <div v-else class="h-full flex flex-col items-center justify-center text-muted-color">
            <i class="pi pi-search text-3xl mb-3 opacity-50" />
            <p>{{ $t('builder.nodePicker.noResults', { query: searchQuery }) }}</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { normalizeIcon } from '@planetcrust/human-js/src/automation/types/icon'
import { DEFAULT_ICONS } from '@planetcrust/human-js/src/automation/types/icon'
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import TaqIcon from '../common/TaqIcon.vue'
import CTypeChip from '@planetcrust/human-vue/src/components/chip/CTypeChip.vue'
import { useAutomationStore } from '@planetcrust/human-vue'
import {
  DEFAULT_ACTION_ICON,
  DEFAULT_TRIGGER_ICON,
  getTriggerMeta,
} from '../../utils/flow-constants'

const { t } = useI18n()
const store = useAutomationStore()

const props = defineProps({
  filterCategory: {
    type: String,
    default: null, // 'trigger' or 'step'
  },
})

const emit = defineEmits(['select', 'close'])

const searchQuery = ref('')
const selectedGroup = ref(null)

// Helper to reliably sanitize group names for IDs
function slugify(text) {
  return (text || '')
    .toLowerCase()
    .replace(/\s+/g, '-')
    .replace(/[^\w-]/g, '')
}

// Icon mapping for groups
const GROUP_ICONS = {
  // Step categories
  branches: { type: 'name', value: 'sitemap' },
  loops: { type: 'name', value: 'refresh' },
  records: { type: 'name', value: 'database' },
  attachments: { type: 'name', value: 'paperclip' },
  notifications: { type: 'name', value: 'bell' },
  users: { type: 'name', value: 'user' },
  roles: { type: 'name', value: 'users' },
  reminders: { type: 'name', value: 'clock' },
  templates: { type: 'name', value: 'file' },
  email: { type: 'name', value: 'envelope' },
  http: { type: 'name', value: 'link' },
  agents: { type: 'name', value: 'sparkles' },
  logging: { type: 'name', value: 'list' },

  // Trigger categories
  manual: { type: 'name', value: 'user' },
  schedule: { type: 'name', value: 'calendar' },
  general: { type: 'name', value: 'bolt' },
  system: { type: 'name', value: 'cog' },
}

function getGroupIcon(groupName) {
  const slug = slugify(groupName)
  return GROUP_ICONS[slug] || null
}

// Connector groups have no fixed icon; use the connector's brand mark (groupIcon)
// so the category shows its own logo regardless of per-node icons.
function groupIconFor(label, node) {
  const mapped = getGroupIcon(label)
  if (mapped) return mapped
  if (node.groupIcon) return node.groupIcon
  if (node.icon && (node.icon.type === 'brand' || node.icon.type === 'url')) {
    return node.icon
  }
  return { type: 'name', value: 'folder' }
}

// Helper to map a trigger to a node format
function mapTriggerNode(trigger) {
  const meta = getTriggerMeta(trigger.eventType, trigger.resourceType)
  const icon = normalizeIcon(trigger.meta?.icon) || meta?.icon || DEFAULT_TRIGGER_ICON
  return {
    id: `${trigger.resourceType}:${trigger.eventType}`,
    type: 'trigger',
    label: trigger.meta?.short || trigger.eventType,
    icon,
    groupIcon: normalizeIcon(trigger.groupIcon),
    description: trigger.meta?.description || '',
    eventType: trigger.eventType,
    resourceType: trigger.resourceType,
    group: trigger.groups?.[0] || 'General',
    weight: trigger.meta?.weight || 0,
  }
}

// The branch constructs (exclusive + inclusive) of the Branches group
const branchNodes = computed(() => [
  {
    id: 'branchExclusive',
    type: 'condition',
    label: t('builder.nodePicker.nodes.branches.exclusive.label'),
    icon: DEFAULT_ICONS.BRANCH,
    description: t('builder.nodePicker.nodes.branches.exclusive.description'),
    ref: 'gatewayExclusive',
    group: 'Branches',
    weight: 0,
  },
  {
    id: 'branchInclusive',
    type: 'condition',
    label: t('builder.nodePicker.nodes.branches.inclusive.label'),
    icon: DEFAULT_ICONS.BRANCH,
    description: t('builder.nodePicker.nodes.branches.inclusive.description'),
    ref: 'gatewayInclusive',
    group: 'Branches',
    weight: 1,
  },
])

// Every construct-library function except gateways, as picker nodes
const functionNodes = computed(() =>
  store.functions
    .filter(fn => fn.kind !== 'gateway')
    .map(fn => ({
      id: fn.ref,
      type: 'action',
      label: fn.meta?.short || fn.ref,
      icon:
        normalizeIcon(fn.meta?.icon) ||
        (fn.kind === 'iterator' ? DEFAULT_ICONS.ITERATOR : DEFAULT_ACTION_ICON),
      groupIcon: normalizeIcon(fn.groupIcon),
      description: fn.meta?.description || '',
      ref: fn.ref,
      kind: fn.kind,
      group: fn.groups?.[0] || 'System',
      weight: fn.meta?.weight || 0,
      disabled: fn.disabled === true,
    })),
)

// Flow-control constructs pinned under the search box: branches and iterators
const pinnedNodes = computed(() => {
  if (props.filterCategory === 'trigger') return []
  return [...branchNodes.value, ...functionNodes.value.filter(n => n.kind === 'iterator')]
})

// Compute all available categories based on `filterCategory`
const availableCategories = computed(() => {
  const groupsMap = {} // { "slug": { id, label, icon, nodes: [] } }

  const addNodeToGroup = node => {
    const label = node.group || 'System'
    const id = slugify(label)

    if (!groupsMap[id]) {
      groupsMap[id] = {
        id,
        label,
        icon: groupIconFor(label, node),
        nodes: [],
      }
    }
    groupsMap[id].nodes.push(node)
  }

  // Populate Triggers (if filterCategory is 'trigger')
  if (props.filterCategory === 'trigger') {
    store.triggers.forEach(t => {
      addNodeToGroup(mapTriggerNode(t))
    })
  }

  // Populate Steps/Actions (if filterCategory isn't 'trigger')
  if (props.filterCategory !== 'trigger') {
    groupsMap['branches'] = {
      id: 'branches',
      label: t('builder.nodePicker.categories.branches'),
      icon: getGroupIcon('branches'),
      nodes: [...branchNodes.value],
    }
    functionNodes.value.forEach(addNodeToGroup)
  }

  return Object.values(groupsMap).sort((a, b) => a.label.localeCompare(b.label))
})

const filteredCategories = computed(() => {
  let categories = availableCategories.value

  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    categories = categories
      .map(category => ({
        ...category,
        nodes: category.nodes.filter(
          node =>
            node.label.toLowerCase().includes(q) ||
            (node.description && node.description.toLowerCase().includes(q)),
        ),
      }))
      .filter(category => category.nodes.length > 0)
  }

  return categories
})

// Auto-select the first category when the modal opens or search changes
watch(
  filteredCategories,
  newVal => {
    if (!selectedGroup.value || !newVal.find(c => c.id === selectedGroup.value)) {
      if (newVal.length > 0) {
        selectedGroup.value = newVal[0].id
      } else {
        selectedGroup.value = null
      }
    }
  },
  { immediate: true },
)

// Active category being viewed
const activeCategory = computed(() => {
  if (!selectedGroup.value) return null
  return filteredCategories.value.find(c => c.id === selectedGroup.value) || null
})

const isSearching = computed(() => searchQuery.value.trim() !== '')

// By weight, then alphabetically
function sortNodes(nodes) {
  return [...nodes].sort((a, b) => {
    if (a.weight !== b.weight) {
      return a.weight - b.weight
    }
    return a.label.localeCompare(b.label)
  })
}

function rowsOf(category) {
  return sortNodes(category.nodes).map(node => ({
    key: `${category.id}:${node.id}`,
    groupLabel: category.label,
    node,
  }))
}

// The listed rows ({ key, groupLabel, node }): every match across all groups while searching, else the active group's nodes
const visibleNodes = computed(() => {
  if (isSearching.value) return filteredCategories.value.flatMap(rowsOf)
  return activeCategory.value ? rowsOf(activeCategory.value) : []
})

// Keyboard-highlighted row index into visibleNodes, -1 for none
const highlighted = ref(-1)
const rowEls = []

function firstEnabled() {
  return visibleNodes.value.findIndex(row => !row.node.disabled)
}

watch(
  [searchQuery, selectedGroup, visibleNodes],
  () => {
    highlighted.value = firstEnabled()
  },
  { immediate: true },
)

// Moves the highlight by `step` to the next enabled row, wrapping at either end
function moveHighlight(step) {
  const rows = visibleNodes.value
  if (rows.length === 0) return
  let i = highlighted.value
  for (let n = 0; n < rows.length; n++) {
    i = (i + step + rows.length) % rows.length
    if (!rows[i].node.disabled) {
      highlighted.value = i
      nextTick(() => rowEls[i]?.scrollIntoView?.({ block: 'nearest' }))
      return
    }
  }
}

function onSearchKeydown(event) {
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    moveHighlight(1)
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    moveHighlight(-1)
  } else if (event.key === 'Enter') {
    event.preventDefault()
    const row = visibleNodes.value[highlighted.value]
    if (row) selectNode(row.node)
  }
}

// A construct the server lists but cannot run here is shown, never added.
function disabledHint(node) {
  return node.ref === 'corredorExec'
    ? t('builder.nodePicker.disabled.corredor')
    : t('builder.nodePicker.disabled.generic')
}

function selectNode(node) {
  if (node.disabled) return
  emit('select', node)
  emit('close')
}
</script>

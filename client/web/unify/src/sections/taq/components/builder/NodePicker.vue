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
      <p v-if="isSearching" class="search-key-hint text-xs text-muted-color">
        <CKeysText :text="$t('builder.nodePicker.keyHint')" />
      </p>

      <!-- Flow-control constructs, one click away -->
      <div
        v-if="pinnedNodes.length > 0"
        class="flex flex-wrap items-center gap-2"
        role="group"
        :aria-label="$t('builder.nodePicker.pinned')"
      >
        <button
          v-for="node in pinnedNodes"
          :key="node.id"
          type="button"
          class="pinned-node group flex items-center gap-2 ps-1 pe-2 py-1 rounded-border border border-surface text-sm text-color transition-colors"
          :class="node.disabled ? 'opacity-60 cursor-not-allowed' : 'hover:bg-emphasis'"
          :data-pinned-ref="node.ref"
          :aria-disabled="node.disabled"
          :title="node.description"
          @click="selectNode(node)"
        >
          <TaqTile :icon="node.icon" :hue="node.hue" size="xs" :lift="!node.disabled" />
          <span class="whitespace-normal break-words text-start">{{ node.label }}</span>
        </button>
      </div>
    </div>

    <!-- Panes -->
    <div class="flex flex-1 overflow-hidden">
      <!-- Left Pane: Groups under their concern headings -->
      <div class="w-72 shrink-0 border-e border-surface p-3 overflow-y-auto">
        <!-- Searching: every match, or one group's -->
        <button
          v-if="isSearching"
          type="button"
          class="search-all w-full flex items-center gap-3 px-3 py-1.5 mb-2 rounded-border text-start text-color transition-colors"
          :class="!searchGroup ? 'bg-emphasis font-semibold' : 'font-medium hover:bg-emphasis'"
          :aria-current="!searchGroup ? 'true' : undefined"
          @click="searchGroup = null"
        >
          <span class="flex-1 whitespace-normal break-words">
            {{ $t('builder.nodePicker.allResults') }}
          </span>
          <span class="text-xs text-muted-color font-normal">{{ matchCount }}</span>
        </button>

        <section
          v-for="heading in headedCategories"
          :key="heading.key"
          class="picker-heading mb-2 last:mb-0"
          :data-heading="heading.key"
        >
          <h3
            class="px-3 pt-1 pb-1 text-xs font-semibold uppercase tracking-wider text-muted-color"
          >
            {{ heading.label }}
          </h3>

          <!-- Searching: the groups holding a match, with their match counts; one narrows the list to its matches -->
          <div v-if="isSearching" class="space-y-0.5">
            <button
              v-for="category in heading.categories"
              :key="category.id"
              type="button"
              class="search-group w-full flex items-center gap-3 px-3 py-1.5 rounded-border text-start text-color transition-colors"
              :class="searchGroup === category.id ? 'bg-emphasis' : 'hover:bg-emphasis'"
              :aria-current="searchGroup === category.id ? 'true' : undefined"
              @click="searchGroup = category.id"
            >
              <TaqTile
                :icon="category.icon"
                :hue="category.hue"
                :connector="category.connector"
                size="sm"
                :solid="searchGroup === category.id"
                lift
              />
              <span
                class="flex-1 whitespace-normal break-words"
                :class="searchGroup === category.id ? 'font-semibold' : 'font-medium'"
              >
                {{ category.label }}
              </span>
              <span class="search-group-count text-xs text-muted-color">
                {{ category.nodes.length }}
              </span>
            </button>
          </div>

          <!-- Browsing: pick a group -->
          <div v-else class="space-y-0.5">
            <button
              v-for="category in heading.categories"
              :key="category.id"
              type="button"
              class="picker-category group w-full flex items-center gap-3 px-3 py-1.5 rounded-border text-start text-color transition-colors"
              :class="
                selectedGroup === category.id ? 'bg-emphasis font-semibold' : 'hover:bg-emphasis'
              "
              :aria-current="selectedGroup === category.id ? 'true' : undefined"
              @click="selectedGroup = category.id"
            >
              <TaqTile
                :icon="category.icon"
                :hue="category.hue"
                :connector="category.connector"
                size="sm"
                :solid="selectedGroup === category.id"
                lift
              />
              <span
                class="flex-1 whitespace-normal break-words"
                :class="selectedGroup === category.id ? 'font-semibold' : 'font-medium'"
              >
                {{ category.label }}
              </span>
            </button>
          </div>
        </section>
      </div>

      <!-- Right Pane: Items -->
      <div class="node-pane flex-1 flex flex-col p-4 overflow-hidden">
        <div class="flex-1 overflow-y-auto pe-2">
          <!-- The open group, or every group holding a match, each under its heading -->
          <div v-if="visibleNodes.length > 0" class="space-y-6" role="listbox">
            <section
              v-for="section in sections"
              :key="section.id"
              class="node-section"
              role="group"
              :aria-labelledby="`node-heading-${section.id}`"
            >
              <!-- The group's name and count, then a rule to the cards' edge -->
              <div class="node-heading flex items-center gap-2 mb-3">
                <!-- Title and count share one baseline -->
                <div class="min-w-0 flex flex-wrap items-baseline gap-x-2">
                  <h3
                    :id="`node-heading-${section.id}`"
                    class="node-heading-title font-semibold leading-tight text-color whitespace-normal break-words"
                  >
                    {{ section.label }}
                  </h3>
                  <span class="text-sm leading-tight text-muted-color" aria-hidden="true">·</span>
                  <span class="node-heading-count text-sm leading-tight text-muted-color">
                    {{ section.count }}
                  </span>
                </div>
                <div
                  class="node-heading-rule flex-1 min-w-4 border-t border-surface"
                  aria-hidden="true"
                />
              </div>

              <div class="node-grid grid gap-2">
                <div
                  v-for="{ key, node, index } in section.rows"
                  :key="key"
                  :ref="el => (rowEls[index] = el)"
                  role="option"
                  class="node-item group px-4 py-3 rounded-xl border border-surface transition-colors"
                  :class="[
                    node.disabled
                      ? 'opacity-60 cursor-not-allowed'
                      : 'cursor-pointer hover:bg-emphasis',
                    index === highlighted ? 'bg-emphasis' : '',
                  ]"
                  :aria-disabled="node.disabled"
                  :aria-selected="index === highlighted ? 'true' : 'false'"
                  @mousemove="onRowPointer($event, index, node)"
                  @click="selectNode(node)"
                >
                  <div class="flex items-start gap-3">
                    <TaqTile
                      :icon="node.icon"
                      :hue="node.hue"
                      :connector="node.connector"
                      :solid="index === highlighted"
                      :lift="!node.disabled"
                    />
                    <div class="flex-1 min-w-0 min-h-10 flex flex-col justify-center">
                      <div
                        class="node-title font-medium leading-tight text-color whitespace-normal break-words"
                      >
                        {{ node.label }}
                      </div>
                      <div v-if="node.description" class="text-description mt-0.5">
                        {{ node.description }}
                      </div>
                      <div
                        v-if="node.disabled"
                        class="node-disabled-hint text-xs text-muted-color mt-0.5"
                      >
                        {{ disabledHint(node) }}
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </section>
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
import {
  DEFAULT_ICONS,
  branchIcon,
  normalizeIcon,
} from '@planetcrust/human-js/src/automation/types/icon'
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import TaqTile from '../common/TaqTile.vue'
import { HEADINGS, byUsage, categoryKey, categoryTile } from '../../config/categories'
import CKeysText from '@planetcrust/human-vue/src/components/keys/CKeysText.vue'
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
    icon: branchIcon('gatewayExclusive'),
    description: t('builder.nodePicker.nodes.branches.exclusive.description'),
    ref: 'gatewayExclusive',
    group: 'Branches',
    weight: 0,
  },
  {
    id: 'branchInclusive',
    type: 'condition',
    label: t('builder.nodePicker.nodes.branches.inclusive.label'),
    icon: branchIcon('gatewayInclusive'),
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
  return [...branchNodes.value, ...functionNodes.value.filter(n => n.kind === 'iterator')].map(
    node => ({ ...node, hue: categoryTile(node.group, node.groupIcon).hue }),
  )
})

// Compute all available categories based on `filterCategory`
const availableCategories = computed(() => {
  const groupsMap = {} // { "slug": { id, label, icon, nodes: [] } }

  const addNodeToGroup = node => {
    const label = node.group || 'System'
    const id = categoryKey(label, !!node.groupIcon)

    if (!groupsMap[id]) {
      groupsMap[id] = { id, label, ...categoryTile(label, node.groupIcon), nodes: [] }
    }
    const group = groupsMap[id]
    groupsMap[id].nodes.push({ ...node, hue: group.hue, connector: group.connector })
  }

  // Populate Triggers (if filterCategory is 'trigger')
  if (props.filterCategory === 'trigger') {
    store.triggers.forEach(t => {
      addNodeToGroup(mapTriggerNode(t))
    })
  }

  // Populate Steps/Actions (if filterCategory isn't 'trigger')
  if (props.filterCategory !== 'trigger') {
    const tile = categoryTile('branches')
    groupsMap['branches'] = {
      id: 'branches',
      label: t('builder.nodePicker.categories.branches'),
      ...tile,
      nodes: branchNodes.value.map(node => ({ ...node, hue: tile.hue })),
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

// The matching categories under their headings, most used first; a heading
// with none is left out.
const headedCategories = computed(() =>
  HEADINGS.map(heading => ({
    key: heading.key,
    label: t(`builder.nodePicker.headings.${heading.key}`),
    categories: filteredCategories.value
      .filter(c => c.heading === heading.key)
      .sort(byUsage(heading.key)),
  })).filter(heading => heading.categories.length > 0),
)

// The categories in the order the left pane lists them.
const orderedCategories = computed(() => headedCategories.value.flatMap(h => h.categories))

// Auto-select the first category when the modal opens or search changes
watch(
  orderedCategories,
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

// Usable steps before turned-off ones, then by weight, then alphabetically
function sortNodes(nodes) {
  return [...nodes].sort((a, b) => {
    if (!!a.disabled !== !!b.disabled) {
      return a.disabled ? 1 : -1
    }
    if (a.weight !== b.weight) {
      return a.weight - b.weight
    }
    return a.label.localeCompare(b.label)
  })
}

// The count beside a group's heading: its matches while searching, else its triggers or steps
function countLabel(n) {
  if (isSearching.value) return t('builder.nodePicker.count.matches', n)
  return t(
    `builder.nodePicker.count.${props.filterCategory === 'trigger' ? 'triggers' : 'steps'}`,
    n,
  )
}

// The group a search is narrowed to, null for every match
const searchGroup = ref(null)

watch(orderedCategories, categories => {
  if (searchGroup.value && !categories.some(c => c.id === searchGroup.value)) {
    searchGroup.value = null
  }
})

watch(isSearching, searching => {
  if (!searching) searchGroup.value = null
})

const matchCount = computed(() =>
  orderedCategories.value.reduce((sum, c) => sum + c.nodes.length, 0),
)

// The listed groups, each with its heading and rows ({ key, node, index }): while
// searching, every group holding a match or the one narrowed to, else the active
// group; index runs across all of them
const sections = computed(() => {
  let categories = []
  if (isSearching.value) {
    const narrowed = orderedCategories.value.find(c => c.id === searchGroup.value)
    categories = narrowed ? [narrowed] : orderedCategories.value
  } else if (activeCategory.value) {
    categories = [activeCategory.value]
  }
  let index = 0
  return categories.map(category => {
    const rows = sortNodes(category.nodes).map(node => ({
      key: `${category.id}:${node.id}`,
      node,
      index: index++,
    }))
    return {
      id: category.id,
      label: category.label,
      count: countLabel(rows.length),
      rows,
    }
  })
})

// Every listed row, in the order the arrow keys walk them
const visibleNodes = computed(() => sections.value.flatMap(section => section.rows))

// Highlighted row index into visibleNodes, -1 for none. Every list starts with
// none, so Enter adds nothing until the pointer or an arrow key lands on a row.
const highlighted = ref(-1)
const rowEls = []

watch(
  [searchQuery, selectedGroup, searchGroup, visibleNodes],
  () => {
    highlighted.value = -1
  },
  { immediate: true },
)

// The pointer's last position over the rows. A row is highlighted only when the
// pointer really moves: the mousemove a browser sends for a pointer resting
// where the dialog opened carries the position it already had.
let lastPointer = null

function onRowPointer(event, index, node) {
  const at = `${event.clientX},${event.clientY}`
  const moved = lastPointer !== null && lastPointer !== at
  lastPointer = at
  if (moved && !node.disabled) highlighted.value = index
}

// Moves the highlight by `step` to the next enabled row, wrapping at either
// end; from none, down lands on the first row and up on the last
function moveHighlight(step) {
  const rows = visibleNodes.value
  if (rows.length === 0) return
  let i = highlighted.value < 0 ? (step > 0 ? -1 : rows.length) : highlighted.value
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

<style scoped>
/* One card per row, two once the pane has room for both */
.node-pane {
  container-type: inline-size;
}

.node-grid {
  grid-template-columns: minmax(0, 1fr);
}

@container (min-width: 36rem) {
  .node-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>

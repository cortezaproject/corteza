<template>
  <div class="h-full flex flex-col gap-4 min-w-0" data-resource-list>
    <CPageHeader
      v-if="title || $slots.actions || $slots.header || $slots.filter || !hideSearch"
      :icon="icon"
      :resource="resource"
      :title="title"
      :description="description"
      class="shrink-0"
      data-test-id="resource-list-intro"
    >
      <template v-if="$slots.actions" #actions>
        <slot name="actions" />
      </template>
      <template v-if="$slots.header || $slots.filter || !hideSearch" #toolbar>
        <div
          class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 w-full border-t border-surface"
        >
          <div class="flex-1 min-w-0">
            <slot name="header" />
          </div>
          <div
            v-if="!hideSearch || $slots.filter"
            class="flex items-center justify-end gap-2"
            :class="hideSearch ? 'shrink-0' : 'flex-1'"
            data-toolbar-part="actions"
          >
            <div class="flex min-w-0">
              <slot v-if="$slots.filter" name="filter" />
            </div>
            <CInputSearch
              v-if="!hideSearch"
              :model-value="filter[queryField]"
              :placeholder="translations.searchPlaceholder"
              size="small"
              class="flex-1 min-w-0 max-w-xl"
              @update:model-value="$emit('update:filter', { ...filter, [queryField]: $event })"
            />
          </div>
        </div>
      </template>
    </CPageHeader>

    <CPanel
      flush
      fill
      class="flex-1"
      :class="{ '!border-0 !rounded-none !bg-transparent': embedded }"
    >
      <div class="flex-1 overflow-auto min-h-0 min-w-0 flex flex-col h-full w-full">
        <div
          v-if="filterChips.length"
          data-test-id="active-filters"
          class="flex items-center flex-wrap gap-2 px-3 py-2 border-b shrink-0"
        >
          <Chip
            v-for="chip in filterChips"
            :key="chip.key"
            removable
            class="text-sm rounded-border"
            @remove="clearFilters([chip.key])"
          >
            <template v-if="chip.tag">
              <span>{{ chip.value }}</span>
              <CPill :tone="severityMeaning(chip.tag.severity)">{{ chip.tag.value }}</CPill>
            </template>
            <template v-else>
              <span class="font-semibold text-primary">{{ chip.label }}</span>
              <slot :name="`filter-chip-${chip.key}`" :value="filter[chip.key]" :text="chip.value">
                <CLabelList v-if="chip.labels" :labels="filter[chip.key]" />
                <span v-else>{{ chip.value }}</span>
              </slot>
            </template>
          </Chip>
          <Button
            :label="t('general.resourceList.filter.reset')"
            icon="pi pi-filter-slash"
            severity="secondary"
            text
            size="small"
            @click="clearFilters(filterChips.map(c => c.key))"
          />
        </div>
        <DataTable
          ref="tableRef"
          v-model:selection="selected"
          v-model:expandedRows="expandedRows"
          :dataKey="primaryKey"
          :value="items"
          :loading="masked"
          :sortOrder="sorting.sortDesc ? -1 : 1"
          :sortField="sorting.sortBy"
          scrollable
          scrollHeight="flex"
          row-hover
          lazy
          resizableColumns
          columnResizeMode="expand"
          tableStyle="min-width: 50rem"
          :row-class="rowClass"
          :class="{ 'select-none': reorderableRows }"
          :pt="{
            root: { class: 'flex-1 flex flex-col min-h-0 max-w-full' },
            tableContainer: { class: 'flex-1 overflow-auto max-w-full' },
            emptyMessageCell: { class: 'h-full' },
            footer: { class: 'p-0 border-0' },
            rowExpansion: { class: EXPANSION_ROW },
          }"
          @sort="onSort"
          @row-click="$emit('row-click', $event)"
          @row-reorder="$emit('row-reorder', $event)"
        >
          <template #empty>
            <div v-if="!loading" class="flex items-center justify-center p-4 text-muted-color">
              {{ translations.noItems || t('general.resourceList.noItems') }}
            </div>
          </template>

          <Column
            v-if="selectable"
            selectionMode="multiple"
            headerStyle="width: 3rem"
            :pt="{ headerCell: { class: headerCellClass } }"
          />
          <Column
            v-if="expandable"
            :expander="true"
            style="width: 3rem"
            :pt="{ headerCell: { class: headerCellClass } }"
          />
          <Column
            v-if="reorderableRows"
            rowReorder
            headerStyle="width: 2.5rem"
            :pt="{
              headerCell: { class: headerCellClass },
              bodyCell: { class: 'cursor-move' },
            }"
          />
          <Column
            v-for="field in computedFields"
            :key="field.key"
            :field="field.key"
            :header="field.header || field.label"
            :sortable="field.sortable"
            :class="field.class"
            :style="field.style"
            :pt="{
              ...field.pt,
              headerCell: {
                ...field.pt?.headerCell,
                'data-field': field.key,
                class: [headerCellClass, field.pt?.headerCell?.class],
              },
            }"
            :frozen="field.frozen"
            :alignFrozen="field.alignFrozen"
          >
            <template v-if="sortingColumn === field.key" #sorticon="{ class: iconClass }">
              <i :class="[iconClass, 'pi pi-spin pi-spinner']" />
            </template>
            <template #body="slotProps">
              <span
                v-if="field.key === CHANGED_AT_KEY"
                :title="changedAtTitle(slotProps.data) || undefined"
                data-changed-at
              >
                <slot :name="`body-${field.key}`" :data="slotProps.data" :field="field">
                  {{ slotProps.data[field.key] }}
                </slot>
              </span>
              <slot v-else :name="`body-${field.key}`" :data="slotProps.data" :field="field">
                {{ slotProps.data[field.key] }}
              </slot>
            </template>
          </Column>

          <!-- Built-in actions column when actionItems prop is provided -->
          <Column
            v-if="actionItems"
            key="__actions"
            header=""
            class="text-right w-12"
            frozen
            alignFrozen="right"
            :pt="{
              headerCell: { class: [headerCellClass, 'border-l-0'] },
              bodyCell: { class: 'px-2 py-1 border-l-0' },
            }"
          >
            <template #body="slotProps">
              <Button
                v-if="actionItems(slotProps.data).length"
                icon="pi pi-ellipsis-v"
                text
                severity="secondary"
                size="small"
                class="row-action-btn w-full"
                @click.stop="showActionsMenu($event, slotProps.data)"
              />
            </template>
          </Column>

          <template v-if="expandable" #expansion="slotProps">
            <slot name="expansion" :data="slotProps.data" />
          </template>

          <template v-if="!hidePagination || $slots.footer" #footer>
            <slot name="footer" />
            <div v-if="!hidePagination" class="flex items-center flex-wrap gap-2 px-3 py-2">
              <div class="flex items-center text-sm">
                <span v-if="!hideTotal" class="whitespace-nowrap">
                  {{ getPagination }}
                </span>

                <Divider layout="vertical" />

                <div v-if="!hidePerPageOption" class="flex items-center gap-2 whitespace-nowrap">
                  <span>
                    {{ translations.recordsPerPage }}
                  </span>
                  <Select
                    :model-value="pagination.limit"
                    :options="perPageOptions"
                    size="small"
                    class="w-24"
                    @update:model-value="handlePerPageChange"
                  />
                </div>
              </div>

              <CPager
                class="ml-auto"
                :has-prev="hasPrevPage"
                :has-next="hasNextPage"
                :prev-label="translations.prevPagination"
                :next-label="translations.nextPagination"
                @first="goToPage()"
                @prev="goToPage('prevPage')"
                @next="goToPage('nextPage')"
              />
            </div>
          </template>
        </DataTable>
      </div>

      <!-- One popup shared by every row's actions button -->
      <Menu v-if="actionItems" ref="actionsMenuRef" :model="currentMenuItems" popup>
        <template #item="{ item, props: menuProps }">
          <router-link v-if="item.route" v-slot="{ href, navigate }" :to="item.route" custom>
            <a v-ripple :href="href" v-bind="menuProps.action" @click="navigate">
              <span :class="item.icon" />
              <span class="ml-2">{{ item.label }}</span>
            </a>
          </router-link>
          <a v-else v-ripple v-bind="menuProps.action" :class="item.class">
            <span :class="item.icon" />
            <span class="ml-2">{{ item.label }}</span>
          </a>
        </template>
      </Menu>
    </CPanel>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import CPill from '../chip/CPill.vue'
import { severityMeaning } from '../chip/pillTones'
import { useI18n } from 'vue-i18n'
import CInputSearch from '../input/CInputSearch.vue'
import CPager from './CPager.vue'
import CPageHeader from '../page/CPageHeader.vue'
import CPanel from '../card/CPanel.vue'
import CLabelList from '../label/CLabelList.vue'
import { CHANGED_AT_KEY, changedAtTitle, resourceState } from '../../composables/useChangedAt'
import { statusFilter, statusOf } from '../../composables/useResourceStatus'
import { useTableBusy } from '../../composables/useTableBusy'
import { useGrowOnlyColumns } from '../../composables/useGrowOnlyColumns'

const emit = defineEmits([
  'search',
  'sort',
  'row-click',
  'row-reorder',
  'update:filter',
  'page-change',
])

const props = defineProps({
  primaryKey: {
    type: String,
    required: true,
  },
  // The list's own heading above the toolbar: icon, title and a one-line
  // description, shown when `title` is set; `resource` (an RBAC type) gives
  // the icon its kind's glyph
  icon: {
    type: String,
    default: '',
  },
  resource: {
    type: String,
    default: '',
  },
  title: {
    type: String,
    default: '',
  },
  description: {
    type: String,
    default: '',
  },
  selectable: {
    type: Boolean,
    default: false,
  },
  // { key, header, sortable, class, style, pt, frozen, alignFrozen, wrap }; a
  // `wrap` column takes the room the others leave, as `name` does unless
  // `wrap: false`
  fields: {
    type: Array,
    default: () => [],
  },
  items: {
    type: Array,
    default: () => [],
  },
  filter: {
    type: Object,
    default: () => ({}),
  },
  expandable: {
    type: Boolean,
    default: false,
  },
  clickable: {
    type: Boolean,
    default: false,
  },
  sorting: {
    type: Object,
    default: () => ({}),
  },
  pagination: {
    type: Object,
    default: () => ({}),
  },
  loading: {
    type: Boolean,
    default: false,
  },
  queryField: {
    type: String,
    default: 'query',
  },
  // What `filter` holds when nothing is filtered; a labelled key that differs
  // from it shows as a chip above the table.
  filterDefaults: {
    type: Object,
    default: () => ({}),
  },
  // The lifecycle states the list's status filter picks from (deleted,
  // suspended, archived, disabled); a status other than Active is a chip.
  states: {
    type: Array,
    default: () => [],
  },
  // Filter keys shown as chips: `{ key: label }` for a without/including/only
  // state filter ('0'/'1'/'2'), shown as the option and the row-state tag, or
  // `{ key: { label, value: v => text } }`.
  filterLabels: {
    type: Object,
    default: () => ({}),
  },
  // The list sits inside another card: its table drops its own frame.
  embedded: { type: Boolean, default: false },
  hideSearch: {
    type: Boolean,
    default: false,
  },
  hidePagination: {
    type: Boolean,
    default: false,
  },
  // A drag-handle column; `row-reorder` carries the reordered rows and the
  // parent persists them. Only for a list shown whole, in its stored order.
  reorderableRows: {
    type: Boolean,
    default: false,
  },
  hideTotal: {
    type: Boolean,
    default: false,
  },
  hidePerPageOption: {
    type: Boolean,
    default: false,
  },
  perPageOptions: {
    type: Array,
    default: () => [10, 20, 50, 100],
  },
  translations: {
    type: Object,
    default: () => ({}),
  },
  /**
   * Function that receives row data and returns an array of PrimeVue MenuItem objects.
   * When provided, the component auto-adds an actions column with ellipsis button
   * and one popup Menu shared by every row.
   * Items can have: label, icon, command, class, route (for router-link), separator.
   * Flat only — Menu renders a nested `items` array as a section header with its
   * children inline, and drops anything deeper.
   */
  actionItems: {
    type: Function,
    default: null,
  },
})

const { t } = useI18n()
const selected = ref([])
const expandedRows = ref([])

const { masked, sortingColumn, sortStarted } = useTableBusy(() => props.loading)

const tableRef = ref(null)
useGrowOnlyColumns(() => tableRef.value?.$el, [() => props.items, () => props.fields], {
  flexible: key => props.fields.find(f => f.key === key)?.wrap ?? key === 'name',
})

function onSort(event) {
  emit('sort', event)
  sortStarted(event.sortField)
}

// -- Actions menu --
const actionsMenuRef = ref()
const currentMenuItems = ref([])

/**
 * Filters out the 'actions' field from the fields array when actionItems is provided,
 * since the component will render its own built-in actions column.
 */
const computedFields = computed(() => {
  if (props.actionItems) {
    return props.fields.filter(f => f.key !== 'actions')
  }
  return props.fields
})

/** Every header cell, the frozen actions column included, shares one look. */
const headerCellClass = 'bg-emphasis text-muted-color font-semibold uppercase text-sm tracking-wide'

// An expanded row's panel keeps the table's own row colours under the pointer;
// the row hover is for the rows themselves.
const EXPANSION_ROW = '!bg-[var(--p-datatable-row-background)] !text-[var(--p-datatable-row-color)]'

// show() rather than toggle(): one popup serves every row, so clicking a second
// row's button must re-anchor and open there rather than close the first.
function showActionsMenu(event, rowData) {
  currentMenuItems.value = props.actionItems(rowData)
  actionsMenuRef.value.show(event, event.currentTarget)
}

function hideActionsMenu() {
  if (actionsMenuRef.value) {
    actionsMenuRef.value.hide()
  }
}

defineExpose({
  hideActionsMenu,
})

const hasPrevPage = computed(() => !!props.pagination.prevPage)
const hasNextPage = computed(() => !!props.pagination.nextPage)

const getPagination = computed(() => {
  let { total = 0, limit = 10, page = 1 } = props.pagination
  total = isNaN(total) ? 0 : total

  const from = (page - 1) * limit + 1
  const to = limit > 0 ? Math.min(page * limit, total) : total
  const data = total === 1 ? props.translations.resourceSingle : props.translations.resourcePlural

  if (total > limit && props.translations.showingPagination) {
    return t(props.translations.showingPagination, { from, to, count: total, data })
  }

  if (total <= limit && props.translations.singlePluralPagination) {
    return t(props.translations.singlePluralPagination, { count: total, data }, total)
  }

  return `${from} - ${to} of ${total}`
})

const goToPage = direction => {
  if (!direction) {
    // First page
    emit('page-change', { pageCursor: '', page: 1 })
  } else if (direction === 'prevPage') {
    emit('page-change', { pageCursor: props.pagination.prevPage, page: props.pagination.page - 1 })
  } else if (direction === 'nextPage') {
    emit('page-change', { pageCursor: props.pagination.nextPage, page: props.pagination.page + 1 })
  }
}

const handlePerPageChange = value => {
  emit('page-change', { pageCursor: '', page: 1, limit: value })
}

const STATE_SEVERITY = {
  deleted: 'danger',
  suspended: 'contrast',
  archived: 'secondary',
  disabled: 'secondary',
}

const STATE_FILTER = { 0: 'excluded', 1: 'inclusive', 2: 'exclusive' }

const STATUS_CHIP = '__status'

const filterChips = computed(() => {
  const chips = []

  const status = statusOf(props.filter, props.states)
  if (status !== 'active') {
    chips.push({
      key: STATUS_CHIP,
      value: t('general.resourceList.status.label'),
      tag: { value: t(`general.resourceList.state.${status}`), severity: STATE_SEVERITY[status] },
    })
  }

  for (const [key, label] of Object.entries(props.filterLabels)) {
    if (String(props.filter[key] ?? '') === String(props.filterDefaults[key] ?? '')) continue
    const value = props.filter[key]
    const option = STATE_FILTER[value]
    if (typeof label === 'string' && option) {
      chips.push({
        key,
        value: t(`general.resourceList.filter.${option}`),
        tag: { value: label, severity: 'secondary' },
      })
    } else if (typeof label === 'string') {
      chips.push({ key, label, value: String(value ?? '') })
    } else {
      chips.push({ key, label: label.label, value: label.value(value) })
    }
  }

  // A `labels` filter holds catalogue keys and is shown as their pills.
  const labels = props.filter.labels
  if (!('labels' in props.filterLabels) && Array.isArray(labels) && labels.length) {
    chips.push({ key: 'labels', label: t('general.resourceLabels.filter.label'), labels: true })
  }

  return chips
})

function clearFilters(keys) {
  const reset = {}
  for (const k of keys) {
    if (k === STATUS_CHIP) Object.assign(reset, statusFilter('active', props.states))
    else if (k === 'labels') reset[k] = props.filterDefaults[k] ?? []
    else reset[k] = props.filterDefaults[k]
  }
  emit('update:filter', reset)
}

const rowClass = row => {
  return {
    'cursor-pointer': props.clickable,
    '[&>td]:text-muted-color': resourceState(row) === 'deleted',
  }
}
</script>

<style scoped>
:deep(.p-datatable-gridlines .p-datatable-paginator-bottom) {
  border-width: 0;
}

:deep(.p-datatable-gridlines :is(.p-datatable-thead, .p-datatable-tbody) tr > :first-child) {
  border-left: 0;
}

:deep(.p-datatable-gridlines :is(.p-datatable-thead, .p-datatable-tbody) tr > :last-child) {
  border-right: 0;
}

:deep(.p-datatable-gridlines .p-datatable-thead > tr > th) {
  border-top: 0;
}

:deep(.p-datatable-mask) {
  background: color-mix(in srgb, var(--p-content-background) 80%, transparent) !important;
}

:deep(.p-datatable-mask .p-icon-spin) {
  color: var(--p-primary-color);
}

/* The actively sorted column reads primary — label and sort arrow both — so
   the sort state is visible at a glance, not just by the small arrow. Done in
   CSS (not a conditional header class) because the Aura theme colours the
   sorted th/icon via its own higher-specificity token rules, which quietly win
   over a single utility class. */
:deep(th.p-datatable-column-sorted),
:deep(th.p-datatable-column-sorted .p-sortable-column-icon) {
  color: var(--p-primary-color);
}

:deep(.row-action-btn) {
  opacity: 0;
  transition: opacity 0.15s ease;
}

:deep(.p-datatable-tbody > tr:hover .row-action-btn) {
  opacity: 1;
}
</style>

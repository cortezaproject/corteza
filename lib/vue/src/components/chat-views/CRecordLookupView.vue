<template>
  <!-- One record: a card of its fields -->
  <CChatViewPanel v-if="card" :title="cardTitle" data-test-id="chat-view-record">
    <template #kind>
      <CTypeChip resource="compose:record" :label="t('mcpApp.view.record')" />
    </template>
    <template v-if="cardStatus" #aside>
      <CPill
        :tone="cardStatusColors ? 'plain' : 'neutral'"
        :style="cardStatusColors"
        data-test-id="chat-view-status"
      >
        {{ cardStatus }}
      </CPill>
    </template>

    <dl class="grid gap-x-4 gap-y-2 px-4 py-3 grid-cols-[repeat(auto-fit,minmax(9rem,1fr))]">
      <div v-for="f in cardFields" :key="f.name" class="min-w-0">
        <dt class="text-caption">{{ f.label || f.name }}</dt>
        <dd class="m-0 font-medium whitespace-normal break-words">
          <CRecordValue
            :field="f"
            :row="card"
            :refs="page.refs"
            :references="page.view?.references"
            chip="full"
            @open="emit('open', $event)"
          />
        </dd>
      </div>
    </dl>

    <slot
      v-if="hasMapSlot && cardMap.pins.length"
      name="map"
      :map="cardMap"
      :strip="true"
      :open="openRecord"
    />

    <template #footer>
      <span data-test-id="chat-view-source">
        <template v-if="cardLeftOut">
          {{ t('mcpApp.view.fieldsShown', { shown: cardShown, total: cardHeld }) }} ·
        </template>
        {{ t('mcpApp.view.fromModule', { module: page.view?.module.name || '' }) }}
        <template v-if="page.view?.module.namespace">· {{ page.view.module.namespace }}</template>
      </span>
      <a
        v-if="linkOf(card)"
        :href="linkOf(card)"
        target="_blank"
        rel="noopener noreferrer"
        class="ms-auto text-primary font-medium no-underline hover:underline"
        @click.prevent="emit('open', linkOf(card)!)"
      >
        {{ t('mcpApp.view.openRecord') }} ↗
      </a>
    </template>
  </CChatViewPanel>

  <!-- Several: a table -->
  <CChatViewPanel v-else :title="page.view?.module.name || ''" data-test-id="chat-view-table">
    <template #kind>
      <CTypeChip resource="compose:module" :label="t('mcpApp.view.module')" />
    </template>
    <template #aside>
      <CSegmented
        v-if="hasMap"
        v-model="mode"
        :options="modes"
        size="medium"
        test-id="chat-view-mode"
      />
      <span v-else class="text-xs text-muted-color tabular-nums" data-test-id="chat-view-count">
        {{ countText }}
      </span>
    </template>

    <slot
      v-if="hasMap && mode === 'map'"
      name="map"
      :map="tableMap"
      :strip="false"
      :open="openRecord"
    />

    <CResourceTable
      v-else
      :items="page.rows"
      :fields="tableFields"
      size="small"
      embedded
      scrollable
      scroll-height="24rem"
      :pt="VIEW_TABLE_PT"
      :row-class="(row: Row) => (linkOf(row) ? 'cursor-pointer' : '')"
      @row-click="openRow($event.data)"
    >
      <template v-for="col in columns" :key="col.name" #[`body-${col.name}`]="{ data }">
        <CPill
          v-if="col === tableStatusField && statusColors(data)"
          tone="plain"
          :style="statusColors(data)"
          data-test-id="chat-view-row-status"
        >
          {{ optionText(col, statusValue(data)) }}
        </CPill>
        <CRecordValue
          v-else
          :field="col"
          :row="data"
          :refs="page.refs"
          :references="page.view?.references"
          chip="compact"
          @open="emit('open', $event)"
        />
      </template>
    </CResourceTable>

    <div
      v-if="page.cursor && loadable && !(hasMap && mode === 'map')"
      class="flex flex-wrap items-center gap-3 px-4 py-2 border-t border-surface"
    >
      <Button
        :label="loading ? t('mcpApp.recordLookup.loading') : t('mcpApp.recordLookup.loadMore')"
        :loading="loading"
        size="small"
        severity="secondary"
        @click="emit('loadMore')"
      />
      <span v-if="loadError" class="text-red-500 text-xs">{{ loadError }}</span>
    </div>

    <template #footer>
      <span data-test-id="chat-view-source">
        <template v-if="hasMap">
          <span data-test-id="chat-view-count">{{ countText }}</span>
          ·
          <template v-if="tableMap.unplaced">
            {{ t('mcpApp.recordMap.unplaced', tableMap.unplaced) }} ·
          </template>
        </template>
        <template v-if="columns.length < tableHeld && !(hasMap && mode === 'map')">
          {{ t('mcpApp.view.fieldsShown', { shown: columns.length, total: fields.length }) }} ·
        </template>
        {{ t('mcpApp.view.fromRecords') }}
        <template v-if="page.view?.module.namespace">· {{ page.view.module.namespace }}</template>
      </span>
      <a
        v-if="page.view?.list"
        :href="page.view.list"
        target="_blank"
        rel="noopener noreferrer"
        class="ms-auto text-primary font-medium no-underline hover:underline"
        data-test-id="chat-view-open-list"
        @click.prevent="emit('open', page.view.list)"
      >
        {{ listText }} ↗
      </a>
    </template>
  </CChatViewPanel>
</template>

<script setup lang="ts">
import Button from 'primevue/button'
import { computed, ref, useSlots } from 'vue'
import { useI18n } from 'vue-i18n'
import CPill from '../chip/CPill.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import CSegmented from '../input/CSegmented.vue'
import CResourceTable from '../resource-table/CResourceTable.vue'
import CChatViewPanel from './CChatViewPanel.vue'
import CRecordValue from './CRecordValue.vue'
import { VIEW_TABLE_PT, viewColumn } from './chatViews'
import {
  type Page,
  type Row,
  columnsOf,
  isStatusField,
  optionColors,
  optionText,
  statusField,
  tableColumnsOf,
  titleField,
} from './recordLookup'
import { recordMapOf } from './recordMap'

// What a compose_record_lookup returned: a table of the records, or a card
// when it found exactly one, or returned the first of several in the order
// it asked for. A link opens through `open`, which the caller
// routes (a new tab in the chat, the host in an MCP Apps page). A caller that
// draws maps fills the `map` slot: records holding a location then open on a
// map with a Map / Table switch, and a card gets a map strip.
defineOptions({ name: 'CRecordLookupView' })

const props = withDefaults(
  defineProps<{
    page: Page
    // A further page can be fetched here (an MCP Apps page can; the chat cannot).
    loadable?: boolean
    loading?: boolean
    loadError?: string
  }>(),
  { loadable: false, loading: false, loadError: '' },
)

const emit = defineEmits<{ open: [url: string]; loadMore: [] }>()

const { t } = useI18n()

// The most fields a card shows besides its title and status.
const cardFieldsMax = 6

const fields = computed(() => columnsOf(props.page))

// A table draws the name, status and asked-about fields first, up to a few.
const columns = computed(() =>
  tableColumnsOf(fields.value, props.page.rows, props.page.view?.named),
)
const tableHeld = computed(
  () => fields.value.filter(f => props.page.rows.some(r => held(r, f.name))).length,
)
// The table's status column is a pill only where the status option sets
// colours; elsewhere it is the option's text.
const tableStatusField = computed(() => columns.value.find(isStatusField))

function statusValue(row: Row) {
  const f = tableStatusField.value
  return f ? String([row.values[f.name]].flat()[0] ?? '') : ''
}

function statusColors(row: Row) {
  const f = tableStatusField.value
  const v = statusValue(row)
  return f && v ? optionColors(f, v) : undefined
}

const tableFields = computed(() =>
  columns.value.map(f => viewColumn(f.name, f.label || f.name, f.kind === 'Number' && !f.multi)),
)

// More records match than came back: a further page, or a total beyond them.
const moreMatch = computed(
  () => !!props.page.cursor || (props.page.total ?? 0) > props.page.rows.length,
)

// One record is a card when it is all that matched, or the first in the
// caller's order; never where a further page can be loaded here.
const card = computed(() => {
  const p = props.page
  if (p.rows.length !== 1 || (p.cursor && props.loadable)) return undefined
  return !moreMatch.value || p.view?.sorted ? p.rows[0] : undefined
})
const cardTitleField = computed(() => card.value && titleField(fields.value, card.value))
const cardStatusField = computed(() => card.value && statusField(fields.value, card.value))
const cardTitle = computed(() => {
  const f = cardTitleField.value
  const v = f && card.value ? [card.value.values[f.name]].flat()[0] : ''
  return v || props.page.view?.module.name || ''
})
const cardStatusValue = computed(() => {
  const f = cardStatusField.value
  return f && card.value ? String([card.value.values[f.name]].flat()[0] ?? '') : ''
})
const cardStatus = computed(() =>
  cardStatusField.value && cardStatusValue.value
    ? optionText(cardStatusField.value, cardStatusValue.value)
    : '',
)
const cardStatusColors = computed(() =>
  cardStatusField.value && cardStatusValue.value
    ? optionColors(cardStatusField.value, cardStatusValue.value)
    : undefined,
)
const cardFields = computed(() => {
  const row = card.value
  if (!row) return []
  const skip = new Set([cardTitleField.value?.name, cardStatusField.value?.name])
  return fields.value.filter(f => !skip.has(f.name) && held(row, f.name)).slice(0, cardFieldsMax)
})

// The fields the card shows (its title's, its status's and the rest) against
// those holding a value; the footer counts them only when some were left out.
const cardShown = computed(
  () => cardFields.value.length + (cardTitleField.value ? 1 : 0) + (cardStatus.value ? 1 : 0),
)
const cardHeld = computed(() =>
  card.value ? fields.value.filter(f => held(card.value!, f.name)).length : 0,
)
const cardLeftOut = computed(() => cardShown.value < cardHeld.value)

function held(row: Row, name: string) {
  return [row.values[name]].flat().filter(Boolean).length > 0
}

const countText = computed(() => {
  const n = props.page.rows.length
  const total = props.page.total
  if (total !== undefined && total > n) return t('mcpApp.view.shownOf', { shown: n, total })
  if (props.page.cursor) return t('mcpApp.view.shownMore', { shown: n })
  return t('mcpApp.recordLookup.count', n)
})

// The whole module's list is what was found only when nothing narrowed it.
const listText = computed(() => {
  const total = props.page.total
  if (!props.page.view?.filtered && total !== undefined)
    return t('mcpApp.view.openAll', { count: total })
  return t('mcpApp.view.openModule', { module: props.page.view?.module.name || '' })
})

function linkOf(row: Row) {
  return props.page.view?.links?.[row.recordID]
}

const slots = useSlots()
const hasMapSlot = computed(() => !!slots.map)

const tableMap = computed(() => recordMapOf(props.page))
const cardMap = computed(() =>
  card.value ? recordMapOf({ ...props.page, rows: [card.value] }) : tableMap.value,
)
const hasMap = computed(() => hasMapSlot.value && tableMap.value.pins.length > 0)

const mode = ref<'map' | 'table'>('map')
const modes = computed(() => [
  { label: t('mcpApp.recordMap.map'), value: 'map' },
  { label: t('mcpApp.recordMap.table'), value: 'table' },
])

function openRecord(recordID: string) {
  const url = props.page.view?.links?.[recordID]
  if (url) emit('open', url)
}

function openRow(row: Row) {
  const url = linkOf(row)
  if (url) emit('open', url)
}
</script>

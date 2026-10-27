<template>
  <Dialog
    :visible="visible"
    modal
    :style="{ width: '55rem', height: '90vh' }"
    :breakpoints="{ '960px': '95vw' }"
    :draggable="false"
    :content-class="'flex-1 min-h-0 flex flex-col gap-4 !overflow-hidden'"
    data-test-id="mr-evr"
    @update:visible="$event || $emit('close')"
  >
    <template #header>
      <div class="flex items-center gap-3 min-w-0">
        <span
          class="shrink-0 grid place-items-center w-9 h-9 rounded-lg ring-1"
          :class="[BLUE.bg, BLUE.ring, BLUE.text]"
        >
          <i class="pi pi-book" />
        </span>
        <div class="flex flex-col min-w-0">
          <span class="text-base font-semibold text-color">{{ $t(`${R}.title`) }}</span>
          <span class="text-sm text-muted-color whitespace-normal break-words">
            {{ $t(`${R}.lead`) }}
          </span>
        </div>
      </div>
    </template>

    <RegisterToolbar
      v-model:filter="filter"
      v-model:query="query"
      :filters="filterSpecs"
      :search-placeholder="$t(`${R}.search`)"
      test-id="mr-evr"
    />

    <div class="flex-1 min-h-0 overflow-y-auto flex flex-col gap-4" data-test-id="mr-evr-list">
      <CEmptyState v-if="!shownGroups.length" data-test-id="mr-evr-none">
        {{ $t(`${R}.none`) }}
      </CEmptyState>

      <section
        v-for="g in shownGroups"
        :key="g.key"
        class="shrink-0 rounded-xl border border-surface overflow-clip"
        :data-test-id="`mr-evr-group-${g.key}`"
      >
        <div class="sticky top-0 z-10 bg-surface" data-test-id="mr-evr-group-head">
          <div class="flex items-center gap-2.5 px-3.5 py-2.5 bg-emphasis border-b border-surface">
            <i
              :class="[g.icon, g.hue ? hue(g.hue).text : 'text-muted-color']"
              class="shrink-0 text-sm"
              data-test-id="mr-evr-group-icon"
            />
            <span
              class="flex-1 min-w-0 text-sm font-semibold text-color whitespace-normal break-words"
            >
              {{ g.label }}
            </span>
            <span class="shrink-0 text-xs font-semibold text-muted-color">
              {{ $t(`${R}.events`, { count: g.items.length }, g.items.length) }}
            </span>
          </div>
        </div>
        <div
          v-for="e in g.items"
          :key="e.value"
          class="flex flex-wrap items-start gap-3 px-3.5 py-2.5 border-t border-surface first:border-t-0"
          :data-test-id="`mr-evr-event-${e.value}`"
        >
          <div class="flex-1 basis-56 min-w-0 flex flex-col items-start gap-1.5">
            <span class="text-sm font-semibold text-color whitespace-normal break-words">
              {{ e.label }}
            </span>
            <Button
              v-if="editable"
              :label="$t(`${R}.createRule`)"
              icon="pi pi-plus"
              size="small"
              severity="secondary"
              outlined
              :data-test-id="`mr-evr-create-${e.value}`"
              @click="$emit('create', e)"
            />
          </div>
          <span
            class="flex-1 basis-64 min-w-0 text-xs whitespace-normal break-words"
            :class="e.log ? 'text-color' : 'text-muted-color'"
          >
            {{ e.log ? logLine(e.log) : $t(`${R}.noLog`) }}
          </span>
          <span class="shrink-0 w-20 flex">
            <CPill :tone="SEVERITY_TONE[e.severity] || 'neutral'">
              {{ $t(`${R}.severities.${SEVERITY_TONE[e.severity] ? e.severity : 'other'}`) }}
            </CPill>
          </span>
        </div>
      </section>
    </div>

    <template #footer>
      <span class="flex-1 self-center text-xs text-muted-color" data-test-id="mr-evr-count">
        {{
          narrowed
            ? $t(`${R}.matching`, { shown, count: total })
            : $t(`${R}.count`, { count: total }, total)
        }}
      </span>
      <Button
        size="small"
        :label="$t(`${R}.close`)"
        severity="secondary"
        data-test-id="mr-evr-close"
        @click="$emit('close')"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { components, hue } from '@planetcrust/human-vue'
import { computed, provide, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ACTION_KINDS, eventGroups, eventMatches, logLine } from '../../config/monitoringRules'
import RegisterToolbar from '../shared/RegisterToolbar.vue'

// Every event a monitoring rule step may watch, by category, searchable by
// title, log message, category or key and narrowed by resource and kind of
// action; each one can start a new rule.
const props = defineProps({
  visible: { type: Boolean, default: false },
  catalogue: { type: Array, default: () => [] },
  editable: { type: Boolean, default: false },
})

defineEmits(['close', 'create'])

const { CEmptyState, CPill } = components
const { t } = useI18n()

const R = 'project.console.monitoringRules.reference'
const BLUE = hue('blue')

const KIND_ICON = {
  create: 'pi pi-plus',
  update: 'pi pi-pencil',
  delete: 'pi pi-trash',
  restore: 'pi pi-undo',
  read: 'pi pi-eye',
  other: 'pi pi-ellipsis-h',
}

const SEVERITY_TONE = {
  debug: 'neutral',
  info: 'info',
  notice: 'attention',
  warning: 'negative',
}

// The toolbar stays in the dialog, not the pane's header.
provide('projectPaneToolbar', null)

const query = ref('')
const filter = ref({ resource: [], kind: [] })
watch(
  () => props.visible,
  v => {
    if (!v) return
    query.value = ''
    filter.value = { resource: [], kind: [] }
  },
)

const groups = computed(() => eventGroups(props.catalogue))
const total = computed(() => groups.value.reduce((n, g) => n + g.items.length, 0))

const filterSpecs = computed(() => {
  const counts = {}
  for (const g of groups.value) for (const e of g.items) counts[e.kind] = (counts[e.kind] || 0) + 1
  return [
    {
      key: 'resource',
      label: t(`${R}.filter.resourceLabel`),
      all: t(`${R}.filter.resource`),
      multiple: true,
      filter: true,
      options: groups.value.map(g => ({
        value: g.key,
        label: g.label,
        icon: g.icon,
        count: g.items.length,
      })),
    },
    {
      key: 'kind',
      label: t(`${R}.filter.kindLabel`),
      all: t(`${R}.filter.kind`),
      multiple: true,
      checkbox: true,
      options: ACTION_KINDS.filter(k => counts[k]).map(k => ({
        value: k,
        label: t(`${R}.kinds.${k}`),
        icon: KIND_ICON[k],
        count: counts[k],
      })),
    },
  ]
})

const narrowed = computed(
  () => !!(query.value.trim() || filter.value.resource?.length || filter.value.kind?.length),
)

const shownGroups = computed(() => {
  const { resource = [], kind = [] } = filter.value
  return groups.value
    .filter(g => !resource?.length || resource.includes(g.key))
    .map(g => ({
      ...g,
      items: g.items.filter(
        e => (!kind?.length || kind.includes(e.kind)) && eventMatches(e, query.value),
      ),
    }))
    .filter(g => g.items.length)
})
const shown = computed(() => shownGroups.value.reduce((n, g) => n + g.items.length, 0))
</script>

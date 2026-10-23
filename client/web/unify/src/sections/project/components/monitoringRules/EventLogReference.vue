<template>
  <Dialog
    :visible="visible"
    modal
    :style="{ width: '55rem', height: '90vh' }"
    :breakpoints="{ '960px': '95vw' }"
    :draggable="false"
    :content-class="'flex-1 flex flex-col gap-4'"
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

    <div class="flex flex-wrap items-center gap-2" data-test-id="mr-evr-tools">
      <MultiSelect
        v-model="resources"
        :options="resourceOptions"
        option-label="label"
        option-value="value"
        :placeholder="$t(`${R}.filter.resource`)"
        :aria-label="$t(`${R}.filter.resource`)"
        :max-selected-labels="1"
        :selected-items-label="
          $t(`${R}.filter.resources`, { count: resources?.length || 0 }, resources?.length || 0)
        "
        filter
        show-clear
        class="w-full sm:w-56"
        data-test-id="mr-evr-filter-resource"
      >
        <template #option="{ option }">
          <IconLabel :icon="option.icon" :label="option.label" :count="option.count" />
        </template>
      </MultiSelect>
      <IconSelect
        v-model="kind"
        :options="kindOptions"
        :placeholder="$t(`${R}.filter.kind`)"
        :aria-label="$t(`${R}.filter.kind`)"
        show-clear
        class="w-full sm:w-44"
        data-test-id="mr-evr-filter-kind"
      />
      <IconField class="w-full sm:w-auto sm:flex-1 sm:min-w-64">
        <InputIcon class="pi pi-search" />
        <InputText
          v-model="query"
          :placeholder="$t(`${R}.search`)"
          fluid
          :aria-label="$t(`${R}.search`)"
          data-test-id="mr-evr-search"
        />
      </IconField>
    </div>

    <CEmptyState v-if="!shownGroups.length" data-test-id="mr-evr-none">
      {{ $t(`${R}.none`) }}
    </CEmptyState>

    <section
      v-for="g in shownGroups"
      :key="g.key"
      class="shrink-0 rounded-xl border border-surface overflow-hidden"
      :data-test-id="`mr-evr-group-${g.key}`"
    >
      <div class="flex items-center gap-2.5 px-3.5 py-2.5 bg-emphasis border-b border-surface">
        <i
          :class="g.icon"
          class="shrink-0 text-sm text-muted-color"
          data-test-id="mr-evr-group-icon"
        />
        <span class="flex-1 min-w-0 text-sm font-semibold text-color whitespace-normal break-words">
          {{ g.label }}
        </span>
        <span class="shrink-0 text-xs font-semibold text-muted-color">
          {{ $t(`${R}.events`, { count: g.items.length }, g.items.length) }}
        </span>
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

    <template #footer>
      <span class="flex-1 self-center text-xs text-muted-color" data-test-id="mr-evr-count">
        {{
          narrowed
            ? $t(`${R}.matching`, { shown, count: total })
            : $t(`${R}.count`, { count: total }, total)
        }}
      </span>
      <Button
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
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ACTION_KINDS, eventGroups, eventMatches, logLine } from '../../config/monitoringRules'
import IconLabel from '../shared/IconLabel.vue'
import IconSelect from '../shared/IconSelect.vue'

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

const SEVERITY_TONE = { debug: 'neutral', info: 'blue', notice: 'amber', warning: 'rose' }

const query = ref('')
const resources = ref([])
const kind = ref('')
watch(
  () => props.visible,
  v => {
    if (!v) return
    query.value = ''
    resources.value = []
    kind.value = ''
  },
)

const groups = computed(() => eventGroups(props.catalogue))
const total = computed(() => groups.value.reduce((n, g) => n + g.items.length, 0))

const resourceOptions = computed(() =>
  groups.value.map(g => ({ value: g.key, label: g.label, icon: g.icon, count: g.items.length })),
)

const kindOptions = computed(() => {
  const counts = {}
  for (const g of groups.value) for (const e of g.items) counts[e.kind] = (counts[e.kind] || 0) + 1
  return ACTION_KINDS.filter(k => counts[k]).map(k => ({
    value: k,
    label: t(`${R}.kinds.${k}`),
    icon: KIND_ICON[k],
    count: counts[k],
  }))
})

const narrowed = computed(() => !!(query.value.trim() || resources.value?.length || kind.value))

const shownGroups = computed(() =>
  groups.value
    .filter(g => !resources.value?.length || resources.value.includes(g.key))
    .map(g => ({
      ...g,
      items: g.items.filter(
        e => (!kind.value || e.kind === kind.value) && eventMatches(e, query.value),
      ),
    }))
    .filter(g => g.items.length),
)
const shown = computed(() => shownGroups.value.reduce((n, g) => n + g.items.length, 0))
</script>

<template>
  <div class="flex flex-col" :data-test-id="`dl-rules-${tab}`">
    <div class="flex flex-col gap-3 px-4 py-4">
      <ol class="flex items-center gap-1.5 flex-wrap" data-test-id="dl-rules-flow">
        <li v-for="(step, i) in flow" :key="step.key" class="flex items-center gap-1.5">
          <span
            class="inline-flex items-center gap-1.5 h-7 px-2.5 rounded-full text-xs font-semibold"
            :class="step.on ? 'bg-primary text-primary-contrast' : 'bg-emphasis text-muted-color'"
          >
            <i :class="step.icon" class="text-xs" />
            {{ $t(`project.console.dataLayer.rules.flow.${step.key}`) }}
          </span>
          <i v-if="i < flow.length - 1" class="pi pi-angle-right text-xs text-muted-color" />
        </li>
      </ol>
      <p class="text-sm text-muted-color whitespace-normal break-words">
        {{ $t(`project.console.dataLayer.rules.${tab}.intro`) }}
      </p>
    </div>

    <div
      class="hidden md:grid gap-x-4 px-4 py-3 border-y border-surface bg-emphasis text-muted-color font-semibold uppercase text-sm tracking-wide md:grid-cols-[minmax(10rem,1.3fr)_minmax(8rem,0.8fr)_minmax(16rem,3fr)]"
      data-test-id="dl-rules-header"
    >
      <span>{{ $t('project.console.dataLayer.field.columns.field') }}</span>
      <span>{{ $t('project.console.dataLayer.field.columns.kind') }}</span>
      <span>{{ $t(`project.console.dataLayer.rules.${tab}.title`) }}</span>
    </div>

    <div
      v-for="row in rows"
      :key="row.field.name"
      :role="editable ? 'button' : undefined"
      :tabindex="editable ? 0 : undefined"
      class="grid gap-x-4 gap-y-2 px-4 py-4 min-h-16 items-center border-b border-surface last:border-b-0 md:grid-cols-[minmax(10rem,1.3fr)_minmax(8rem,0.8fr)_minmax(16rem,3fr)]"
      :class="
        editable
          ? 'cursor-pointer hover:bg-emphasis focus-visible:outline-none focus-visible:bg-emphasis'
          : ''
      "
      :aria-label="
        editable
          ? $t('project.console.dataLayer.field.edit', { label: label(row.field) })
          : undefined
      "
      :data-test-id="`dl-rules-row-${row.field.name}`"
      @click="editable && $emit('open', row.field)"
      @keydown.enter.self.prevent="editable && $emit('open', row.field)"
      @keydown.space.self.prevent="editable && $emit('open', row.field)"
    >
      <span class="min-w-0 flex flex-col">
        <span class="text-sm font-semibold text-color whitespace-normal break-words">
          {{ label(row.field) }}
        </span>
        <span class="text-xs text-muted-color font-mono whitespace-normal break-words">
          {{ row.field.name }}
        </span>
      </span>
      <span><KindChip :kind="row.field.kind" /></span>
      <span class="min-w-0 flex flex-wrap items-center gap-1.5">
        <CPill
          v-for="r in row.rules"
          :key="r.required ? 'required' : r.index"
          v-tooltip.bottom="tooltipOf(r)"
          :tone="r.preset ? 'violet' : 'orange'"
          :icon="r.preset ? '' : 'pi pi-code'"
          data-test-id="dl-rules-chip"
        >
          {{ chipOf(r) }}
        </CPill>
        <span v-if="!row.rules.length" class="text-sm text-muted-color">—</span>
      </span>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { userFields } from '../../config/dataLayer'
import { fieldRules } from '../../config/dataLayerRules'
import KindChip from './KindChip.vue'

// One rule tab of a module: where the step sits between entry and storage,
// what it does, and every field as a row with its rules of this step as
// chips. Rules are edited in the field's dialog, which a row opens.
const props = defineProps({
  module: { type: Object, required: true },
  tab: { type: String, required: true },
  editable: { type: Boolean, default: false },
})

defineEmits(['open'])

const { CPill } = components
const { t } = useI18n()

// One path a value takes on every tab, so the steps stay put and only the
// tab's own step is highlighted.
const FLOW = ['entered', 'sanitize', 'validate', 'stored', 'format', 'shown']
const ICONS = {
  entered: 'pi pi-pencil',
  sanitize: 'pi pi-eraser',
  validate: 'pi pi-shield',
  stored: 'pi pi-database',
  format: 'pi pi-pen-to-square',
  shown: 'pi pi-eye',
}
const ACTIVE = { sanitization: 'sanitize', validation: 'validate', formatting: 'format' }

const flow = computed(() =>
  FLOW.map(key => ({ key, icon: ICONS[key], on: key === ACTIVE[props.tab] })),
)

const label = f => f.label || f.name

const rows = computed(() =>
  userFields(props.module).map(field => ({ field, rules: fieldRules(field, props.tab) })),
)

const chipOf = r =>
  r.preset
    ? t(`project.console.dataLayer.rules.${props.tab}.presets.${r.preset}`)
    : t('project.console.dataLayer.rules.custom')

// A custom rule's expression, and a validator's message, on hover.
const tooltipOf = r =>
  [r.preset ? '' : r.expr, r.required ? '' : r.error].filter(Boolean).join(' — ') || null
</script>

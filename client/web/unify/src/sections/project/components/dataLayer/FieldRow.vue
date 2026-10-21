<template>
  <div
    :role="editable ? 'button' : undefined"
    :tabindex="editable ? 0 : undefined"
    class="w-full text-left grid gap-x-4 gap-y-2 px-4 py-4 min-h-16 items-start border-b border-surface last:border-b-0 md:grid-cols-[minmax(10rem,1.3fr)_minmax(8rem,0.9fr)_minmax(10rem,1.6fr)_minmax(7rem,0.9fr)_minmax(10rem,1.4fr)_minmax(7rem,auto)_minmax(8rem,auto)]"
    :class="
      editable
        ? 'cursor-pointer hover:bg-emphasis focus-visible:outline-none focus-visible:bg-emphasis'
        : ''
    "
    :aria-label="editable ? $t('project.console.dataLayer.field.edit', { label }) : undefined"
    :data-test-id="`dl-field-${field.name}`"
    @click="editable && $emit('open')"
    @keydown.enter.self.prevent="editable && $emit('open')"
    @keydown.space.self.prevent="editable && $emit('open')"
  >
    <span class="min-w-0 flex flex-col">
      <span
        class="text-sm font-semibold text-color whitespace-normal break-words"
        data-test-id="dl-field-label"
      >
        {{ label }}
        <span v-if="field.isRequired" class="text-red-500" data-test-id="dl-field-required">*</span>
      </span>
      <span class="text-xs text-muted-color font-mono whitespace-normal break-words">
        {{ field.name }}
      </span>
    </span>

    <span class="flex flex-wrap items-center gap-1.5">
      <KindChip :kind="field.kind" />
      <CPill v-if="field.isMulti" tone="blue" variant="outline" data-test-id="dl-field-multiple">
        {{ $t('project.console.dataLayer.field.multiple') }}
      </CPill>
    </span>

    <span class="min-w-0 flex flex-wrap items-center gap-1.5">
      <template v-if="field.kind === 'Record'">
        <RelationChip
          v-if="target"
          :target="target.name"
          :fields="[label]"
          data-test-id="dl-field-target"
        />
        <span v-else class="text-sm text-muted-color" data-test-id="dl-field-target">
          {{ $t('project.console.dataLayer.field.noModule') }}
        </span>
      </template>
      <template v-else-if="field.kind === 'Select'">
        <CPill
          v-for="o in options"
          :key="o.value"
          variant="outline"
          tone="plain"
          data-test-id="dl-field-option-item"
        >
          {{ o.text }}
        </CPill>
      </template>
    </span>

    <span
      class="min-w-0 text-sm text-color whitespace-normal break-words"
      data-test-id="dl-field-default"
    >
      <span class="md:hidden text-xs text-muted-color">
        {{ $t('project.console.dataLayer.field.columns.default') }}:
      </span>
      {{ defaultText || '—' }}
    </span>

    <span class="min-w-0" data-test-id="dl-field-calculated">
      <code
        v-if="calculated"
        class="inline-flex items-start gap-1.5 rounded-md px-1.5 py-0.5 text-xs bg-emphasis text-color whitespace-pre-wrap break-all"
      >
        <i class="pi pi-calculator text-xs mt-0.5" />
        {{ calculated }}
      </code>
      <span v-else class="text-sm text-muted-color">—</span>
    </span>

    <span class="flex flex-wrap items-center gap-1.5 md:justify-end">
      <CPill v-if="uniqueMode" tone="teal" data-test-id="dl-field-unique-mode">
        {{ $t(`project.console.dataLayer.field.uniqueModes.${uniqueMode}`) }}
      </CPill>
    </span>

    <span class="flex items-center md:justify-end">
      <CPill
        v-if="sensitivityHidden"
        tone="neutral"
        icon="pi pi-lock"
        data-test-id="dl-field-sensitivity-restricted"
      >
        {{ $t('project.console.restricted.inline') }}
      </CPill>
      <button
        v-else
        type="button"
        class="rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary"
        :title="sensitivityTitle"
        :data-state="sensitivity ? sensitivity.level : 'default'"
        data-test-id="dl-field-sensitivity"
        @click.stop="$emit('sensitivity')"
        @keydown.enter.stop
        @keydown.space.stop
      >
        <StatusPill v-if="sensitivity" :tone="LEVEL_TONE[sensitivity.level]">
          {{ $t(`project.console.sensitiveData.levels.${sensitivity.level}`) }}
        </StatusPill>
        <CPill v-else tone="blue" variant="outline">
          {{ $t('project.console.dataLayer.sensitivity.byDefault', { level: internal }) }}
        </CPill>
      </button>
    </span>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { calculatedOf, defaultLabel, selectOptions, targetModuleID } from '../../config/dataLayer'
import { LEVEL_TONE } from '../../config/sensitiveData'
import StatusPill from '../StatusPill.vue'
import KindChip from './KindChip.vue'
import RelationChip from './RelationChip.vue'

// One field of a module as a row of its table: label and key, kind and
// Multiple, the module a relation points at or a Select's option labels, the
// default value, the expression that calculates it, how it must be unique,
// and its sensitivity level from the Sensitive Data Registry — Internal by
// default when no entry lists it — which opens that entry's summary. On an
// editable version the rest of the row opens the field's dialog.
const props = defineProps({
  field: { type: Object, required: true },
  modules: { type: Array, default: () => [] },
  editable: { type: Boolean, default: false },
  uniqueMode: { type: String, default: '' },
  // The Sensitive Data Registry entry that classifies the field, if any.
  sensitivity: { type: Object, default: null },
  // Whether the viewer's project roles hide the Sensitive Data Registry.
  sensitivityHidden: { type: Boolean, default: false },
})

defineEmits(['open', 'sensitivity'])

const { CPill } = components
const { t } = useI18n()

const label = computed(() => props.field.label || props.field.name)

const internal = computed(() => t('project.console.sensitiveData.levels.internal'))
const sensitivityTitle = computed(() =>
  props.sensitivity
    ? t('project.console.dataLayer.sensitivity.fromEntry', {
        name: props.sensitivity.name || t('project.console.sensitiveData.untitled'),
      })
    : t('project.console.dataLayer.sensitivity.notListed', { level: internal.value }),
)
const options = computed(() => selectOptions(props.field))
const calculated = computed(() => calculatedOf(props.field))

const defaultText = computed(() =>
  defaultLabel(props.field, yes =>
    t(`project.console.dataLayer.field.${yes ? 'boolYes' : 'boolNo'}`),
  ),
)

const target = computed(
  () => props.modules.find(m => m.moduleID === targetModuleID(props.field)) || null,
)
</script>

<template>
  <div v-for="g in groups" :key="g.key" :class="GROUP">
    <span class="text-item-title" :data-test-id="`${idPrefix}-group-${g.key}`">
      {{ $t(`${T}.groups.${g.key}`) }}
    </span>
    <div v-for="r in g.rows" :key="r.long" :class="r.long ? 'flex flex-col gap-3' : ROW">
      <CFormGroup
        v-for="f in r.fields"
        :key="f.key"
        :input-id="`${idPrefix}-field-${f.key}`"
        :label="$t(`${T}.fields.${f.key}`)"
      >
        <CInputSelect
          v-if="f.options"
          :model-value="modelValue[f.key] || null"
          :input-id="`${idPrefix}-field-${f.key}`"
          :options="f.options.map(v => ({ value: v, label: $t(`${T}.values.${f.key}.${v}`) }))"
          option-label="label"
          option-value="value"
          :placeholder="$t(`${T}.record.notSet`)"
          show-clear
          :disabled="!editable"
          :data-test-id="`${idPrefix}-field-${f.key}`"
          @update:model-value="set(f.key, $event)"
        />
        <MarkdownTextarea
          v-else-if="f.kind === 'longtext'"
          :id="`${idPrefix}-field-${f.key}`"
          :model-value="modelValue[f.key] || ''"
          rows="3"
          auto-resize
          :disabled="!editable"
          :data-test-id="`${idPrefix}-field-${f.key}`"
          @update:model-value="set(f.key, $event)"
        />
        <p
          v-else-if="f.kind === 'due'"
          :id="`${idPrefix}-field-${f.key}`"
          class="min-h-9 flex flex-col justify-center text-sm"
          :data-test-id="`${idPrefix}-field-${f.key}`"
        >
          <span class="text-color">
            {{ formatDate(modelValue[f.key], locale) || $t(`${T}.record.dueFromClock`) }}
          </span>
          <span class="text-caption">{{ $t(`${T}.record.dueHint`) }}</span>
        </p>
        <InputText
          v-else
          :id="`${idPrefix}-field-${f.key}`"
          :model-value="modelValue[f.key] || ''"
          :type="f.kind === 'datetime' ? 'datetime-local' : 'text'"
          :disabled="!editable"
          :data-test-id="`${idPrefix}-field-${f.key}`"
          @update:model-value="set(f.key, $event)"
        />
      </CFormGroup>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { fieldGroups } from '../../config/requests'
import { formatDate } from '../../utils/time'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

const { CInputSelect } = components
const { locale } = useI18n()

// The canonical fields a request type adds to the envelope, group by group,
// each group a full-width row of its own inside the caller's grid. Folded groups show once `showAll` is set, or while
// one of their fields is filled; `template` leaves out the fields a template
// cannot know, such as when something was detected.
const props = defineProps({
  type: { type: String, required: true },
  modelValue: { type: Object, default: () => ({}) },
  showAll: { type: Boolean, default: false },
  editable: { type: Boolean, default: false },
  template: { type: Boolean, default: false },
  idPrefix: { type: String, default: 'request' },
})

const emit = defineEmits(['update:modelValue'])

const T = 'project.console.requests'
const GROUP =
  'col-span-full border-t border-surface pt-3 flex flex-col gap-3 first:border-t-0 first:pt-0'
const ROW =
  'grid gap-x-4 gap-y-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,240px),1fr))]'

// A group's short fields share one row, its long texts follow at full width.
const groups = computed(() =>
  fieldGroups(props.type, props.template)
    .filter(g => !g.advanced || props.showAll || g.fields.some(f => props.modelValue[f.key]))
    .map(g => ({
      ...g,
      rows: [false, true]
        .map(long => ({ long, fields: g.fields.filter(f => (f.kind === 'longtext') === long) }))
        .filter(r => r.fields.length),
    })),
)

const set = (key, value) => {
  const fields = { ...props.modelValue }
  if (value) fields[key] = value
  else delete fields[key]
  emit('update:modelValue', fields)
}
</script>

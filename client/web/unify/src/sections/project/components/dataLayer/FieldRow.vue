<template>
  <div
    v-if="open"
    class="flex flex-col gap-3 px-4 py-3 border-t border-surface bg-emphasis"
    :data-test-id="`dl-field-${field.name}`"
    data-editing="true"
  >
    <div class="grid gap-3 items-start md:grid-cols-2 xl:grid-cols-4">
      <FormField :id="`${uid}-label`" :label="$t('project.console.dataLayer.field.label')">
        <InputText
          :id="`${uid}-label`"
          ref="labelInput"
          v-model="labelEntry"
          size="small"
          data-test-id="dl-field-label-input"
          @keydown.enter.prevent="commitLabel"
          @keydown.esc.prevent="cancel"
          @blur="commitLabel"
        />
      </FormField>
      <FormField :id="`${uid}-kind`" :label="$t('project.console.dataLayer.field.kind')">
        <IconSelect
          :model-value="field.kind"
          :input-id="`${uid}-kind`"
          :options="kindOptions"
          size="small"
          data-test-id="dl-field-kind"
          @update:model-value="setKind"
        />
      </FormField>
      <FormField
        v-if="field.kind === 'Record'"
        :id="`${uid}-module`"
        :label="$t('project.console.dataLayer.field.module')"
      >
        <IconSelect
          :model-value="targetModuleID(field)"
          :input-id="`${uid}-module`"
          :options="targetOptions"
          :placeholder="$t('project.console.dataLayer.field.noModule')"
          size="small"
          data-test-id="dl-field-module"
          @update:model-value="$emit('target', $event || '')"
        />
      </FormField>
      <FormField
        v-if="allowsMulti(field.kind)"
        :id="`${uid}-multi`"
        :label="$t('project.console.dataLayer.field.multiple')"
      >
        <div class="flex items-center gap-2 min-h-8">
          <ToggleSwitch
            :model-value="field.isMulti"
            :input-id="`${uid}-multi`"
            data-test-id="dl-field-multi"
            @update:model-value="$emit('multi', $event)"
          />
          <span class="text-sm text-muted-color">
            {{ $t('project.console.dataLayer.field.multipleHint') }}
          </span>
        </div>
      </FormField>
    </div>

    <FormField
      v-if="field.kind === 'Select'"
      :label="$t('project.console.dataLayer.field.options')"
      :hint="$t('project.console.dataLayer.field.optionsHint')"
    >
      <TagInput
        :model-value="selectValues(field)"
        :placeholder="$t('project.console.dataLayer.field.optionsPlaceholder')"
        test-id="dl-field-options"
        @update:model-value="$emit('options', $event)"
      />
    </FormField>

    <div class="flex items-center gap-3 flex-wrap">
      <Button
        :label="$t('project.console.dataLayer.field.delete')"
        icon="pi pi-trash"
        size="small"
        severity="danger"
        variant="outlined"
        data-test-id="dl-field-delete"
        @click="$emit('delete')"
      />
      <span class="flex-1 min-w-0 text-xs text-muted-color whitespace-normal break-words">
        {{ $t('project.console.dataLayer.field.key', { name: field.name }) }}
      </span>
      <Button
        :label="$t('project.console.dataLayer.field.done')"
        icon="pi pi-check"
        size="small"
        severity="secondary"
        data-test-id="dl-field-done"
        @click="$emit('close')"
      />
    </div>
  </div>

  <div
    v-else
    class="flex items-center gap-3 flex-wrap px-4 py-3 border-t border-surface"
    :data-test-id="`dl-field-${field.name}`"
  >
    <button
      v-if="editable"
      type="button"
      class="text-sm text-color text-left hover:underline"
      data-test-id="dl-field-label"
      @click="$emit('open')"
    >
      {{ label }}
    </button>
    <span v-else class="text-sm text-color" data-test-id="dl-field-label">{{ label }}</span>
    <KindChip :kind="field.kind" />
    <span
      v-if="field.isMulti"
      class="inline-flex items-center gap-1.5 text-xs font-semibold"
      data-test-id="dl-field-multiple"
    >
      <span class="text-muted-color">·</span>
      <span :class="hue('blue').text">{{ $t('project.console.dataLayer.field.multiple') }}</span>
    </span>
    <span
      v-if="field.kind === 'Record'"
      class="inline-flex items-center gap-1.5 text-xs text-muted-color"
      data-test-id="dl-field-target"
    >
      <i class="pi pi-arrow-right text-xs" />
      {{ targetName || $t('project.console.dataLayer.field.noModule') }}
    </span>
    <span
      v-if="field.kind === 'Select' && selectValues(field).length"
      class="min-w-0 text-xs text-muted-color whitespace-normal break-words"
      data-test-id="dl-field-option-list"
    >
      {{ selectValues(field).join(', ') }}
    </span>
    <CPill v-if="defaultText" data-test-id="dl-field-default">
      {{ $t('project.console.dataLayer.field.default', { value: defaultText }) }}
    </CPill>
    <CPill
      v-if="field.expressions?.value"
      v-tooltip.bottom="field.expressions.value"
      tone="blue"
      icon="pi pi-calculator"
      data-test-id="dl-field-calculated"
    >
      {{ $t('project.console.dataLayer.field.calculated') }}
    </CPill>
    <span class="flex-1" />
    <div class="flex items-center gap-2" data-test-id="dl-field-unique">
      <Select
        v-if="uniqueMode && editable"
        :model-value="uniqueMode"
        :options="uniqueOptions"
        option-label="label"
        option-value="value"
        size="small"
        :aria-label="$t('project.console.dataLayer.field.uniqueMode')"
        data-test-id="dl-field-unique-mode"
        @update:model-value="$emit('unique', $event)"
      />
      <span
        v-else-if="uniqueMode"
        class="text-xs text-muted-color"
        data-test-id="dl-field-unique-mode"
      >
        {{ $t(`project.console.dataLayer.field.uniqueModes.${uniqueMode}`) }}
      </span>
      <label :for="`${uid}-unique`" class="text-xs font-semibold text-muted-color">
        {{ $t('project.console.dataLayer.field.unique') }}
      </label>
      <ToggleSwitch
        :model-value="!!uniqueMode"
        :input-id="`${uid}-unique`"
        :disabled="!editable"
        data-test-id="dl-field-unique-toggle"
        @update:model-value="$emit('unique', $event ? 'exact' : '')"
      />
    </div>
    <Button
      v-if="editable"
      v-tooltip.bottom="$t('project.console.dataLayer.field.edit', { label })"
      :aria-label="$t('project.console.dataLayer.field.edit', { label })"
      icon="pi pi-pencil"
      size="small"
      severity="secondary"
      variant="text"
      rounded
      data-test-id="dl-field-edit"
      @click="$emit('open')"
    />
  </div>
</template>

<script setup>
import { computed, nextTick, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  allowsMulti,
  FIELD_KINDS,
  kindIcon,
  kindLabelKey,
  selectValues,
  targetModuleID,
} from '../../config/dataLayer'
import { components, hue } from '@planetcrust/human-vue'
import { UNIQUE_MODES } from '../../config/dataLayerRules'
import FormField from '../shared/FormField.vue'
import IconSelect from '../shared/IconSelect.vue'
import TagInput from '../shared/TagInput.vue'
import KindChip from './KindChip.vue'

// One field of a module: its label, kind chip and Multiple mark, for a
// relation the module it points at, its default value, whether it is
// calculated, and how it must be unique. While `open` (editable versions only)
// the row edits the label, kind, Multiple, target module or select options,
// and offers delete. Every change is emitted; the module owns the field.
const props = defineProps({
  field: { type: Object, required: true },
  modules: { type: Array, default: () => [] },
  editable: { type: Boolean, default: false },
  open: { type: Boolean, default: false },
  uniqueMode: { type: String, default: '' },
})

const emit = defineEmits([
  'open',
  'close',
  'label',
  'kind',
  'multi',
  'target',
  'options',
  'delete',
  'unique',
])

const { CPill } = components

const { t } = useI18n()
const uid = `dl-${useId()}`

const label = computed(() => props.field.label || props.field.name)

// What a new record starts with in this field, as people read it.
const defaultText = computed(() => {
  const values = (props.field.defaultValue || []).map(v => v.value).filter(v => v !== '')
  if (!values.length) return ''
  if (props.field.kind === 'Bool') {
    return t(`project.console.dataLayer.field.${values[0] === '1' ? 'boolYes' : 'boolNo'}`)
  }
  return values.join(', ')
})

const uniqueOptions = computed(() =>
  UNIQUE_MODES.map(value => ({
    value,
    label: t(`project.console.dataLayer.field.uniqueModes.${value}`),
  })),
)

const kindOptions = computed(() =>
  FIELD_KINDS.map(value => ({ value, label: t(kindLabelKey(value)), icon: kindIcon(value) })),
)

const targetOptions = computed(() =>
  props.modules.map(m => ({ value: m.moduleID, label: m.name, icon: 'pi pi-database' })),
)

const targetName = computed(
  () => props.modules.find(m => m.moduleID === targetModuleID(props.field))?.name || '',
)

const labelEntry = ref(props.field.label)
const labelInput = ref(null)

watch(
  () => props.field.label,
  v => (labelEntry.value = v),
)

// An opened row starts on its label.
watch(
  () => props.open,
  async open => {
    if (!open) return
    labelEntry.value = props.field.label
    await nextTick()
    labelInput.value?.$el?.focus()
    labelInput.value?.$el?.select()
  },
  { immediate: true },
)

// An empty label is refused: the last one comes back.
const commitLabel = () => {
  const value = labelEntry.value.trim()
  if (!value) return (labelEntry.value = props.field.label)
  if (value !== props.field.label) emit('label', value)
}

const cancel = () => {
  labelEntry.value = props.field.label
  emit('close')
}

const setKind = kind => {
  if (kind && kind !== props.field.kind) emit('kind', kind)
}
</script>

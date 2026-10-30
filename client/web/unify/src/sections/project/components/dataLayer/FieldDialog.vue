<template>
  <CDialog
    :visible="!!field"
    :title="
      $t('project.console.dataLayer.field.dialogTitle', { label: field?.label || field?.name })
    "
    data-test-id="dl-field-dialog"
    @update:visible="$event || $emit('close')"
    size="lg"
  >
    <div v-if="field" class="flex flex-col gap-8">
      <div class="grid gap-x-4 gap-y-6 md:grid-cols-2">
        <CFormGroup :input-id="`${uid}-label`" :label="$t('project.console.dataLayer.field.label')">
          <InputText
            :id="`${uid}-label`"
            v-model="d.label"
            :invalid="!d.label.trim()"
            autofocus
            data-test-id="dl-field-label-input"
          />
        </CFormGroup>
        <CFormGroup
          :input-id="`${uid}-kind`"
          :label="$t('project.console.dataLayer.field.kind')"
          :description="kindLocked ? $t('project.console.dataLayer.field.kindLocked') : ''"
        >
          <CInputSelect
            v-model="d.kind"
            :input-id="`${uid}-kind`"
            :options="kindOptions"
            option-value="value"
            option-look="chip"
            :show-clear="false"
            :disabled="kindLocked"
            data-test-id="dl-field-kind"
          />
        </CFormGroup>
        <CFormGroup
          v-if="d.kind === 'Record'"
          :input-id="`${uid}-module`"
          :label="$t('project.console.dataLayer.field.module')"
          :description="targetLocked ? $t('project.console.dataLayer.field.targetLocked') : ''"
          class="md:col-span-2"
        >
          <CInputSelect
            v-model="d.moduleID"
            :input-id="`${uid}-module`"
            :options="targetOptions"
            option-value="value"
            option-look="chip"
            :show-clear="false"
            :disabled="targetLocked"
            :placeholder="$t('project.console.dataLayer.field.noModule')"
            data-test-id="dl-field-module"
          />
        </CFormGroup>
      </div>

      <div class="grid gap-3 md:grid-cols-2 items-start" data-test-id="dl-field-toggles">
        <CInputToggleCard
          class="w-full max-w-none"
          v-model="d.isRequired"
          :label="$t('project.console.dataLayer.field.required')"
          :description="$t('project.console.dataLayer.field.requiredHint')"
          data-test-id="dl-field-required"
        />
        <CInputToggleCard
          class="w-full max-w-none"
          v-if="allowsMulti(d.kind)"
          v-model="d.isMulti"
          :label="$t('project.console.dataLayer.field.multiple')"
          :description="$t('project.console.dataLayer.field.multipleHint')"
          data-test-id="dl-field-multi"
        />
        <div class="flex flex-col gap-2">
          <CInputToggleCard
            class="w-full max-w-none"
            :model-value="d.unique !== NONE"
            :label="$t('project.console.dataLayer.field.unique')"
            :description="$t('project.console.dataLayer.field.uniqueHint')"
            data-test-id="dl-field-unique"
            @update:model-value="d.unique = $event ? 'exact' : NONE"
          />
          <CInputSelect
            v-if="d.unique !== NONE"
            v-model="d.unique"
            :options="uniqueOptions"
            option-label="label"
            option-value="value"
            size="small"
            :aria-label="$t('project.console.dataLayer.field.uniqueModeLabel')"
            data-test-id="dl-field-unique-mode"
          />
        </div>
      </div>

      <CFormGroup v-if="d.kind === 'Select'" :label="$t('project.console.dataLayer.field.options')">
        <ul class="flex flex-col gap-2" data-test-id="dl-field-options">
          <li
            v-for="(o, i) in d.options"
            :key="i"
            class="flex items-start gap-2"
            data-test-id="dl-field-option"
          >
            <div class="flex-1 min-w-0 flex flex-col gap-1">
              <InputText
                v-model="o.text"
                size="small"
                :aria-label="$t('project.console.dataLayer.field.optionLabel')"
                data-test-id="dl-field-option-label"
              />
              <InputText
                v-if="o.editValue"
                v-model.trim="o.value"
                size="small"
                class="font-mono text-xs"
                :aria-label="$t('project.console.dataLayer.field.optionValue')"
                data-test-id="dl-field-option-value-input"
              />
              <button
                v-else
                type="button"
                class="self-start text-caption hover:underline text-left"
                data-test-id="dl-field-option-value"
                @click="o.editValue = true"
              >
                {{ $t('project.console.dataLayer.field.storedAs', { value: o.value }) }}
              </button>
            </div>
            <Button
              icon="pi pi-trash"
              severity="secondary"
              variant="text"
              rounded
              size="small"
              :aria-label="$t('project.console.dataLayer.field.removeOption', { label: o.text })"
              data-test-id="dl-field-option-remove"
              @click="d.options.splice(i, 1)"
            />
          </li>
        </ul>
        <div class="flex items-center gap-2 mt-2">
          <InputText
            v-model="newOption"
            size="small"
            class="flex-1"
            :placeholder="$t('project.console.dataLayer.field.optionsPlaceholder')"
            data-test-id="dl-field-option-new"
            @keydown.enter.prevent="addOption"
          />
          <Button
            :label="$t('project.console.dataLayer.field.addOption')"
            icon="pi pi-plus"
            size="small"
            severity="secondary"
            :disabled="!newOption.trim()"
            data-test-id="dl-field-option-add"
            @click="addOption"
          />
        </div>
      </CFormGroup>

      <div class="flex flex-col gap-8">
        <div class="flex flex-col gap-6">
          <CFormGroup
            v-if="DEFAULT_KINDS.includes(d.kind)"
            :input-id="`${uid}-default`"
            :label="$t('project.console.dataLayer.field.defaultValue')"
            :description="$t('project.console.dataLayer.field.defaultHint')"
          >
            <CInputSelect
              v-if="d.kind === 'Bool' || d.kind === 'Select'"
              v-model="d.default"
              :input-id="`${uid}-default`"
              :options="defaultChoices"
              option-label="label"
              option-value="value"
              data-test-id="dl-field-default-input"
            />
            <InputText
              v-else
              :id="`${uid}-default`"
              v-model="d.default"
              :type="d.kind === 'Number' ? 'number' : 'text'"
              data-test-id="dl-field-default-input"
            />
          </CFormGroup>
          <CFormGroup
            :input-id="`${uid}-calculated`"
            :label="$t('project.console.dataLayer.field.calculatedValue')"
            :description="$t('project.console.dataLayer.field.calculatedHint')"
          >
            <Textarea
              :id="`${uid}-calculated`"
              v-model="d.calculated"
              rows="2"
              auto-resize
              class="font-mono text-sm"
              :placeholder="$t('project.console.dataLayer.field.calculatedPlaceholder')"
              data-test-id="dl-field-calculated-input"
            />
          </CFormGroup>
        </div>

        <div class="flex flex-col gap-6 border-t border-surface pt-6" data-test-id="dl-field-rules">
          <FieldRules
            v-for="tab in RULE_TABS"
            :key="tab"
            :field="ruleField"
            :module="module"
            :tab="tab"
          />
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex items-center gap-2 w-full">
        <Button
          size="small"
          v-if="!isNew"
          :label="$t('project.console.dataLayer.field.delete')"
          icon="pi pi-trash"
          severity="danger"
          variant="outlined"
          data-test-id="dl-field-delete"
          @click="$emit('delete')"
        />
        <span class="flex-1" />
        <Button
          size="small"
          :label="$t('project.console.dataLayer.field.cancel')"
          severity="secondary"
          variant="text"
          data-test-id="dl-field-cancel"
          @click="$emit('close')"
        />
        <Button
          size="small"
          :label="$t('project.console.dataLayer.field.apply')"
          icon="pi pi-check"
          :disabled="!d.label.trim()"
          data-test-id="dl-field-apply"
          @click="apply"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { components, isHue } from '@planetcrust/human-vue'
import { computed, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  allowsMulti,
  calculatedOf,
  DEFAULT_KINDS,
  defaultOf,
  FIELD_KINDS,
  kindIcon,
  kindLabelKey,
  moduleIdentity,
  optionValueFor,
  selectOptions,
  targetModuleID,
} from '../../config/dataLayer'
import { RULE_TABS, ruleListsOf, UNIQUE_MODES } from '../../config/dataLayerRules'
import FieldRules from './FieldRules.vue'

// One field of a module in a dialog: label, kind, target module, required,
// multiple, uniqueness, Select options (typed as labels, each value made from
// its label and editable on request), default value and the expression that
// calculates it. It edits a copy; Apply hands the copy back and the module's
// Save writes it.
const props = defineProps({
  // The field shown; null keeps the dialog closed.
  field: { type: Object, default: null },
  modules: { type: Array, default: () => [] },
  uniqueMode: { type: String, default: '' },
  // The module the field is on, for the fields a rule can point at.
  module: { type: Object, default: () => ({ fields: [] }) },
  // A field just added: no Delete, and Cancel drops it.
  isNew: { type: Boolean, default: false },
  // A saved field whose records fix its type.
  // A saved field of a module with records: its type, and the module a
  // Record field links to once it links to one, are fixed.
  kindLocked: { type: Boolean, default: false },
})

const emit = defineEmits(['apply', 'delete', 'close'])

const { CInputSelect, CInputToggleCard } = components

const { t } = useI18n()
const uid = `dl-field-${useId()}`

// PrimeVue's Select shows '' as nothing chosen, so "none" is a value of its own.
const NONE = '-'

const copyOf = f => ({
  label: f?.label || '',
  kind: f?.kind || 'String',
  moduleID: targetModuleID(f),
  isMulti: !!f?.isMulti,
  isRequired: !!f?.isRequired,
  unique: props.uniqueMode || NONE,
  options: selectOptions(f).map(o => ({ ...o, editValue: false })),
  default: defaultOf(f) || (['Bool', 'Select'].includes(f?.kind) ? NONE : ''),
  calculated: calculatedOf(f),
  rules: ruleListsOf(f),
})

const d = ref(copyOf(props.field))
const newOption = ref('')

watch(
  () => props.field,
  f => {
    d.value = copyOf(f)
    newOption.value = ''
  },
)

// A kind picked from a list starts on "none" rather than a blank choice.
watch(
  () => d.value.kind,
  kind => {
    const listed = ['Bool', 'Select'].includes(kind)
    if (listed && d.value.default === '') d.value.default = NONE
    if (!listed && d.value.default === NONE) d.value.default = ''
  },
)

// The field as its rules read it: its key, and the label and kind as edited,
// over the dialog's copy of its rule lists.
const ruleField = computed(() => ({
  name: props.field?.name || '',
  label: d.value.label,
  kind: d.value.kind,
  expressions: d.value.rules,
}))

const addOption = () => {
  const text = newOption.value.trim()
  if (!text) return
  const value = optionValueFor(
    text,
    d.value.options.map(o => o.value),
  )
  d.value.options.push({ value, text, editValue: false })
  newOption.value = ''
}

const kindOptions = computed(() =>
  FIELD_KINDS.map(value => ({ value, label: t(kindLabelKey(value)), icon: kindIcon(value) })),
)

const targetLocked = computed(() => props.kindLocked && !!targetModuleID(props.field))

const targetOptions = computed(() =>
  props.modules.map(m => ({ value: m.moduleID, label: m.name, ...moduleIdentity(m, isHue) })),
)

const uniqueOptions = computed(() => [
  ...UNIQUE_MODES.map(value => ({
    value,
    label: t(`project.console.dataLayer.field.uniqueModes.${value}`),
  })),
])

const defaultChoices = computed(() => {
  const none = { value: NONE, label: t('project.console.dataLayer.field.noDefault') }
  if (d.value.kind === 'Bool') {
    return [
      none,
      { value: '1', label: t('project.console.dataLayer.field.boolYes') },
      { value: '0', label: t('project.console.dataLayer.field.boolNo') },
    ]
  }
  return [none, ...d.value.options.map(o => ({ value: o.value, label: o.text || o.value }))]
})

const apply = () => {
  const { label, options, ...rest } = d.value
  emit('apply', {
    ...rest,
    unique: rest.unique === NONE ? '' : rest.unique,
    default: rest.default === NONE ? '' : rest.default,
    label: label.trim(),
    options: options
      .filter(o => o.text.trim() || o.value)
      .map(o => ({ value: o.value || optionValueFor(o.text), text: o.text.trim() })),
  })
}
</script>

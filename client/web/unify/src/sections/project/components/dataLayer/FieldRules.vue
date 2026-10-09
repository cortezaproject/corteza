<template>
  <section class="flex flex-col gap-2" :data-test-id="`dl-field-rules-${tab}`">
    <div class="flex flex-col">
      <span class="text-xs font-bold tracking-wide uppercase text-muted-color">
        {{ $t(`project.console.dataLayer.rules.${tab}.title`) }}
      </span>
      <span class="text-xs text-muted-color whitespace-normal break-words">
        {{ $t(`project.console.dataLayer.rules.${tab}.hint`) }}
      </span>
    </div>

    <div v-if="rules.length || pending" class="border border-surface rounded-lg overflow-hidden">
      <RuleCard
        v-for="r in rules"
        :key="r.index"
        class="first:border-t-0"
        :rule="r"
        :tab="tab"
        :module="module"
        editable
        compact
        :editing="editing === r.index"
        @edit="editing = r.index"
        @cancel="editing = null"
        @save="saveRule(r, $event)"
        @delete="deleteRule(r)"
      />
      <RuleCard
        v-if="pending"
        :class="rules.length ? '' : 'border-t-0'"
        :rule="pending"
        :tab="tab"
        :module="module"
        editable
        compact
        editing
        @cancel="pending = null"
        @save="addCustom($event)"
      />
    </div>

    <div class="flex items-center gap-2 flex-wrap" data-test-id="dl-rules-add">
      <Button
        v-for="p in presets"
        :key="p"
        :label="$t(`project.console.dataLayer.rules.${tab}.presets.${p}`)"
        icon="pi pi-plus"
        size="small"
        :severity="params.preset === p ? undefined : 'secondary'"
        variant="outlined"
        :data-test-id="`dl-rules-add-${p}`"
        @click="pickPreset(p)"
      />
      <Button
        :label="$t('project.console.dataLayer.rules.addCustom')"
        icon="pi pi-code"
        size="small"
        severity="secondary"
        variant="text"
        data-test-id="dl-rules-add-custom"
        @click="startCustom"
      />
    </div>

    <div v-if="params.preset" class="flex items-end gap-2 flex-wrap" data-test-id="dl-rules-params">
      <FormField
        v-for="p in presetParams(params.preset)"
        :id="`${uid}-${p}`"
        :key="p"
        :label="$t(`project.console.dataLayer.rules.validation.params.${p}`)"
      >
        <InputNumber
          v-model="params[p]"
          :input-id="`${uid}-${p}`"
          size="small"
          :max-fraction-digits="6"
          :data-test-id="`dl-rules-param-${p}`"
        />
      </FormField>
      <FormField
        v-if="presetOther(params.preset)"
        :id="`${uid}-other`"
        :label="$t(`project.console.dataLayer.rules.validation.params.${params.preset}`)"
      >
        <Select
          v-model="params.other"
          :input-id="`${uid}-other`"
          :options="otherOptions"
          option-label="label"
          option-value="value"
          size="small"
          class="min-w-48"
          :placeholder="$t('project.console.dataLayer.rules.validation.params.noOther')"
          data-test-id="dl-rules-param-other"
        />
      </FormField>
      <Button
        :label="$t('project.console.dataLayer.rules.add')"
        icon="pi pi-check"
        size="small"
        :disabled="!paramsComplete"
        data-test-id="dl-rules-param-add"
        @click="addPreset(params.preset)"
      />
      <Button
        :label="$t('project.console.dataLayer.rules.cancel')"
        size="small"
        severity="secondary"
        variant="text"
        @click="resetParams"
      />
    </div>
  </section>
</template>

<script setup>
import { computed, onMounted, reactive, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  addRule,
  fieldRules,
  otherFieldsFor,
  presetOther,
  presetParams,
  presetsFor,
  removeRule,
  setRule,
  transformExpr,
  validatorTest,
} from '../../config/dataLayerRules'
import FormField from '../shared/FormField.vue'
import RuleCard from './RuleCard.vue'

// One rule step of a field in its dialog: the field's sanitizers, validators
// or formatters, the presets that suit its kind, and a custom expression.
// Required is the dialog's own toggle, so it is not listed here. Changes are
// made on `field`, the dialog's copy.
const props = defineProps({
  field: { type: Object, required: true },
  module: { type: Object, required: true },
  tab: { type: String, required: true },
  // A preset (or 'custom') to start on when the section opens.
  start: { type: String, default: '' },
})

const { t } = useI18n()
const uid = `dl-field-rules-${useId()}`

const rules = computed(() => fieldRules(props.field, props.tab, { required: false }))
const presets = computed(() => presetsFor(props.tab, props.field))

const label = f => f.label || f.name

const params = reactive({ preset: '', min: null, max: null, other: '' })
const resetParams = () => Object.assign(params, { preset: '', min: null, max: null, other: '' })

const otherOptions = computed(() =>
  params.preset
    ? otherFieldsFor(params.preset, props.field, props.module).map(f => ({
        value: f.name,
        label: label(f),
      }))
    : [],
)

const paramsComplete = computed(() => {
  if (!params.preset) return false
  const nums = presetParams(params.preset)
  if (nums.some(p => params[p] == null)) return false
  if (nums.length === 2 && params.min > params.max) return false
  return !presetOther(params.preset) || !!params.other
})

// A preset with parameters asks for them first; the rest are added at once.
const pickPreset = p => {
  if (props.tab === 'validation' && (presetParams(p).length || presetOther(p))) {
    resetParams()
    params.preset = p
    return
  }
  addPreset(p)
}

const addPreset = p => {
  const f = props.field
  if (props.tab !== 'validation') {
    addRule(f, props.tab, transformExpr(p))
  } else {
    const { min, max, other } = params
    const otherField = (props.module.fields || []).find(x => x.name === other)
    const words = { label: label(f), min, max, other: otherField ? label(otherField) : '' }
    addRule(f, 'validation', {
      test: validatorTest(p, f, { min, max, other }),
      error: t(`project.console.dataLayer.rules.validation.errors.${p}`, words),
    })
  }
  resetParams()
}

const editing = ref(null)
const pending = ref(null)

const startCustom = () => {
  resetParams()
  editing.value = null
  pending.value = { field: props.field, index: -2, expr: '', error: '', preset: '', params: {} }
}

const addCustom = entry => {
  addRule(props.field, props.tab, entry)
  pending.value = null
}

const saveRule = (r, entry) => {
  setRule(props.field, props.tab, r.index, entry)
  editing.value = null
}

onMounted(() => {
  if (props.start === 'custom') startCustom()
  else if (props.start) pickPreset(props.start)
})

const deleteRule = r => {
  removeRule(props.field, props.tab, r.index)
  editing.value = null
}
</script>

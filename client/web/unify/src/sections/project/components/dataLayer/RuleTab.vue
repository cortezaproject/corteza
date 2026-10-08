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
      <p class="text-sm text-muted-color max-w-3xl whitespace-normal break-words">
        {{ $t(`project.console.dataLayer.rules.${tab}.intro`) }}
      </p>
    </div>

    <p
      v-if="!rules.length && !pending"
      class="px-4 py-3 border-t border-surface text-sm text-muted-color"
      data-test-id="dl-rules-empty"
    >
      {{ $t(`project.console.dataLayer.rules.${tab}.empty`) }}
    </p>

    <RuleCard
      v-for="r in rules"
      :key="`${r.field.name}-${r.required ? 'required' : r.index}`"
      :rule="r"
      :tab="tab"
      :module="module"
      :editable="editable"
      :editing="editing === keyOf(r)"
      @edit="editing = keyOf(r)"
      @cancel="editing = ''"
      @save="saveRule(r, $event)"
      @delete="deleteRule(r)"
    />

    <RuleCard
      v-if="pending"
      :rule="pending"
      :tab="tab"
      :module="module"
      editable
      editing
      @cancel="pending = null"
      @save="addCustom($event)"
    />

    <div
      v-if="editable && fields.length"
      class="flex flex-col gap-3 px-4 py-3 border-t border-surface"
      data-test-id="dl-rules-add"
    >
      <div class="flex items-center gap-2 flex-wrap">
        <label :for="`${uid}-field`" class="text-sm text-muted-color">
          {{ $t('project.console.dataLayer.rules.addFor') }}
        </label>
        <Select
          v-model="addField"
          :input-id="`${uid}-field`"
          :options="fieldOptions"
          option-label="label"
          option-value="value"
          size="small"
          class="min-w-48"
          data-test-id="dl-rules-field"
        />
        <Button
          v-if="tab === 'validation' && target && !target.isRequired"
          :label="$t('project.console.dataLayer.rules.validation.presets.required')"
          icon="pi pi-plus"
          size="small"
          severity="secondary"
          data-test-id="dl-rules-add-required"
          @click="setRequired(true)"
        />
        <Button
          v-for="p in presets"
          :key="p"
          :label="$t(`project.console.dataLayer.rules.${tab}.presets.${p}`)"
          icon="pi pi-plus"
          size="small"
          :severity="params.preset === p ? undefined : 'secondary'"
          :data-test-id="`dl-rules-add-${p}`"
          @click="pickPreset(p)"
        />
        <Button
          :label="$t('project.console.dataLayer.rules.addCustom')"
          icon="pi pi-code"
          size="small"
          severity="secondary"
          variant="outlined"
          data-test-id="dl-rules-add-custom"
          @click="startCustom"
        />
      </div>

      <div
        v-if="params.preset"
        class="flex items-end gap-2 flex-wrap"
        data-test-id="dl-rules-params"
      >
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
    </div>
  </div>
</template>

<script setup>
import { computed, reactive, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { userFields } from '../../config/dataLayer'
import {
  addRule,
  otherFieldsFor,
  presetOther,
  presetParams,
  presetsFor,
  removeRule,
  rulesOf,
  setRule,
  transformExpr,
  validatorTest,
} from '../../config/dataLayerRules'
import FormField from '../shared/FormField.vue'
import RuleCard from './RuleCard.vue'

// One rule tab of a module: where the step sits between entry and storage,
// what it does, the rules field by field, and an add bar that offers the
// presets that suit the chosen field, a Custom expression, and on Validation
// the field's Required flag. Each change is made on `module` and announced
// with `change`; the record saves it.
const props = defineProps({
  module: { type: Object, required: true },
  tab: { type: String, required: true },
  editable: { type: Boolean, default: false },
})

const emit = defineEmits(['change'])

const { t } = useI18n()
const uid = `dl-rules-${useId()}`

const FLOWS = {
  sanitization: ['entered', 'sanitize', 'validate', 'stored'],
  validation: ['entered', 'sanitize', 'validate', 'stored'],
  formatting: ['stored', 'format', 'shown'],
}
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
  FLOWS[props.tab].map(key => ({ key, icon: ICONS[key], on: key === ACTIVE[props.tab] })),
)

const fields = computed(() => userFields(props.module))
const rules = computed(() => rulesOf(props.module, props.tab))

const label = f => f.label || f.name
const fieldOptions = computed(() => fields.value.map(f => ({ value: f.name, label: label(f) })))

const addField = ref('')
watch(
  fields,
  list => {
    if (!list.some(f => f.name === addField.value)) addField.value = list[0]?.name || ''
  },
  { immediate: true },
)

const target = computed(() => fields.value.find(f => f.name === addField.value) || null)
const presets = computed(() => presetsFor(props.tab, target.value))

// --- presets ------------------------------------------------------------------

const params = reactive({ preset: '', min: null, max: null, other: '' })

const resetParams = () => Object.assign(params, { preset: '', min: null, max: null, other: '' })

watch(addField, resetParams)
watch(() => props.tab, resetParams)

const otherOptions = computed(() =>
  params.preset && target.value
    ? otherFieldsFor(params.preset, target.value, props.module).map(f => ({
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
  const f = target.value
  if (!f) return
  if (props.tab !== 'validation') {
    addRule(f, props.tab, transformExpr(p))
  } else {
    const { min, max, other } = params
    const otherField = fields.value.find(x => x.name === other)
    const words = { label: label(f), min, max, other: otherField ? label(otherField) : '' }
    addRule(f, 'validation', {
      test: validatorTest(p, f, { min, max, other }),
      error: t(`project.console.dataLayer.rules.validation.errors.${p}`, words),
    })
  }
  resetParams()
  emit('change')
}

const setRequired = on => {
  if (!target.value) return
  target.value.isRequired = on
  emit('change')
}

// --- custom rules -------------------------------------------------------------

const keyOf = r => `${r.field.name}-${r.index}`
const editing = ref('')
const pending = ref(null)

watch(
  () => props.tab,
  () => {
    editing.value = ''
    pending.value = null
  },
)

const startCustom = () => {
  if (!target.value) return
  resetParams()
  editing.value = ''
  pending.value = { field: target.value, index: -2, expr: '', error: '', preset: '', params: {} }
}

const addCustom = entry => {
  addRule(pending.value.field, props.tab, entry)
  pending.value = null
  emit('change')
}

const saveRule = (r, entry) => {
  setRule(r.field, props.tab, r.index, entry)
  editing.value = ''
  emit('change')
}

const deleteRule = r => {
  if (r.required) {
    r.field.isRequired = false
  } else {
    removeRule(r.field, props.tab, r.index)
  }
  editing.value = ''
  emit('change')
}
</script>

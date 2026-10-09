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

    <PresetParams
      v-if="params.preset"
      :field="field"
      :module="module"
      :preset="params.preset"
      @add="addValidator"
      @cancel="resetParams"
    />
  </section>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import {
  addRule,
  fieldRules,
  presetOther,
  presetParams,
  presetsFor,
  removeRule,
  setRule,
  transformExpr,
} from '../../config/dataLayerRules'
import PresetParams from './PresetParams.vue'
import RuleCard from './RuleCard.vue'

// One rule step of a field in its dialog: the field's sanitizers, validators
// or formatters, the presets that suit its kind, and a custom expression.
// Required is the dialog's own toggle, so it is not listed here. Changes are
// made on `field`, the dialog's copy.
const props = defineProps({
  field: { type: Object, required: true },
  module: { type: Object, required: true },
  tab: { type: String, required: true },
})

const rules = computed(() => fieldRules(props.field, props.tab, { required: false }))
const presets = computed(() => presetsFor(props.tab, props.field))

// The validator preset whose values are being asked for.
const params = reactive({ preset: '' })
const resetParams = () => (params.preset = '')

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
  addRule(props.field, props.tab, transformExpr(p))
  resetParams()
}

const addValidator = rule => {
  addRule(props.field, 'validation', rule)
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

const deleteRule = r => {
  removeRule(props.field, props.tab, r.index)
  editing.value = null
}
</script>

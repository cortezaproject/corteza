<template>
  <div
    class="flex items-start gap-3 px-4 py-3 border-t border-surface"
    :data-test-id="`dl-rule-${rule.field.name}-${rule.required ? 'required' : rule.index}`"
    :data-preset="rule.preset || 'custom'"
  >
    <div class="flex flex-col gap-1.5 flex-1 min-w-0">
      <div v-if="!compact" class="flex items-center gap-2 flex-wrap">
        <span class="text-sm font-semibold text-color whitespace-normal break-words">
          {{ fieldLabel }}
        </span>
        <KindChip :kind="rule.field.kind" />
      </div>

      <template v-if="!editing">
        <div class="flex items-baseline gap-2 flex-wrap text-sm">
          <span class="text-xs font-bold tracking-wider uppercase" :class="verbClass">
            {{ $t(`project.console.dataLayer.rules.${tab}.verb`) }}
          </span>
          <span class="text-color whitespace-normal break-words" data-test-id="dl-rule-says">
            {{ says }}
          </span>
        </div>
        <div
          v-if="tab === 'validation'"
          class="flex items-center gap-1.5 text-sm"
          :class="hue('red').text"
          data-test-id="dl-rule-error"
        >
          <i class="pi pi-exclamation-circle text-xs" />
          <span class="whitespace-normal break-words">{{ errorText }}</span>
        </div>
        <div class="flex items-center gap-2 flex-wrap">
          <CPill :tone="rule.preset ? 'violet' : 'orange'" data-test-id="dl-rule-chip">
            {{ chip }}
          </CPill>
          <code
            v-if="rule.expr"
            class="px-2 py-0.5 rounded-md border border-surface bg-emphasis text-xs text-muted-color whitespace-normal break-all"
            data-test-id="dl-rule-expr"
          >
            {{ rule.expr }}
          </code>
        </div>
      </template>

      <div v-else class="flex flex-col gap-2" data-test-id="dl-rule-editor">
        <CInputExpression
          v-model="exprEntry"
          dialect="expr"
          :scope="scope"
          :min-lines="1"
          size="small"
          :invalid="!exprEntry.trim()"
          :placeholder="$t(`project.console.dataLayer.rules.${tab}.exprPlaceholder`)"
          data-test-id="dl-rule-expr-input"
        />
        <InputText
          v-if="tab === 'validation'"
          v-model="errorEntry"
          size="small"
          :invalid="!errorEntry.trim()"
          :placeholder="$t('project.console.dataLayer.rules.validation.errorPlaceholder')"
          data-test-id="dl-rule-error-input"
        />
        <div class="flex items-center gap-2">
          <Button
            :label="$t('project.console.dataLayer.rules.save')"
            icon="pi pi-check"
            size="small"
            :disabled="!complete"
            data-test-id="dl-rule-save"
            @click="save"
          />
          <Button
            :label="$t('project.console.dataLayer.rules.cancel')"
            size="small"
            severity="secondary"
            variant="text"
            data-test-id="dl-rule-cancel"
            @click="$emit('cancel')"
          />
        </div>
      </div>
    </div>

    <template v-if="editable && !editing">
      <Button
        v-if="!rule.preset"
        v-tooltip.bottom="$t('project.console.dataLayer.rules.edit')"
        :aria-label="$t('project.console.dataLayer.rules.edit')"
        icon="pi pi-pencil"
        size="small"
        severity="secondary"
        variant="text"
        rounded
        data-test-id="dl-rule-edit"
        @click="$emit('edit')"
      />
      <Button
        v-tooltip.bottom="$t('project.console.dataLayer.rules.delete')"
        :aria-label="$t('project.console.dataLayer.rules.delete')"
        icon="pi pi-trash"
        size="small"
        severity="secondary"
        variant="text"
        rounded
        data-test-id="dl-rule-delete"
        @click="$emit('delete')"
      />
    </template>
  </div>
</template>

<script setup>
import { buildFieldExprScope, components, hue } from '@planetcrust/human-vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { isCompleteRule } from '../../config/dataLayerRules'
import KindChip from './KindChip.vue'

// One rule of a Data Layer rule tab: the field it is on, what it does in
// words, a validator's message, its preset (or Custom) and its expression.
// A custom rule edits as an expression, with a message on Validation, and is
// saved only once complete; a new custom rule starts in `editing`.
const props = defineProps({
  rule: { type: Object, required: true },
  tab: { type: String, required: true },
  module: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  editing: { type: Boolean, default: false },
  // Inside a field's own dialog: the field is not named again.
  compact: { type: Boolean, default: false },
})

const emit = defineEmits(['edit', 'cancel', 'save', 'delete'])

const { CPill } = components
const { t } = useI18n()

const label = f => f.label || f.name
const fieldLabel = computed(() => label(props.rule.field))

const otherLabel = computed(() => {
  const name = props.rule.params?.other
  const f = (props.module.fields || []).find(x => x.name === name)
  return f ? label(f) : name || ''
})

const words = computed(() => ({
  ...props.rule.params,
  label: fieldLabel.value,
  other: otherLabel.value,
}))

const says = computed(() =>
  t(
    `project.console.dataLayer.rules.${props.tab}.says.${props.rule.preset || 'custom'}`,
    words.value,
  ),
)

const chip = computed(() =>
  props.rule.preset
    ? t(`project.console.dataLayer.rules.${props.tab}.presets.${props.rule.preset}`)
    : t('project.console.dataLayer.rules.custom'),
)

const errorText = computed(() =>
  props.rule.required
    ? t('project.console.dataLayer.rules.validation.requiredError', { label: fieldLabel.value })
    : props.rule.error,
)

const verbClass = computed(
  () =>
    ({ validation: hue('red'), sanitization: hue('violet'), formatting: hue('teal') })[props.tab]
      .text,
)

const scope = computed(() =>
  props.tab === 'validation'
    ? buildFieldExprScope('validator', props.module)
    : buildFieldExprScope('sanitizer'),
)

const exprEntry = ref('')
const errorEntry = ref('')

watch(
  () => props.editing,
  on => {
    if (!on) return
    exprEntry.value = props.rule.expr || ''
    errorEntry.value = props.rule.error || ''
  },
  { immediate: true },
)

const entry = computed(() =>
  props.tab === 'validation'
    ? { test: exprEntry.value.trim(), error: errorEntry.value.trim() }
    : exprEntry.value.trim(),
)

const complete = computed(() => isCompleteRule(props.tab, entry.value))

const save = () => {
  if (complete.value) emit('save', entry.value)
}
</script>

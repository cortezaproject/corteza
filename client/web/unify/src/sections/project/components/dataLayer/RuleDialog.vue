<template>
  <Dialog
    :visible="!!field && !!tab && !!preset"
    modal
    :header="header"
    :style="{ width: '40rem' }"
    :breakpoints="{ '768px': '95vw' }"
    data-test-id="dl-rule-dialog"
    @update:visible="$event || $emit('close')"
  >
    <div v-if="field" class="flex flex-col gap-3">
      <p class="text-sm text-muted-color whitespace-normal break-words">
        {{ $t(`project.console.dataLayer.rules.${tab}.hint`) }}
      </p>
      <div v-if="preset === 'custom'" class="border border-surface rounded-lg overflow-hidden">
        <RuleCard
          class="border-t-0"
          :rule="pending"
          :tab="tab"
          :module="module"
          editable
          compact
          editing
          @cancel="$emit('close')"
          @save="$emit('add', $event)"
        />
      </div>
      <PresetParams
        v-else
        :field="field"
        :module="module"
        :preset="preset"
        @add="$emit('add', $event)"
        @cancel="$emit('close')"
      />
    </div>
  </Dialog>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import PresetParams from './PresetParams.vue'
import RuleCard from './RuleCard.vue'

// One rule being added from a rule tab's row: the values a preset needs, or a
// custom expression (with its message on Validation), and nothing else of the
// field. Add hands the finished rule back; the module's Save writes it.
const props = defineProps({
  // The field the rule is for; null keeps the dialog closed.
  field: { type: Object, default: null },
  module: { type: Object, required: true },
  tab: { type: String, default: '' },
  // A validator preset, or 'custom'.
  preset: { type: String, default: '' },
})

defineEmits(['add', 'close'])

const { t } = useI18n()

const header = computed(() => {
  if (!props.field || !props.tab) return ''
  const what =
    props.preset === 'custom'
      ? t('project.console.dataLayer.rules.custom')
      : t(`project.console.dataLayer.rules.${props.tab}.presets.${props.preset}`)
  return t('project.console.dataLayer.rules.addTitle', {
    step: t(`project.console.dataLayer.rules.${props.tab}.title`),
    what: what.replace(/…$/, ''),
    label: props.field.label || props.field.name,
  })
})

const pending = computed(() => ({
  field: props.field,
  index: -2,
  expr: '',
  error: '',
  preset: '',
  params: {},
}))
</script>

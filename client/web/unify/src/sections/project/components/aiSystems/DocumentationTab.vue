<template>
  <PanelBody>
    <CPanel
      :icon="icon"
      :hue="hue"
      :title="$t(`${T}.title`)"
      :description="$t(`${T}.text`)"
      :data-test-id="testId"
    >
      <template #actions>
        <span
          class="rounded-full bg-emphasis px-2 py-0.5 text-[0.7rem] font-bold text-muted-color whitespace-nowrap"
          :data-test-id="`${testId}-recorded`"
        >
          {{ $t(`${T}.recorded`, count) }}
        </span>
      </template>

      <div class="grid gap-4 md:grid-cols-2">
        <CFormGroup
          v-for="p in points"
          :key="p.key"
          :input-id="`${testId}-${p.key}`"
          :label="$t(`${T}.points.${p.key}.label`)"
          :description="$t(`${T}.points.${p.key}.hint`)"
        >
          <MarkdownTextarea
            v-if="p.long"
            :id="`${testId}-${p.key}`"
            :model-value="bag[p.key] || ''"
            rows="3"
            auto-resize
            :placeholder="$t('project.console.aiSystems.documentation.long')"
            :disabled="!editable"
            :data-test-id="`${testId}-${p.key}`"
            @update:model-value="set(p.key, $event)"
          />
          <InputText
            v-else
            :id="`${testId}-${p.key}`"
            :model-value="bag[p.key] || ''"
            :placeholder="$t('project.console.aiSystems.documentation.short')"
            :disabled="!editable"
            :data-test-id="`${testId}-${p.key}`"
            @update:model-value="set(p.key, $event)"
          />
        </CFormGroup>
      </div>
    </CPanel>
  </PanelBody>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { recorded } from '../../config/aiDocumentation'
import PanelBody from '../shared/PanelBody.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'

const { CPanel } = components

// Govern › AI Systems › Human oversight or Transparency: one card of the
// points an article asks for, each a prose answer on the system's meta, with
// how many are recorded. Every edit emits the whole bag.
const props = defineProps({
  modelValue: { type: Object, default: () => ({}) },
  // The locale key under `project.console.aiSystems`; also names the tab.
  section: { type: String, required: true },
  points: { type: Array, required: true },
  icon: { type: String, required: true },
  hue: { type: String, required: true },
  editable: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

const emit = defineEmits(['update:modelValue'])

const T = computed(() => `project.console.aiSystems.${props.section}`)
const bag = computed(() => props.modelValue || {})
const count = computed(() => recorded(bag.value, props.points))

const set = (key, value) => {
  if (!props.editable) return
  emit('update:modelValue', { ...bag.value, [key]: value })
}
</script>

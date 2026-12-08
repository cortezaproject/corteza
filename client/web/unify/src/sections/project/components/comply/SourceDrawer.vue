<template>
  <Drawer
    :visible="!!source"
    :position="direction === 'rtl' ? 'left' : 'right'"
    :style="{ width: 'min(28rem, 100vw)' }"
    :header="w(`source.title`)"
    data-test-id="comply-source"
    @update:visible="v => !v && $emit('close')"
  >
    <div v-if="source" class="flex flex-col gap-4">
      <div class="flex flex-col gap-1">
        <span :class="LABEL">{{ source.requirement }}</span>
        <p class="text-body whitespace-pre-line break-words" data-test-id="comply-source-value">
          {{ source.sourced }}
        </p>
      </div>
      <div class="flex flex-col gap-1">
        <span :class="LABEL">{{ w(`source.record`) }}</span>
        <span class="text-item-title" data-test-id="comply-source-where">
          {{ source.where }}
        </span>
        <span v-if="source.legalRef" :class="LEGAL_REF" class="self-start">
          {{ source.legalRef }}
        </span>
      </div>
      <p class="text-description">{{ w(`source.note`) }}</p>
      <Button
        v-if="target"
        :label="w(`source.open`, { where: whereName })"
        icon="pi pi-arrow-up-right"
        icon-pos="right"
        severity="secondary"
        size="small"
        class="self-start"
        data-test-id="comply-source-open"
        as="router-link"
        :to="goTo"
        @click="closeOnPlainClick"
      />
    </div>
  </Drawer>
</template>

<script setup>
import { usePageDirection } from '@planetcrust/human-vue'
import { useComplyWords } from '../../composables/useComplyWords'
import Drawer from 'primevue/drawer'
import { computed } from 'vue'
import { areaRoute, LEGAL_REF } from '../../config/comply'

// Where one sourced row of a report was read from: the value, the project
// record it comes from, and a way there to change it. The report keeps what
// it read until it is regenerated.
const props = defineProps({
  source: { type: Object, default: null },
  projectId: { type: String, required: true },
})

const emit = defineEmits(['close'])

const { w } = useComplyWords()
const direction = usePageDirection()
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'

const target = computed(() => areaRoute(props.source?.area))

// The section the source's path names ("Govern › AI Systems › Art. 13").
const whereName = computed(() => {
  const parts = String(props.source?.where || '').split(' › ')
  return parts[1] || parts[0]
})

// The version the report was read from, where the row's record lives.
const goTo = computed(() => ({
  name: 'project.stage',
  params: { projectId: props.projectId, stage: target.value.stage, section: target.value.section },
}))

// A plain click goes there in this tab; a modified one opens a tab and
// leaves the drawer open.
const closeOnPlainClick = e => {
  if (!(e.ctrlKey || e.metaKey || e.shiftKey)) emit('close')
}
</script>
